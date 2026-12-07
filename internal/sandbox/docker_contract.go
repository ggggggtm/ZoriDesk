package sandbox

import (
	"context"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	DockerBackendName   = "docker"
	DockerContractID    = "docker-sandbox-v1"
	DockerNamePrefix    = "zoridesk-"
	DockerWorkspaceRoot = "/workspace"

	DockerLabelManaged    = "io.github.ggggggtm.zoridesk.managed"
	DockerLabelContract   = "io.github.ggggggtm.zoridesk.contract"
	DockerLabelInstanceID = "io.github.ggggggtm.zoridesk.instance_id"
	DockerLabelJobID      = "io.github.ggggggtm.zoridesk.job_id"
	DockerLabelRunID      = "io.github.ggggggtm.zoridesk.run_id"
	DockerLabelGeneration = "io.github.ggggggtm.zoridesk.generation"

	minDockerMemoryBytes = 16 << 20
	maxDockerMemoryBytes = 16 << 30
	defDockerMemoryBytes = 512 << 20

	minDockerNanoCPUs = 100_000_000    // 0.1 CPU
	maxDockerNanoCPUs = 16_000_000_000 // 16 CPUs
	defDockerNanoCPUs = 1_000_000_000  // 1.0 CPU

	minDockerPidsLimit = 16
	maxDockerPidsLimit = 4096
	defDockerPidsLimit = 128

	minDockerTmpfsBytes = 4 << 20
	maxDockerTmpfsBytes = 1 << 30
	defDockerTmpfsBytes = 64 << 20

	maxDockerEnvVars      = 32
	maxDockerEnvValueSize = 4096
)

type DockerNetworkMode string

const (
	DockerNetworkNone DockerNetworkMode = "none"
)

var (
	ErrCapabilityUnsupported = errors.New("sandbox backend capability unsupported")
	ErrInvalidDockerContract = errors.New("invalid docker sandbox contract")
	ErrForbiddenDockerMount  = errors.New("forbidden docker sandbox mount")
	ErrForbiddenDockerEnv    = errors.New("forbidden docker sandbox environment")
	ErrForeignContainer      = errors.New("container is not owned by zoridesk sandbox")
)

type DockerResourceLimits struct {
	MemoryBytes     int64
	MemorySwapBytes int64
	NanoCPUs        int64
	PidsLimit       int64
	TmpfsSizeBytes  int64
}

type DockerSecurityProfile struct {
	User                string
	ReadOnlyRootfs      bool
	DropAllCapabilities bool
	NoNewPrivileges     bool
	Privileged          bool
}

type DockerMount struct {
	HostPath      string
	ContainerPath string
	ReadOnly      bool
}

type DockerContainerConfig struct {
	Request        CreateRequest
	Image          string
	Network        DockerNetworkMode
	Resources      DockerResourceLimits
	Security       DockerSecurityProfile
	Mounts         []DockerMount
	Env            map[string]string
	OutputMaxBytes int
}

// DockerContainerSummary is the narrow inspect projection used to verify
// container ownership before Exec, Cancel, or Destroy touches a container.
type DockerContainerSummary struct {
	ContainerID string
	Name        string
	Running     bool
	Labels      map[string]string
}

// DockerExecSpec describes one bounded command execution inside a managed container.
type DockerExecSpec struct {
	ContainerID string
	Command     string
	Env         map[string]string
	Stdout      io.Writer
	Stderr      io.Writer
}

// DockerClient is the narrow daemon transport boundary implemented by a fake
// client in unit tests and a controlled Docker adapter in Q14.
type DockerClient interface {
	Ping(ctx context.Context) error
	InspectByName(ctx context.Context, name string) (DockerContainerSummary, bool, error)
	CreateContainer(ctx context.Context, name string, labels map[string]string, cfg DockerContainerConfig) (string, error)
	StartContainer(ctx context.Context, containerID string) error
	ExecInContainer(ctx context.Context, spec DockerExecSpec) (int, error)
	KillContainerExec(ctx context.Context, containerID string) error
	RemoveContainer(ctx context.Context, containerID string, force bool) error
}

// DockerCapabilities declares the exact v1 Docker backend capabilities.
// Pause and Resume are intentionally omitted and must return
// ErrCapabilityUnsupported rather than faking success or falling back to host.
func DockerCapabilities() Capabilities {
	return Capabilities{Supported: []string{
		"create", "exec", "cancel", "destroy",
	}}
}

func SupportsCapability(caps Capabilities, name string) bool {
	for _, c := range caps.Supported {
		if c == name {
			return true
		}
	}
	return false
}

func DefaultDockerResourceLimits() DockerResourceLimits {
	return DockerResourceLimits{
		MemoryBytes:     defDockerMemoryBytes,
		MemorySwapBytes: defDockerMemoryBytes,
		NanoCPUs:        defDockerNanoCPUs,
		PidsLimit:       defDockerPidsLimit,
		TmpfsSizeBytes:  defDockerTmpfsBytes,
	}
}

func DefaultDockerSecurityProfile() DockerSecurityProfile {
	return DockerSecurityProfile{
		User:                "65532:65532",
		ReadOnlyRootfs:      true,
		DropAllCapabilities: true,
		NoNewPrivileges:     true,
		Privileged:          false,
	}
}

func isValidLogicalInstanceID(id string) bool {
	if !strings.HasPrefix(id, "sb-") || len(id) != 19 {
		return false
	}
	for _, r := range id[3:] {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			return false
		}
	}
	return true
}

func DockerContainerName(instanceID string) (string, error) {
	if !isValidLogicalInstanceID(instanceID) {
		return "", ErrInvalidDockerContract
	}
	return DockerNamePrefix + instanceID, nil
}

func BuildDockerLabels(req CreateRequest) (map[string]string, error) {
	if req.JobID == "" || req.RunID == "" || req.Generation < 0 {
		return nil, ErrInvalidDockerContract
	}
	instanceID := deterministicInstanceID(req.JobID, req.RunID, req.Generation)
	return map[string]string{
		DockerLabelManaged:    "true",
		DockerLabelContract:   DockerContractID,
		DockerLabelInstanceID: instanceID,
		DockerLabelJobID:      req.JobID,
		DockerLabelRunID:      req.RunID,
		DockerLabelGeneration: strconv.FormatInt(req.Generation, 10),
	}, nil
}

func IsManagedDockerContainer(labels map[string]string, expectedInstanceID string) bool {
	if !isValidLogicalInstanceID(expectedInstanceID) || len(labels) == 0 {
		return false
	}
	return labels[DockerLabelManaged] == "true" &&
		labels[DockerLabelContract] == DockerContractID &&
		labels[DockerLabelInstanceID] == expectedInstanceID
}

// ValidateDockerImage enforces digest-pinned images from an explicit allowlist.
func ValidateDockerImage(image string, allowedRepos []string) error {
	if len(allowedRepos) == 0 || image == "" || strings.ContainsAny(image, " \t\r\n;$`|&<>\"'\\") {
		return ErrInvalidDockerContract
	}
	at := strings.Index(image, "@sha256:")
	if at <= 0 {
		return ErrInvalidDockerContract
	}
	repoPart := image[:at]
	digest := image[at+len("@sha256:"):]
	if len(digest) != 64 {
		return ErrInvalidDockerContract
	}
	for _, r := range digest {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			return ErrInvalidDockerContract
		}
	}
	// Strip optional immutable tag before @sha256: when matching repository allowlist.
	repoName := repoPart
	lastSlash := strings.LastIndex(repoPart, "/")
	if colon := strings.LastIndex(repoPart, ":"); colon > lastSlash {
		repoName = repoPart[:colon]
	}
	for _, allowed := range allowedRepos {
		if allowed != "" && repoName == allowed {
			return nil
		}
	}
	return ErrInvalidDockerContract
}

func ValidateDockerMount(m DockerMount, allowedWorkspaceRoot string) error {
	if allowedWorkspaceRoot == "" || !filepath.IsAbs(allowedWorkspaceRoot) ||
		filepath.Clean(allowedWorkspaceRoot) != allowedWorkspaceRoot ||
		strings.ContainsRune(allowedWorkspaceRoot, 0) {
		return ErrForbiddenDockerMount
	}
	if m.HostPath == "" || !filepath.IsAbs(m.HostPath) ||
		filepath.Clean(m.HostPath) != m.HostPath ||
		strings.ContainsRune(m.HostPath, 0) {
		return ErrForbiddenDockerMount
	}
	if m.ContainerPath == "" || !strings.HasPrefix(m.ContainerPath, "/") ||
		strings.ContainsRune(m.ContainerPath, 0) ||
		path.Clean(m.ContainerPath) != m.ContainerPath {
		return ErrForbiddenDockerMount
	}
	if m.ContainerPath != DockerWorkspaceRoot && !strings.HasPrefix(m.ContainerPath, DockerWorkspaceRoot+"/") {
		return ErrForbiddenDockerMount
	}
	if isForbiddenHostPathPattern(m.HostPath) {
		return ErrForbiddenDockerMount
	}

	rootResolved, err := filepath.EvalSymlinks(allowedWorkspaceRoot)
	if err != nil || rootResolved != allowedWorkspaceRoot {
		return ErrForbiddenDockerMount
	}
	linfo, err := os.Lstat(m.HostPath)
	if err != nil || !linfo.IsDir() || linfo.Mode()&os.ModeSymlink != 0 {
		return ErrForbiddenDockerMount
	}
	hostResolved, err := filepath.EvalSymlinks(m.HostPath)
	if err != nil || hostResolved != m.HostPath {
		return ErrForbiddenDockerMount
	}
	if isForbiddenHostPathPattern(hostResolved) {
		return ErrForbiddenDockerMount
	}
	rel, err := filepath.Rel(rootResolved, hostResolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return ErrForbiddenDockerMount
	}
	return nil
}

func isForbiddenHostPathPattern(p string) bool {
	if p == "/" {
		return true
	}
	lower := strings.ToLower(p)
	for _, denied := range []string{
		"/var/run/docker.sock",
		"/.ssh",
		"/.aws",
		"/.gnupg",
		"/library/application support/loom",
		"/library/application support/zoridesk",
		"/library/keychains",
	} {
		if lower == denied || strings.HasSuffix(lower, denied) || strings.Contains(lower, denied+"/") {
			return true
		}
	}
	for _, deniedPrefix := range []string{"/etc", "/proc", "/sys", "/dev"} {
		if lower == deniedPrefix || strings.HasPrefix(lower, deniedPrefix+"/") {
			return true
		}
	}
	return false
}

func ValidateDockerEnv(env map[string]string) error {
	if len(env) > maxDockerEnvVars {
		return ErrForbiddenDockerEnv
	}
	for key, val := range env {
		if !isValidEnvKey(key) || strings.ContainsRune(val, 0) || len(val) > maxDockerEnvValueSize {
			return ErrForbiddenDockerEnv
		}
		upperKey := strings.ToUpper(key)
		for _, blockedPrefix := range []string{"AWS_", "DOCKER_", "LOOM_", "ZORIDESK_", "OPENAI_", "ANTHROPIC_", "DEEPSEEK_", "GITHUB_", "GH_"} {
			if strings.HasPrefix(upperKey, blockedPrefix) {
				return ErrForbiddenDockerEnv
			}
		}
		for _, blockedSubstr := range []string{"SECRET", "TOKEN", "PASSWORD", "PASSWD", "API_KEY", "PRIVATE_KEY", "CREDENTIAL", "AUTH_"} {
			if strings.Contains(upperKey, blockedSubstr) {
				return ErrForbiddenDockerEnv
			}
		}
		if looksLikeSecretValue(val) {
			return ErrForbiddenDockerEnv
		}
	}
	return nil
}

func isValidEnvKey(k string) bool {
	if k == "" || len(k) > 64 {
		return false
	}
	for i, r := range k {
		if i == 0 && !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r == '_') {
			return false
		}
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}

func looksLikeSecretValue(v string) bool {
	for _, marker := range []string{"sk-", "ghp_", "gho_", "github_pat_", "BEGIN PRIVATE KEY", "BEGIN RSA PRIVATE KEY", "BEGIN OPENSSH PRIVATE KEY"} {
		if strings.Contains(v, marker) {
			return true
		}
	}
	return false
}

func isNonRootNumericUser(u string) bool {
	parts := strings.Split(u, ":")
	if len(parts) != 2 {
		return false
	}
	uid, err1 := strconv.ParseInt(parts[0], 10, 64)
	gid, err2 := strconv.ParseInt(parts[1], 10, 64)
	return err1 == nil && err2 == nil && uid > 0 && gid > 0
}

func ValidateDockerContainerConfig(cfg DockerContainerConfig, allowedRepos []string, allowedWorkspaceRoot string) error {
	if _, err := BuildDockerLabels(cfg.Request); err != nil {
		return err
	}
	if err := ValidateDockerImage(cfg.Image, allowedRepos); err != nil {
		return err
	}
	if cfg.Network != DockerNetworkNone {
		return ErrInvalidDockerContract
	}
	if cfg.Resources.MemoryBytes < minDockerMemoryBytes || cfg.Resources.MemoryBytes > maxDockerMemoryBytes ||
		cfg.Resources.MemorySwapBytes != cfg.Resources.MemoryBytes ||
		cfg.Resources.NanoCPUs < minDockerNanoCPUs || cfg.Resources.NanoCPUs > maxDockerNanoCPUs ||
		cfg.Resources.PidsLimit < minDockerPidsLimit || cfg.Resources.PidsLimit > maxDockerPidsLimit ||
		cfg.Resources.TmpfsSizeBytes < minDockerTmpfsBytes || cfg.Resources.TmpfsSizeBytes > maxDockerTmpfsBytes {
		return ErrInvalidDockerContract
	}
	if cfg.Security.Privileged || !cfg.Security.ReadOnlyRootfs ||
		!cfg.Security.DropAllCapabilities || !cfg.Security.NoNewPrivileges ||
		!isNonRootNumericUser(cfg.Security.User) {
		return ErrInvalidDockerContract
	}
	if cfg.OutputMaxBytes != loopbackOutputLimit {
		return ErrInvalidDockerContract
	}
	for _, m := range cfg.Mounts {
		if err := ValidateDockerMount(m, allowedWorkspaceRoot); err != nil {
			return err
		}
	}
	if err := ValidateDockerEnv(cfg.Env); err != nil {
		return err
	}
	return nil
}
