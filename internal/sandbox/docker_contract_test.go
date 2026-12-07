package sandbox

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDockerContractCapabilitiesDeclarePauseResumeUnsupported(t *testing.T) {
	caps := DockerCapabilities()
	for _, want := range []string{"create", "exec", "cancel", "destroy"} {
		if !SupportsCapability(caps, want) {
			t.Fatalf("missing required docker capability %q in %v", want, caps.Supported)
		}
	}
	for _, unsupported := range []string{"pause", "resume"} {
		if SupportsCapability(caps, unsupported) {
			t.Fatalf("docker v1 contract must not advertise %q in %v", unsupported, caps.Supported)
		}
	}
}

func TestDockerContractContainerIdentityAndOwnershipLabels(t *testing.T) {
	req := CreateRequest{
		JobID:           "job-1",
		RunID:           "run-1",
		Generation:      3,
		WorkspaceDigest: "sha256:abcd",
	}
	id := deterministicInstanceID(req.JobID, req.RunID, req.Generation)
	name, err := DockerContainerName(id)
	if err != nil {
		t.Fatalf("DockerContainerName(%q) error = %v", id, err)
	}
	if name != "zoridesk-"+id {
		t.Fatalf("container name = %q, want %q", name, "zoridesk-"+id)
	}

	for _, badID := range []string{"", "sb-", "sb-xyz", "../sb-0123456789abcdef", "sb-0123456789ABCDEF"} {
		if _, err := DockerContainerName(badID); !errors.Is(err, ErrInvalidDockerContract) {
			t.Fatalf("DockerContainerName(%q) = %v, want ErrInvalidDockerContract", badID, err)
		}
	}

	labels, err := BuildDockerLabels(req)
	if err != nil {
		t.Fatalf("BuildDockerLabels error = %v", err)
	}
	if !IsManagedDockerContainer(labels, id) {
		t.Fatal("expected own labels to satisfy IsManagedDockerContainer")
	}
	if IsManagedDockerContainer(labels, deterministicInstanceID("job-2", "run-1", 3)) {
		t.Fatal("other instance ID must not match managed ownership")
	}
	if IsManagedDockerContainer(map[string]string{DockerLabelInstanceID: id}, id) {
		t.Fatal("unmanaged container missing managed/contract labels must be rejected")
	}
	if IsManagedDockerContainer(nil, id) {
		t.Fatal("nil labels must be rejected")
	}
}

func TestDockerContractImagePinningAndAllowlist(t *testing.T) {
	allowed := []string{"ghcr.io/ggggggtm/zoridesk-sandbox", "docker.io/library/alpine"}
	validDigest := "@sha256:" + strings.Repeat("a", 64)

	if err := ValidateDockerImage("ghcr.io/ggggggtm/zoridesk-sandbox"+validDigest, allowed); err != nil {
		t.Fatalf("expected pinned allowlisted image to pass, got %v", err)
	}
	if err := ValidateDockerImage("docker.io/library/alpine:3.20"+validDigest, allowed); err != nil {
		t.Fatalf("expected tag+digest allowlisted image to pass, got %v", err)
	}

	badImages := []string{
		"",
		"alpine:latest",
		"docker.io/library/alpine:3.20",
		"ghcr.io/ggggggtm/zoridesk-sandbox@sha256:short",
		"ghcr.io/ggggggtm/zoridesk-sandbox@sha256:" + strings.Repeat("A", 64),
		"evil.example/repo" + validDigest,
		"ghcr.io/ggggggtm/zoridesk-sandbox;rm -rf /" + validDigest,
	}
	for _, img := range badImages {
		if err := ValidateDockerImage(img, allowed); !errors.Is(err, ErrInvalidDockerContract) {
			t.Fatalf("ValidateDockerImage(%q) = %v, want ErrInvalidDockerContract", img, err)
		}
	}
	if err := ValidateDockerImage("ghcr.io/ggggggtm/zoridesk-sandbox"+validDigest, nil); !errors.Is(err, ErrInvalidDockerContract) {
		t.Fatalf("empty allowlist must fail closed, got %v", err)
	}
}

func TestDockerContractMountAllowlistAndEscapeRejection(t *testing.T) {
	workspaceRoot, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	projectDir := filepath.Join(workspaceRoot, "proj")
	if err := os.MkdirAll(projectDir, 0o700); err != nil {
		t.Fatal(err)
	}
	outsideDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	escapeLink := filepath.Join(workspaceRoot, "escape")
	if err := os.Symlink(outsideDir, escapeLink); err != nil {
		t.Fatal(err)
	}

	okMount := DockerMount{HostPath: projectDir, ContainerPath: "/workspace", ReadOnly: true}
	if err := ValidateDockerMount(okMount, workspaceRoot); err != nil {
		t.Fatalf("valid workspace mount rejected: %v", err)
	}

	badMounts := []struct {
		name  string
		mount DockerMount
	}{
		{"outside_workspace", DockerMount{HostPath: outsideDir, ContainerPath: "/workspace", ReadOnly: true}},
		{"symlink_escape", DockerMount{HostPath: escapeLink, ContainerPath: "/workspace", ReadOnly: true}},
		{"host_root", DockerMount{HostPath: "/", ContainerPath: "/workspace", ReadOnly: true}},
		{"docker_socket", DockerMount{HostPath: "/var/run/docker.sock", ContainerPath: "/workspace", ReadOnly: true}},
		{"ssh_dir", DockerMount{HostPath: filepath.Join(workspaceRoot, ".ssh"), ContainerPath: "/workspace", ReadOnly: true}},
		{"loom_data_dir", DockerMount{HostPath: filepath.Join(workspaceRoot, "Library", "Application Support", "Loom"), ContainerPath: "/workspace", ReadOnly: true}},
		{"zoridesk_data_dir", DockerMount{HostPath: filepath.Join(workspaceRoot, "Library", "Application Support", "ZoriDesk"), ContainerPath: "/workspace", ReadOnly: true}},
		{"container_etc_target", DockerMount{HostPath: projectDir, ContainerPath: "/etc/passwd", ReadOnly: true}},
		{"container_traversal", DockerMount{HostPath: projectDir, ContainerPath: "/workspace/../etc", ReadOnly: true}},
		{"relative_host_path", DockerMount{HostPath: "proj", ContainerPath: "/workspace", ReadOnly: true}},
	}
	for _, tc := range badMounts {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateDockerMount(tc.mount, workspaceRoot)
			if !errors.Is(err, ErrForbiddenDockerMount) {
				t.Fatalf("mount %s error = %v, want ErrForbiddenDockerMount", tc.name, err)
			}
			if strings.Contains(err.Error(), workspaceRoot) || strings.Contains(err.Error(), outsideDir) {
				t.Fatalf("mount error disclosed host path: %q", err.Error())
			}
		})
	}
}

func TestDockerContractEnvBlocksCredentialsAndSecrets(t *testing.T) {
	if err := ValidateDockerEnv(map[string]string{
		"LANG":   "C.UTF-8",
		"TERM":   "dumb",
		"GOPATH": "/workspace/.gopath",
	}); err != nil {
		t.Fatalf("safe env rejected: %v", err)
	}

	badEnvs := []struct {
		name string
		env  map[string]string
	}{
		{"openai_key", map[string]string{"OPENAI_API_KEY": "placeholder"}},
		{"anthropic_key", map[string]string{"ANTHROPIC_API_KEY": "placeholder"}},
		{"generic_token", map[string]string{"MY_ACCESS_TOKEN": "abc"}},
		{"generic_secret", map[string]string{"CLIENT_SECRET": "abc"}},
		{"docker_host", map[string]string{"DOCKER_HOST": "unix:///var/run/docker.sock"}},
		{"loom_internal", map[string]string{"LOOM_DEBUG_DAEMON": "1"}},
		{"zoridesk_internal", map[string]string{"ZORIDESK_HOME": "/tmp"}},
		{"aws_env", map[string]string{"AWS_SESSION": "x"}},
		{"sk_value_in_safe_key", map[string]string{"APP_MODE": "sk-proj-secret1234567890"}},
		{"private_key_value", map[string]string{"NOTES": "-----BEGIN PRIVATE KEY-----"}},
		{"invalid_key_chars", map[string]string{"BAD=KEY": "1"}},
		{"nul_in_value", map[string]string{"LANG": "C\x00UTF-8"}},
	}
	for _, tc := range badEnvs {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateDockerEnv(tc.env)
			if !errors.Is(err, ErrForbiddenDockerEnv) {
				t.Fatalf("env %s error = %v, want ErrForbiddenDockerEnv", tc.name, err)
			}
			if strings.Contains(err.Error(), "sk-proj") || strings.Contains(err.Error(), "PRIVATE KEY") {
				t.Fatalf("env error disclosed secret value: %q", err.Error())
			}
		})
	}
}

func TestDockerContractContainerConfigFailClosedDefaults(t *testing.T) {
	workspaceRoot, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	projectDir := filepath.Join(workspaceRoot, "repo")
	if err := os.MkdirAll(projectDir, 0o700); err != nil {
		t.Fatal(err)
	}
	allowed := []string{"ghcr.io/ggggggtm/zoridesk-sandbox"}
	image := "ghcr.io/ggggggtm/zoridesk-sandbox@sha256:" + strings.Repeat("b", 64)

	validCfg := func() DockerContainerConfig {
		return DockerContainerConfig{
			Request: CreateRequest{
				JobID:           "job-q13",
				RunID:           "run-q13",
				Generation:      1,
				WorkspaceDigest: "sha256:1234",
			},
			Image:          image,
			Network:        DockerNetworkNone,
			Resources:      DefaultDockerResourceLimits(),
			Security:       DefaultDockerSecurityProfile(),
			Mounts:         []DockerMount{{HostPath: projectDir, ContainerPath: "/workspace", ReadOnly: true}},
			Env:            map[string]string{"LANG": "C.UTF-8"},
			OutputMaxBytes: loopbackOutputLimit,
		}
	}

	if err := ValidateDockerContainerConfig(validCfg(), allowed, workspaceRoot); err != nil {
		t.Fatalf("valid container config rejected: %v", err)
	}

	mutations := []struct {
		name   string
		mutate func(*DockerContainerConfig)
	}{
		{"host_network", func(c *DockerContainerConfig) { c.Network = "host" }},
		{"bridge_network", func(c *DockerContainerConfig) { c.Network = "bridge" }},
		{"empty_network", func(c *DockerContainerConfig) { c.Network = "" }},
		{"privileged_true", func(c *DockerContainerConfig) { c.Security.Privileged = true }},
		{"root_user", func(c *DockerContainerConfig) { c.Security.User = "0:0" }},
		{"named_root_user", func(c *DockerContainerConfig) { c.Security.User = "root" }},
		{"writable_rootfs", func(c *DockerContainerConfig) { c.Security.ReadOnlyRootfs = false }},
		{"keep_caps", func(c *DockerContainerConfig) { c.Security.DropAllCapabilities = false }},
		{"allow_new_privs", func(c *DockerContainerConfig) { c.Security.NoNewPrivileges = false }},
		{"zero_memory", func(c *DockerContainerConfig) { c.Resources.MemoryBytes = 0 }},
		{"excess_memory", func(c *DockerContainerConfig) { c.Resources.MemoryBytes = 64 << 30 }},
		{"swap_enabled", func(c *DockerContainerConfig) { c.Resources.MemorySwapBytes = c.Resources.MemoryBytes * 2 }},
		{"zero_cpu", func(c *DockerContainerConfig) { c.Resources.NanoCPUs = 0 }},
		{"zero_pids", func(c *DockerContainerConfig) { c.Resources.PidsLimit = 0 }},
		{"zero_tmpfs", func(c *DockerContainerConfig) { c.Resources.TmpfsSizeBytes = 0 }},
		{"wrong_output_limit", func(c *DockerContainerConfig) { c.OutputMaxBytes = loopbackOutputLimit * 2 }},
		{"missing_job_id", func(c *DockerContainerConfig) { c.Request.JobID = "" }},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			cfg := validCfg()
			tc.mutate(&cfg)
			if err := ValidateDockerContainerConfig(cfg, allowed, workspaceRoot); err == nil {
				t.Fatalf("mutation %s unexpectedly passed validation", tc.name)
			}
		})
	}
}
