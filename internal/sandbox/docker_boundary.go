package sandbox

// SandboxBackendProfile describes the concrete runtime capabilities and
// isolation boundaries of a SandboxBackend implementation.
type SandboxBackendProfile struct {
	Backend                 string   `json:"backend"`
	IsolationTier           string   `json:"isolation_tier"`
	IsVMLevelIsolation      bool     `json:"is_vm_level_isolation"`
	IsProductionMultiTenant bool     `json:"is_production_multi_tenant"`
	NetworkDefault          string   `json:"network_default"`
	ReadOnlyRootfs          bool     `json:"read_only_rootfs"`
	NonRootEnforced         bool     `json:"non_root_enforced"`
	ResourceLimitsEnforced  bool     `json:"resource_limits_enforced"`
	OutputLimitBytes        int      `json:"output_limit_bytes"`
	SupportedCapabilities   []string `json:"supported_capabilities"`
	UnsupportedCapabilities []string `json:"unsupported_capabilities"`
	KnownLimitations        []string `json:"known_limitations"`
}

// SandboxCapabilityMatrix returns fresh, immutable-by-copy profiles contrasting
// LoopbackBackend and DockerBackend without overstating isolation guarantees.
func SandboxCapabilityMatrix() []SandboxBackendProfile {
	dockerCaps := DockerCapabilities().Supported
	return []SandboxBackendProfile{
		{
			Backend:                 "loopback",
			IsolationTier:           "host_process",
			IsVMLevelIsolation:      false,
			IsProductionMultiTenant: false,
			NetworkDefault:          "host_shared",
			ReadOnlyRootfs:          false,
			NonRootEnforced:         false,
			ResourceLimitsEnforced:  false,
			OutputLimitBytes:        loopbackOutputLimit,
			SupportedCapabilities:   []string{"create", "exec", "cancel", "pause", "resume", "destroy"},
			UnsupportedCapabilities: []string{},
			KnownLimitations: []string{
				"Runs directly as a host OS process; not a security boundary for untrusted code.",
				"Shares host network stack, filesystem visibility, and resource pools.",
				"Process-group reclamation does not guarantee termination of escaped daemonized subtrees.",
			},
		},
		{
			Backend:                 DockerBackendName,
			IsolationTier:           "container_shared_kernel",
			IsVMLevelIsolation:      false,
			IsProductionMultiTenant: false,
			NetworkDefault:          string(DockerNetworkNone),
			ReadOnlyRootfs:          true,
			NonRootEnforced:         true,
			ResourceLimitsEnforced:  true,
			OutputLimitBytes:        loopbackOutputLimit,
			SupportedCapabilities:   append([]string(nil), dockerCaps...),
			UnsupportedCapabilities: []string{"pause", "resume"},
			KnownLimitations: []string{
				"Container isolation shares the Linux kernel (or local VM kernel such as Colima on macOS); not VM-level or production multi-tenant kernel-escape isolation.",
				"Pause and Resume are intentionally unsupported in v1 and fail closed with ErrCapabilityUnsupported.",
				"Requires a locally available digest-pinned image (--pull never) and a reachable Docker daemon.",
				"Bind-mounted host directories must lie inside an explicit canonical AllowedWorkspaceRoot shared with the Docker daemon.",
			},
		},
	}
}
