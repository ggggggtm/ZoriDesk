package settingsmigration

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"loom-pi-rebuild/internal/productidentity"
)

type migrationFixture struct {
	home       string
	paths      productidentity.Paths
	legacyRoot string
	sourcePath string
}

func newMigrationFixture(t *testing.T) migrationFixture {
	t.Helper()
	rawHome, err := os.MkdirTemp("/tmp", "zdm-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(rawHome) })
	home, err := filepath.EvalSymlinks(rawHome)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(home, 0o700); err != nil {
		t.Fatal(err)
	}
	paths, err := productidentity.ForHome(home)
	if err != nil {
		t.Fatal(err)
	}
	legacyRoot := filepath.Join(home, "Library", "Application Support", "Loom")
	if err := os.MkdirAll(filepath.Join(legacyRoot, "state"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyRoot, "state", "loom.db"), []byte("legacy-db-sentinel"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyRoot, "state", "credential-vault.db"), []byte("legacy-vault-sentinel"), 0o600); err != nil {
		t.Fatal(err)
	}
	exportDir := filepath.Join(home, "exports")
	if err := os.MkdirAll(exportDir, 0o700); err != nil {
		t.Fatal(err)
	}
	fixtureBytes, err := os.ReadFile(filepath.Join("..", "..", "testdata", "settings-migration-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	sourcePath := filepath.Join(exportDir, "loom-settings-export.json")
	if err := os.WriteFile(sourcePath, fixtureBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	return migrationFixture{
		home:       home,
		paths:      paths,
		legacyRoot: legacyRoot,
		sourcePath: sourcePath,
	}
}

func treeSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := make(map[string]string)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		val := fmt.Sprintf("%o", info.Mode())
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			val += ":" + hex.EncodeToString(sum[:])
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			val += ":" + target
		}
		out[rel] = val
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (f migrationFixture) assertLegacyAndSourceUntouched(t *testing.T, origSource []byte) {
	t.Helper()
	db, err := os.ReadFile(filepath.Join(f.legacyRoot, "state", "loom.db"))
	if err != nil || string(db) != "legacy-db-sentinel" {
		t.Fatalf("legacy db changed: %q err=%v", db, err)
	}
	vault, err := os.ReadFile(filepath.Join(f.legacyRoot, "state", "credential-vault.db"))
	if err != nil || string(vault) != "legacy-vault-sentinel" {
		t.Fatalf("legacy vault changed: %q err=%v", vault, err)
	}
	src, err := os.ReadFile(f.sourcePath)
	if err != nil || string(src) != string(origSource) {
		t.Fatalf("source export file mutated: err=%v", err)
	}
}

func (f migrationFixture) seedTargetPreferences(t *testing.T, gen uint64, settings map[string]any) []byte {
	t.Helper()
	settingsDir := filepath.Join(f.paths.Root, "settings")
	if err := os.MkdirAll(filepath.Dir(f.paths.Root), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(f.paths.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(f.paths.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(settingsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(settingsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	raw, err := json.MarshalIndent(map[string]any{
		"format":         TargetFormatV1,
		"schema_version": SchemaVersionV1,
		"generation":     gen,
		"settings":       settings,
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')
	prefPath := filepath.Join(settingsDir, "preferences.json")
	if err := os.WriteFile(prefPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestSettingsMigrationPreviewIsReadOnlyAndDeterministic(t *testing.T) {
	f := newMigrationFixture(t)
	origSource, err := os.ReadFile(f.sourcePath)
	if err != nil {
		t.Fatal(err)
	}

	beforeClean := treeSnapshot(t, f.home)
	preview1, err := Preview(f.sourcePath, f.paths, PreviewOptions{
		SelectedKeys:   []string{"show_runtime_health_banner", "ui_density", "diagnostics_retention_days"},
		ConflictPolicy: ConflictKeepTarget,
	})
	if err != nil {
		t.Fatalf("clean preview failed: %v", err)
	}
	if !reflect.DeepEqual(beforeClean, treeSnapshot(t, f.home)) {
		t.Fatal("preview mutated filesystem")
	}
	if preview1.Format != ExportFormatV1 || preview1.SchemaVersion != SchemaVersionV1 || preview1.SourceProduct != "loom" {
		t.Fatalf("unexpected preview header: %+v", preview1)
	}
	wantNew := []string{"diagnostics_retention_days", "show_runtime_health_banner", "ui_density"}
	if !reflect.DeepEqual(preview1.NewKeys, wantNew) || len(preview1.ConflictKeys) != 0 || len(preview1.UnchangedKeys) != 0 {
		t.Fatalf("unexpected clean plan: new=%v conflict=%v unchanged=%v", preview1.NewKeys, preview1.ConflictKeys, preview1.UnchangedKeys)
	}
	if preview1.TargetGeneration != 0 || preview1.TargetSHA256 != AbsentDigest || len(preview1.PreviewDigest) != 64 {
		t.Fatalf("unexpected clean target metadata: %+v", preview1)
	}

	preview2, err := Preview(f.sourcePath, f.paths, PreviewOptions{
		SelectedKeys:   []string{"ui_density", "diagnostics_retention_days", "show_runtime_health_banner"},
		ConflictPolicy: ConflictKeepTarget,
	})
	if err != nil {
		t.Fatal(err)
	}
	if preview1.PreviewDigest != preview2.PreviewDigest {
		t.Fatalf("preview digest not deterministic across selection ordering: %s vs %s", preview1.PreviewDigest, preview2.PreviewDigest)
	}

	f.seedTargetPreferences(t, 2, map[string]any{
		"ui_density":                 "comfortable",
		"show_runtime_health_banner": true,
	})
	beforeExisting := treeSnapshot(t, f.home)
	preview3, err := Preview(f.sourcePath, f.paths, PreviewOptions{
		SelectedKeys:   []string{"ui_density", "diagnostics_retention_days", "show_runtime_health_banner"},
		ConflictPolicy: ConflictKeepTarget,
	})
	if err != nil {
		t.Fatalf("existing target preview failed: %v", err)
	}
	if !reflect.DeepEqual(beforeExisting, treeSnapshot(t, f.home)) {
		t.Fatal("preview against existing target mutated filesystem")
	}
	if !reflect.DeepEqual(preview3.NewKeys, []string{"diagnostics_retention_days"}) ||
		!reflect.DeepEqual(preview3.ConflictKeys, []string{"ui_density"}) ||
		!reflect.DeepEqual(preview3.UnchangedKeys, []string{"show_runtime_health_banner"}) {
		t.Fatalf("unexpected conflict plan: new=%v conflict=%v unchanged=%v", preview3.NewKeys, preview3.ConflictKeys, preview3.UnchangedKeys)
	}
	if preview3.TargetGeneration != 2 || preview3.PreviewDigest == preview1.PreviewDigest {
		t.Fatalf("preview did not bind target generation/state: %+v", preview3)
	}
	f.assertLegacyAndSourceUntouched(t, origSource)
}

func TestSettingsMigrationRejectsForbiddenFieldsAndUnsupportedSchemas(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		wantErr error
	}{
		{
			name:    "unsupported_schema_version",
			payload: `{"format":"zoridesk-settings-export-v1","schema_version":2,"source_product":"loom","settings":{"ui_density":"compact"}}`,
			wantErr: ErrUnsupportedSchema,
		},
		{
			name:    "unsupported_format",
			payload: `{"format":"loom-raw-export-v9","schema_version":1,"source_product":"loom","settings":{"ui_density":"compact"}}`,
			wantErr: ErrUnsupportedSchema,
		},
		{
			name:    "unknown_source_product",
			payload: `{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"other","settings":{"ui_density":"compact"}}`,
			wantErr: ErrUnsupportedSchema,
		},
		{
			name:    "forbidden_top_level_credentials",
			payload: `{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","api_key":"sk-secret-value-12345","settings":{"ui_density":"compact"}}`,
			wantErr: ErrForbiddenField,
		},
		{
			name:    "forbidden_setting_grant",
			payload: `{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","settings":{"ui_density":"compact","endpoint_grants":["https://example.com"]}}`,
			wantErr: ErrForbiddenField,
		},
		{
			name:    "forbidden_setting_vault_key",
			payload: `{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","settings":{"vault_passphrase":"super-secret-passphrase"}}`,
			wantErr: ErrForbiddenField,
		},
		{
			name:    "invalid_ui_density_value",
			payload: `{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","settings":{"ui_density":"giant"}}`,
			wantErr: ErrInvalidValue,
		},
		{
			name:    "out_of_range_retention_days",
			payload: `{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","settings":{"diagnostics_retention_days":365}}`,
			wantErr: ErrInvalidValue,
		},
		{
			name:    "float_retention_days",
			payload: `{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","settings":{"diagnostics_retention_days":14.5}}`,
			wantErr: ErrInvalidValue,
		},
		{
			name:    "empty_settings",
			payload: `{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","settings":{}}`,
			wantErr: ErrInvalidValue,
		},
		{
			name:    "trailing_json_document",
			payload: `{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","settings":{"ui_density":"compact"}}{"extra":true}`,
			wantErr: ErrUnsupportedSchema,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newMigrationFixture(t)
			badPath := filepath.Join(f.home, "exports", tc.name+".json")
			if err := os.WriteFile(badPath, []byte(tc.payload), 0o600); err != nil {
				t.Fatal(err)
			}
			before := treeSnapshot(t, f.home)
			_, err := Preview(badPath, f.paths, PreviewOptions{SelectedKeys: []string{"ui_density"}})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
			if strings.Contains(err.Error(), f.home) || strings.Contains(err.Error(), "sk-secret") || strings.Contains(err.Error(), "super-secret") {
				t.Fatalf("error disclosed path or secret: %q", err.Error())
			}
			if !reflect.DeepEqual(before, treeSnapshot(t, f.home)) {
				t.Fatal("rejected preview mutated filesystem")
			}
		})
	}

	t.Run("unsafe_source_symlink_and_permissions", func(t *testing.T) {
		f := newMigrationFixture(t)
		linkPath := filepath.Join(f.home, "exports", "link.json")
		if err := os.Symlink(f.sourcePath, linkPath); err != nil {
			t.Fatal(err)
		}
		if _, err := Preview(linkPath, f.paths, PreviewOptions{SelectedKeys: []string{"ui_density"}}); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("symlink source error = %v, want ErrUnsafePath", err)
		}
		if err := os.Chmod(f.sourcePath, 0o666); err != nil {
			t.Fatal(err)
		}
		if _, err := Preview(f.sourcePath, f.paths, PreviewOptions{SelectedKeys: []string{"ui_density"}}); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("world-writable source error = %v, want ErrUnsafePath", err)
		}
	})
}

func TestSettingsMigrationCommitConflictDefaultsAndExplicitOverwrite(t *testing.T) {
	f := newMigrationFixture(t)
	origSource, err := os.ReadFile(f.sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	f.seedTargetPreferences(t, 1, map[string]any{
		"ui_density": "comfortable",
	})

	selected := []string{"ui_density", "default_workspace_view", "diagnostics_retention_days"}
	preview, err := Preview(f.sourcePath, f.paths, PreviewOptions{
		SelectedKeys:   selected,
		ConflictPolicy: ConflictKeepTarget,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Default policy must keep existing target value and only apply non-conflicting keys.
	res, err := Commit(CommitRequest{
		SourcePath:             f.sourcePath,
		TargetPaths:            f.paths,
		SelectedKeys:           selected,
		ConflictPolicy:         "", // defaults to ConflictKeepTarget
		ConfirmedPreviewDigest: preview.PreviewDigest,
	})
	if err != nil {
		t.Fatalf("commit keep_target failed: %v", err)
	}
	if res.Replayed || res.Receipt.NewGeneration != 2 {
		t.Fatalf("unexpected commit result: %+v", res)
	}
	if !reflect.DeepEqual(res.Receipt.AppliedKeys, []string{"default_workspace_view", "diagnostics_retention_days"}) ||
		!reflect.DeepEqual(res.Receipt.SkippedConflicts, []string{"ui_density"}) {
		t.Fatalf("unexpected applied/skipped: %+v", res.Receipt)
	}

	stored, err := ReadTargetPreferences(f.paths)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Generation != 2 || stored.Settings.UIDensity == nil || *stored.Settings.UIDensity != "comfortable" ||
		stored.Settings.DefaultWorkspaceView == nil || *stored.Settings.DefaultWorkspaceView != "mission" ||
		stored.Settings.DiagnosticsRetentionDays == nil || *stored.Settings.DiagnosticsRetentionDays != 30 {
		t.Fatalf("unexpected stored preferences after keep_target: %+v", stored)
	}

	// Receipt file must be 0600 and contain no paths or raw setting values.
	receiptPath := filepath.Join(f.paths.Root, "settings", "migration-receipt.json")
	info, err := os.Stat(receiptPath)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("unexpected receipt permissions: err=%v mode=%v", err, info)
	}
	receiptBytes, err := os.ReadFile(receiptPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(receiptBytes), f.home) || strings.Contains(string(receiptBytes), "comfortable") || strings.Contains(string(receiptBytes), "mission") {
		t.Fatalf("receipt disclosed paths or raw values: %s", receiptBytes)
	}

	// Stale preview digest must be rejected with zero writes when policy changes.
	beforeStale := treeSnapshot(t, f.home)
	if _, err := Commit(CommitRequest{
		SourcePath:             f.sourcePath,
		TargetPaths:            f.paths,
		SelectedKeys:           []string{"ui_density"},
		ConflictPolicy:         ConflictOverwriteTarget,
		ConfirmedPreviewDigest: preview.PreviewDigest,
	}); !errors.Is(err, ErrPreviewStale) {
		t.Fatalf("stale digest error = %v, want ErrPreviewStale", err)
	}
	if !reflect.DeepEqual(beforeStale, treeSnapshot(t, f.home)) {
		t.Fatal("stale commit mutated filesystem")
	}

	// Explicit overwrite bound to fresh preview digest succeeds.
	overwritePreview, err := Preview(f.sourcePath, f.paths, PreviewOptions{
		SelectedKeys:   []string{"ui_density"},
		ConflictPolicy: ConflictOverwriteTarget,
	})
	if err != nil {
		t.Fatal(err)
	}
	overwriteRes, err := Commit(CommitRequest{
		SourcePath:             f.sourcePath,
		TargetPaths:            f.paths,
		SelectedKeys:           []string{"ui_density"},
		ConflictPolicy:         ConflictOverwriteTarget,
		ConfirmedPreviewDigest: overwritePreview.PreviewDigest,
	})
	if err != nil {
		t.Fatalf("explicit overwrite failed: %v", err)
	}
	if overwriteRes.Receipt.NewGeneration != 3 || !reflect.DeepEqual(overwriteRes.Receipt.AppliedKeys, []string{"ui_density"}) {
		t.Fatalf("unexpected overwrite receipt: %+v", overwriteRes.Receipt)
	}
	storedAfter, err := ReadTargetPreferences(f.paths)
	if err != nil || storedAfter.Settings.UIDensity == nil || *storedAfter.Settings.UIDensity != "compact" {
		t.Fatalf("expected compact after explicit overwrite, got %+v err=%v", storedAfter, err)
	}
	f.assertLegacyAndSourceUntouched(t, origSource)
}

func TestSettingsMigrationCommitIdempotentReplayAndGenerationBinding(t *testing.T) {
	f := newMigrationFixture(t)
	selected := []string{"ui_density", "sidebar_collapsed"}
	preview, err := Preview(f.sourcePath, f.paths, PreviewOptions{
		SelectedKeys:   selected,
		ConflictPolicy: ConflictKeepTarget,
	})
	if err != nil {
		t.Fatal(err)
	}

	req := CommitRequest{
		SourcePath:             f.sourcePath,
		TargetPaths:            f.paths,
		SelectedKeys:           selected,
		ConflictPolicy:         ConflictKeepTarget,
		ConfirmedPreviewDigest: preview.PreviewDigest,
	}
	first, err := Commit(req)
	if err != nil || first.Replayed {
		t.Fatalf("first commit failed: res=%+v err=%v", first, err)
	}
	afterFirst := treeSnapshot(t, f.home)

	replay, err := Commit(req)
	if err != nil || !replay.Replayed || !reflect.DeepEqual(replay.Receipt, first.Receipt) {
		t.Fatalf("idempotent replay failed: res=%+v err=%v", replay, err)
	}
	if !reflect.DeepEqual(afterFirst, treeSnapshot(t, f.home)) {
		t.Fatal("idempotent replay mutated filesystem")
	}

	// Mutating target after commit invalidates replay and requires fresh preview.
	f.seedTargetPreferences(t, 5, map[string]any{"ui_density": "comfortable"})
	beforeMismatch := treeSnapshot(t, f.home)
	if _, err := Commit(req); !errors.Is(err, ErrPreviewStale) {
		t.Fatalf("commit after external target change = %v, want ErrPreviewStale", err)
	}
	if !reflect.DeepEqual(beforeMismatch, treeSnapshot(t, f.home)) {
		t.Fatal("rejected commit after target change mutated filesystem")
	}
}

func TestSettingsMigrationRollbackAndCrashRecovery(t *testing.T) {
	t.Run("automatic_rollback_on_pre_commit_failure", func(t *testing.T) {
		for _, fault := range []faultPoint{faultAfterActiveReceipt, faultAfterSwapBeforeCommit} {
			f := newMigrationFixture(t)
			origSource, _ := os.ReadFile(f.sourcePath)
			f.seedTargetPreferences(t, 1, map[string]any{"ui_density": "comfortable"})
			before := treeSnapshot(t, f.home)

			preview, err := Preview(f.sourcePath, f.paths, PreviewOptions{
				SelectedKeys:   []string{"default_workspace_view"},
				ConflictPolicy: ConflictKeepTarget,
			})
			if err != nil {
				t.Fatal(err)
			}
			_, err = commitWithHooks(CommitRequest{
				SourcePath:             f.sourcePath,
				TargetPaths:            f.paths,
				SelectedKeys:           []string{"default_workspace_view"},
				ConflictPolicy:         ConflictKeepTarget,
				ConfirmedPreviewDigest: preview.PreviewDigest,
			}, commitHooks{failAt: fault})
			if err == nil {
				t.Fatalf("expected fault %v to fail", fault)
			}
			if !reflect.DeepEqual(before, treeSnapshot(t, f.home)) {
				t.Fatalf("automatic rollback for %v did not restore exact target bytes and modes", fault)
			}
			f.assertLegacyAndSourceUntouched(t, origSource)
		}
	})

	t.Run("crash_before_commit_recovers_backup", func(t *testing.T) {
		f := newMigrationFixture(t)
		origSource, _ := os.ReadFile(f.sourcePath)
		f.seedTargetPreferences(t, 2, map[string]any{"ui_density": "comfortable"})
		before := treeSnapshot(t, f.home)

		preview, err := Preview(f.sourcePath, f.paths, PreviewOptions{
			SelectedKeys:   []string{"default_workspace_view"},
			ConflictPolicy: ConflictKeepTarget,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, err = commitWithHooks(CommitRequest{
			SourcePath:             f.sourcePath,
			TargetPaths:            f.paths,
			SelectedKeys:           []string{"default_workspace_view"},
			ConflictPolicy:         ConflictKeepTarget,
			ConfirmedPreviewDigest: preview.PreviewDigest,
		}, commitHooks{crashAt: faultAfterSwapBeforeCommit})
		if err == nil {
			t.Fatal("simulated crash unexpectedly succeeded")
		}

		// Competing commit must fail closed with ErrRecoveryRequired and zero writes.
		crashed := treeSnapshot(t, f.home)
		if _, err := Commit(CommitRequest{
			SourcePath:             f.sourcePath,
			TargetPaths:            f.paths,
			SelectedKeys:           []string{"default_workspace_view"},
			ConflictPolicy:         ConflictKeepTarget,
			ConfirmedPreviewDigest: preview.PreviewDigest,
		}); !errors.Is(err, ErrRecoveryRequired) {
			t.Fatalf("competing commit during crash = %v, want ErrRecoveryRequired", err)
		}
		if !reflect.DeepEqual(crashed, treeSnapshot(t, f.home)) {
			t.Fatal("competing commit mutated crashed transaction")
		}

		rec, err := Recover(f.paths)
		if err != nil || rec.Action != RecoveryRestoredBackup {
			t.Fatalf("pre-commit recovery failed: res=%+v err=%v", rec, err)
		}
		if !reflect.DeepEqual(before, treeSnapshot(t, f.home)) {
			t.Fatal("pre-commit recovery did not restore exact backup bytes and modes")
		}
		f.assertLegacyAndSourceUntouched(t, origSource)
	})

	t.Run("crash_after_commit_finalizes_without_rollback", func(t *testing.T) {
		f := newMigrationFixture(t)
		origSource, _ := os.ReadFile(f.sourcePath)
		f.seedTargetPreferences(t, 1, map[string]any{"ui_density": "comfortable"})

		preview, err := Preview(f.sourcePath, f.paths, PreviewOptions{
			SelectedKeys:   []string{"default_workspace_view"},
			ConflictPolicy: ConflictKeepTarget,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, err = commitWithHooks(CommitRequest{
			SourcePath:             f.sourcePath,
			TargetPaths:            f.paths,
			SelectedKeys:           []string{"default_workspace_view"},
			ConflictPolicy:         ConflictKeepTarget,
			ConfirmedPreviewDigest: preview.PreviewDigest,
		}, commitHooks{crashAt: faultAfterCommitBeforeCleanup})
		if err == nil {
			t.Fatal("simulated post-commit crash unexpectedly succeeded")
		}

		rec, err := Recover(f.paths)
		if err != nil || rec.Action != RecoveryFinalizedCommitted {
			t.Fatalf("post-commit recovery failed: res=%+v err=%v", rec, err)
		}
		stored, err := ReadTargetPreferences(f.paths)
		if err != nil || stored.Generation != 2 || stored.Settings.DefaultWorkspaceView == nil || *stored.Settings.DefaultWorkspaceView != "mission" {
			t.Fatalf("post-commit recovery lost committed settings: %+v err=%v", stored, err)
		}
		if _, err := os.Lstat(filepath.Join(f.paths.Root, "settings", ".migration-transaction")); !os.IsNotExist(err) {
			t.Fatal("post-commit recovery left transaction dir behind")
		}
		f.assertLegacyAndSourceUntouched(t, origSource)
	})

	t.Run("corrupted_backup_refused_without_writes", func(t *testing.T) {
		f := newMigrationFixture(t)
		f.seedTargetPreferences(t, 1, map[string]any{"ui_density": "comfortable"})
		preview, err := Preview(f.sourcePath, f.paths, PreviewOptions{
			SelectedKeys:   []string{"default_workspace_view"},
			ConflictPolicy: ConflictKeepTarget,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = commitWithHooks(CommitRequest{
			SourcePath:             f.sourcePath,
			TargetPaths:            f.paths,
			SelectedKeys:           []string{"default_workspace_view"},
			ConflictPolicy:         ConflictKeepTarget,
			ConfirmedPreviewDigest: preview.PreviewDigest,
		}, commitHooks{crashAt: faultAfterSwapBeforeCommit})

		backupPath := filepath.Join(f.paths.Root, "settings", ".migration-transaction", "backup.json")
		if err := os.WriteFile(backupPath, []byte(`{"tampered":true}`), 0o600); err != nil {
			t.Fatal(err)
		}
		before := treeSnapshot(t, f.home)
		if _, err := Recover(f.paths); !errors.Is(err, ErrInvalidTransaction) {
			t.Fatalf("tampered backup recovery = %v, want ErrInvalidTransaction", err)
		}
		if !reflect.DeepEqual(before, treeSnapshot(t, f.home)) {
			t.Fatal("failed recovery on tampered backup mutated filesystem")
		}
	})
}

func TestSettingsMigrationConcurrentLockRejected(t *testing.T) {
	f := newMigrationFixture(t)
	f.seedTargetPreferences(t, 1, map[string]any{"ui_density": "comfortable"})
	preview, err := Preview(f.sourcePath, f.paths, PreviewOptions{
		SelectedKeys:   []string{"default_workspace_view"},
		ConflictPolicy: ConflictKeepTarget,
	})
	if err != nil {
		t.Fatal(err)
	}
	lockDir := filepath.Join(f.paths.Root, "settings", ".migration-lock")
	if err := os.Mkdir(lockDir, 0o700); err != nil {
		t.Fatal(err)
	}
	before := treeSnapshot(t, f.home)
	if _, err := Commit(CommitRequest{
		SourcePath:             f.sourcePath,
		TargetPaths:            f.paths,
		SelectedKeys:           []string{"default_workspace_view"},
		ConflictPolicy:         ConflictKeepTarget,
		ConfirmedPreviewDigest: preview.PreviewDigest,
	}); !errors.Is(err, ErrTargetLocked) {
		t.Fatalf("locked commit = %v, want ErrTargetLocked", err)
	}
	if _, err := Recover(f.paths); !errors.Is(err, ErrTargetLocked) {
		t.Fatalf("locked recover = %v, want ErrTargetLocked", err)
	}
	if !reflect.DeepEqual(before, treeSnapshot(t, f.home)) {
		t.Fatal("locked operations mutated filesystem")
	}
}
