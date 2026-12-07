# ADR-0024：Docker 容器沙箱后端契约（Q13）

**Date**: 2026-12-07
**Status**: accepted（Q13 契约与可执行策略校验已于 2026-12-07 合入 main，进入 Q14 执行闭环实现）
**Deciders**: ZoriDesk 维护者

## Context

`internal/sandbox` 已冻结 7 能力接口 `SandboxBackend`（[backend.go](../../internal/sandbox/backend.go)），并由 `Controller`（[reconcile.go](../../internal/sandbox/reconcile.go)）以 Event Journal 为唯一状态权威完成创建、执行、失败栅栏（`SandboxCreateFailed`）与清理重放。

当前已交付的 `LoopbackBackend`（[loopback.go](../../internal/sandbox/loopback.go)）运行在宿主机进程组中，虽已在 Q09/Q10 完成 64 KiB 固定输出尾缓冲与取消/同组回收，但**不提供文件系统、网络或非特权容器隔离**。在进入 Q14 Docker 最小执行闭环之前，Q13 必须先冻结容器后端契约、安全默认、能力矩阵、失败/回收语义与威胁边界。

## Decision（TARGET）

### 1. 接口映射、逻辑 ID 与容器归属

1. **逻辑沙箱 ID 与容器命名**：
   - 继续使用 `Controller` 推导的确定性逻辑 ID：`deterministicInstanceID(jobID, runID, generation)` → `sb-<16位小写十六进制>`。
   - 容器固定命名为 `zoridesk-<InstanceID>`（`DockerContainerName`），严禁使用随机名或接受未校验的外部返回 ID。
2. **强制归属标签（零接管不变量）**：
   - 每个受管容器必须同时携带 6 个标签：`io.github.ggggggtm.zoridesk.managed=true`、`io.github.ggggggtm.zoridesk.contract=docker-sandbox-v1`、`instance_id`、`job_id`、`run_id`、`generation`。
   - `Exec`、`Cancel`、`Destroy` 在操作容器前必须先通过 `InspectByName` 核验 `IsManagedDockerContainer(labels, expectedInstanceID)`；同名但缺少受管标签或 `instance_id` 不符的容器必须返回 `ErrForeignContainer`，绝不接管、不停止、不删除。
3. **7 方法契约、并发与幂等**：

| 方法 | 输入/输出与状态契约 | 并发与幂等语义 |
| --- | --- | --- |
| `Create(ctx, req)` | 校验镜像白名单与摘要、资源/安全/挂载/网络/环境契约 → 核查同名容器归属 → 创建并启动常驻非特权容器 → 返回 `Instance{InstanceID}` | 同一 `InstanceID` 串行互斥；若创建或启动半途失败，必须清理受管容器并返回错误，由 `Controller` 写入 `SandboxCreateFailed` 栅栏并在需要时经 `Reconcile` 重试 |
| `Exec(ctx, req)` | 校验受管归属与运行状态 → 在容器内执行受限命令并绑定 `ctx` 与 `Timeout` → 合并 stdout/stderr 写入 64 KiB `outputTail` → 返回 `ExecResult{ExitCode, OutputDigest}` | 单实例同时仅允许一个活动 `Exec`（并发请求拒绝，与 `LoopbackBackend` 一致）；重复 `operationID` 仍由 `Controller` 从 Event Journal 重放，不重复运行 |
| `Cancel(ctx, instanceID)` | 校验受管归属 → 终止该容器内活动执行并收敛输出流 | 幂等；已结束或不存在时安全收敛，不误伤其他实例容器 |
| `Pause` / `Resume` | **v1 明确不支持**，直接返回 `ErrCapabilityUnsupported` | **禁止伪装返回 `nil` 成功，禁止静默回退到 `LoopbackBackend` 或宿主机执行** |
| `Destroy(ctx, instanceID)` | 校验受管归属 → 停止并强制删除受管容器 → 确认不存在后返回 `nil` | 幂等；容器已不存在返回 `nil`；守护进程不可达或删除失败必须返回错误，禁止伪造 `SandboxDestroyed` |
| `InspectCapabilities(ctx)` | 主动带超时探测 Docker daemon 连通性（`Ping`）→ 仅在可用时返回 `{"create","exec","cancel","destroy"}` | daemon 不可用时返回错误，使 `BackendGate.BackendAvailable` fail-closed（当 `SandboxPolicy.Required == true` 时硬拒绝，不回退宿主机） |

### 2. 能力表与 Pause/Resume 语义

- `DockerCapabilities()` 显式仅声明 `["create", "exec", "cancel", "destroy"]`，不包含 `"pause"` 与 `"resume"`。
- 原因：`docker pause` 依赖 cgroup freezer，在 rootless Docker、Colima 与不同宿主机内核上对挂起 I/O 与恢复确认语义不一致；v1 选择诚实声明不支持而非提供不可靠假语义。

### 3. 镜像、资源、挂载、网络、凭证与输出策略（Fail-Closed）

1. **镜像来源**：必须同时满足“显式仓库白名单”与“不可变摘要钉死（`@sha256:<64位小写hex>`）”；拒绝 `:latest`、浮动标签、未授权仓库及含 shell 元字符的镜像名。白名单为空时 fail-closed。
2. **资源限制**：禁止无界配置。强制非零区间并禁用 swap：
   - 内存：`16 MiB`–`16 GiB`（默认 `512 MiB`），且 `MemorySwapBytes == MemoryBytes`。
   - CPU：`0.1`–`16` 核（`NanoCPUs`，默认 `1.0` 核）。
   - 进程数：`PidsLimit` `16`–`4096`（默认 `128`）。
   - 临时目录：`tmpfs /tmp` `4 MiB`–`1 GiB`（默认 `64 MiB`，`noexec,nosuid,nodev`）。
3. **安全基线**：强制 `Privileged=false`、`ReadOnlyRootfs=true`、`DropAllCapabilities=true`、`NoNewPrivileges=true`、非 root 数值型 `uid:gid`（默认 `65532:65532`，拒绝 `0` 或 `root`）。
4. **挂载白名单**：仅允许挂载位于已授权规范工作区根之下的真实非软链目录，且容器内目标路径必须位于 `/workspace` 下（默认只读）。硬拒绝 `/`、`/etc`、`/proc`、`/sys`、`/dev`、`/var/run/docker.sock`、`.ssh`、`.aws`、`.gnupg`、`Library/Application Support/Loom`、`Library/Application Support/ZoriDesk`、`Library/Keychains`、路径穿越与软链逃逸；错误文本不回显宿主机路径。
5. **网络默认策略**：v1 强制 `DockerNetworkNone`（`none`），拒绝 `host`、`bridge`、自定义网络与 `container:*` 共享网络命名空间。
6. **凭证注入边界**：**零宿主机环境变量继承**。仅允许显式传入有界环境表（最多 32 项、单值 `<= 4 KiB`），拒绝 `OPENAI_*`、`ANTHROPIC_*`、`DEEPSEEK_*`、`AWS_*`、`GITHUB_*`、`DOCKER_*`、`LOOM_*`、`ZORIDESK_*`、`*SECRET*`、`*TOKEN*`、`*PASSWORD*`、`*API_KEY*`、`*PRIVATE_KEY*` 与疑似密钥值（如 `sk-`、`ghp_`、`BEGIN PRIVATE KEY`）；Event Journal 仅记录 `EnvDigest(env)`。
7. **输出限制**：复用 Q09 `outputTail`（[output_tail.go](../../internal/sandbox/output_tail.go)），合并 stdout/stderr 仅保留最后 64 KiB 计算 `sha256:<hex>`，持续排空管道防止死锁或宿主内存无限增长。

### 4. 正常 / 失败 / 回收流程

- **正常流程**：`ValidateDockerContainerConfig` → `Create`（建容器+启动）→ `Exec`（受限超时+64 KiB 尾摘要）→ `Destroy`（验证归属后删除）。
- **创建失败流程**：镜像不存在、daemon 不可用或启动失败 → 若已建受管容器则立即按 `InstanceID` 清理 → `Controller` 记录 `SandboxCreateFailed`（仅清理成功才写 `SandboxDestroyed`）。
- **中断与回收流程**：`Exec` 超时或 `Cancel` 终止容器内执行并返回非零/124；守护进程重启后 `Controller.Reconcile` 对未销毁实例调用幂等 `Destroy`，通过受管标签识别并回收残留容器，确认无泄漏。

### 5. 威胁边界（不夸大隔离等级）

- Docker 容器提供优于 `LoopbackBackend` 的文件系统、网络、PID、权限与资源边界，但仍共享 Linux 内核（macOS 下为 Colima 虚拟机内 Linux 内核），**不等于 VM 级或生产级多租户抗内核逃逸隔离**。
- 可执行契约与校验位于 [docker_contract.go](../../internal/sandbox/docker_contract.go)，接口 `DockerClient` 为 Q14 预留 fake client 与受控真实 Docker 适配器的统一边界。

## 测试计划（Q13 → Q14 → Q15）

- **Q13（本批已执行，无需 Docker daemon）**：`internal/sandbox/docker_contract_test.go` 在普通与 `-race` 模式下覆盖能力表、`Pause/Resume` 显式缺省、容器命名与归属标签、镜像钉死与白名单、挂载越界/软链逃逸、凭证与密钥环境拦截、默认安全/资源配置 fail-closed；纳入 `scripts/verify-sandbox.sh`。
- **Q14（契约评审通过后实现）**：基于 `DockerClient` 的 fake client 全状态机单测（正常/镜像缺失/daemon 不可达/半途创建失败/超时/取消/并发/重复清理/外源容器保护），外加可用 Docker/Colima 环境下的受控集成测试（验证零容器残留）。
- **Q15（Q14 验收后）**：实测 CPU/内存/PID 限制、挂载越界拒绝、默认断网、凭证零泄露、非特权运行与无真实模型凭证的可展示样例。

## Consequences

- `SandboxBackend` 7 方法接口与 Event Journal schema 保持 100% 兼容，不破坏既有 `LoopbackBackend` 与 `Controller` 回归。
- 任何需要 `Pause`/`Resume` 的调用方可在调用前通过 `InspectCapabilities` 识别能力缺口，避免静默降级或假成功。
