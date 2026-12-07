package execution

import (
	"context"
	"sort"

	"loom-pi-rebuild/internal/sandbox"
)

// SandboxPolicy is the per-Job execution isolation policy (Phase 3B). When
// Required is true the execution adapter must route through a sandbox backend;
// an unavailable backend fails closed (never falls back to local execution).
type SandboxPolicy struct {
	Required bool
	Backend  string
}

// SandboxGate resolves the per-Job policy and backend availability. It is
// advisory-free: nil means no sandbox requirement (default local executor).
type SandboxGate interface {
	ResolvePolicy(context.Context, string) (SandboxPolicy, error)
	BackendAvailable(context.Context, string) (bool, error)
}

// BackendGate routes per-Job sandbox policies across one or more mounted
// SandboxBackend instances (for example, "loopback" and "docker").
// Availability is decided by the selected backend's InspectCapabilities; a
// missing or unhealthy target backend always fails closed and never falls back
// to another mounted backend or host execution.
type BackendGate struct {
	backends    map[string]sandbox.SandboxBackend
	defaultName string
	resolve     func(context.Context, string) (SandboxPolicy, error)
}

// NewBackendGate constructs a single-backend gate mounting backend as
// "loopback" for backward compatibility with existing callers.
func NewBackendGate(
	backend sandbox.SandboxBackend,
	resolve func(context.Context, string) (SandboxPolicy, error),
) *BackendGate {
	var backends map[string]sandbox.SandboxBackend
	if backend != nil {
		backends = map[string]sandbox.SandboxBackend{"loopback": backend}
	}
	return NewMultiBackendGate(backends, "loopback", resolve)
}

// NewMultiBackendGate constructs a fail-closed policy gate over named sandbox
// backends (such as "loopback" and "docker"). The input map is cloned
// defensively, ignoring empty names and nil backends.
func NewMultiBackendGate(
	backends map[string]sandbox.SandboxBackend,
	defaultBackend string,
	resolve func(context.Context, string) (SandboxPolicy, error),
) *BackendGate {
	cloned := make(map[string]sandbox.SandboxBackend, len(backends))
	for name, b := range backends {
		if name == "" || b == nil {
			continue
		}
		cloned[name] = b
	}
	return &BackendGate{
		backends:    cloned,
		defaultName: defaultBackend,
		resolve:     resolve,
	}
}

// MountedBackends returns the sorted names of all mounted sandbox backends.
func (gate *BackendGate) MountedBackends() []string {
	names := make([]string, 0, len(gate.backends))
	for name := range gate.backends {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// SelectBackend resolves the mounted backend matching backendName, or
// defaultName when backendName is empty. Unknown or unmounted names fail closed.
func (gate *BackendGate) SelectBackend(backendName string) (string, sandbox.SandboxBackend, bool) {
	target := backendName
	if target == "" {
		target = gate.defaultName
	}
	if target == "" {
		return "", nil, false
	}
	backend, ok := gate.backends[target]
	if !ok || backend == nil {
		return "", nil, false
	}
	return target, backend, true
}

func (gate *BackendGate) ResolvePolicy(ctx context.Context, jobID string) (SandboxPolicy, error) {
	if gate.resolve == nil {
		return SandboxPolicy{}, nil
	}
	return gate.resolve(ctx, jobID)
}

func (gate *BackendGate) BackendAvailable(ctx context.Context, backendName string) (bool, error) {
	_, backend, ok := gate.SelectBackend(backendName)
	if !ok {
		return false, nil
	}
	capabilities, err := backend.InspectCapabilities(ctx)
	if err != nil {
		return false, err
	}
	return containsCapability(capabilities.Supported, "exec"), nil
}

func containsCapability(supported []string, name string) bool {
	for _, capability := range supported {
		if capability == name {
			return true
		}
	}
	return false
}
