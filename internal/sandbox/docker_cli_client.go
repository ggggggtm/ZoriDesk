package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

const dockerKeepaliveScript = `trap 'exit 0' TERM INT; while :; do sleep 3600 & wait $!; done`
const dockerExecWrapper = `echo $$ > /tmp/.zd-exec.pid; trap 'rm -f /tmp/.zd-exec.pid' EXIT; /bin/sh -c "$1"`
const dockerKillExecScript = `if [ -f /tmp/.zd-exec.pid ]; then p=$(cat /tmp/.zd-exec.pid 2>/dev/null || true); rm -f /tmp/.zd-exec.pid; case "$p" in ''|*[!0-9]*) ;; *) kill -KILL -"$p" "$p" 2>/dev/null || true ;; esac; fi`

// DockerCLIClient implements DockerClient using direct argument slices to the
// docker CLI without invoking a host shell or adding third-party dependencies.
type DockerCLIClient struct {
	Binary string
}

func NewDockerCLIClient(binary string) *DockerCLIClient {
	if binary == "" {
		binary = "docker"
	}
	return &DockerCLIClient{Binary: binary}
}

func (c *DockerCLIClient) bin() string {
	if c.Binary == "" {
		return "docker"
	}
	return c.Binary
}

// BuildDockerCreateArgs translates a validated DockerContainerConfig into
// strict fail-closed docker create arguments.
func BuildDockerCreateArgs(name string, labels map[string]string, cfg DockerContainerConfig) ([]string, error) {
	if !strings.HasPrefix(name, DockerNamePrefix) || len(labels) == 0 {
		return nil, ErrInvalidDockerContract
	}
	cpus := float64(cfg.Resources.NanoCPUs) / 1_000_000_000.0
	args := []string{
		"create",
		"--pull", "never",
		"--name", name,
		"--network", string(cfg.Network),
		"--memory", strconv.FormatInt(cfg.Resources.MemoryBytes, 10),
		"--memory-swap", strconv.FormatInt(cfg.Resources.MemorySwapBytes, 10),
		"--cpus", fmt.Sprintf("%.3f", cpus),
		"--pids-limit", strconv.FormatInt(cfg.Resources.PidsLimit, 10),
		"--read-only",
		"--tmpfs", fmt.Sprintf("/tmp:rw,noexec,nosuid,nodev,size=%d", cfg.Resources.TmpfsSizeBytes),
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges:true",
		"--user", cfg.Security.User,
		"--init",
	}

	labelKeys := make([]string, 0, len(labels))
	for k := range labels {
		labelKeys = append(labelKeys, k)
	}
	sort.Strings(labelKeys)
	for _, k := range labelKeys {
		args = append(args, "--label", k+"="+labels[k])
	}

	hasWorkspace := false
	for _, m := range cfg.Mounts {
		mountSpec := fmt.Sprintf("type=bind,source=%s,target=%s", m.HostPath, m.ContainerPath)
		if m.ReadOnly {
			mountSpec += ",readonly"
		}
		args = append(args, "--mount", mountSpec)
		if m.ContainerPath == DockerWorkspaceRoot {
			hasWorkspace = true
		}
	}
	if hasWorkspace {
		args = append(args, "--workdir", DockerWorkspaceRoot)
	}

	envKeys := make([]string, 0, len(cfg.Env))
	for k := range cfg.Env {
		envKeys = append(envKeys, k)
	}
	sort.Strings(envKeys)
	for _, k := range envKeys {
		args = append(args, "-e", k+"="+cfg.Env[k])
	}

	args = append(args, "--entrypoint", "/bin/sh", cfg.Image, "-c", dockerKeepaliveScript)
	return args, nil
}

func (c *DockerCLIClient) Ping(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, c.bin(), "info", "--format", "{{.ServerVersion}}")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return classifyDockerCLIError(err, stderr.String())
	}
	return nil
}

type dockerInspectRecord struct {
	ID    string `json:"Id"`
	Name  string `json:"Name"`
	State struct {
		Running bool `json:"Running"`
	} `json:"State"`
	Config struct {
		Labels map[string]string `json:"Labels"`
	} `json:"Config"`
}

func (c *DockerCLIClient) InspectByName(ctx context.Context, name string) (DockerContainerSummary, bool, error) {
	cmd := exec.CommandContext(ctx, c.bin(), "inspect", "--type", "container", name)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.ToLower(stderr.String())
		if strings.Contains(msg, "no such container") || strings.Contains(msg, "no such object") {
			return DockerContainerSummary{}, false, nil
		}
		return DockerContainerSummary{}, false, classifyDockerCLIError(err, stderr.String())
	}
	var records []dockerInspectRecord
	if err := json.Unmarshal(stdout.Bytes(), &records); err != nil || len(records) == 0 {
		return DockerContainerSummary{}, false, fmt.Errorf("docker inspect decode failed")
	}
	rec := records[0]
	return DockerContainerSummary{
		ContainerID: rec.ID,
		Name:        strings.TrimPrefix(rec.Name, "/"),
		Running:     rec.State.Running,
		Labels:      rec.Config.Labels,
	}, true, nil
}

func (c *DockerCLIClient) CreateContainer(ctx context.Context, name string, labels map[string]string, cfg DockerContainerConfig) (string, error) {
	args, err := BuildDockerCreateArgs(name, labels, cfg)
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, c.bin(), args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", classifyDockerCLIError(err, stderr.String())
	}
	cid := strings.TrimSpace(stdout.String())
	if cid == "" {
		return "", errors.New("docker create returned empty container id")
	}
	return cid, nil
}

func (c *DockerCLIClient) StartContainer(ctx context.Context, containerID string) error {
	cmd := exec.CommandContext(ctx, c.bin(), "start", containerID)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return classifyDockerCLIError(err, stderr.String())
	}
	return nil
}

func (c *DockerCLIClient) ExecInContainer(ctx context.Context, spec DockerExecSpec) (int, error) {
	args := []string{"exec"}
	envKeys := make([]string, 0, len(spec.Env))
	for k := range spec.Env {
		envKeys = append(envKeys, k)
	}
	sort.Strings(envKeys)
	for _, k := range envKeys {
		args = append(args, "-e", k+"="+spec.Env[k])
	}
	args = append(args, spec.ContainerID, "/bin/sh", "-c", dockerExecWrapper, "zoridesk-exec", spec.Command)

	cmd := exec.CommandContext(ctx, c.bin(), args...)
	cmd.Stdout = spec.Stdout
	cmd.Stderr = spec.Stderr
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	if ctx.Err() != nil {
		return -1, ctx.Err()
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	return -1, classifyDockerCLIError(err, err.Error())
}

func (c *DockerCLIClient) KillContainerExec(ctx context.Context, containerID string) error {
	cmd := exec.CommandContext(ctx, c.bin(), "exec", containerID, "/bin/sh", "-c", dockerKillExecScript)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.ToLower(stderr.String())
		if strings.Contains(msg, "is not running") || strings.Contains(msg, "no such container") {
			return nil
		}
		return classifyDockerCLIError(err, stderr.String())
	}
	return nil
}

func (c *DockerCLIClient) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	args := []string{"rm"}
	if force {
		args = append(args, "-f")
	}
	args = append(args, containerID)
	cmd := exec.CommandContext(ctx, c.bin(), args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.ToLower(stderr.String())
		if strings.Contains(msg, "no such container") {
			return nil
		}
		return classifyDockerCLIError(err, stderr.String())
	}
	return nil
}

func classifyDockerCLIError(err error, stderr string) error {
	lower := strings.ToLower(stderr + " " + err.Error())
	switch {
	case strings.Contains(lower, "cannot connect to the docker daemon"),
		strings.Contains(lower, "is the docker daemon running"),
		strings.Contains(lower, "connection refused"),
		strings.Contains(lower, "executable file not found"):
		return fmt.Errorf("%w: %v", ErrDockerDaemonUnavailable, err)
	case strings.Contains(lower, "no such image"),
		strings.Contains(lower, "unable to find image"),
		strings.Contains(lower, "manifest unknown"),
		strings.Contains(lower, "pull access denied"):
		return fmt.Errorf("%w: %v", ErrDockerImageUnavailable, err)
	case strings.Contains(lower, "mounts denied"),
		strings.Contains(lower, "bind source path does not exist"),
		strings.Contains(lower, "invalid mount config"):
		return fmt.Errorf("%w: %v", ErrForbiddenDockerMount, err)
	default:
		return err
	}
}
