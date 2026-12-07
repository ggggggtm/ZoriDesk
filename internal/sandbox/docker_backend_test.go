package sandbox

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeDockerContainer struct {
	id      string
	name    string
	running bool
	labels  map[string]string
	cfg     DockerContainerConfig
}

type fakeDockerClient struct {
	mu          sync.Mutex
	pingErr     error
	createErr   error
	startErr    error
	removeErr   error
	killErr     error
	nextID      int
	containers  map[string]*fakeDockerContainer // by name
	execFn      func(ctx context.Context, spec DockerExecSpec) (int, error)
	killCalls   int
	removeCalls int
	createCalls int
}

func newFakeDockerClient() *fakeDockerClient {
	return &fakeDockerClient{
		containers: make(map[string]*fakeDockerContainer),
	}
}

func (f *fakeDockerClient) Ping(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.pingErr
}

func (f *fakeDockerClient) InspectByName(ctx context.Context, name string) (DockerContainerSummary, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.pingErr != nil {
		return DockerContainerSummary{}, false, f.pingErr
	}
	c, ok := f.containers[name]
	if !ok {
		return DockerContainerSummary{}, false, nil
	}
	labelsCopy := make(map[string]string, len(c.labels))
	for k, v := range c.labels {
		labelsCopy[k] = v
	}
	return DockerContainerSummary{
		ContainerID: c.id,
		Name:        c.name,
		Running:     c.running,
		Labels:      labelsCopy,
	}, true, nil
}

func (f *fakeDockerClient) CreateContainer(ctx context.Context, name string, labels map[string]string, cfg DockerContainerConfig) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.createCalls++
	if f.createErr != nil {
		return "", f.createErr
	}
	if _, exists := f.containers[name]; exists {
		return "", errors.New("container name conflict")
	}
	f.nextID++
	id := fmt.Sprintf("cid-%04d", f.nextID)
	labelsCopy := make(map[string]string, len(labels))
	for k, v := range labels {
		labelsCopy[k] = v
	}
	f.containers[name] = &fakeDockerContainer{
		id:      id,
		name:    name,
		running: false,
		labels:  labelsCopy,
		cfg:     cfg,
	}
	return id, nil
}

func (f *fakeDockerClient) StartContainer(ctx context.Context, containerID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.startErr != nil {
		return f.startErr
	}
	for _, c := range f.containers {
		if c.id == containerID {
			c.running = true
			return nil
		}
	}
	return errors.New("container not found")
}

func (f *fakeDockerClient) ExecInContainer(ctx context.Context, spec DockerExecSpec) (int, error) {
	f.mu.Lock()
	fn := f.execFn
	f.mu.Unlock()
	if fn != nil {
		return fn(ctx, spec)
	}
	_, _ = spec.Stdout.Write([]byte("ok:" + spec.Command))
	return 0, nil
}

func (f *fakeDockerClient) KillContainerExec(ctx context.Context, containerID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.killCalls++
	return f.killErr
}

func (f *fakeDockerClient) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removeCalls++
	if f.removeErr != nil {
		return f.removeErr
	}
	for name, c := range f.containers {
		if c.id == containerID {
			delete(f.containers, name)
			return nil
		}
	}
	return nil
}

func newTestDockerBackend(t *testing.T, client DockerClient) (*DockerBackend, string) {
	t.Helper()
	workspaceRoot, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	proj := filepath.Join(workspaceRoot, "proj")
	if err := os.MkdirAll(proj, 0o700); err != nil {
		t.Fatal(err)
	}
	backend, err := NewDockerBackend(client, DockerBackendOptions{
		Image:                "docker.io/library/alpine@sha256:" + strings.Repeat("a", 64),
		AllowedRepos:         []string{"docker.io/library/alpine"},
		AllowedWorkspaceRoot: workspaceRoot,
		Mounts: []DockerMount{
			{HostPath: proj, ContainerPath: "/workspace", ReadOnly: true},
		},
		Env: map[string]string{"LANG": "C.UTF-8"},
	})
	if err != nil {
		t.Fatalf("NewDockerBackend error = %v", err)
	}
	return backend, workspaceRoot
}

func TestDockerBackendLifecycleBoundedOutputAndPauseUnsupported(t *testing.T) {
	client := newFakeDockerClient()
	backend, _ := newTestDockerBackend(t, client)
	ctx := context.Background()

	caps, err := backend.InspectCapabilities(ctx)
	if err != nil {
		t.Fatalf("InspectCapabilities error = %v", err)
	}
	if !SupportsCapability(caps, "exec") || SupportsCapability(caps, "pause") || SupportsCapability(caps, "resume") {
		t.Fatalf("unexpected capabilities: %+v", caps)
	}

	req := CreateRequest{JobID: "job-1", RunID: "run-1", Generation: 1, WorkspaceDigest: "sha256:11"}
	inst, err := backend.Create(ctx, req)
	if err != nil {
		t.Fatalf("Create error = %v", err)
	}
	wantID := deterministicInstanceID(req.JobID, req.RunID, req.Generation)
	if inst.InstanceID != wantID {
		t.Fatalf("InstanceID = %q, want %q", inst.InstanceID, wantID)
	}

	// Pause and Resume must fail closed with ErrCapabilityUnsupported.
	if err := backend.Pause(ctx, inst.InstanceID); !errors.Is(err, ErrCapabilityUnsupported) {
		t.Fatalf("Pause error = %v, want ErrCapabilityUnsupported", err)
	}
	if err := backend.Resume(ctx, inst.InstanceID); !errors.Is(err, ErrCapabilityUnsupported) {
		t.Fatalf("Resume error = %v, want ErrCapabilityUnsupported", err)
	}

	// Verify >64 KiB output uses exact Q09 64 KiB suffix digest and preserves non-zero exit code.
	bigPrefix := strings.Repeat("x", loopbackOutputLimit+4096)
	suffix := "tail-marker-7"
	client.execFn = func(ctx context.Context, spec DockerExecSpec) (int, error) {
		_, _ = spec.Stdout.Write([]byte(bigPrefix))
		_, _ = spec.Stderr.Write([]byte(suffix))
		return 7, nil
	}
	res, err := backend.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command:    "echo large && exit 7",
		Timeout:    5 * time.Second,
	})
	if err != nil {
		t.Fatalf("Exec error = %v", err)
	}
	combined := bigPrefix + suffix
	wantSum := sha256.Sum256([]byte(combined[len(combined)-loopbackOutputLimit:]))
	wantDigest := "sha256:" + hex.EncodeToString(wantSum[:])
	if res.ExitCode != 7 || res.OutputDigest != wantDigest {
		t.Fatalf("Exec result = %+v, want exit 7 digest %s", res, wantDigest)
	}

	if err := backend.Destroy(ctx, inst.InstanceID); err != nil {
		t.Fatalf("Destroy error = %v", err)
	}
	if len(client.containers) != 0 {
		t.Fatalf("leftover containers after Destroy: %d", len(client.containers))
	}
	// Repeat Destroy must be idempotent.
	if err := backend.Destroy(ctx, inst.InstanceID); err != nil {
		t.Fatalf("repeat Destroy error = %v", err)
	}
}

func TestDockerBackendDaemonImageAndPartialCreateFailures(t *testing.T) {
	ctx := context.Background()

	t.Run("daemon_unavailable", func(t *testing.T) {
		client := newFakeDockerClient()
		client.pingErr = ErrDockerDaemonUnavailable
		backend, _ := newTestDockerBackend(t, client)
		if _, err := backend.InspectCapabilities(ctx); !errors.Is(err, ErrDockerDaemonUnavailable) {
			t.Fatalf("InspectCapabilities error = %v, want ErrDockerDaemonUnavailable", err)
		}
		if _, err := backend.Create(ctx, CreateRequest{JobID: "j1", RunID: "r1", Generation: 1}); !errors.Is(err, ErrDockerDaemonUnavailable) {
			t.Fatalf("Create error = %v, want ErrDockerDaemonUnavailable", err)
		}
	})

	t.Run("image_unavailable", func(t *testing.T) {
		client := newFakeDockerClient()
		client.createErr = ErrDockerImageUnavailable
		backend, _ := newTestDockerBackend(t, client)
		if _, err := backend.Create(ctx, CreateRequest{JobID: "j2", RunID: "r2", Generation: 1}); !errors.Is(err, ErrDockerImageUnavailable) {
			t.Fatalf("Create error = %v, want ErrDockerImageUnavailable", err)
		}
	})

	t.Run("partial_create_cleans_up_automatically", func(t *testing.T) {
		client := newFakeDockerClient()
		client.startErr = errors.New("start failed")
		backend, _ := newTestDockerBackend(t, client)
		if _, err := backend.Create(ctx, CreateRequest{JobID: "j3", RunID: "r3", Generation: 1}); err == nil {
			t.Fatal("expected start failure")
		}
		if len(client.containers) != 0 || client.removeCalls != 1 {
			t.Fatalf("partial create did not clean container: containers=%d removeCalls=%d", len(client.containers), client.removeCalls)
		}
	})

	t.Run("partial_create_cleanup_failure_retries_via_controller_reconcile", func(t *testing.T) {
		client := newFakeDockerClient()
		client.startErr = errors.New("start failed")
		client.removeErr = errors.New("temporary remove error")
		backend, _ := newTestDockerBackend(t, client)
		ctrl, _ := newTestController(t, backend)

		req := CreateRequest{JobID: "j4", RunID: "r4", Generation: 1}
		if _, err := ctrl.Create(ctx, req, "op-create", "corr-1"); err == nil {
			t.Fatal("expected controller create failure")
		}
		id := deterministicInstanceID(req.JobID, req.RunID, req.Generation)
		state, err := ctrl.rebuildOne(ctx, id)
		if err != nil || !state.CreationFailed || state.Destroyed {
			t.Fatalf("expected sticky CreationFailed and not Destroyed, got %+v err=%v", state, err)
		}

		// Clear transient remove failure and reconcile.
		client.mu.Lock()
		client.removeErr = nil
		client.mu.Unlock()
		results, err := ctrl.Reconcile(ctx)
		if err != nil || len(results) != 1 || !results[0].Destroyed || results[0].Err != nil {
			t.Fatalf("Reconcile failed: results=%+v err=%v", results, err)
		}
		if len(client.containers) != 0 {
			t.Fatalf("container leaked after reconcile: %d", len(client.containers))
		}
	})
}

func TestDockerBackendTimeoutCancelConcurrencyAndForeignProtection(t *testing.T) {
	ctx := context.Background()

	t.Run("timeout_returns_124_and_kills_exec", func(t *testing.T) {
		client := newFakeDockerClient()
		client.execFn = func(execCtx context.Context, spec DockerExecSpec) (int, error) {
			<-execCtx.Done()
			return -1, execCtx.Err()
		}
		backend, _ := newTestDockerBackend(t, client)
		inst, err := backend.Create(ctx, CreateRequest{JobID: "jt", RunID: "rt", Generation: 1})
		if err != nil {
			t.Fatal(err)
		}
		res, err := backend.Exec(ctx, ExecRequest{InstanceID: inst.InstanceID, Command: "sleep 60", Timeout: 40 * time.Millisecond})
		if !errors.Is(err, context.DeadlineExceeded) || res.ExitCode != 124 {
			t.Fatalf("timeout result = %+v err=%v, want exit 124 DeadlineExceeded", res, err)
		}
		if client.killCalls == 0 {
			t.Fatal("expected KillContainerExec on timeout")
		}
		_ = backend.Destroy(ctx, inst.InstanceID)
	})

	t.Run("cancel_and_concurrent_exec_rejection", func(t *testing.T) {
		client := newFakeDockerClient()
		started := make(chan struct{})
		client.execFn = func(execCtx context.Context, spec DockerExecSpec) (int, error) {
			close(started)
			<-execCtx.Done()
			return 137, execCtx.Err()
		}
		backend, _ := newTestDockerBackend(t, client)
		inst, err := backend.Create(ctx, CreateRequest{JobID: "jc", RunID: "rc", Generation: 1})
		if err != nil {
			t.Fatal(err)
		}

		done := make(chan error, 1)
		go func() {
			_, execErr := backend.Exec(ctx, ExecRequest{InstanceID: inst.InstanceID, Command: "sleep 60", Timeout: 5 * time.Second})
			done <- execErr
		}()
		<-started

		// Second concurrent Exec on same instance must be rejected.
		if _, err := backend.Exec(ctx, ExecRequest{InstanceID: inst.InstanceID, Command: "echo hi", Timeout: time.Second}); !errors.Is(err, ErrDockerExecInProgress) {
			t.Fatalf("concurrent Exec error = %v, want ErrDockerExecInProgress", err)
		}
		if err := backend.Cancel(ctx, inst.InstanceID); err != nil {
			t.Fatalf("Cancel error = %v", err)
		}
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled Exec error = %v, want context.Canceled", err)
		}
		if err := backend.Destroy(ctx, inst.InstanceID); err != nil {
			t.Fatalf("Destroy error = %v", err)
		}
	})

	t.Run("foreign_container_never_adopted_or_deleted", func(t *testing.T) {
		client := newFakeDockerClient()
		req := CreateRequest{JobID: "jf", RunID: "rf", Generation: 1}
		id := deterministicInstanceID(req.JobID, req.RunID, req.Generation)
		name, _ := DockerContainerName(id)
		client.containers[name] = &fakeDockerContainer{
			id:      "foreign-cid",
			name:    name,
			running: true,
			labels:  map[string]string{"owner": "unrelated"},
		}
		backend, _ := newTestDockerBackend(t, client)

		if _, err := backend.Create(ctx, req); !errors.Is(err, ErrForeignContainer) {
			t.Fatalf("Create on foreign name = %v, want ErrForeignContainer", err)
		}
		if _, err := backend.Exec(ctx, ExecRequest{InstanceID: id, Command: "id", Timeout: time.Second}); !errors.Is(err, ErrForeignContainer) {
			t.Fatalf("Exec on foreign container = %v, want ErrForeignContainer", err)
		}
		if err := backend.Cancel(ctx, id); !errors.Is(err, ErrForeignContainer) {
			t.Fatalf("Cancel on foreign container = %v, want ErrForeignContainer", err)
		}
		if err := backend.Destroy(ctx, id); !errors.Is(err, ErrForeignContainer) {
			t.Fatalf("Destroy on foreign container = %v, want ErrForeignContainer", err)
		}
		if _, stillThere := client.containers[name]; !stillThere {
			t.Fatal("foreign container was deleted")
		}
	})
}

func TestDockerCLICreateArgsEnforceContractFlags(t *testing.T) {
	workspaceRoot, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	proj := filepath.Join(workspaceRoot, "proj")
	if err := os.MkdirAll(proj, 0o700); err != nil {
		t.Fatal(err)
	}
	req := CreateRequest{JobID: "jcli", RunID: "rcli", Generation: 2}
	labels, err := BuildDockerLabels(req)
	if err != nil {
		t.Fatal(err)
	}
	id := deterministicInstanceID(req.JobID, req.RunID, req.Generation)
	name, err := DockerContainerName(id)
	if err != nil {
		t.Fatal(err)
	}
	cfg := DockerContainerConfig{
		Request:        req,
		Image:          "docker.io/library/alpine@sha256:" + strings.Repeat("c", 64),
		Network:        DockerNetworkNone,
		Resources:      DefaultDockerResourceLimits(),
		Security:       DefaultDockerSecurityProfile(),
		Mounts:         []DockerMount{{HostPath: proj, ContainerPath: "/workspace", ReadOnly: true}},
		Env:            map[string]string{"LANG": "C.UTF-8"},
		OutputMaxBytes: loopbackOutputLimit,
	}
	args, err := BuildDockerCreateArgs(name, labels, cfg)
	if err != nil {
		t.Fatalf("BuildDockerCreateArgs error = %v", err)
	}
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--pull never",
		"--name " + name,
		"--network none",
		"--read-only",
		"--cap-drop ALL",
		"--security-opt no-new-privileges:true",
		"--user 65532:65532",
		"--init",
		"--pids-limit 128",
		"--memory 536870912",
		"--memory-swap 536870912",
		"--cpus 1.000",
		"--tmpfs /tmp:rw,noexec,nosuid,nodev,size=67108864",
		"--label io.github.ggggggtm.zoridesk.managed=true",
		"--label io.github.ggggggtm.zoridesk.instance_id=" + id,
		"--mount type=bind,source=" + proj + ",target=/workspace,readonly",
		"-e LANG=C.UTF-8",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing expected docker create flag %q in %q", want, joined)
		}
	}
	if strings.Contains(joined, "--privileged") {
		t.Fatalf("forbidden --privileged present in %q", joined)
	}
}
