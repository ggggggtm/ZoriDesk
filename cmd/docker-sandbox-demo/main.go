// Command docker-sandbox-demo runs a credential-free governed Docker sandbox
// demonstration through ZoriDesk's Journal-backed Controller and DockerBackend.
// It never reads model provider credentials, never pulls images over the
// network (--pull never), and guarantees container and temporary state cleanup.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"loom-pi-rebuild/internal/journal"
	"loom-pi-rebuild/internal/sandbox"

	_ "modernc.org/sqlite"
)

type demoStep struct {
	Name         string `json:"name"`
	Passed       bool   `json:"passed"`
	ExitCode     int    `json:"exit_code,omitempty"`
	OutputDigest string `json:"output_digest,omitempty"`
	Detail       string `json:"detail"`
}

type demoReport struct {
	ContractID       string                          `json:"contract_id"`
	Image            string                          `json:"image"`
	InstanceID       string                          `json:"instance_id"`
	ContainerName    string                          `json:"container_name"`
	Capabilities     []string                        `json:"capabilities"`
	CapabilityMatrix []sandbox.SandboxBackendProfile `json:"capability_matrix"`
	Steps            []demoStep                      `json:"steps"`
}

func main() {
	image := flag.String("image", "", "locally cached digest-pinned public image (e.g. alpine@sha256:...)")
	workspace := flag.String("workspace", "", "canonical host workspace directory to mount read-only at /workspace")
	timeout := flag.Duration("timeout", 15*time.Second, "per-command execution timeout")
	asJSON := flag.Bool("json", false, "output structured JSON report")
	flag.Parse()

	if err := run(*image, *workspace, *timeout, *asJSON); err != nil {
		fmt.Fprintln(os.Stderr, "docker-sandbox-demo:", err)
		os.Exit(1)
	}
}

func run(image, workspace string, timeout time.Duration, asJSON bool) error {
	if image == "" {
		return errors.New("missing required --image (must be a locally cached digest-pinned public image)")
	}
	if workspace == "" {
		return errors.New("missing required --workspace directory")
	}
	if timeout <= 0 || timeout > 2*time.Minute {
		return errors.New("--timeout must be between 1ms and 2m")
	}

	at := strings.Index(image, "@sha256:")
	if at <= 0 {
		return errors.New("--image must be digest-pinned with @sha256:<64-hex>")
	}
	repoPart := image[:at]
	repoName := repoPart
	lastSlash := strings.LastIndex(repoPart, "/")
	if colon := strings.LastIndex(repoPart, ":"); colon > lastSlash {
		repoName = repoPart[:colon]
	}

	absWorkspace, err := filepath.Abs(workspace)
	if err != nil {
		return fmt.Errorf("resolve workspace: %w", err)
	}
	canonicalWorkspace, err := filepath.EvalSymlinks(absWorkspace)
	if err != nil {
		return fmt.Errorf("canonicalize workspace: %w", err)
	}

	stateDir, err := os.MkdirTemp("", "zoridesk-docker-demo-*")
	if err != nil {
		return fmt.Errorf("create temp state dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(stateDir) }()

	dbPath := filepath.Join(stateDir, "demo-journal.db")
	db, err := openJournalDB(dbPath)
	if err != nil {
		return fmt.Errorf("open journal db: %w", err)
	}
	defer func() { _ = db.Close() }()

	limits := sandbox.DockerResourceLimits{
		MemoryBytes:     64 << 20,    // 64 MiB
		MemorySwapBytes: 64 << 20,    // swap disabled
		NanoCPUs:        500_000_000, // 0.5 CPU
		PidsLimit:       64,
		TmpfsSizeBytes:  16 << 20, // 16 MiB /tmp
	}

	client := sandbox.NewDockerCLIClient("docker")
	backend, err := sandbox.NewDockerBackend(client, sandbox.DockerBackendOptions{
		Image:                image,
		AllowedRepos:         []string{repoName},
		AllowedWorkspaceRoot: canonicalWorkspace,
		Mounts: []sandbox.DockerMount{
			{
				HostPath:      canonicalWorkspace,
				ContainerPath: sandbox.DockerWorkspaceRoot,
				ReadOnly:      true,
			},
		},
		Env:       map[string]string{"LANG": "C.UTF-8"},
		Resources: limits,
	})
	if err != nil {
		return fmt.Errorf("init docker backend: %w", err)
	}

	ctx := context.Background()
	caps, err := backend.InspectCapabilities(ctx)
	if err != nil {
		return fmt.Errorf("inspect capabilities: %w", err)
	}

	ctrl := sandbox.NewController(journal.NewStore(db), backend, func() time.Time { return time.Now().UTC() })
	runID := fmt.Sprintf("demo-%d", time.Now().UTC().UnixNano())
	req := sandbox.CreateRequest{
		JobID:           "docker-demo",
		RunID:           runID,
		Generation:      1,
		WorkspaceDigest: "sha256:demo-workspace",
	}

	inst, err := ctrl.Create(ctx, req, "op-demo-create", runID)
	if err != nil {
		return fmt.Errorf("create sandbox: %w", err)
	}
	containerName, err := sandbox.DockerContainerName(inst.InstanceID)
	if err != nil {
		return err
	}

	// Always guarantee container teardown even if a mid-demo probe fails.
	destroyed := false
	defer func() {
		if !destroyed {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			_ = backend.Destroy(cleanupCtx, inst.InstanceID)
		}
	}()

	report := demoReport{
		ContractID:       sandbox.DockerContractID,
		Image:            image,
		InstanceID:       inst.InstanceID,
		ContainerName:    containerName,
		Capabilities:     append([]string(nil), caps.Supported...),
		CapabilityMatrix: sandbox.SandboxCapabilityMatrix(),
	}

	// Step 1: Non-root, zero capabilities, NoNewPrivs, loopback-only network, and cgroup v2 limits.
	secCmd := `set -e
test "$(id -u)" = "65532"
test "$(id -g)" = "65532"
grep -q '^CapEff:[[:space:]]*0000000000000000$' /proc/self/status
grep -q '^NoNewPrivs:[[:space:]]*1$' /proc/self/status
ifaces=$(awk -F: 'NR>2 {gsub(/ /,"",$1); print $1}' /proc/net/dev | tr '\n' ' ')
test "$ifaces" = "lo "
test "$(cat /sys/fs/cgroup/memory.max)" = "67108864"
test "$(cat /sys/fs/cgroup/memory.swap.max)" = "0"
test "$(cat /sys/fs/cgroup/pids.max)" = "64"
test "$(cat /sys/fs/cgroup/cpu.max)" = "50000 100000"
ls /workspace >/dev/null
printf 'demo-boundaries-verified\n'`
	resSec, err := ctrl.Exec(ctx, sandbox.ExecRequest{
		InstanceID: inst.InstanceID,
		Command:    secCmd,
		Timeout:    timeout,
	}, 1, "op-demo-boundary", runID)
	if err != nil || resSec.ExitCode != 0 {
		return fmt.Errorf("boundary probe failed: exit=%d err=%v", resSec.ExitCode, err)
	}
	report.Steps = append(report.Steps, demoStep{
		Name:         "boundary_self_check",
		Passed:       true,
		ExitCode:     resSec.ExitCode,
		OutputDigest: resSec.OutputDigest,
		Detail:       "uid/gid=65532, CapEff=0, NoNewPrivs=1, network=lo-only, memory=64MiB(no-swap), cpu=0.5, pids=64, /workspace readable",
	})

	// Step 2: Confirm read-only rootfs and read-only workspace reject writes.
	resRO, err := ctrl.Exec(ctx, sandbox.ExecRequest{
		InstanceID: inst.InstanceID,
		Command:    `touch /etc/zd-demo-probe 2>/dev/null || touch /workspace/zd-demo-probe 2>/dev/null`,
		Timeout:    timeout,
	}, 1, "op-demo-readonly", runID)
	if err != nil || resRO.ExitCode == 0 {
		return fmt.Errorf("read-only probe failed: expected non-zero exit, got exit=%d err=%v", resRO.ExitCode, err)
	}
	report.Steps = append(report.Steps, demoStep{
		Name:         "readonly_enforcement",
		Passed:       true,
		ExitCode:     resRO.ExitCode,
		OutputDigest: resRO.OutputDigest,
		Detail:       "writes to /etc and /workspace rejected with non-zero exit code",
	})

	// Step 3: Confirm Pause fails closed with ErrCapabilityUnsupported.
	pauseErr := backend.Pause(ctx, inst.InstanceID)
	if !errors.Is(pauseErr, sandbox.ErrCapabilityUnsupported) {
		return fmt.Errorf("pause contract check failed: got %v, want ErrCapabilityUnsupported", pauseErr)
	}
	report.Steps = append(report.Steps, demoStep{
		Name:   "pause_fail_closed",
		Passed: true,
		Detail: "Pause returned ErrCapabilityUnsupported without host fallback",
	})

	// Step 4: Destroy via Controller, verify idempotent Reconcile, and confirm container is absent in Docker daemon.
	if err := ctrl.Destroy(ctx, inst.InstanceID, "op-demo-destroy", runID); err != nil {
		return fmt.Errorf("destroy sandbox: %w", err)
	}
	destroyed = true
	reconcileResults, err := ctrl.Reconcile(ctx)
	if err != nil {
		return fmt.Errorf("reconcile after destroy: %w", err)
	}
	if len(reconcileResults) != 1 || reconcileResults[0].InstanceID != inst.InstanceID || !reconcileResults[0].Destroyed || reconcileResults[0].Err != nil {
		return fmt.Errorf("unexpected reconcile result after destroy: %+v", reconcileResults)
	}
	if _, found, err := client.InspectByName(ctx, containerName); err != nil {
		return fmt.Errorf("post-destroy inspect failed: %w", err)
	} else if found {
		return fmt.Errorf("container %s still present in Docker daemon after destroy", containerName)
	}
	report.Steps = append(report.Steps, demoStep{
		Name:   "destroy_and_reconcile",
		Passed: true,
		Detail: "container destroyed via Controller, Reconcile confirmed destroyed=true, and docker inspect confirmed container absent",
	})

	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}

	fmt.Printf("ZoriDesk Docker Sandbox Demo (%s)\n", report.ContractID)
	fmt.Printf("Image:      %s\n", report.Image)
	fmt.Printf("Instance:   %s (%s)\n", report.InstanceID, report.ContainerName)
	fmt.Printf("Caps:       %s\n", strings.Join(report.Capabilities, ", "))
	fmt.Println("\nCapability Matrix Summary:")
	for _, p := range report.CapabilityMatrix {
		fmt.Printf("  - %-8s tier=%-23s vm_isolation=%v net=%-11s ro_rootfs=%v non_root=%v res_caps=%v output=%dB unsupported=%v\n",
			p.Backend, p.IsolationTier, p.IsVMLevelIsolation, p.NetworkDefault,
			p.ReadOnlyRootfs, p.NonRootEnforced, p.ResourceLimitsEnforced,
			p.OutputLimitBytes, p.UnsupportedCapabilities)
	}
	fmt.Println("\nMeasured Demo Steps:")
	for _, s := range report.Steps {
		if s.OutputDigest != "" {
			fmt.Printf("  [PASS] %-22s exit=%d digest=%s (%s)\n", s.Name, s.ExitCode, s.OutputDigest, s.Detail)
		} else {
			fmt.Printf("  [PASS] %-22s (%s)\n", s.Name, s.Detail)
		}
	}
	fmt.Println("\nNotice: Docker provides container-level isolation sharing the Linux kernel (or local VM kernel such as Colima), not VM-level or production multi-tenant isolation.")
	return nil
}

func openJournalDB(path string) (*sql.DB, error) {
	values := url.Values{}
	values.Add("_pragma", "foreign_keys(1)")
	values.Add("_pragma", "busy_timeout(5000)")
	values.Add("_pragma", "journal_mode(WAL)")
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?%s", path, values.Encode()))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := journal.Migrate(context.Background(), db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}
