package execution

import (
	"context"
	"errors"
	"testing"
	"time"

	"loom-pi-rebuild/internal/permissions"
	"loom-pi-rebuild/internal/sandbox"
)

// stubSandboxGate is a deterministic Phase 3B policy gate for tests.
type stubSandboxGate struct {
	policy    SandboxPolicy
	policyErr error
	available bool
	availErr  error

	policyJobs []string
	availSeen  []string
}

func (gate *stubSandboxGate) ResolvePolicy(ctx context.Context, jobID string) (SandboxPolicy, error) {
	gate.policyJobs = append(gate.policyJobs, jobID)
	return gate.policy, gate.policyErr
}

func (gate *stubSandboxGate) BackendAvailable(ctx context.Context, backend string) (bool, error) {
	gate.availSeen = append(gate.availSeen, backend)
	return gate.available, gate.availErr
}

func mustSandboxAdapter(
	t testing.TB,
	gate SandboxGate,
) (*Adapter, *recordingExecutor, error) {
	t.Helper()
	store := openExecStore(t)
	projection, err := mustProfileProjection(t, store, "p-sb", nil)
	if err != nil {
		return nil, nil, err
	}
	executor := &recordingExecutor{}
	now := func() time.Time { return time.Date(2026, 8, 5, 12, 0, 0, 0, time.UTC) }
	adapter := mustAdapter(t, store, projection, executor, now)
	if gate != nil {
		adapter = adapter.WithSandboxGate(gate)
	}
	return adapter, executor, nil
}

func sandboxProposal(operationID string) Proposal {
	return Proposal{
		JobID: execTestJobA, OperationID: operationID, JourneyID: execTestCorrelation,
		Call: permissions.ProposedCall{Tool: permissions.ToolBash, Command: "ls -la"},
	}
}

// TestRedSB2_RequiredSandboxUnavailableFailsClosed: a Required policy with an
// unavailable backend must deny with zero side effects and never fall back to
// local execution.
func TestRedSB2_RequiredSandboxUnavailableFailsClosed(t *testing.T) {
	gate := &stubSandboxGate{
		policy:    SandboxPolicy{Required: true, Backend: "gVisor"},
		available: false,
	}
	adapter, executor, err := mustSandboxAdapter(t, gate)
	if err != nil {
		t.Fatal(err)
	}
	result, err := adapter.Execute(context.Background(), sandboxProposal("op-sb-deny"))
	if err != nil {
		t.Fatal(err)
	}
	if result.Verdict != permissions.VerdictDeny {
		t.Fatalf("expected deny, got %+v", result)
	}
	if executor.runCount() != 0 {
		t.Fatalf("unavailable sandbox must never fall back to local execution, runs=%d", executor.runCount())
	}
	if len(gate.policyJobs) != 1 || gate.policyJobs[0] != execTestJobA {
		t.Fatalf("policy not resolved for job: %+v", gate.policyJobs)
	}
	if len(gate.availSeen) != 1 || gate.availSeen[0] != "gVisor" {
		t.Fatalf("backend availability not checked: %+v", gate.availSeen)
	}
	if result.Denial.Reason == "" || result.Denial.AuthorizationPath == "" {
		t.Fatalf("denial must carry actionable reason/path, got %+v", result.Denial)
	}
}

// TestRedSB2a_RequiredSandboxPolicyErrorFailsClosed: a policy resolution error
// must also fail closed.
func TestRedSB2a_RequiredSandboxPolicyErrorFailsClosed(t *testing.T) {
	gate := &stubSandboxGate{policyErr: errors.New("policy store unavailable")}
	adapter, executor, err := mustSandboxAdapter(t, gate)
	if err != nil {
		t.Fatal(err)
	}
	result, err := adapter.Execute(context.Background(), sandboxProposal("op-sb-perr"))
	if err != nil {
		t.Fatal(err)
	}
	if result.Verdict != permissions.VerdictDeny || executor.runCount() != 0 {
		t.Fatalf("policy error must fail closed: verdict=%s runs=%d", result.Verdict, executor.runCount())
	}
}

// TestRedSB2b_RequiredSandboxAvailableExecutes: with an available backend the
// allow path executes exactly once through the deterministic executor.
func TestRedSB2b_RequiredSandboxAvailableExecutes(t *testing.T) {
	gate := &stubSandboxGate{
		policy:    SandboxPolicy{Required: true, Backend: "gVisor"},
		available: true,
	}
	adapter, executor, err := mustSandboxAdapter(t, gate)
	if err != nil {
		t.Fatal(err)
	}
	result, err := adapter.Execute(context.Background(), sandboxProposal("op-sb-ok"))
	if err != nil {
		t.Fatal(err)
	}
	if result.Verdict != permissions.VerdictAllow || executor.runCount() != 1 {
		t.Fatalf("available sandbox must execute: result=%+v runs=%d", result, executor.runCount())
	}
	if len(gate.availSeen) != 1 {
		t.Fatalf("availability must be consulted once, got %+v", gate.availSeen)
	}
}

// TestRedSB2c_NilGatePreservesDefaultLocalExecution: no sandbox gate means no
// sandbox requirement; the default allow path still executes.
func TestRedSB2c_NilGatePreservesDefaultLocalExecution(t *testing.T) {
	adapter, executor, err := mustSandboxAdapter(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	result, err := adapter.Execute(context.Background(), sandboxProposal("op-sb-nil"))
	if err != nil {
		t.Fatal(err)
	}
	if result.Verdict != permissions.VerdictAllow || executor.runCount() != 1 {
		t.Fatalf("nil gate must preserve default execution: result=%+v runs=%d", result, executor.runCount())
	}
}

type stubCapBackend struct {
	caps      sandbox.Capabilities
	err       error
	inspected int
}

func (s *stubCapBackend) Create(context.Context, sandbox.CreateRequest) (sandbox.Instance, error) {
	return sandbox.Instance{}, nil
}
func (s *stubCapBackend) Exec(context.Context, sandbox.ExecRequest) (sandbox.ExecResult, error) {
	return sandbox.ExecResult{}, nil
}
func (s *stubCapBackend) Cancel(context.Context, string) error  { return nil }
func (s *stubCapBackend) Pause(context.Context, string) error   { return nil }
func (s *stubCapBackend) Resume(context.Context, string) error  { return nil }
func (s *stubCapBackend) Destroy(context.Context, string) error { return nil }
func (s *stubCapBackend) InspectCapabilities(context.Context) (sandbox.Capabilities, error) {
	s.inspected++
	return s.caps, s.err
}

func TestMultiBackendGateSwitchesByPolicyBetweenLoopbackAndDocker(t *testing.T) {
	lb := &stubCapBackend{caps: sandbox.Capabilities{Supported: []string{"create", "exec", "cancel", "pause", "resume", "destroy"}}}
	dk := &stubCapBackend{caps: sandbox.DockerCapabilities()}

	policies := map[string]SandboxPolicy{
		execTestJobA: {Required: true, Backend: "loopback"},
		"job-docker": {Required: true, Backend: sandbox.DockerBackendName},
		"job-empty":  {Required: true, Backend: ""},
		"job-unseen": {Required: true, Backend: "gVisor"},
	}
	registry := map[string]sandbox.SandboxBackend{
		"loopback":                lb,
		sandbox.DockerBackendName: dk,
		"":                        lb,  // ignored
		"nil-backend":             nil, // ignored
	}
	gate := NewMultiBackendGate(registry, sandbox.DockerBackendName, func(_ context.Context, jobID string) (SandboxPolicy, error) {
		return policies[jobID], nil
	})
	// External mutation after construction must not affect gate state.
	registry["loopback"] = nil
	registry["evil"] = lb

	mounted := gate.MountedBackends()
	if len(mounted) != 2 || mounted[0] != "docker" || mounted[1] != "loopback" {
		t.Fatalf("MountedBackends() = %v, want [docker loopback]", mounted)
	}

	ctx := context.Background()
	if name, b, ok := gate.SelectBackend("loopback"); !ok || name != "loopback" || b != lb {
		t.Fatalf("SelectBackend(loopback) = (%q, %v, %v)", name, b, ok)
	}
	if name, b, ok := gate.SelectBackend(sandbox.DockerBackendName); !ok || name != sandbox.DockerBackendName || b != dk {
		t.Fatalf("SelectBackend(docker) = (%q, %v, %v)", name, b, ok)
	}
	if name, b, ok := gate.SelectBackend(""); !ok || name != sandbox.DockerBackendName || b != dk {
		t.Fatalf("SelectBackend(default) = (%q, %v, %v)", name, b, ok)
	}
	if _, _, ok := gate.SelectBackend("gVisor"); ok {
		t.Fatal("SelectBackend(gVisor) unexpectedly succeeded")
	}

	// 1. Route to loopback via Adapter.Execute.
	adapter, executor, err := mustSandboxAdapter(t, gate)
	if err != nil {
		t.Fatal(err)
	}
	resLB, err := adapter.Execute(ctx, sandboxProposal("op-multi-lb"))
	if err != nil || resLB.Verdict != permissions.VerdictAllow || executor.runCount() != 1 || lb.inspected != 1 || dk.inspected != 0 {
		t.Fatalf("loopback policy route failed: res=%+v err=%v runs=%d lb=%d dk=%d", resLB, err, executor.runCount(), lb.inspected, dk.inspected)
	}

	// 2. Route to docker directly via gate availability & policy switch.
	policies[execTestJobA] = SandboxPolicy{Required: true, Backend: sandbox.DockerBackendName}
	resDK, err := adapter.Execute(ctx, sandboxProposal("op-multi-dk"))
	if err != nil || resDK.Verdict != permissions.VerdictAllow || executor.runCount() != 2 || dk.inspected != 1 {
		t.Fatalf("docker policy route failed: res=%+v err=%v runs=%d dk=%d", resDK, err, executor.runCount(), dk.inspected)
	}

	// 3. When docker daemon becomes unavailable, docker policy MUST fail closed and NEVER fall back to mounted loopback.
	dk.err = sandbox.ErrDockerDaemonUnavailable
	resFail, err := adapter.Execute(ctx, sandboxProposal("op-multi-dk-down"))
	if err != nil || resFail.Verdict != permissions.VerdictDeny || executor.runCount() != 2 || lb.inspected != 1 {
		t.Fatalf("docker down must fail closed without falling back to loopback: res=%+v err=%v runs=%d lb=%d", resFail, err, executor.runCount(), lb.inspected)
	}

	// 4. Unmounted backend must fail closed without falling back to default or loopback.
	policies[execTestJobA] = SandboxPolicy{Required: true, Backend: "gVisor"}
	resUnmounted, err := adapter.Execute(ctx, sandboxProposal("op-multi-gvisor"))
	if err != nil || resUnmounted.Verdict != permissions.VerdictDeny || executor.runCount() != 2 {
		t.Fatalf("unmounted backend must fail closed: res=%+v err=%v runs=%d", resUnmounted, err, executor.runCount())
	}

	// 5. Empty backend name with no default must fail closed.
	noDefaultGate := NewMultiBackendGate(map[string]sandbox.SandboxBackend{"loopback": lb}, "", nil)
	if ok, err := noDefaultGate.BackendAvailable(ctx, ""); err != nil || ok {
		t.Fatalf("empty default BackendAvailable = (%v, %v), want (false, nil)", ok, err)
	}
}
