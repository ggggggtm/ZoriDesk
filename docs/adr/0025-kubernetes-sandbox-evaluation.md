# ADR-0025: Kubernetes 沙箱后端接入评估（Q16 — 仅评估，不自动实现）

- Status: proposed (evaluation only — implementation deferred pending maintainer approval)
- Date: 2026-12-07
- Task: Q16
- Related: [ADR-0024](0024-docker-sandbox-backend-contract.md), [DOCKER-SANDBOX-DEMO.md](../DOCKER-SANDBOX-DEMO.md), [internal/sandbox/backend.go](../../internal/sandbox/backend.go), [internal/sandbox/reconcile.go](../../internal/sandbox/reconcile.go)

## 1. 背景与评估边界

在 Q13–Q15 完成后，ZoriDesk 已具备：
- 冻结的 7 能力 `SandboxBackend` 契约与 Event Journal 单一事实源 `Controller`；
- 宿主机进程级测试后端 `LoopbackBackend`；
- 本地单机容器级受控后端 `DockerBackend`（`docker-sandbox-v1`，默认 `--network none`、非 root `65532:65532`、只读根、`--cap-drop ALL`、`no-new-privileges`、cgroup v2 资源限额、64 KiB `outputTail`、零宿主凭据继承与零残留回收）。

本地 `DockerBackend` 满足“本地优先桌面工作台”的单机可控执行需求，但存在两个固有上限：
1. **隔离上限**：Docker 与宿主机（或本地 Colima VM）共享 Linux 内核，不提供 VM 级或生产多租户内核逃逸防护；
2. **算力与拓扑上限**：受限于单台开发机 CPU/内存与本地镜像缓存，无法向远端集群卸载长耗时或高资源任务。

**本次评估严格边界**：
- 仅基于公开 Kubernetes API（`v1 Pod`、`batch/v1 Job`、`networking.k8s.io/v1 NetworkPolicy`、`node.k8s.io/v1 RuntimeClass`、`rbac.authorization.k8s.io/v1`）及公开开源社区方案（如 Kubernetes SIGs 生态的 `agent-sandbox` / CRD 控制器模式、gVisor / Kata Containers）开展架构对比；
- **不连接任何工作/生产集群，不使用任何私有或雇主内部平台实现，不新增任何 Kubernetes Go 依赖（保持 `go.mod`/`go.sum` 不变），也不自动进入代码实现**。

## 2. 两条接入路径对比：直接 `Job`/`Pod` vs 公开 Agent Sandbox（CRD/控制器）

| 对比维度 | 方案 A：直接 Kubernetes `Pod` / `batch/v1 Job` | 方案 B：公开 Agent Sandbox CRD（如 Kubernetes SIGs `agent-sandbox`：`Sandbox` / `SandboxTemplate` / `SandboxWarmPool`） | 对 ZoriDesk `SandboxBackend` 的映射影响 |
| --- | --- | --- | --- |
| **生命周期（Lifecycle）** | `Create` 创建单 Pod（常驻受控 keepalive）或按次创建 Job；`Exec` 走 Pod `exec` 子资源；`Cancel` 终止进程或删 Pod；`Destroy` 删除 Pod/Job。原生**无可靠挂起恢复**，`Pause`/`Resume` 继续返回 `ErrCapabilityUnsupported`。 | `Create` 声明一个 `Sandbox` CR（可从 `SandboxWarmPool` 领取预热 Pod）；`Exec` 经受控执行通道或 Pod `exec`；`Destroy` 删除 CR 由控制器回收关联 Pod/PVC/Service。部分社区控制器探索快照/休眠（如 CRIU/微虚拟机快照），但仍高度依赖底层运行时。 | 两者均可映射到冻结的 7 能力接口，且 Event Journal 仍是唯一状态权威；ZoriDesk 逻辑实例 ID `sb-<16hex>` 通过不可变标签 `io.github.ggggggtm.zoridesk.instance_id` 绑定，严禁接管外源对象。 |
| **调度与启动延迟** | 直接走 `kube-scheduler` + 镜像拉取/解压，冷启动通常数秒至数十秒；若启用 `RuntimeClass`（如 `kata` / `gvisor`）会再增加数百毫秒至数秒。 | 通过 `SandboxWarmPool` 提前调度空 Pod 并挂载目标 `RuntimeClass`，领取阶段可降到亚秒～秒级，但需要持续为闲置预热副本付费并处理池污染隔离。 | 对短命令交互频繁的 Agent 工作流，直接 `Job` 每次重建延迟偏高；常驻单实例 `Pod`（类似 Q14 单容器多次 `Exec`）或 WarmPool 更贴合 `Create` → 多次 `Exec` → `Destroy`。 |
| **鉴权与凭证边界** | 需在目标 Namespace 内创建最小权限 `Role`/`RoleBinding`（仅限 `pods`、`pods/exec`、`pods/log` 或 `jobs` 的特定动作），Pod 内强制 `automountServiceAccountToken: false`、`runAsNonRoot: true`、`allowPrivilegeEscalation: false`、`capabilities.drop: ["ALL"]`、`seccompProfile: RuntimeDefault`。 | 除客户端对 `Sandbox` CR 的 RBAC 外，还需集群内安装并信任集群级 CRD 与 Operator 控制器（集群管理员权限），增加了控制面攻击面与运维前置条件。 | ZoriDesk 宿主机 kubeconfig / OIDC 凭据与模型 Vault 凭据**严禁进入 Pod 环境变量、ConfigMap/Secret 或 Event Journal**。 |
| **网络默认策略** | Kubernetes 默认 Pod 间互通且可访问集群 DNS/外网；**必须**在 Namespace 中启用默认拒绝全部 Ingress + Egress 的 `NetworkPolicy`，且集群 CNI（如 Cilium/Calico）必须实际执行 `NetworkPolicy`（默认 `kindnet` 等基础 CNI 不会强制生效！）。 | 可由 `SandboxTemplate` 统一注入默认拒绝 `NetworkPolicy`、隔离标签或受控 Egress 代理，减少每个客户端重复下发策略的遗漏风险。 | 相比本地 Docker `--network none` 的内核级断网，Kubernetes 的“默认断网”**强依赖集群 CNI 实现**，若缺乏 CNI 实测校验极易出现“策略已下发但实际未拦截”的 fail-open 隐患。 |
| **日志、输出与工作区** | Pod `exec` 通过 SPDY/WebSocket 返回 stdout/stderr 流，ZoriDesk 可直接接入 Q09 固定 64 KiB `outputTail` 环形缓冲；需额外区分进程退出码与 Pod `OOMKilled`(137) / 驱逐状态。最大差异在于**无宿主机直挂 bind mount**：必须显式设计只读工作区打包上传或受控增量同步协议（并限制体积与排除敏感目录）。 | 同样通过受控执行端点或 `exec` 流回传输出，可复用 `outputTail`；但工作区同步、产物回传与只读快照仍需单独协议或临时卷声明（PVC/ephemeral volume）。 | **工作区同步是比容器启动更大的工程分水岭**：本地 Docker 只需校验路径并只读 bind mount，远端 K8s 必须明确哪些文件离开开发机、传输加密、大小上限与回写审阅边界。 |
| **清理与孤儿回收** | 若本地 ZoriDesk 进程异常退出，远端 Pod 不会随宿主机进程消失，会产生孤儿资源与持续计费。必须组合 `activeDeadlineSeconds`（硬寿命上限）+ Job `ttlSecondsAfterFinished` + `Controller.Reconcile` 启动按受管标签清理。 | 控制器天然支持基于 CR TTL / 租约心跳（lease timeout）的集群侧自动回收，即使本地客户端离线数天也能由集群侧 GC 兜底删除。 | 无论哪条路径，都不能只依赖客户端 `defer Destroy`；必须具备集群侧超时自毁与客户端 `Reconcile` 双重兜底。 |

## 3. 最小可行方案（仅在获准实施时采用）

如果未来维护者确认需要远端或强隔离 Kubernetes 后端，建议保持与 Q13–Q15 完全一致的渐进、低耦合架构：

1. **保持 `SandboxBackend` 7 能力接口与 Event Journal 不变**：
   - 不改 `internal/sandbox/backend.go` 与 `internal/sandbox/reconcile.go`；
   - 新增独立契约与实现（例如 `internal/sandbox/k8s_contract.go`、`k8s_backend.go`、`k8s_client.go`），定义窄传输接口 `K8sSandboxClient`（隔离具体 `client-go` 或 REST 传输细节，避免在未批准前引入庞大 `k8s.io/*` 依赖树）。
2. **优先采用“单实例常驻 Pod + 强制 `NetworkPolicy` + 可选 `RuntimeClass`”作为 Phase 1，预留公开 `agent-sandbox` CRD 适配器为 Phase 2**：
   - 原因：方案 A 无需目标集群预装集群级 Operator/CRD，且在本地一次性公开测试集群（如 `kind` / `k3d`）即可零特权验证；若团队已有支持 `agent-sandbox` CRD 的集群，可仅替换 `K8sSandboxClient` 适配层而不改上层 `Controller` 与安全契约。
3. **强制 Fail-Closed 契约（对齐 ADR-0024）**：
   - 镜像：仅允许仓库白名单 + `@sha256:<64-hex>` 摘要钉死（`imagePullPolicy: IfNotPresent` 或受控策略）；
   - 安全上下文：`runAsNonRoot: true`、`runAsUser: 65532`、`runAsGroup: 65532`、`readOnlyRootFilesystem: true`、`allowPrivilegeEscalation: false`、`capabilities.drop: ["ALL"]`、`automountServiceAccountToken: false`、`seccompProfile.type: RuntimeDefault`；
   - 资源与寿命：显式 `limits.cpu` / `limits.memory` / `limits.ephemeral-storage`、`activeDeadlineSeconds` 硬上限、`emptyDir` 挂载 `/tmp` 且有 `sizeLimit`；
   - 网络检查：`InspectCapabilities` 除校验 API Server 可达与 Namespace RBAC 外，必须要求显式声明网络策略已就绪（或探针验证出网被拒），严禁静默降级到宿主机 `LoopbackBackend`；
   - 能力声明：`Pause`/`Resume` 明确缺省并返回 `ErrCapabilityUnsupported`。
4. **测试分层（不连接工作集群）**：
   - 离线默认 CI：fake `K8sSandboxClient` 契约/状态机/并发/孤儿回收普通与 `-race` 单测（零网络、零跳过）；
   - 受控集成验证（显式 build tag，如 `//go:build k8s_integration`）：仅在开发者本机显式创建的一次性 `kind` / `k3d` 集群（配支持 `NetworkPolicy` 的 CNI）上实测，严禁默认读取 `~/.kube/config` 的当前工作 context。

## 4. 成本、环境要求与主要风险

| 类别 | 具体要求 / 风险 | 缓解措施 |
| --- | --- | --- |
| **依赖与二进制膨胀** | 引入官方 `k8s.io/client-go` 会显著增加 `go.mod`/`go.sum` 依赖数量与编译体积 | 方案评估阶段零依赖；若进入实现，先审慎评估轻量受控 HTTP/JSON 客户端 vs `client-go` |
| **工作区数据离开本机** | 远端 K8s 无法安全复用本地 bind mount，打包上传可能误带 `.git` 凭据、`.env` 或大体积产物 | 引入类似 Q08 白名单策略的显式工作区快照清单、大小上限与敏感路径拦截，必须单独评审 |
| **误连工作/生产集群风险** | 开发者本机 `~/.kube/config` 常指向公司或生产集群，自动探测 context 极其危险 | 强制要求显式指定专用 kubeconfig + 专用 context + 专用 Namespace 标注，拒绝默认 `current-context` |
| **CNI `NetworkPolicy` 假生效** | 许多本地/基础集群默认 CNI 忽略 `NetworkPolicy`，导致容器仍可访问内网元数据服务（如 `169.254.169.254`）或外网 | 必须作为上线前硬门槛通过真实出网拦截探针验证，否则 fail-closed 拒绝启动 |
| **隔离层级诚实声明** | 默认 `runc` 的 Kubernetes Pod 与 Docker 同样共享节点内核，并不自动等于 VM 级隔离 | 仅当集群显式提供并校验 `RuntimeClass`（如 Kata Containers / gVisor）时才可声明增强边界，仍需实测证据 |
| **运维与成本** | 需要持续维护集群升级、镜像仓库、配额、孤儿监控与节点成本，违背个人桌面“开箱即用”体验 | 保持本地 `DockerBackend` 为默认容器后端，K8s 仅作为明确选配的远端扩展 |

## 5. 评估结论与下一阶段边界

- **明确结论：当前阶段不值得立刻投入 Kubernetes 实现**。
  - ZoriDesk 的核心定位是“本地优先的多 Agent 桌面工作台”。在 Q13–Q15 完成后，本地 `DockerBackend` 已在单机上以零外部集群运维成本、零第三方 Go 依赖提供了受控容器隔离、资源上限、断网、零凭据继承与零残留回收。
  - 引入 Kubernetes 会立即带来三项高成本前置问题：① `kubeconfig`/context 误连防护；② 本地工作区向远端 Pod 的受控同步与脱敏；③ 集群 CNI `NetworkPolicy` 与 `RuntimeClass` 的真实运维依赖。在缺乏明确远端算力卸载或强隔离多租户需求前，投入产出比偏低。
- **重新触发实现的明确前提（需维护者确认）**：
  1. 明确出现本地机器无法承载的隔离（需要 Kata/gVisor `RuntimeClass`）或算力卸载需求；
  2. 维护者书面确认目标接入形态（直接 Pod vs 公开 `agent-sandbox` CRD）、工作区同步边界及依赖策略；
  3. 具备可重复的本地一次性 `kind`/`k3d`（含 `NetworkPolicy` CNI）集成验证环境。
- 在维护者明确批准上述范围前，**Q16 以本评估文档收口，不编写 Kubernetes 运行代码，不修改 `go.mod`/`go.sum`**。
