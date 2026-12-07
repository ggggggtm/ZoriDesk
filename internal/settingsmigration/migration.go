// Package settingsmigration implements explicit, preview-bound migration of
// allowlisted non-authorization settings into ZoriDesk's private root.
// It never scans legacy roots, opens live databases, or migrates credentials,
// grants, approvals, or active session handles.
package settingsmigration

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"loom-pi-rebuild/internal/productidentity"
)

const (
	ExportFormatV1  = "zoridesk-settings-export-v1"
	TargetFormatV1  = "zoridesk-settings-preferences-v1"
	ReceiptFormatV1 = "zoridesk-settings-migration-receipt-v1"
	PreviewFormatV1 = "zoridesk-settings-preview-v1"
	SchemaVersionV1 = 1
	AbsentDigest    = "absent"

	maxSettingsFileBytes = 64 * 1024
)

type ConflictPolicy string

const (
	ConflictKeepTarget      ConflictPolicy = "keep_target"
	ConflictOverwriteTarget ConflictPolicy = "overwrite_target"
)

type RecoveryAction string

const (
	RecoveryRestoredBackup     RecoveryAction = "restored_backup"
	RecoveryFinalizedCommitted RecoveryAction = "finalized_committed"
)

var (
	ErrUnsafePath         = errors.New("unsafe settings migration path")
	ErrUnsupportedSchema  = errors.New("unsupported settings migration schema")
	ErrForbiddenField     = errors.New("forbidden or unknown settings field")
	ErrInvalidValue       = errors.New("invalid settings value")
	ErrInvalidSelection   = errors.New("invalid settings migration selection")
	ErrPreviewStale       = errors.New("settings migration preview is stale")
	ErrTargetLocked       = errors.New("settings migration target is locked")
	ErrRecoveryRequired   = errors.New("settings migration recovery required")
	ErrInvalidTransaction = errors.New("invalid settings migration transaction")
	ErrNoTransaction      = errors.New("no settings migration transaction to recover")
)

type NonAuthSettings struct {
	UIDensity                *string `json:"ui_density,omitempty"`
	DefaultWorkspaceView     *string `json:"default_workspace_view,omitempty"`
	SidebarCollapsed         *bool   `json:"sidebar_collapsed,omitempty"`
	DiagnosticsRetentionDays *int    `json:"diagnostics_retention_days,omitempty"`
	ShowRuntimeHealthBanner  *bool   `json:"show_runtime_health_banner,omitempty"`
}

type ExportDocument struct {
	Format        string          `json:"format"`
	SchemaVersion int             `json:"schema_version"`
	SourceProduct string          `json:"source_product"`
	Settings      NonAuthSettings `json:"settings"`
}

type TargetPreferences struct {
	Format        string          `json:"format"`
	SchemaVersion int             `json:"schema_version"`
	Generation    uint64          `json:"generation"`
	Settings      NonAuthSettings `json:"settings"`
}

type PreviewOptions struct {
	SelectedKeys   []string
	ConflictPolicy ConflictPolicy
}

type PreviewResult struct {
	Format           string
	SchemaVersion    int
	SourceProduct    string
	SourceSHA256     string
	SelectedKeys     []string
	ConflictPolicy   ConflictPolicy
	NewKeys          []string
	ConflictKeys     []string
	UnchangedKeys    []string
	TargetGeneration uint64
	TargetSHA256     string
	PreviewDigest    string
}

type CommitRequest struct {
	SourcePath             string
	TargetPaths            productidentity.Paths
	SelectedKeys           []string
	ConflictPolicy         ConflictPolicy
	ConfirmedPreviewDigest string
}

type Receipt struct {
	Format               string         `json:"format"`
	Phase                string         `json:"phase"`
	SourceSHA256         string         `json:"source_sha256"`
	PreviewDigest        string         `json:"preview_digest"`
	ConflictPolicy       ConflictPolicy `json:"conflict_policy"`
	SelectedKeys         []string       `json:"selected_keys"`
	AppliedKeys          []string       `json:"applied_keys"`
	SkippedConflicts     []string       `json:"skipped_conflicts"`
	PreviousGeneration   uint64         `json:"previous_generation"`
	NewGeneration        uint64         `json:"new_generation"`
	PreviousTargetSHA256 string         `json:"previous_target_sha256"`
	NewTargetSHA256      string         `json:"new_target_sha256"`
}

type CommitResult struct {
	Replayed bool
	Receipt  Receipt
}

type RecoverResult struct {
	Action  RecoveryAction
	Receipt Receipt
}

type faultPoint int

const (
	faultNone faultPoint = iota
	faultAfterActiveReceipt
	faultAfterSwapBeforeCommit
	faultAfterCommitBeforeCleanup
)

type commitHooks struct {
	failAt  faultPoint
	crashAt faultPoint
}

var errInjectedFault = errors.New("injected settings migration failure")

func Preview(sourcePath string, paths productidentity.Paths, opts PreviewOptions) (PreviewResult, error) {
	policy, err := normalizeConflictPolicy(opts.ConflictPolicy)
	if err != nil {
		return PreviewResult{}, err
	}
	sourceRaw, err := readSafeRegularFile(sourcePath, maxSettingsFileBytes, false)
	if err != nil {
		return PreviewResult{}, err
	}
	exportDoc, presentKeys, err := parseExportDocument(sourceRaw)
	if err != nil {
		return PreviewResult{}, err
	}
	selected, err := normalizeSelectedKeys(opts.SelectedKeys, presentKeys)
	if err != nil {
		return PreviewResult{}, err
	}
	targetPref, targetSHA, err := readTargetReadOnly(paths)
	if err != nil {
		return PreviewResult{}, err
	}
	return buildPreview(exportDoc, sha256Hex(sourceRaw), targetPref, targetSHA, selected, policy), nil
}

func ReadTargetPreferences(paths productidentity.Paths) (TargetPreferences, error) {
	pref, sha, err := readTargetReadOnly(paths)
	if err != nil {
		return TargetPreferences{}, err
	}
	if sha == AbsentDigest {
		return TargetPreferences{
			Format:        TargetFormatV1,
			SchemaVersion: SchemaVersionV1,
			Generation:    0,
		}, nil
	}
	return pref, nil
}

func Commit(req CommitRequest) (CommitResult, error) {
	return commitWithHooks(req, commitHooks{})
}

func commitWithHooks(req CommitRequest, hooks commitHooks) (CommitResult, error) {
	if len(req.ConfirmedPreviewDigest) != 64 {
		return CommitResult{}, ErrPreviewStale
	}
	policy, err := normalizeConflictPolicy(req.ConflictPolicy)
	if err != nil {
		return CommitResult{}, err
	}
	sourceRaw, err := readSafeRegularFile(req.SourcePath, maxSettingsFileBytes, false)
	if err != nil {
		return CommitResult{}, err
	}
	exportDoc, presentKeys, err := parseExportDocument(sourceRaw)
	if err != nil {
		return CommitResult{}, err
	}
	selected, err := normalizeSelectedKeys(req.SelectedKeys, presentKeys)
	if err != nil {
		return CommitResult{}, err
	}
	sourceSHA := sha256Hex(sourceRaw)

	// Validate target state before mutating/creating any target directory so
	// stale previews against an uninitialized target perform zero writes.
	targetPrefBefore, targetSHABefore, err := readTargetReadOnly(req.TargetPaths)
	if err != nil {
		return CommitResult{}, err
	}
	settingsDir := filepath.Join(req.TargetPaths.Root, "settings")
	settingsExists, err := dirExistsStrict(settingsDir)
	if err != nil {
		return CommitResult{}, err
	}
	if !settingsExists {
		preview := buildPreview(exportDoc, sourceSHA, targetPrefBefore, targetSHABefore, selected, policy)
		if preview.PreviewDigest != req.ConfirmedPreviewDigest {
			return CommitResult{}, ErrPreviewStale
		}
	}

	if err := prepareTargetSettingsDir(req.TargetPaths); err != nil {
		return CommitResult{}, err
	}
	unlock, err := acquireTargetLock(settingsDir)
	if err != nil {
		return CommitResult{}, err
	}
	defer unlock()

	txDir := filepath.Join(settingsDir, ".migration-transaction")
	if _, err := os.Lstat(txDir); err == nil {
		return CommitResult{}, ErrRecoveryRequired
	} else if !os.IsNotExist(err) {
		return CommitResult{}, ErrUnsafePath
	}

	targetPref, targetSHA, err := readTargetReadOnly(req.TargetPaths)
	if err != nil {
		return CommitResult{}, err
	}

	// Check completed receipt for exact idempotent replay before checking staleness.
	completedPath := filepath.Join(settingsDir, "migration-receipt.json")
	if _, err := os.Lstat(completedPath); err == nil {
		completedRaw, err := readSafeRegularFile(completedPath, maxSettingsFileBytes, true)
		if err != nil {
			return CommitResult{}, err
		}
		completed, err := parseReceipt(completedRaw)
		if err != nil {
			return CommitResult{}, err
		}
		if completed.Phase == "committed" &&
			completed.PreviewDigest == req.ConfirmedPreviewDigest &&
			completed.SourceSHA256 == sourceSHA &&
			completed.ConflictPolicy == policy &&
			equalStringSlices(completed.SelectedKeys, selected) &&
			completed.NewGeneration == targetPref.Generation &&
			completed.NewTargetSHA256 == targetSHA {
			return CommitResult{Replayed: true, Receipt: completed}, nil
		}
	} else if !os.IsNotExist(err) {
		return CommitResult{}, ErrUnsafePath
	}

	preview := buildPreview(exportDoc, sourceSHA, targetPref, targetSHA, selected, policy)
	if preview.PreviewDigest != req.ConfirmedPreviewDigest {
		return CommitResult{}, ErrPreviewStale
	}

	merged, applied, skipped := mergeSettings(targetPref, exportDoc.Settings, selected, policy)
	stagedBytes, err := marshalTargetPreferences(merged)
	if err != nil {
		return CommitResult{}, err
	}
	// Re-parse staged bytes strictly before creating transaction artifacts.
	if _, err := parseTargetPreferences(stagedBytes); err != nil {
		return CommitResult{}, err
	}
	newTargetSHA := sha256Hex(stagedBytes)

	if err := os.Mkdir(txDir, 0o700); err != nil {
		return CommitResult{}, ErrRecoveryRequired
	}

	prefPath := filepath.Join(settingsDir, "preferences.json")
	var backupBytes []byte
	if targetSHA != AbsentDigest {
		backupBytes, err = readSafeRegularFile(prefPath, maxSettingsFileBytes, true)
		if err != nil || sha256Hex(backupBytes) != targetSHA {
			_ = os.RemoveAll(txDir)
			return CommitResult{}, ErrPreviewStale
		}
		if err := writePrivateFileAtomic(txDir, "backup.json", backupBytes); err != nil {
			_ = os.RemoveAll(txDir)
			return CommitResult{}, err
		}
	}

	if err := writePrivateFileAtomic(txDir, "staged.json", stagedBytes); err != nil {
		_ = os.RemoveAll(txDir)
		return CommitResult{}, err
	}

	receipt := Receipt{
		Format:               ReceiptFormatV1,
		Phase:                "active",
		SourceSHA256:         sourceSHA,
		PreviewDigest:        preview.PreviewDigest,
		ConflictPolicy:       policy,
		SelectedKeys:         selected,
		AppliedKeys:          applied,
		SkippedConflicts:     skipped,
		PreviousGeneration:   targetPref.Generation,
		NewGeneration:        merged.Generation,
		PreviousTargetSHA256: targetSHA,
		NewTargetSHA256:      newTargetSHA,
	}
	receiptBytes, err := marshalReceipt(receipt)
	if err != nil {
		_ = os.RemoveAll(txDir)
		return CommitResult{}, err
	}
	if err := writePrivateFileAtomic(txDir, "receipt.json", receiptBytes); err != nil {
		_ = os.RemoveAll(txDir)
		return CommitResult{}, err
	}

	rollbackPreCommit := func(cause error) (CommitResult, error) {
		if err := restoreTargetFromBackup(settingsDir, txDir, targetSHA); err != nil {
			return CommitResult{}, ErrRecoveryRequired
		}
		if err := os.RemoveAll(txDir); err != nil {
			return CommitResult{}, ErrRecoveryRequired
		}
		return CommitResult{}, cause
	}

	if hooks.crashAt == faultAfterActiveReceipt {
		return CommitResult{}, errInjectedFault
	}
	if hooks.failAt == faultAfterActiveReceipt {
		return rollbackPreCommit(errInjectedFault)
	}

	if err := os.Rename(filepath.Join(txDir, "staged.json"), prefPath); err != nil {
		return rollbackPreCommit(err)
	}
	if err := syncDir(settingsDir); err != nil {
		return rollbackPreCommit(err)
	}

	if hooks.crashAt == faultAfterSwapBeforeCommit {
		return CommitResult{}, errInjectedFault
	}
	if hooks.failAt == faultAfterSwapBeforeCommit {
		return rollbackPreCommit(errInjectedFault)
	}

	receipt.Phase = "committed"
	committedBytes, err := marshalReceipt(receipt)
	if err != nil {
		return rollbackPreCommit(err)
	}
	if err := writePrivateFileAtomic(settingsDir, "migration-receipt.json", committedBytes); err != nil {
		return rollbackPreCommit(err)
	}
	if err := writePrivateFileAtomic(txDir, "receipt.json", committedBytes); err != nil {
		return CommitResult{}, ErrRecoveryRequired
	}

	if hooks.crashAt == faultAfterCommitBeforeCleanup {
		return CommitResult{}, errInjectedFault
	}

	if err := os.RemoveAll(txDir); err != nil {
		return CommitResult{}, ErrRecoveryRequired
	}
	return CommitResult{Replayed: false, Receipt: receipt}, nil
}

func Recover(paths productidentity.Paths) (RecoverResult, error) {
	settingsDir := filepath.Join(paths.Root, "settings")
	if _, _, err := readTargetReadOnly(paths); err != nil && !errors.Is(err, ErrUnsupportedSchema) {
		// Still ensure ancestors are strictly valid before touching anything.
		if ancErr := validateTargetAncestors(paths, false); ancErr != nil {
			return RecoverResult{}, ancErr
		}
	}
	if err := validateTargetAncestors(paths, false); err != nil {
		return RecoverResult{}, err
	}
	exists, err := dirExistsStrict(settingsDir)
	if err != nil {
		return RecoverResult{}, err
	}
	if !exists {
		return RecoverResult{}, ErrNoTransaction
	}

	unlock, err := acquireTargetLock(settingsDir)
	if err != nil {
		return RecoverResult{}, err
	}
	defer unlock()

	txDir := filepath.Join(settingsDir, ".migration-transaction")
	txInfo, err := os.Lstat(txDir)
	if err != nil {
		if os.IsNotExist(err) {
			return RecoverResult{}, ErrNoTransaction
		}
		return RecoverResult{}, ErrInvalidTransaction
	}
	if !txInfo.IsDir() || txInfo.Mode()&os.ModeSymlink != 0 || txInfo.Mode().Perm() != 0o700 {
		return RecoverResult{}, ErrInvalidTransaction
	}
	txStat, ok := txInfo.Sys().(*syscall.Stat_t)
	if !ok || txStat.Uid != uint32(os.Geteuid()) {
		return RecoverResult{}, ErrInvalidTransaction
	}
	entries, err := os.ReadDir(txDir)
	if err != nil {
		return RecoverResult{}, ErrInvalidTransaction
	}
	for _, entry := range entries {
		switch entry.Name() {
		case "receipt.json", "backup.json", "staged.json":
		default:
			return RecoverResult{}, ErrInvalidTransaction
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return RecoverResult{}, ErrInvalidTransaction
		}
	}

	receiptRaw, err := readSafeRegularFile(filepath.Join(txDir, "receipt.json"), maxSettingsFileBytes, true)
	if err != nil {
		return RecoverResult{}, ErrInvalidTransaction
	}
	receipt, err := parseReceipt(receiptRaw)
	if err != nil {
		return RecoverResult{}, ErrInvalidTransaction
	}

	prefPath := filepath.Join(settingsDir, "preferences.json")
	switch receipt.Phase {
	case "active":
		if err := restoreTargetFromBackup(settingsDir, txDir, receipt.PreviousTargetSHA256); err != nil {
			return RecoverResult{}, ErrInvalidTransaction
		}
		if err := os.RemoveAll(txDir); err != nil {
			return RecoverResult{}, ErrRecoveryRequired
		}
		return RecoverResult{Action: RecoveryRestoredBackup, Receipt: receipt}, nil
	case "committed":
		prefRaw, err := readSafeRegularFile(prefPath, maxSettingsFileBytes, true)
		if err != nil || sha256Hex(prefRaw) != receipt.NewTargetSHA256 {
			return RecoverResult{}, ErrInvalidTransaction
		}
		if _, err := parseTargetPreferences(prefRaw); err != nil {
			return RecoverResult{}, ErrInvalidTransaction
		}
		completedRaw, err := readSafeRegularFile(filepath.Join(settingsDir, "migration-receipt.json"), maxSettingsFileBytes, true)
		if err != nil {
			return RecoverResult{}, ErrInvalidTransaction
		}
		completed, err := parseReceipt(completedRaw)
		if err != nil || completed.Phase != "committed" ||
			completed.PreviewDigest != receipt.PreviewDigest ||
			completed.NewTargetSHA256 != receipt.NewTargetSHA256 {
			return RecoverResult{}, ErrInvalidTransaction
		}
		if err := os.RemoveAll(txDir); err != nil {
			return RecoverResult{}, ErrRecoveryRequired
		}
		return RecoverResult{Action: RecoveryFinalizedCommitted, Receipt: receipt}, nil
	default:
		return RecoverResult{}, ErrInvalidTransaction
	}
}

func restoreTargetFromBackup(settingsDir, txDir, expectedPrevSHA string) error {
	prefPath := filepath.Join(settingsDir, "preferences.json")
	if expectedPrevSHA == AbsentDigest {
		if _, err := os.Lstat(prefPath); err == nil {
			if err := os.Remove(prefPath); err != nil {
				return err
			}
			return syncDir(settingsDir)
		} else if !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	backupRaw, err := readSafeRegularFile(filepath.Join(txDir, "backup.json"), maxSettingsFileBytes, true)
	if err != nil {
		return ErrInvalidTransaction
	}
	if sha256Hex(backupRaw) != expectedPrevSHA {
		return ErrInvalidTransaction
	}
	if _, err := parseTargetPreferences(backupRaw); err != nil {
		return ErrInvalidTransaction
	}
	if err := writePrivateFileAtomic(settingsDir, "preferences.json", backupRaw); err != nil {
		return err
	}
	verifyRaw, err := readSafeRegularFile(prefPath, maxSettingsFileBytes, true)
	if err != nil || sha256Hex(verifyRaw) != expectedPrevSHA {
		return ErrInvalidTransaction
	}
	return nil
}

func buildPreview(exportDoc ExportDocument, sourceSHA string, target TargetPreferences, targetSHA string, selected []string, policy ConflictPolicy) PreviewResult {
	var newKeys, conflictKeys, unchangedKeys []string
	for _, key := range selected {
		srcVal, _ := exportDoc.Settings.valueForKey(key)
		dstVal, exists := target.Settings.valueForKey(key)
		if !exists {
			newKeys = append(newKeys, key)
		} else if reflectEqualScalar(srcVal, dstVal) {
			unchangedKeys = append(unchangedKeys, key)
		} else {
			conflictKeys = append(conflictKeys, key)
		}
	}
	digest := CanonicalPreviewDigest(
		exportDoc.Format,
		exportDoc.SchemaVersion,
		exportDoc.SourceProduct,
		sourceSHA,
		selected,
		policy,
		target.Generation,
		targetSHA,
	)
	return PreviewResult{
		Format:           exportDoc.Format,
		SchemaVersion:    exportDoc.SchemaVersion,
		SourceProduct:    exportDoc.SourceProduct,
		SourceSHA256:     sourceSHA,
		SelectedKeys:     selected,
		ConflictPolicy:   policy,
		NewKeys:          newKeys,
		ConflictKeys:     conflictKeys,
		UnchangedKeys:    unchangedKeys,
		TargetGeneration: target.Generation,
		TargetSHA256:     targetSHA,
		PreviewDigest:    digest,
	}
}

func CanonicalPreviewDigest(
	format string,
	schemaVersion int,
	sourceProduct string,
	sourceSHA256 string,
	selectedKeys []string,
	policy ConflictPolicy,
	targetGeneration uint64,
	targetSHA256 string,
) string {
	sorted := append([]string(nil), selectedKeys...)
	sort.Strings(sorted)
	canonical := fmt.Sprintf(
		"%s\nformat=%s\nschema_version=%d\nsource_product=%s\nsource_sha256=%s\nselected_keys=%s\nconflict_policy=%s\ntarget_generation=%d\ntarget_sha256=%s\n",
		PreviewFormatV1,
		format,
		schemaVersion,
		sourceProduct,
		sourceSHA256,
		strings.Join(sorted, ","),
		policy,
		targetGeneration,
		targetSHA256,
	)
	return sha256Hex([]byte(canonical))
}

func mergeSettings(target TargetPreferences, source NonAuthSettings, selected []string, policy ConflictPolicy) (TargetPreferences, []string, []string) {
	merged := TargetPreferences{
		Format:        TargetFormatV1,
		SchemaVersion: SchemaVersionV1,
		Generation:    target.Generation + 1,
		Settings:      cloneSettings(target.Settings),
	}
	var applied, skipped []string
	for _, key := range selected {
		srcVal, ok := source.valueForKey(key)
		if !ok {
			continue
		}
		dstVal, exists := merged.Settings.valueForKey(key)
		if exists && !reflectEqualScalar(srcVal, dstVal) {
			if policy == ConflictKeepTarget {
				skipped = append(skipped, key)
				continue
			}
			merged.Settings.setValueForKey(key, srcVal)
			applied = append(applied, key)
			continue
		}
		if !exists {
			merged.Settings.setValueForKey(key, srcVal)
			applied = append(applied, key)
		}
	}
	return merged, applied, skipped
}

func cloneSettings(s NonAuthSettings) NonAuthSettings {
	var out NonAuthSettings
	if s.UIDensity != nil {
		v := *s.UIDensity
		out.UIDensity = &v
	}
	if s.DefaultWorkspaceView != nil {
		v := *s.DefaultWorkspaceView
		out.DefaultWorkspaceView = &v
	}
	if s.SidebarCollapsed != nil {
		v := *s.SidebarCollapsed
		out.SidebarCollapsed = &v
	}
	if s.DiagnosticsRetentionDays != nil {
		v := *s.DiagnosticsRetentionDays
		out.DiagnosticsRetentionDays = &v
	}
	if s.ShowRuntimeHealthBanner != nil {
		v := *s.ShowRuntimeHealthBanner
		out.ShowRuntimeHealthBanner = &v
	}
	return out
}

func (s NonAuthSettings) valueForKey(key string) (any, bool) {
	switch key {
	case "ui_density":
		if s.UIDensity != nil {
			return *s.UIDensity, true
		}
	case "default_workspace_view":
		if s.DefaultWorkspaceView != nil {
			return *s.DefaultWorkspaceView, true
		}
	case "sidebar_collapsed":
		if s.SidebarCollapsed != nil {
			return *s.SidebarCollapsed, true
		}
	case "diagnostics_retention_days":
		if s.DiagnosticsRetentionDays != nil {
			return *s.DiagnosticsRetentionDays, true
		}
	case "show_runtime_health_banner":
		if s.ShowRuntimeHealthBanner != nil {
			return *s.ShowRuntimeHealthBanner, true
		}
	}
	return nil, false
}

func (s *NonAuthSettings) setValueForKey(key string, val any) {
	switch key {
	case "ui_density":
		v := val.(string)
		s.UIDensity = &v
	case "default_workspace_view":
		v := val.(string)
		s.DefaultWorkspaceView = &v
	case "sidebar_collapsed":
		v := val.(bool)
		s.SidebarCollapsed = &v
	case "diagnostics_retention_days":
		v := val.(int)
		s.DiagnosticsRetentionDays = &v
	case "show_runtime_health_banner":
		v := val.(bool)
		s.ShowRuntimeHealthBanner = &v
	}
}

func reflectEqualScalar(a, b any) bool {
	return a == b
}

func normalizeConflictPolicy(p ConflictPolicy) (ConflictPolicy, error) {
	switch p {
	case "", ConflictKeepTarget:
		return ConflictKeepTarget, nil
	case ConflictOverwriteTarget:
		return ConflictOverwriteTarget, nil
	default:
		return "", ErrInvalidSelection
	}
}

func normalizeSelectedKeys(requested []string, present map[string]bool) ([]string, error) {
	if len(requested) == 0 {
		return nil, ErrInvalidSelection
	}
	seen := make(map[string]bool, len(requested))
	out := make([]string, 0, len(requested))
	for _, key := range requested {
		if !isAllowedSettingKey(key) || !present[key] {
			return nil, ErrInvalidSelection
		}
		if !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out, nil
}

func isAllowedSettingKey(key string) bool {
	switch key {
	case "ui_density", "default_workspace_view", "sidebar_collapsed",
		"diagnostics_retention_days", "show_runtime_health_banner":
		return true
	default:
		return false
	}
}

func decodeSingleObject(raw []byte) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var obj map[string]json.RawMessage
	if err := dec.Decode(&obj); err != nil || obj == nil {
		return nil, ErrUnsupportedSchema
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return nil, ErrUnsupportedSchema
	}
	return obj, nil
}

func parseExportDocument(raw []byte) (ExportDocument, map[string]bool, error) {
	obj, err := decodeSingleObject(raw)
	if err != nil {
		return ExportDocument{}, nil, err
	}
	for k := range obj {
		switch k {
		case "format", "schema_version", "source_product", "settings":
		default:
			return ExportDocument{}, nil, ErrForbiddenField
		}
	}
	formatStr, err := decodeStrictString(obj["format"])
	if err != nil || formatStr != ExportFormatV1 {
		return ExportDocument{}, nil, ErrUnsupportedSchema
	}
	version, err := decodeStrictInt(obj["schema_version"])
	if err != nil || version != SchemaVersionV1 {
		return ExportDocument{}, nil, ErrUnsupportedSchema
	}
	sourceProduct, err := decodeStrictString(obj["source_product"])
	if err != nil || (sourceProduct != "loom" && sourceProduct != "zoridesk") {
		return ExportDocument{}, nil, ErrUnsupportedSchema
	}
	settings, present, err := parseSettingsObject(obj["settings"], true)
	if err != nil {
		return ExportDocument{}, nil, err
	}
	return ExportDocument{
		Format:        formatStr,
		SchemaVersion: version,
		SourceProduct: sourceProduct,
		Settings:      settings,
	}, present, nil
}

func parseTargetPreferences(raw []byte) (TargetPreferences, error) {
	obj, err := decodeSingleObject(raw)
	if err != nil {
		return TargetPreferences{}, err
	}
	for k := range obj {
		switch k {
		case "format", "schema_version", "generation", "settings":
		default:
			return TargetPreferences{}, ErrForbiddenField
		}
	}
	formatStr, err := decodeStrictString(obj["format"])
	if err != nil || formatStr != TargetFormatV1 {
		return TargetPreferences{}, ErrUnsupportedSchema
	}
	version, err := decodeStrictInt(obj["schema_version"])
	if err != nil || version != SchemaVersionV1 {
		return TargetPreferences{}, ErrUnsupportedSchema
	}
	gen, err := decodeStrictUint64(obj["generation"])
	if err != nil {
		return TargetPreferences{}, ErrUnsupportedSchema
	}
	settings, _, err := parseSettingsObject(obj["settings"], false)
	if err != nil {
		return TargetPreferences{}, err
	}
	return TargetPreferences{
		Format:        formatStr,
		SchemaVersion: version,
		Generation:    gen,
		Settings:      settings,
	}, nil
}

func parseSettingsObject(raw json.RawMessage, requireNonEmpty bool) (NonAuthSettings, map[string]bool, error) {
	if len(raw) == 0 {
		return NonAuthSettings{}, nil, ErrUnsupportedSchema
	}
	obj, err := decodeSingleObject(raw)
	if err != nil {
		return NonAuthSettings{}, nil, ErrUnsupportedSchema
	}
	if requireNonEmpty && len(obj) == 0 {
		return NonAuthSettings{}, nil, ErrInvalidValue
	}
	var out NonAuthSettings
	present := make(map[string]bool, len(obj))
	for k, v := range obj {
		if !isAllowedSettingKey(k) {
			return NonAuthSettings{}, nil, ErrForbiddenField
		}
		switch k {
		case "ui_density":
			s, err := decodeStrictString(v)
			if err != nil || (s != "comfortable" && s != "compact") {
				return NonAuthSettings{}, nil, ErrInvalidValue
			}
			out.UIDensity = &s
		case "default_workspace_view":
			s, err := decodeStrictString(v)
			if err != nil || (s != "chat" && s != "mission" && s != "roundtable") {
				return NonAuthSettings{}, nil, ErrInvalidValue
			}
			out.DefaultWorkspaceView = &s
		case "sidebar_collapsed":
			b, err := decodeStrictBool(v)
			if err != nil {
				return NonAuthSettings{}, nil, ErrInvalidValue
			}
			out.SidebarCollapsed = &b
		case "diagnostics_retention_days":
			n, err := decodeStrictInt(v)
			if err != nil || n < 1 || n > 90 {
				return NonAuthSettings{}, nil, ErrInvalidValue
			}
			out.DiagnosticsRetentionDays = &n
		case "show_runtime_health_banner":
			b, err := decodeStrictBool(v)
			if err != nil {
				return NonAuthSettings{}, nil, ErrInvalidValue
			}
			out.ShowRuntimeHealthBanner = &b
		}
		present[k] = true
	}
	return out, present, nil
}

func parseReceipt(raw []byte) (Receipt, error) {
	obj, err := decodeSingleObject(raw)
	if err != nil {
		return Receipt{}, ErrInvalidTransaction
	}
	for k := range obj {
		switch k {
		case "format", "phase", "source_sha256", "preview_digest", "conflict_policy",
			"selected_keys", "applied_keys", "skipped_conflicts", "previous_generation",
			"new_generation", "previous_target_sha256", "new_target_sha256":
		default:
			return Receipt{}, ErrInvalidTransaction
		}
	}
	var r Receipt
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return Receipt{}, ErrInvalidTransaction
	}
	if r.Format != ReceiptFormatV1 || (r.Phase != "active" && r.Phase != "committed") {
		return Receipt{}, ErrInvalidTransaction
	}
	if !isHexDigest(r.SourceSHA256) || !isHexDigest(r.PreviewDigest) || !isHexDigest(r.NewTargetSHA256) {
		return Receipt{}, ErrInvalidTransaction
	}
	if r.PreviousTargetSHA256 != AbsentDigest && !isHexDigest(r.PreviousTargetSHA256) {
		return Receipt{}, ErrInvalidTransaction
	}
	if _, err := normalizeConflictPolicy(r.ConflictPolicy); err != nil {
		return Receipt{}, ErrInvalidTransaction
	}
	if len(r.SelectedKeys) == 0 {
		return Receipt{}, ErrInvalidTransaction
	}
	for _, list := range [][]string{r.SelectedKeys, r.AppliedKeys, r.SkippedConflicts} {
		for _, k := range list {
			if !isAllowedSettingKey(k) {
				return Receipt{}, ErrInvalidTransaction
			}
		}
	}
	return r, nil
}

func decodeStrictString(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return "", ErrInvalidValue
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", ErrInvalidValue
	}
	return s, nil
}

func decodeStrictBool(raw json.RawMessage) (bool, error) {
	trimmed := bytes.TrimSpace(raw)
	if !bytes.Equal(trimmed, []byte("true")) && !bytes.Equal(trimmed, []byte("false")) {
		return false, ErrInvalidValue
	}
	var b bool
	if err := json.Unmarshal(trimmed, &b); err != nil {
		return false, ErrInvalidValue
	}
	return b, nil
}

func decodeStrictInt(raw json.RawMessage) (int, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || strings.ContainsAny(trimmed, ".eE+") {
		return 0, ErrInvalidValue
	}
	n, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, ErrInvalidValue
	}
	return n, nil
}

func decodeStrictUint64(raw json.RawMessage) (uint64, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || strings.ContainsAny(trimmed, ".eE+-") {
		return 0, ErrInvalidValue
	}
	n, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil {
		return 0, ErrInvalidValue
	}
	return n, nil
}

func isHexDigest(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func readTargetReadOnly(paths productidentity.Paths) (TargetPreferences, string, error) {
	if err := validateTargetAncestors(paths, false); err != nil {
		return TargetPreferences{}, "", err
	}
	prefPath := filepath.Join(paths.Root, "settings", "preferences.json")
	if _, err := os.Lstat(prefPath); err != nil {
		if os.IsNotExist(err) {
			return TargetPreferences{
				Format:        TargetFormatV1,
				SchemaVersion: SchemaVersionV1,
				Generation:    0,
			}, AbsentDigest, nil
		}
		return TargetPreferences{}, "", ErrUnsafePath
	}
	raw, err := readSafeRegularFile(prefPath, maxSettingsFileBytes, true)
	if err != nil {
		return TargetPreferences{}, "", err
	}
	pref, err := parseTargetPreferences(raw)
	if err != nil {
		return TargetPreferences{}, "", err
	}
	return pref, sha256Hex(raw), nil
}

func validateTargetAncestors(paths productidentity.Paths, createMissing bool) error {
	home := filepath.Dir(filepath.Dir(filepath.Dir(paths.Root)))
	expected, err := productidentity.ForHome(home)
	if err != nil || expected.Root != paths.Root {
		return ErrUnsafePath
	}
	ancestors := []string{
		home,
		filepath.Join(home, "Library"),
		filepath.Join(home, "Library", "Application Support"),
		paths.Root,
		filepath.Join(paths.Root, "settings"),
	}
	euid := uint32(os.Geteuid())
	for i, dir := range ancestors {
		info, err := os.Lstat(dir)
		if err != nil {
			if os.IsNotExist(err) {
				if !createMissing {
					if i == 0 {
						return ErrUnsafePath
					}
					return nil
				}
				if i == 0 {
					return ErrUnsafePath
				}
				if mkErr := os.Mkdir(dir, 0o700); mkErr != nil {
					return ErrUnsafePath
				}
				info, err = os.Lstat(dir)
				if err != nil {
					return ErrUnsafePath
				}
			} else {
				return ErrUnsafePath
			}
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return ErrUnsafePath
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok || st.Uid != euid || info.Mode().Perm()&0o022 != 0 {
			return ErrUnsafePath
		}
		if (i >= 3) && info.Mode().Perm() != 0o700 {
			return ErrUnsafePath
		}
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil || resolved != dir {
			return ErrUnsafePath
		}
	}
	return nil
}

func prepareTargetSettingsDir(paths productidentity.Paths) error {
	return validateTargetAncestors(paths, true)
}

func dirExistsStrict(dir string) (bool, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, ErrUnsafePath
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return false, ErrUnsafePath
	}
	return true, nil
}

func readSafeRegularFile(path string, maxBytes int64, requireMode0600 bool) ([]byte, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || strings.ContainsRune(path, 0) {
		return nil, ErrUnsafePath
	}
	parent := filepath.Dir(path)
	parentInfo, err := os.Lstat(parent)
	if err != nil || !parentInfo.IsDir() || parentInfo.Mode()&os.ModeSymlink != 0 {
		return nil, ErrUnsafePath
	}
	parentResolved, err := filepath.EvalSymlinks(parent)
	if err != nil || parentResolved != parent {
		return nil, ErrUnsafePath
	}
	euid := uint32(os.Geteuid())
	if pst, ok := parentInfo.Sys().(*syscall.Stat_t); !ok || pst.Uid != euid || parentInfo.Mode().Perm()&0o022 != 0 {
		return nil, ErrUnsafePath
	}

	linfo, err := os.Lstat(path)
	if err != nil || !linfo.Mode().IsRegular() || linfo.Mode()&os.ModeSymlink != 0 {
		return nil, ErrUnsafePath
	}
	lst, ok := linfo.Sys().(*syscall.Stat_t)
	if !ok || lst.Uid != euid || uint64(lst.Nlink) != 1 || linfo.Mode().Perm()&0o022 != 0 {
		return nil, ErrUnsafePath
	}
	if requireMode0600 && linfo.Mode().Perm() != 0o600 {
		return nil, ErrUnsafePath
	}
	if linfo.Size() < 0 || linfo.Size() > maxBytes {
		return nil, ErrUnsafePath
	}

	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, ErrUnsafePath
	}
	defer f.Close()

	finfo, err := f.Stat()
	if err != nil || !finfo.Mode().IsRegular() {
		return nil, ErrUnsafePath
	}
	fst, ok := finfo.Sys().(*syscall.Stat_t)
	if !ok || fst.Dev != lst.Dev || fst.Ino != lst.Ino || fst.Uid != euid || uint64(fst.Nlink) != 1 {
		return nil, ErrUnsafePath
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil || int64(len(data)) > maxBytes {
		return nil, ErrUnsafePath
	}
	return data, nil
}

func acquireTargetLock(settingsDir string) (func(), error) {
	lockDir := filepath.Join(settingsDir, ".migration-lock")
	if err := os.Mkdir(lockDir, 0o700); err != nil {
		return nil, ErrTargetLocked
	}
	return func() {
		_ = os.Remove(lockDir)
	}, nil
}

func writePrivateFileAtomic(dir, name string, data []byte) error {
	tmp, err := os.CreateTemp(dir, "."+name+".tmp.*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, filepath.Join(dir, name)); err != nil {
		return err
	}
	cleanupTmp = false
	return syncDir(dir)
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func marshalTargetPreferences(p TargetPreferences) ([]byte, error) {
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

func marshalReceipt(r Receipt) ([]byte, error) {
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
