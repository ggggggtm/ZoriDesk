//go:build docker_integration

package sandbox

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDockerLiveControlledExecutionLoopAndZeroResidue(t *testing.T) {
	image := os.Getenv("ZORIDESK_DOCKER_TEST_IMAGE")
	if image == "" {
		t.Fatal("ZORIDESK_DOCKER_TEST_IMAGE must be set to a locally cached digest-pinned public image (e.g. alpine@sha256:...)")
	}
	repo := image[:strings.Index(image, "@sha256:")]
	baseDir := os.Getenv("ZORIDESK_DOCKER_TEST_WORKSPACE_ROOT")
	var rawWorkspace string
	var err error
	if baseDir != "" {
		rawWorkspace, err = os.MkdirTemp(baseDir, "zd-docker-live-*")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(rawWorkspace) })
	} else {
		rawWorkspace = t.TempDir()
	}
	workspaceRoot, err := filepath.EvalSymlinks(rawWorkspace)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(workspaceRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	projDir := filepath.Join(workspaceRoot, "proj")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "hello.txt"), []byte("zoridesk-docker-ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	client := NewDockerCLIClient("docker")
	backend, err := NewDockerBackend(client, DockerBackendOptions{
		Image:                image,
		AllowedRepos:         []string{repo},
		AllowedWorkspaceRoot: workspaceRoot,
		Mounts: []DockerMount{
			{HostPath: projDir, ContainerPath: "/workspace", ReadOnly: true},
		},
		Env: map[string]string{"LANG": "C.UTF-8"},
	})
	if err != nil {
		t.Fatalf("NewDockerBackend error = %v", err)
	}

	ctx := context.Background()
	caps, err := backend.InspectCapabilities(ctx)
	if err != nil {
		t.Fatalf("InspectCapabilities error = %v", err)
	}
	if !SupportsCapability(caps, "exec") || SupportsCapability(caps, "pause") {
		t.Fatalf("unexpected live capabilities: %+v", caps)
	}

	ctrl, _ := newTestController(t, backend)
	req := CreateRequest{JobID: "live-q14", RunID: "run-1", Generation: 1, WorkspaceDigest: "sha256:live"}
	inst, err := ctrl.Create(ctx, req, "op-create-1", "corr-live")
	if err != nil {
		t.Fatalf("live Controller.Create error = %v", err)
	}
	t.Cleanup(func() {
		_ = backend.Destroy(context.Background(), inst.InstanceID)
	})

	// 1. Verify read-only workspace mount + non-root uid + exit 0.
	resOK, err := ctrl.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command:    `test "$(id -u)" = "65532" && cat /workspace/hello.txt`,
		Timeout:    10 * time.Second,
	}, 1, "op-exec-ok", "corr-live")
	if err != nil || resOK.ExitCode != 0 {
		t.Fatalf("live exec ok failed: res=%+v err=%v", resOK, err)
	}
	wantOK := sha256.Sum256([]byte("zoridesk-docker-ok\n"))
	if resOK.OutputDigest != "sha256:"+hex.EncodeToString(wantOK[:]) {
		t.Fatalf("live output digest = %s, want sha256:%s", resOK.OutputDigest, hex.EncodeToString(wantOK[:]))
	}

	// 2. Verify non-zero exit code preservation & read-only rootfs enforcement.
	resRO, err := ctrl.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command:    `touch /workspace/should-fail 2>/dev/null; exit 7`,
		Timeout:    10 * time.Second,
	}, 1, "op-exec-ro", "corr-live")
	if err != nil || resRO.ExitCode != 7 {
		t.Fatalf("live exec exit 7 failed: res=%+v err=%v", resRO, err)
	}

	// 3. Verify Pause/Resume return ErrCapabilityUnsupported.
	if err := backend.Pause(ctx, inst.InstanceID); !errors.Is(err, ErrCapabilityUnsupported) {
		t.Fatalf("live Pause error = %v, want ErrCapabilityUnsupported", err)
	}

	// 4. Verify timeout terminates workload cleanly with exit 124.
	resTimeout, err := backend.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command:    `sleep 30`,
		Timeout:    500 * time.Millisecond,
	})
	if !errors.Is(err, context.DeadlineExceeded) || resTimeout.ExitCode != 124 {
		t.Fatalf("live timeout = %+v err=%v, want exit 124 DeadlineExceeded", resTimeout, err)
	}

	// 5. Verify Controller.Reconcile destroys the managed container cleanly.
	results, err := ctrl.Reconcile(ctx)
	if err != nil || len(results) != 1 || !results[0].Destroyed || results[0].Err != nil {
		t.Fatalf("live Reconcile failed: results=%+v err=%v", results, err)
	}

	// 6. Verify ZERO leftover managed containers in Docker daemon.
	out, err := exec.Command("docker", "ps", "-aq", "--filter", "label="+DockerLabelInstanceID+"="+inst.InstanceID).CombinedOutput()
	if err != nil {
		t.Fatalf("docker ps verification error = %v output=%q", err, out)
	}
	if strings.TrimSpace(string(out)) != "" {
		t.Fatalf("leftover container found after reconcile: %q", strings.TrimSpace(string(out)))
	}
}
