package sandbox

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const testPinnedImage = "alpine@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func makeDockerTestWorkspace(t *testing.T) (string, string) {
	t.Helper()
	wsRoot, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	projDir := filepath.Join(wsRoot, "proj")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	return wsRoot, projDir
}

func TestSandboxCapabilityMatrixContrastsLoopbackAndDocker(t *testing.T) {
	matrix := SandboxCapabilityMatrix()
	if len(matrix) != 2 {
		t.Fatalf("len(SandboxCapabilityMatrix()) = %d, want 2", len(matrix))
	}

	byName := make(map[string]SandboxBackendProfile, len(matrix))
	for _, p := range matrix {
		byName[p.Backend] = p
	}

	lb, ok := byName["loopback"]
	if !ok {
		t.Fatal("missing loopback profile in capability matrix")
	}
	if lb.IsolationTier != "host_process" {
		t.Fatalf("loopback IsolationTier = %q, want host_process", lb.IsolationTier)
	}
	if lb.IsVMLevelIsolation || lb.IsProductionMultiTenant {
		t.Fatalf("loopback must not claim VM-level or production multi-tenant isolation: %+v", lb)
	}
	if lb.NetworkDefault != "host_shared" || lb.ReadOnlyRootfs || lb.NonRootEnforced || lb.ResourceLimitsEnforced {
		t.Fatalf("unexpected loopback isolation flags: %+v", lb)
	}
	if lb.OutputLimitBytes != loopbackOutputLimit {
		t.Fatalf("loopback OutputLimitBytes = %d, want %d", lb.OutputLimitBytes, loopbackOutputLimit)
	}
	if !slices.Contains(lb.SupportedCapabilities, "pause") || !slices.Contains(lb.SupportedCapabilities, "resume") {
		t.Fatalf("loopback must declare pause/resume support: %+v", lb.SupportedCapabilities)
	}
	if len(lb.UnsupportedCapabilities) != 0 {
		t.Fatalf("loopback UnsupportedCapabilities = %+v, want empty", lb.UnsupportedCapabilities)
	}
	if len(lb.KnownLimitations) == 0 {
		t.Fatal("loopback must document known limitations")
	}

	dk, ok := byName[DockerBackendName]
	if !ok {
		t.Fatalf("missing %s profile in capability matrix", DockerBackendName)
	}
	if dk.IsolationTier != "container_shared_kernel" {
		t.Fatalf("docker IsolationTier = %q, want container_shared_kernel", dk.IsolationTier)
	}
	if dk.IsVMLevelIsolation || dk.IsProductionMultiTenant {
		t.Fatalf("docker must not claim VM-level or production multi-tenant isolation: %+v", dk)
	}
	if dk.NetworkDefault != string(DockerNetworkNone) || !dk.ReadOnlyRootfs || !dk.NonRootEnforced || !dk.ResourceLimitsEnforced {
		t.Fatalf("unexpected docker isolation flags: %+v", dk)
	}
	if dk.OutputLimitBytes != loopbackOutputLimit {
		t.Fatalf("docker OutputLimitBytes = %d, want %d", dk.OutputLimitBytes, loopbackOutputLimit)
	}
	if !slices.Equal(dk.SupportedCapabilities, DockerCapabilities().Supported) {
		t.Fatalf("docker SupportedCapabilities = %+v, want %+v", dk.SupportedCapabilities, DockerCapabilities().Supported)
	}
	if !slices.Equal(dk.UnsupportedCapabilities, []string{"pause", "resume"}) {
		t.Fatalf("docker UnsupportedCapabilities = %+v, want [pause resume]", dk.UnsupportedCapabilities)
	}
	if len(dk.KnownLimitations) == 0 {
		t.Fatal("docker must document known limitations")
	}

	// Mutating returned slices must not corrupt subsequent calls.
	matrix[0].SupportedCapabilities[0] = "corrupted"
	matrix[1].KnownLimitations[0] = "corrupted"
	fresh := SandboxCapabilityMatrix()
	if fresh[0].SupportedCapabilities[0] == "corrupted" || fresh[1].KnownLimitations[0] == "corrupted" {
		t.Fatal("SandboxCapabilityMatrix returned shared mutable slices")
	}
}

func TestDockerBackendDoesNotInheritHostCredentials(t *testing.T) {
	secrets := map[string]string{
		"OPENAI_API_KEY":        "sk-fixture-host-openai-1234567890",
		"ANTHROPIC_API_KEY":     "sk-ant-fixture-host-1234567890",
		"DEEPSEEK_API_KEY":      "sk-ds-fixture-host-1234567890",
		"GITHUB_TOKEN":          "ghp_fixtureHostToken1234567890",
		"AWS_SECRET_ACCESS_KEY": "wJalrXUtnFEMI/K7MDENG/bPxRfiCYFixtureKey",
		"ZORIDESK_MASTER_KEY":   "zd-fixture-master-key-987654",
	}
	for k, v := range secrets {
		t.Setenv(k, v)
	}

	wsRoot, projDir := makeDockerTestWorkspace(t)
	client := newFakeDockerClient()
	var capturedExecEnv map[string]string
	client.execFn = func(ctx context.Context, spec DockerExecSpec) (int, error) {
		capturedExecEnv = cloneDockerEnv(spec.Env)
		_, _ = spec.Stdout.Write([]byte("clean-env\n"))
		return 0, nil
	}

	backend, err := NewDockerBackend(client, DockerBackendOptions{
		Image:                testPinnedImage,
		AllowedRepos:         []string{"alpine"},
		AllowedWorkspaceRoot: wsRoot,
		Mounts: []DockerMount{
			{HostPath: projDir, ContainerPath: DockerWorkspaceRoot, ReadOnly: true},
		},
		Env: map[string]string{"LANG": "C.UTF-8"},
	})
	if err != nil {
		t.Fatalf("NewDockerBackend error = %v", err)
	}

	ctx := context.Background()
	req := CreateRequest{JobID: "job-cred", RunID: "run-1", Generation: 1, WorkspaceDigest: "sha256:ws"}
	inst, err := backend.Create(ctx, req)
	if err != nil {
		t.Fatalf("Create error = %v", err)
	}

	name, err := DockerContainerName(inst.InstanceID)
	if err != nil {
		t.Fatalf("DockerContainerName error = %v", err)
	}
	client.mu.Lock()
	c := client.containers[name]
	client.mu.Unlock()
	if c == nil {
		t.Fatalf("container %s not recorded", name)
	}

	args, err := BuildDockerCreateArgs(name, c.labels, c.cfg)
	if err != nil {
		t.Fatalf("BuildDockerCreateArgs error = %v", err)
	}
	joinedArgs := strings.Join(args, " ")

	if _, err := backend.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command:    "env",
		Timeout:    5 * time.Second,
	}); err != nil {
		t.Fatalf("Exec error = %v", err)
	}

	if len(c.cfg.Env) != 1 || c.cfg.Env["LANG"] != "C.UTF-8" {
		t.Fatalf("container cfg.Env = %+v, want only LANG=C.UTF-8", c.cfg.Env)
	}
	if len(capturedExecEnv) != 1 || capturedExecEnv["LANG"] != "C.UTF-8" {
		t.Fatalf("exec spec Env = %+v, want only LANG=C.UTF-8", capturedExecEnv)
	}
	for k, v := range secrets {
		if strings.Contains(joinedArgs, k) || strings.Contains(joinedArgs, v) {
			t.Fatalf("docker create args leaked host credential key/value for %s", k)
		}
		if _, found := capturedExecEnv[k]; found {
			t.Fatalf("docker exec env inherited host credential key %s", k)
		}
	}
}

func TestDockerBackendRejectsUnsafeMountsBeforeCallingClient(t *testing.T) {
	wsRoot, projDir := makeDockerTestWorkspace(t)
	outsideRoot, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	sshDir := filepath.Join(outsideRoot, ".ssh")
	loomDir := filepath.Join(outsideRoot, "Library", "Application Support", "Loom")
	zoriDir := filepath.Join(outsideRoot, "Library", "Application Support", "ZoriDesk")
	siblingDir := filepath.Join(outsideRoot, "other-repo")
	for _, d := range []string{sshDir, loomDir, zoriDir, siblingDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	symlinkEscape := filepath.Join(wsRoot, "escape-link")
	if err := os.Symlink(siblingDir, symlinkEscape); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		mount DockerMount
	}{
		{name: "host-root", mount: DockerMount{HostPath: "/", ContainerPath: DockerWorkspaceRoot, ReadOnly: true}},
		{name: "host-etc", mount: DockerMount{HostPath: "/etc", ContainerPath: DockerWorkspaceRoot, ReadOnly: true}},
		{name: "docker-socket", mount: DockerMount{HostPath: "/var/run/docker.sock", ContainerPath: DockerWorkspaceRoot, ReadOnly: true}},
		{name: "ssh-dir", mount: DockerMount{HostPath: sshDir, ContainerPath: DockerWorkspaceRoot, ReadOnly: true}},
		{name: "loom-app-support", mount: DockerMount{HostPath: loomDir, ContainerPath: DockerWorkspaceRoot, ReadOnly: true}},
		{name: "zoridesk-app-support", mount: DockerMount{HostPath: zoriDir, ContainerPath: DockerWorkspaceRoot, ReadOnly: true}},
		{name: "sibling-escape", mount: DockerMount{HostPath: siblingDir, ContainerPath: DockerWorkspaceRoot, ReadOnly: true}},
		{name: "symlink-escape", mount: DockerMount{HostPath: symlinkEscape, ContainerPath: DockerWorkspaceRoot, ReadOnly: true}},
		{name: "container-target-etc", mount: DockerMount{HostPath: projDir, ContainerPath: "/etc/host", ReadOnly: true}},
		{name: "container-target-tmp", mount: DockerMount{HostPath: projDir, ContainerPath: "/tmp/evil", ReadOnly: true}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := newFakeDockerClient()
			_, err := NewDockerBackend(client, DockerBackendOptions{
				Image:                testPinnedImage,
				AllowedRepos:         []string{"alpine"},
				AllowedWorkspaceRoot: wsRoot,
				Mounts:               []DockerMount{tc.mount},
			})
			if !errors.Is(err, ErrForbiddenDockerMount) {
				t.Fatalf("NewDockerBackend(%s) err = %v, want ErrForbiddenDockerMount", tc.name, err)
			}
			if client.createCalls != 0 {
				t.Fatalf("NewDockerBackend(%s) invoked client (%d calls)", tc.name, client.createCalls)
			}
			if strings.Contains(err.Error(), tc.mount.HostPath) {
				t.Fatalf("error %q disclosed host mount path %q", err.Error(), tc.mount.HostPath)
			}
		})
	}
}

func TestDockerBackendEnforcesCustomResourceLimitsInCreateArgs(t *testing.T) {
	wsRoot, projDir := makeDockerTestWorkspace(t)
	customLimits := DockerResourceLimits{
		MemoryBytes:     32 << 20,
		MemorySwapBytes: 32 << 20,
		NanoCPUs:        500_000_000,
		PidsLimit:       32,
		TmpfsSizeBytes:  8 << 20,
	}

	client := newFakeDockerClient()
	backend, err := NewDockerBackend(client, DockerBackendOptions{
		Image:                testPinnedImage,
		AllowedRepos:         []string{"alpine"},
		AllowedWorkspaceRoot: wsRoot,
		Mounts: []DockerMount{
			{HostPath: projDir, ContainerPath: DockerWorkspaceRoot, ReadOnly: true},
		},
		Resources: customLimits,
	})
	if err != nil {
		t.Fatalf("NewDockerBackend error = %v", err)
	}

	req := CreateRequest{JobID: "job-res", RunID: "run-1", Generation: 1, WorkspaceDigest: "sha256:ws"}
	inst, err := backend.Create(context.Background(), req)
	if err != nil {
		t.Fatalf("Create error = %v", err)
	}
	name, err := DockerContainerName(inst.InstanceID)
	if err != nil {
		t.Fatal(err)
	}

	client.mu.Lock()
	c := client.containers[name]
	client.mu.Unlock()
	args, err := BuildDockerCreateArgs(name, c.labels, c.cfg)
	if err != nil {
		t.Fatalf("BuildDockerCreateArgs error = %v", err)
	}

	assertFlagPair := func(flag, want string) {
		t.Helper()
		for i := 0; i < len(args)-1; i++ {
			if args[i] == flag && args[i+1] == want {
				return
			}
		}
		t.Fatalf("missing flag pair %s %s in args: %v", flag, want, args)
	}

	assertFlagPair("--pull", "never")
	assertFlagPair("--network", "none")
	assertFlagPair("--memory", "33554432")
	assertFlagPair("--memory-swap", "33554432")
	assertFlagPair("--cpus", "0.500")
	assertFlagPair("--pids-limit", "32")
	assertFlagPair("--tmpfs", "/tmp:rw,noexec,nosuid,nodev,size=8388608")
	assertFlagPair("--cap-drop", "ALL")
	assertFlagPair("--security-opt", "no-new-privileges:true")
	assertFlagPair("--user", "65532:65532")
	if !slices.Contains(args, "--read-only") || !slices.Contains(args, "--init") {
		t.Fatalf("missing --read-only or --init in args: %v", args)
	}

	// Out-of-bounds or swap-enabling resource configs must fail closed before client calls.
	badLimits := []struct {
		name   string
		limits DockerResourceLimits
	}{
		{name: "swap-enabled", limits: DockerResourceLimits{MemoryBytes: 32 << 20, MemorySwapBytes: 64 << 20, NanoCPUs: 500_000_000, PidsLimit: 32, TmpfsSizeBytes: 8 << 20}},
		{name: "memory-too-small", limits: DockerResourceLimits{MemoryBytes: 4 << 20, MemorySwapBytes: 4 << 20, NanoCPUs: 500_000_000, PidsLimit: 32, TmpfsSizeBytes: 8 << 20}},
		{name: "cpu-too-small", limits: DockerResourceLimits{MemoryBytes: 32 << 20, MemorySwapBytes: 32 << 20, NanoCPUs: 50_000_000, PidsLimit: 32, TmpfsSizeBytes: 8 << 20}},
		{name: "pids-too-small", limits: DockerResourceLimits{MemoryBytes: 32 << 20, MemorySwapBytes: 32 << 20, NanoCPUs: 500_000_000, PidsLimit: 4, TmpfsSizeBytes: 8 << 20}},
		{name: "tmpfs-too-small", limits: DockerResourceLimits{MemoryBytes: 32 << 20, MemorySwapBytes: 32 << 20, NanoCPUs: 500_000_000, PidsLimit: 32, TmpfsSizeBytes: 1 << 20}},
	}
	for _, tc := range badLimits {
		t.Run(tc.name, func(t *testing.T) {
			badClient := newFakeDockerClient()
			_, err := NewDockerBackend(badClient, DockerBackendOptions{
				Image:                testPinnedImage,
				AllowedRepos:         []string{"alpine"},
				AllowedWorkspaceRoot: wsRoot,
				Resources:            tc.limits,
			})
			if !errors.Is(err, ErrInvalidDockerContract) {
				t.Fatalf("bad resource %s err = %v, want ErrInvalidDockerContract", tc.name, err)
			}
			if badClient.createCalls != 0 {
				t.Fatalf("bad resource %s invoked client", tc.name)
			}
		})
	}
}
