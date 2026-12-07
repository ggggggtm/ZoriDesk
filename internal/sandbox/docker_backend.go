package sandbox

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrDockerDaemonUnavailable = errors.New("docker daemon unavailable")
	ErrDockerImageUnavailable  = errors.New("docker image unavailable")
	ErrDockerInstanceExists    = errors.New("docker sandbox instance already exists")
	ErrDockerExecInProgress    = errors.New("docker sandbox exec already in progress")
)

const (
	defaultDockerPingTimeout = 5 * time.Second
	defaultDockerOpTimeout   = 30 * time.Second
	defaultDockerExecTimeout = 60 * time.Second
)

type DockerBackendOptions struct {
	Image                string
	AllowedRepos         []string
	AllowedWorkspaceRoot string
	Mounts               []DockerMount
	Env                  map[string]string
	Resources            DockerResourceLimits
	Security             DockerSecurityProfile
	Network              DockerNetworkMode
	PingTimeout          time.Duration
	OpTimeout            time.Duration
	DefaultExecTimeout   time.Duration
}

type dockerExecHandle struct {
	mu       sync.Mutex
	cancel   context.CancelFunc
	canceled atomic.Bool
	done     chan struct{}
}

func (h *dockerExecHandle) setCancel(fn context.CancelFunc) {
	h.mu.Lock()
	h.cancel = fn
	alreadyCanceled := h.canceled.Load()
	h.mu.Unlock()
	if alreadyCanceled && fn != nil {
		fn()
	}
}

func (h *dockerExecHandle) triggerCancel() {
	h.canceled.Store(true)
	h.mu.Lock()
	fn := h.cancel
	h.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// DockerBackend implements the frozen 7-capability SandboxBackend over a
// narrow DockerClient transport (Q14). Event Journal remains the single state
// authority via Controller; Pause and Resume explicitly return
// ErrCapabilityUnsupported and never fall back to host execution.
type DockerBackend struct {
	client DockerClient
	opts   DockerBackendOptions

	mu         sync.Mutex
	creating   map[string]struct{}
	destroying map[string]struct{}
	activeExec map[string]*dockerExecHandle
}

func NewDockerBackend(client DockerClient, opts DockerBackendOptions) (*DockerBackend, error) {
	if client == nil {
		return nil, ErrInvalidDockerContract
	}
	normalized := opts
	if normalized.Network == "" {
		normalized.Network = DockerNetworkNone
	}
	if normalized.Resources == (DockerResourceLimits{}) {
		normalized.Resources = DefaultDockerResourceLimits()
	}
	if normalized.Security == (DockerSecurityProfile{}) {
		normalized.Security = DefaultDockerSecurityProfile()
	}
	if normalized.PingTimeout <= 0 {
		normalized.PingTimeout = defaultDockerPingTimeout
	}
	if normalized.OpTimeout <= 0 {
		normalized.OpTimeout = defaultDockerOpTimeout
	}
	if normalized.DefaultExecTimeout <= 0 {
		normalized.DefaultExecTimeout = defaultDockerExecTimeout
	}
	probe := DockerContainerConfig{
		Request: CreateRequest{
			JobID:           "contract-probe",
			RunID:           "contract-probe",
			Generation:      0,
			WorkspaceDigest: "sha256:probe",
		},
		Image:          normalized.Image,
		Network:        normalized.Network,
		Resources:      normalized.Resources,
		Security:       normalized.Security,
		Mounts:         append([]DockerMount(nil), normalized.Mounts...),
		Env:            cloneDockerEnv(normalized.Env),
		OutputMaxBytes: loopbackOutputLimit,
	}
	if err := ValidateDockerContainerConfig(probe, normalized.AllowedRepos, normalized.AllowedWorkspaceRoot); err != nil {
		return nil, err
	}
	normalized.AllowedRepos = append([]string(nil), normalized.AllowedRepos...)
	normalized.Mounts = append([]DockerMount(nil), normalized.Mounts...)
	normalized.Env = cloneDockerEnv(normalized.Env)

	return &DockerBackend{
		client:     client,
		opts:       normalized,
		creating:   make(map[string]struct{}),
		destroying: make(map[string]struct{}),
		activeExec: make(map[string]*dockerExecHandle),
	}, nil
}

func (b *DockerBackend) InspectCapabilities(ctx context.Context) (Capabilities, error) {
	pingCtx, cancel := context.WithTimeout(ctx, b.opts.PingTimeout)
	defer cancel()
	if err := b.client.Ping(pingCtx); err != nil {
		if errors.Is(err, ErrDockerDaemonUnavailable) {
			return Capabilities{}, err
		}
		return Capabilities{}, fmt.Errorf("%w: %v", ErrDockerDaemonUnavailable, err)
	}
	return DockerCapabilities(), nil
}

func (b *DockerBackend) Create(ctx context.Context, req CreateRequest) (Instance, error) {
	labels, err := BuildDockerLabels(req)
	if err != nil {
		return Instance{}, err
	}
	instanceID := deterministicInstanceID(req.JobID, req.RunID, req.Generation)
	name, err := DockerContainerName(instanceID)
	if err != nil {
		return Instance{}, err
	}
	cfg := DockerContainerConfig{
		Request:        req,
		Image:          b.opts.Image,
		Network:        b.opts.Network,
		Resources:      b.opts.Resources,
		Security:       b.opts.Security,
		Mounts:         append([]DockerMount(nil), b.opts.Mounts...),
		Env:            cloneDockerEnv(b.opts.Env),
		OutputMaxBytes: loopbackOutputLimit,
	}
	if err := ValidateDockerContainerConfig(cfg, b.opts.AllowedRepos, b.opts.AllowedWorkspaceRoot); err != nil {
		return Instance{}, err
	}

	b.mu.Lock()
	if _, busy := b.creating[instanceID]; busy {
		b.mu.Unlock()
		return Instance{}, ErrDockerInstanceExists
	}
	if _, dying := b.destroying[instanceID]; dying {
		b.mu.Unlock()
		return Instance{}, ErrInstanceDestroyed
	}
	b.creating[instanceID] = struct{}{}
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.creating, instanceID)
		b.mu.Unlock()
	}()

	opCtx, cancel := context.WithTimeout(ctx, b.opts.OpTimeout)
	defer cancel()

	summary, found, err := b.client.InspectByName(opCtx, name)
	if err != nil {
		return Instance{}, err
	}
	if found {
		if !IsManagedDockerContainer(summary.Labels, instanceID) {
			return Instance{}, ErrForeignContainer
		}
		return Instance{}, ErrDockerInstanceExists
	}

	containerID, err := b.client.CreateContainer(opCtx, name, labels, cfg)
	if err != nil {
		return Instance{}, err
	}
	if err := b.client.StartContainer(opCtx, containerID); err != nil {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), b.opts.OpTimeout)
		defer cleanupCancel()
		if rmErr := b.client.RemoveContainer(cleanupCtx, containerID, true); rmErr != nil {
			return Instance{}, errors.Join(err, rmErr)
		}
		return Instance{}, err
	}
	return Instance{InstanceID: instanceID}, nil
}

func (b *DockerBackend) Exec(ctx context.Context, req ExecRequest) (ExecResult, error) {
	if req.Command == "" {
		return ExecResult{}, ErrInvalidInput
	}
	name, err := DockerContainerName(req.InstanceID)
	if err != nil {
		return ExecResult{}, ErrInvalidInput
	}

	handle := &dockerExecHandle{done: make(chan struct{})}
	b.mu.Lock()
	if _, dying := b.destroying[req.InstanceID]; dying {
		b.mu.Unlock()
		return ExecResult{}, ErrInstanceDestroyed
	}
	if _, busy := b.activeExec[req.InstanceID]; busy {
		b.mu.Unlock()
		return ExecResult{}, ErrDockerExecInProgress
	}
	b.activeExec[req.InstanceID] = handle
	b.mu.Unlock()
	defer func() {
		close(handle.done)
		b.mu.Lock()
		if b.activeExec[req.InstanceID] == handle {
			delete(b.activeExec, req.InstanceID)
		}
		b.mu.Unlock()
	}()

	inspectCtx, inspectCancel := context.WithTimeout(ctx, b.opts.OpTimeout)
	summary, found, err := b.client.InspectByName(inspectCtx, name)
	inspectCancel()
	if err != nil {
		return ExecResult{}, err
	}
	if !found {
		return ExecResult{}, ErrUnknownInstance
	}
	if !IsManagedDockerContainer(summary.Labels, req.InstanceID) {
		return ExecResult{}, ErrForeignContainer
	}
	if !summary.Running {
		return ExecResult{}, ErrInstanceNotReady
	}

	timeout := req.Timeout
	if timeout <= 0 {
		timeout = b.opts.DefaultExecTimeout
	}
	execCtx, execCancel := context.WithTimeout(ctx, timeout)
	defer execCancel()
	handle.setCancel(execCancel)

	var tail outputTail
	exitCode, execErr := b.client.ExecInContainer(execCtx, DockerExecSpec{
		ContainerID: summary.ContainerID,
		Command:     req.Command,
		Env:         cloneDockerEnv(b.opts.Env),
		Stdout:      &tail,
		Stderr:      &tail,
	})

	if handle.canceled.Load() || execCtx.Err() != nil {
		killCtx, killCancel := context.WithTimeout(context.Background(), b.opts.OpTimeout)
		_ = b.client.KillContainerExec(killCtx, summary.ContainerID)
		killCancel()

		if errors.Is(execCtx.Err(), context.DeadlineExceeded) && !handle.canceled.Load() {
			return ExecResult{ExitCode: 124, OutputDigest: tail.Digest()}, context.DeadlineExceeded
		}
		if exitCode == 0 {
			exitCode = 137
		}
		return ExecResult{ExitCode: exitCode, OutputDigest: tail.Digest()}, context.Canceled
	}
	if execErr != nil {
		return ExecResult{ExitCode: exitCode, OutputDigest: tail.Digest()}, execErr
	}
	return ExecResult{ExitCode: exitCode, OutputDigest: tail.Digest()}, nil
}

func (b *DockerBackend) Cancel(ctx context.Context, instanceID string) error {
	name, err := DockerContainerName(instanceID)
	if err != nil {
		return ErrInvalidInput
	}
	b.mu.Lock()
	handle := b.activeExec[instanceID]
	b.mu.Unlock()
	if handle != nil {
		handle.triggerCancel()
	}

	opCtx, cancel := context.WithTimeout(ctx, b.opts.OpTimeout)
	defer cancel()
	summary, found, err := b.client.InspectByName(opCtx, name)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	if !IsManagedDockerContainer(summary.Labels, instanceID) {
		return ErrForeignContainer
	}
	return b.client.KillContainerExec(opCtx, summary.ContainerID)
}

func (b *DockerBackend) Pause(ctx context.Context, instanceID string) error {
	return ErrCapabilityUnsupported
}

func (b *DockerBackend) Resume(ctx context.Context, instanceID string) error {
	return ErrCapabilityUnsupported
}

func (b *DockerBackend) Destroy(ctx context.Context, instanceID string) error {
	name, err := DockerContainerName(instanceID)
	if err != nil {
		return ErrInvalidInput
	}

	b.mu.Lock()
	b.destroying[instanceID] = struct{}{}
	handle := b.activeExec[instanceID]
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.destroying, instanceID)
		b.mu.Unlock()
	}()

	if handle != nil {
		handle.triggerCancel()
		select {
		case <-handle.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	opCtx, cancel := context.WithTimeout(ctx, b.opts.OpTimeout)
	defer cancel()
	summary, found, err := b.client.InspectByName(opCtx, name)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	if !IsManagedDockerContainer(summary.Labels, instanceID) {
		return ErrForeignContainer
	}
	return b.client.RemoveContainer(opCtx, summary.ContainerID, true)
}

func cloneDockerEnv(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
