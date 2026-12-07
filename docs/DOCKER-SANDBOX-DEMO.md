# Docker 沙箱边界实测与免凭据可运行样例（Q15）

本指南提供 ZoriDesk 受控 Docker 容器沙箱（契约 `docker-sandbox-v1`，详见 [ADR-0024](adr/0024-docker-sandbox-backend-contract.md)）的**免模型凭据最小可运行样例**、**实测边界数据**、**后端能力矩阵**与**明确已知限制**。

> [!IMPORTANT]
> **隔离边界声明**：Docker 容器沙箱提供**共享 Linux 内核的容器级隔离**（在 macOS 上通过 Colima 等本地 Linux VM 内核运行）。它**不是** VM 级硬件虚拟化强隔离，也**不是**面向不可信多租户防内核逃逸的生产级隔离。

## 1. 前置条件（无需任何模型 API 密钥或云账号）

1. **Go 工具链**：满足根目录 `go.mod` 版本要求（`GOTOOLCHAIN=local`，无需联网拉取 Go 模块）。
2. **可达的本地 Docker daemon**（如 Linux Docker Engine 或 macOS Colima），`docker info` 可返回服务端版本。
3. **本地已缓存的摘要钉死公开镜像**：`DockerCLIClient` 强制 `--pull never`，绝不在执行阶段隐式拉取远端镜像。请使用本地已有或事先显式拉取并固定 `@sha256:<64-hex>` 的公开镜像（例如 `alpine@sha256:28bd5fe8b56d1bd048e5babf5b10710ebe0bae67db86916198a6eec434943f8b`）。
4. **规范工作区目录**：宿主挂载目录必须为无软链、非敏感路径的真实目录，且位于 Docker daemon 可共享的路径下（macOS Colima 默认共享 `$HOME` 下的目录如 `$HOME/.cache`，不共享 `/private/var/folders`）。目录权限需允许容器内非 root 用户 `65532:65532` 只读访问（目录 `0755`、文件 `0644`）。
5. **零模型凭据要求**：样例与全部边界测试不读取任何 LLM/云/Git 凭据，且在运行时显式验证宿主环境变量中的凭据不会被继承到容器内。

## 2. 执行步骤

### 2.1 运行免凭据最小样例（文本与 JSON 输出）

```sh
# 1. 在 Docker daemon 可共享的目录下创建只读夹具工作区（退出自动清理）
ws_root=$(mktemp -d "${HOME}/.cache/zoridesk-demo.XXXXXX")
trap 'rm -rf -- "$ws_root"' EXIT
chmod 755 "$ws_root"
printf 'zoridesk-demo-fixture\n' > "$ws_root/README.txt"
chmod 644 "$ws_root/README.txt"

# 2. 替换为你本机已缓存的公开 @sha256 镜像摘要
IMAGE='alpine@sha256:28bd5fe8b56d1bd048e5babf5b10710ebe0bae67db86916198a6eec434943f8b'

# 3. 文本模式运行完整治理闭环（Journal + Controller + DockerBackend）
GOTOOLCHAIN=local GOWORK=off GOPROXY=off go run -mod=readonly ./cmd/docker-sandbox-demo \
  --image "$IMAGE" \
  --workspace "$ws_root"

# 4. 可选：JSON 结构化报告模式
GOTOOLCHAIN=local GOWORK=off GOPROXY=off go run -mod=readonly ./cmd/docker-sandbox-demo \
  --image "$IMAGE" \
  --workspace "$ws_root" \
  --json

# 5. 校验零容器残留
docker ps -aq --filter 'label=io.github.ggggggtm.zoridesk.managed=true'
```

### 2.2 运行真容器边界与故障集成测试（`-race`）

```sh
ws_root=$(mktemp -d "${HOME}/.cache/zoridesk-boundary.XXXXXX")
trap 'rm -rf -- "$ws_root"' EXIT
chmod 755 "$ws_root"

ZORIDESK_DOCKER_TEST_IMAGE='alpine@sha256:28bd5fe8b56d1bd048e5babf5b10710ebe0bae67db86916198a6eec434943f8b' \
ZORIDESK_DOCKER_TEST_WORKSPACE_ROOT="$ws_root" \
GOTOOLCHAIN=local GOWORK=off GOPROXY=off \
  go test -mod=readonly -tags=docker_integration -race -v -count=1 \
  ./internal/sandbox -run '^TestDockerLive'
```

### 2.3 无 Docker 环境下的离线契约与边界基线

```sh
bash scripts/verify-sandbox.sh
bash scripts/verify-sandbox.sh --race
```

## 3. 预期结果与实际测量数据（2026-12-07）

以下数据来自 2026-12-07 在本机 **macOS arm64 + Colima / Docker Engine 28.4.0（`aarch64`，Linux `6.8.0-64-generic`，cgroup v2）**、本地缓存公开镜像 `alpine@sha256:28bd5fe8b56d1bd048e5babf5b10710ebe0bae67db86916198a6eec434943f8b` 的实际运行输出：

### 3.1 `cmd/docker-sandbox-demo` 实测输出摘要

```text
ZoriDesk Docker Sandbox Demo (docker-sandbox-v1)
Image:      alpine@sha256:28bd5fe8b56d1bd048e5babf5b10710ebe0bae67db86916198a6eec434943f8b
Instance:   sb-6c678987c902b793 (zoridesk-sb-6c678987c902b793)
Caps:       create, exec, cancel, destroy

Measured Demo Steps:
  [PASS] boundary_self_check    exit=0 digest=sha256:0c59fa8b... (uid/gid=65532, CapEff=0, NoNewPrivs=1, network=lo-only, memory=64MiB(no-swap), cpu=0.5, pids=64, /workspace readable)
  [PASS] readonly_enforcement   exit=1 digest=sha256:e3b0c442... (writes to /etc and /workspace rejected with non-zero exit code)
  [PASS] pause_fail_closed      (Pause returned ErrCapabilityUnsupported without host fallback)
  [PASS] destroy_and_reconcile  (container destroyed via Controller, Reconcile confirmed destroyed=true, and docker inspect confirmed container absent)
```

- 结束后 `docker ps -aq --filter 'label=io.github.ggggggtm.zoridesk.managed=true'` 返回空（`leftover_managed_containers=none`）。

### 3.2 真容器边界集成实测（`TestDockerLive* -race`）

| 验证维度 | 配置 / 攻击夹具 | 实测观测结果 | 测试来源 |
| --- | --- | --- | --- |
| 非特权与降权 | `--user 65532:65532`、`--cap-drop ALL`、`no-new-privileges:true` | `id -u=65532`、`id -g=65532`、`CapEff=0000000000000000`、`NoNewPrivs=1` | `TestDockerLiveSecurityNetworkResourcesCredentialIsolationAndCancelReclaim` |
| 只读根与 `/tmp` `noexec` | `--read-only`、`/workspace` 只读挂载、`--tmpfs /tmp:rw,noexec,nosuid,nodev,size=8388608` | 写 `/etc` 失败、写 `/workspace` 失败、`/tmp` 可写但直接执行脚本被拒绝 | 同上 |
| 默认断网 | `--network none` | `/proc/net/dev` 仅含 `lo` 接口，`nc -z -w 1 1.1.1.1 53` 外联失败 | 同上 |
| Cgroup v2 资源限额 | `Memory=32MiB`（`MemorySwap=32MiB`）、`CPU=0.5`、`PIDs=32`、`Tmpfs=8MiB` | 实读 `memory.max=33554432`、`memory.swap.max=0`、`pids.max=32`、`cpu.max=50000 100000`；`/tmp` 写 12 MiB 被拒绝 | 同上 |
| 64 KiB 有界输出尾 | 容器连续输出 `131072 B`（128 KiB）`'A'` | 仅保留尾部 `65536 B`，实测摘要精确匹配 `sha256:156c38442089c1323d3e3ba549a6ac24341c47e8b6367bec4740c9b8c865826e` | 同上 |
| 宿主凭据零泄漏 | 宿主测试进程注入虚构 `OPENAI_API_KEY` 与 `GITHUB_TOKEN` | 容器内 `env` 零命中上述键/值，仅含显式白名单 `LANG=C.UTF-8` | 同上 + `TestDockerBackendDoesNotInheritHostCredentials` |
| 挂载越界拦截（调用前） | `/`、`/etc`、`/var/run/docker.sock`、`.ssh`、`Loom`/`ZoriDesk` 数据根、兄弟目录、软链逃逸、非 `/workspace` 目标 | `NewDockerBackend` 在调用 `DockerClient` 前直接返回 `ErrForbiddenDockerMount`（0 次 daemon 调用，错误不泄露宿主机路径） | `TestDockerBackendRejectsUnsafeMountsBeforeCallingClient` |
| 显式取消、超时与零残留 | `sleep 30` 触发 `backend.Cancel` / `500ms` 超时 + `Controller.Reconcile` | 取消返回 `context.Canceled`，超时返回退出码 `124` + `DeadlineExceeded`；`Reconcile` 后全局受管容器数 `0` | `TestDockerLive*`（两项合计 2.87s，`-race` 通过） |

## 4. 后端能力与隔离矩阵（`SandboxCapabilityMatrix()`）

下表与可执行代码 [docker_boundary.go](../internal/sandbox/docker_boundary.go) 中的 `SandboxCapabilityMatrix()` 严格一致（由单测 `TestSandboxCapabilityMatrixContrastsLoopbackAndDocker` 锁死）：

| 维度 | `LoopbackBackend` | `DockerBackend`（`docker-sandbox-v1`） |
| --- | --- | --- |
| 隔离层级 (`IsolationTier`) | `host_process`（宿主机进程） | `container_shared_kernel`（共享内核容器） |
| VM 级隔离 (`IsVMLevelIsolation`) | `false` | `false` |
| 生产多租户隔离 (`IsProductionMultiTenant`) | `false` | `false` |
| 默认网络 (`NetworkDefault`) | `host_shared`（共享宿主网络） | `none`（仅 `lo` 回环） |
| 只读根文件系统 (`ReadOnlyRootfs`) | `false` | `true`（仅 `/tmp` 有界 `noexec` tmpfs 可写） |
| 强制非 root (`NonRootEnforced`) | `false` | `true`（默认数值 `65532:65532` + 全降权 + `NoNewPrivs`） |
| 资源限额 (`ResourceLimitsEnforced`) | `false` | `true`（内存/禁 swap/CPU/PIDs/tmpfs 全项有界） |
| 输出截断窗口 (`OutputLimitBytes`) | `65536`（64 KiB 尾部摘要） | `65536`（64 KiB 尾部摘要，复用 `outputTail`） |
| 支持能力 (`SupportedCapabilities`) | `create`, `exec`, `cancel`, `pause`, `resume`, `destroy` | `create`, `exec`, `cancel`, `destroy` |
| 显式不支持 (`UnsupportedCapabilities`) | 无 | `pause`, `resume`（强制返回 `ErrCapabilityUnsupported`，不回退宿主机） |

## 5. 已知限制与未覆盖范围

1. **非 VM 级 / 非生产多租户隔离**：容器与宿主机（或本地 Colima VM）共享 Linux 内核，不防御内核漏洞逃逸，不适用于不可信多租户生产托管。
2. **`Pause` / `Resume` 在 v1 显式不支持**：不依赖不稳定的 `docker pause` 冻结信号行为，直接返回 `ErrCapabilityUnsupported`。
3. **无在线镜像拉取与无默认外网**：`--pull never` 与 `--network none` 是强制默认策略，需要外部依赖包或联网的工具链不在当前受控执行契约内。
4. **未覆盖桌面 UI 与完整模型 E2E**：本样例仅通过 `Controller` + SQLite `journal.Store` + `DockerBackend` 验证沙箱与治理闭环，尚未接入 macOS SwiftUI 界面切换器或真实模型调用。
5. **CI 与本机环境差异**：GitHub Actions 默认 Linux runner 离线运行 `verify-sandbox.sh`（182 条无跳过，含 fake client 与契约/矩阵校验）；真容器实测需在带 Docker daemon 与本地缓存镜像的受控环境中通过 `-tags=docker_integration` 显式运行。
