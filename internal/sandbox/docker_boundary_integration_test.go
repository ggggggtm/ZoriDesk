//go:build docker_integration

package sandbox

import (
	"bytes"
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

func TestDockerLiveSecurityNetworkResourcesCredentialIsolationAndCancelReclaim(t *testing.T) {
	image := os.Getenv("ZORIDESK_DOCKER_TEST_IMAGE")
	if image == "" {
		t.Fatal("ZORIDESK_DOCKER_TEST_IMAGE must be set to a locally cached digest-pinned public image (e.g. alpine@sha256:...)")
	}
	at := strings.Index(image, "@sha256:")
	if at <= 0 {
		t.Fatalf("ZORIDESK_DOCKER_TEST_IMAGE must be digest-pinned: %q", image)
	}
	repo := image[:at]

	// Inject fake host credentials into this test process to verify live zero-inheritance.
	t.Setenv("OPENAI_API_KEY", "sk-fixture-live-never-leak-9876543210")
	t.Setenv("GITHUB_TOKEN", "ghp_fixtureLiveNeverLeak9876543210")

	baseDir := os.Getenv("ZORIDESK_DOCKER_TEST_WORKSPACE_ROOT")
	var rawWorkspace string
	var err error
	if baseDir != "" {
		rawWorkspace, err = os.MkdirTemp(baseDir, "zd-docker-boundary-*")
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
	if err := os.WriteFile(filepath.Join(projDir, "sample.txt"), []byte("boundary-ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	tightLimits := DockerResourceLimits{
		MemoryBytes:     32 << 20,    // 33554432
		MemorySwapBytes: 32 << 20,    // swap disabled (memory.swap.max == 0)
		NanoCPUs:        500_000_000, // 0.5 CPU (cpu.max == "50000 100000")
		PidsLimit:       32,
		TmpfsSizeBytes:  8 << 20, // 8 MiB /tmp
	}

	client := NewDockerCLIClient("docker")
	backend, err := NewDockerBackend(client, DockerBackendOptions{
		Image:                image,
		AllowedRepos:         []string{repo},
		AllowedWorkspaceRoot: workspaceRoot,
		Mounts: []DockerMount{
			{HostPath: projDir, ContainerPath: DockerWorkspaceRoot, ReadOnly: true},
		},
		Env:       map[string]string{"LANG": "C.UTF-8"},
		Resources: tightLimits,
	})
	if err != nil {
		t.Fatalf("NewDockerBackend error = %v", err)
	}

	ctx := context.Background()
	ctrl, _ := newTestController(t, backend)
	req := CreateRequest{JobID: "live-q15", RunID: "boundary-1", Generation: 1, WorkspaceDigest: "sha256:q15"}
	inst, err := ctrl.Create(ctx, req, "op-q15-create", "corr-q15")
	if err != nil {
		t.Fatalf("live Controller.Create error = %v", err)
	}
	t.Cleanup(func() {
		_ = backend.Destroy(context.Background(), inst.InstanceID)
	})

	// 1. Non-root UID/GID, zero effective capabilities, and NoNewPrivs=1.
	resSec, err := ctrl.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command: `set -e
test "$(id -u)" = "65532"
test "$(id -g)" = "65532"
grep -q '^CapEff:[[:space:]]*0000000000000000$' /proc/self/status
grep -q '^NoNewPrivs:[[:space:]]*1$' /proc/self/status
printf 'sec-ok\n'`,
		Timeout: 10 * time.Second,
	}, 1, "op-q15-sec", "corr-q15")
	if err != nil || resSec.ExitCode != 0 {
		t.Fatalf("security boundary check failed: res=%+v err=%v", resSec, err)
	}
	t.Logf("measured security: uid=65532 gid=65532 CapEff=0000000000000000 NoNewPrivs=1 digest=%s", resSec.OutputDigest)

	// 2. Read-only rootfs, read-only workspace, writable but noexec /tmp.
	resFS, err := ctrl.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command: `set -e
if touch /etc/zd-ro-probe 2>/dev/null; then exit 21; fi
if touch /workspace/zd-ro-probe 2>/dev/null; then exit 22; fi
printf '#!/bin/sh\necho should-not-exec\n' > /tmp/probe.sh
chmod +x /tmp/probe.sh
if /tmp/probe.sh 2>/dev/null; then exit 23; fi
rm -f /tmp/probe.sh
printf 'fs-ok\n'`,
		Timeout: 10 * time.Second,
	}, 1, "op-q15-fs", "corr-q15")
	if err != nil || resFS.ExitCode != 0 {
		t.Fatalf("filesystem boundary check failed: res=%+v err=%v", resFS, err)
	}
	t.Logf("measured filesystem: ro-rootfs=enforced ro-workspace=enforced tmp-writable-noexec=enforced digest=%s", resFS.OutputDigest)

	// 3. Default network isolation (--network none): loopback only, outbound blocked.
	resNet, err := ctrl.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command: `set -e
ifaces=$(awk -F: 'NR>2 {gsub(/ /,"",$1); print $1}' /proc/net/dev | tr '\n' ' ')
test "$ifaces" = "lo "
if nc -z -w 1 1.1.1.1 53 2>/dev/null; then exit 31; fi
printf 'net-ok\n'`,
		Timeout: 10 * time.Second,
	}, 1, "op-q15-net", "corr-q15")
	if err != nil || resNet.ExitCode != 0 {
		t.Fatalf("network boundary check failed: res=%+v err=%v", resNet, err)
	}
	t.Logf("measured network: interfaces=[lo] outbound_1_1_1_1_53=blocked digest=%s", resNet.OutputDigest)

	// 4. Cgroup v2 resource limits (memory.max, memory.swap.max, pids.max, cpu.max) and 8 MiB tmpfs cap.
	resCgroup, err := ctrl.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command: `set -e
test "$(cat /sys/fs/cgroup/memory.max)" = "33554432"
test "$(cat /sys/fs/cgroup/memory.swap.max)" = "0"
test "$(cat /sys/fs/cgroup/pids.max)" = "32"
test "$(cat /sys/fs/cgroup/cpu.max)" = "50000 100000"
if dd if=/dev/zero of=/tmp/too-big bs=1M count=12 2>/dev/null; then rm -f /tmp/too-big; exit 41; fi
rm -f /tmp/too-big
printf 'cgroup-ok\n'`,
		Timeout: 10 * time.Second,
	}, 1, "op-q15-cgroup", "corr-q15")
	if err != nil || resCgroup.ExitCode != 0 {
		t.Fatalf("cgroup/tmpfs boundary check failed: res=%+v err=%v", resCgroup, err)
	}
	t.Logf("measured cgroup v2: memory.max=33554432 memory.swap.max=0 pids.max=32 cpu.max='50000 100000' tmpfs_12MiB_write=rejected digest=%s", resCgroup.OutputDigest)

	// 5. Output tail bounded at exact 64 KiB on >128 KiB stream.
	resTail, err := ctrl.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command:    `head -c 131072 /dev/zero | tr '\0' 'A'`,
		Timeout:    10 * time.Second,
	}, 1, "op-q15-tail", "corr-q15")
	if err != nil || resTail.ExitCode != 0 {
		t.Fatalf("bounded output check failed: res=%+v err=%v", resTail, err)
	}
	wantTail := sha256.Sum256(bytes.Repeat([]byte("A"), loopbackOutputLimit))
	if resTail.OutputDigest != "sha256:"+hex.EncodeToString(wantTail[:]) {
		t.Fatalf("bounded output digest = %s, want sha256:%s", resTail.OutputDigest, hex.EncodeToString(wantTail[:]))
	}
	t.Logf("measured output limit: stream=131072B tail_window=65536B digest=%s", resTail.OutputDigest)

	// 6. Zero host credential leakage into live container environment.
	resCred, err := ctrl.Exec(ctx, ExecRequest{
		InstanceID: inst.InstanceID,
		Command: `set -e
test "$LANG" = "C.UTF-8"
if env | grep -Eq 'OPENAI_API_KEY|GITHUB_TOKEN|sk-fixture-live|ghp_fixtureLive'; then exit 51; fi
printf 'cred-ok\n'`,
		Timeout: 10 * time.Second,
	}, 1, "op-q15-cred", "corr-q15")
	if err != nil || resCred.ExitCode != 0 {
		t.Fatalf("live credential isolation check failed: res=%+v err=%v", resCred, err)
	}
	t.Logf("measured credential isolation: host_secrets_inherited=0 explicit_LANG=C.UTF-8 digest=%s", resCred.OutputDigest)

	// 7. Mid-flight Cancel interrupts running exec cleanly and Reconcile leaves zero managed containers.
	execErrCh := make(chan error, 1)
	go func() {
		_, runErr := backend.Exec(ctx, ExecRequest{
			InstanceID: inst.InstanceID,
			Command:    `sleep 30`,
			Timeout:    20 * time.Second,
		})
		execErrCh <- runErr
	}()

	time.Sleep(300 * time.Millisecond)
	if err := backend.Cancel(ctx, inst.InstanceID); err != nil {
		t.Fatalf("live Cancel error = %v", err)
	}
	select {
	case runErr := <-execErrCh:
		if !errors.Is(runErr, context.Canceled) {
			t.Fatalf("cancelled exec error = %v, want context.Canceled", runErr)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for cancelled exec to exit")
	}

	results, err := ctrl.Reconcile(ctx)
	if err != nil || len(results) != 1 || !results[0].Destroyed || results[0].Err != nil {
		t.Fatalf("live Reconcile failed: results=%+v err=%v", results, err)
	}

	out, err := exec.Command("docker", "ps", "-aq", "--filter", "label="+DockerLabelManaged+"=true").CombinedOutput()
	if err != nil {
		t.Fatalf("docker ps verification error = %v output=%q", err, out)
	}
	if strings.TrimSpace(string(out)) != "" {
		t.Fatalf("leftover managed container found after reconcile: %q", strings.TrimSpace(string(out)))
	}
	t.Logf("measured cancel+reclaim: cancel=context.Canceled reconcile_destroyed=1 leftover_managed_containers=0")
}
