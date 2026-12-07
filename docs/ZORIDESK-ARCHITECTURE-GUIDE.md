# ZoriDesk 架构、完整用户路径与源码导航（Q04）

更新日期：2026-12-07。本文面向希望快速定位 ZoriDesk 真实代码的读者，沿着一条端到端用户路径串起当前仓库的真实入口、关键函数、输入/输出、信任边界与失败分支。

> [!NOTE]
> **范围与历史区分**：根目录继承自上游的 [docs/ARCHITECTURE.md](ARCHITECTURE.md) 与 [docs/CURRENT.md](CURRENT.md) 保留为上游历史参考，本文不重写历史设计。下文明确区分**继承自上游的实现**、**ZoriDesk 已复验/新增的增量**与**未覆盖或待确认的未来方向**；具体测试数据以 [STATUS.md](../STATUS.md) 与 [VERIFICATION.md](../VERIFICATION.md) 为准。

## 1. 系统分层与信任边界总览

```mermaid
flowchart LR
    subgraph Desktop["macOS 桌面端（SwiftUI，用户交互边界）"]
        UI["LoomLocalAppEntry / ContentView<br/>apps/macos/Sources/LoomLocalApp/"]
        Store["LocalProductStore + LocalIPCClient<br/>apps/macos/Sources/LoomLocalAppCore/"]
        Boot["LocalServiceBootstrapper / Migration<br/>SMAppService + 设置只读预览"]
    end

    subgraph Daemon["Go 本地后台服务（cmd/loomd，私有 UDS IPC）"]
        IPC["UDS IPC + PeerCred 校验<br/>internal/localipc/"]
        Mode["模式路由 internal/mode/router.go<br/>Route()：普通输入恒返 conversation"]
        Chat["对话 API internal/api/local_product_chat.go<br/>SendMessage()"]
        Team["团队草案与确认 internal/teams/<br/>NewTeamDraft → DecideStructuredTeamDraft"]
        ExecApp["任务编排 internal/app/<br/>ConfirmBuilder / Execute"]
        GW["Harness Gateway<br/>internal/harnessgateway/gateway.go"]
    end

    subgraph Governance["治理、权限、凭证与事实边界（Fail-Closed）"]
        Auth["执行授权 internal/authorization/authority.go<br/>Issue / Authorize / Revoke"]
        Perm["权限判定 internal/permissions/evaluate.go<br/>Evaluate()：allow / ask / deny"]
        Cred["凭证隔离 internal/credentials/<br/>CredentialBroker + Vault / Keychain"]
        Journal["单一事实源 internal/journal/store.go<br/>SQLite WAL AppendBatchIfStreamHeads"]
        Evid["证据与验收 internal/evidence/ + internal/verification/<br/>Publish / DecideAcceptance"]
    end

    subgraph Sandbox["受控执行与沙箱边界（internal/execution + internal/sandbox）"]
        Adapter["execution.Adapter.Execute()<br/>WithSandboxGate(BackendGate)"]
        Ctrl["sandbox.Controller<br/>Create / Exec / Cancel / Destroy / Reconcile"]
        LB["LoopbackBackend（宿主机进程，非安全隔离）"]
        DK["DockerBackend（docker-sandbox-v1，共享内核容器）"]
    end

    UI --> Store
    UI --> Boot
    Store -- "私有 UDS + 同用户 PeerCred" --> IPC
    IPC --> Mode
    Mode -- "TriggerPlainInput" --> Chat
    Mode -- "显式 Agent/Team 触发" --> Team
    Chat --> GW
    Team -- "用户明确确认决定" --> ExecApp
    ExecApp --> Auth
    ExecApp --> GW
    ExecApp --> Adapter
    Adapter --> Perm
    Adapter --> Cred
    Adapter --> Ctrl
    Ctrl --> LB
    Ctrl --> DK
    ExecApp --> Journal
    Ctrl --> Journal
    Adapter --> Evid
    Evid --> Journal
```

### 六条核心信任边界

| 边界 | 守卫机制 | 真实代码入口 | 失败行为（Fail-Closed） |
| --- | --- | --- | --- |
| **桌面 ↔ 后台通信** | 私有目录 `0700` Unix Domain Socket + 同 UID PeerCred + Build ID 防串连 | `internal/productidentity/`、`internal/localipc/peercred_darwin.go`、`apps/macos/Sources/LoomLocalAppCore/LocalProductPaths.swift` | 拒绝外源进程、旧产品名或构建不匹配连接，不跨产品共享 socket |
| **普通对话 ↔ 执行意图** | 显式触发器白名单（`mode.Route`） | `internal/mode/router.go` | 普通文本输入永远停留在 `ModeConversation`，绝不自动创建团队或执行工具 |
| **模型建议 ↔ 执行授权** | 结构化草案确认 + 带代次/过期时间的授权令牌 | `internal/teams/draft_decision.go`、`internal/authorization/authority.go` | 未确认草案、过期/撤销令牌或陈旧代次直接拒绝 |
| **工具调用 ↔ 权限与凭证** | `permissions.Evaluate`（只读/危险段检测/窄范围 ask 优先）+ 短期凭证租约与脱敏 | `internal/permissions/evaluate.go`、`internal/credentials/credential_broker.go` | 危险/越界调用拦截或要求审批；凭证原文不进日志、诊断或容器环境 |
| **控制面 ↔ 沙箱后端** | `SandboxGate` + `Controller`（Journal 单一事实源）+ 受管标签防接管 | `internal/execution/sandbox_gate.go`、`internal/sandbox/reconcile.go`、`internal/sandbox/docker_contract.go` | 必需沙箱不可用或能力不支持（如 Docker `Pause`）时显式失败，绝不静默回退宿主机 |
| **数据根与升级卸载** | ZoriDesk 私有根隔离 + 显式非授权设置迁移事务 | `scripts/lib/desktop-install-transaction.sh`、`internal/settingsmigration/migration.go` | 绝不覆盖旧 Loom 应用或自动扫描旧数据库/Vault；中断后由显式 `--recover` 恢复 |

---

## 2. 完整用户路径拆解（5 个阶段）

### 阶段一：桌面启动与普通对话（为何普通对话不会自动执行）

1. **桌面启动与服务就绪**：
   - 入口：`apps/macos/Sources/LoomLocalApp/LoomLocalApp.swift`（`LoomLocalAppEntry.main()` 先清理封闭 Provider 环境变量，再启动 `LoomApplication`）。
   - 服务引导：`LocalServiceBootstrapper.prepare()`（`apps/macos/Sources/LoomLocalAppCore/LocalServiceBootstrap.swift`）评估托管服务状态，必要时通过 `LocalServiceProcessHost` 拉起随包 `loomd --zoridesk-app-service` 并等待私有 UDS 就绪。
   - 后台入口：`cmd/loomd/main.go`（`main()` / `reexecLocalAppService`），挂载私有根目录、可选运行工具探测（Q11 解耦：缺少 Pi/Node 仅影响对应运行工具健康码，不阻断后台 IPC 启动）与本地服务。
2. **普通对话请求**：
   - 输入：用户在 SwiftUI 发送普通文本消息 → `LocalProductStore` → `LocalIPCClient.sendChatMessage(threadID:content:)` → Go 端 `internal/api/local_product_chat.go` 的 `LocalProductChatAPI.SendMessage(...)`。
   - **为何普通对话不会自动执行或自动建队**：
     - 模式判定位于 `internal/mode/router.go` 的 `Route(intent Intent) Decision`：
       ```go
       switch intent.Trigger {
       case TriggerUseAgent, TriggerSelectAgent, TriggerSelectTeam, TriggerAssign:
           return Decision{Mode: ModeAgent}
       default:
           return Decision{Mode: ModeConversation}
       }
       ```
     - 当 `Trigger` 为 `TriggerPlainInput`（普通对话）或任何未识别值时，`Route` 恒返回 `ModeConversation`。
     - `SendMessage` 仅构建上下文胶囊（`buildConversationContextCapsule`）、经 `Harness Gateway` 或受控 Provider 路由生成对话回复，并对 Provider 错误码做凭证回显脱敏（Q12）；它**没有**创建团队实例、签发执行授权或调用 `execution.Adapter` 的旁路。
   - 失败分支：Provider 认证失败、超时或响应异常时，归类为安全闭集原因码并保留重试提示（原始请求密钥不进入回复、聊天 JSON 或诊断导出）。

### 阶段二：明确执行意图与团队草案构建

1. **显式进入 Agent / Mission 模式**：
   - 只有用户通过显式交互触发 `TriggerUseAgent` / `TriggerSelectAgent` / `TriggerSelectTeam` / `TriggerAssign` 时，模式才进入 `ModeAgent`。
2. **结构化草案与校验**：
   - 入口：`internal/teams/draft.go`（`NewTeamDraft`、`PresentTeamDraft`、`AnswerTeamDraft`、`EditTeamDraft`、`CheckTeamDraftAcceptable`）及 `internal/app/local_product_setup.go`（`buildBuilderPreview`）。
   - 输入：用户目标、当前目录快照 `TeamDraftCatalogSnapshot`、Agent 与运行工具引用 `TeamDraftReferences`、乐观锁版本 `expectedRevision`。
   - 输出：带有确定性 `CatalogDigest` 与修订号 `Revision` 的 `TeamDraft`。
   - 失败分支：目录漂移、版本冲突或引用了未就绪的必填组件时拒绝推进。

### 阶段三：团队确认与执行授权签发

1. **用户明确确认草案**：
   - 入口：`internal/teams/draft_decision.go`（`DecideStructuredTeamDraft`、`ValidateDecidedTeamDraft`）与 `internal/app/local_product_setup.go`（`ConfirmBuilder`）、`internal/app/local_product_decision.go`（`ExecuteMissionDecision`）。
   - 输入：待确认的结构化草案 `StructuredTeamDraft` 与显式决定命令 `TeamDraftDecisionCommand`（绑定 `CatalogDigest`、`ContentDigest`、`BindingDigest`）。
   - 输出：不可变 `DecidedTeamDraft`（含 `DecisionDigest`）并写入 Event Journal。
2. **执行授权与代次防护**：
   - 入口：`internal/authorization/authority.go`（`Authority.Issue`、`Authority.Authorize`、`Authority.Revoke`）。
   - 输出：绑定 `WorkItemID`、`RunID`、`ClaimID`、`ClaimGeneration`、`AllowedOperations` 与 `ExpiresAt` 的短生命周期 `IssuedGrant` / `Token`（`Token.String()` 已脱敏，防日志泄漏）。
   - 失败分支：跳过确认、修改已确认内容导致摘要不匹配、或授权过期/撤销时，`Authorize` 直接拒绝执行。

### 阶段四：任务执行、Harness 会话、权限与沙箱边界

1. **编排调度与 Harness 会话**：
   - 任务编排入口：`internal/app/local_product_execution.go`（`LocalProductExecutionService.execute`）与 `internal/app/team_execution.go`。
   - Agent 工具会话管理：`internal/harnessgateway/gateway.go`（统一维护 `session_opening` → `session_ready` → `response_started` → `response_completed` / `cancelled` / `failed` 事件；`Event.Valid()` 强制禁止在事件中携带 `WorkspacePath`、`Content` 或 `ProviderBody` 原文）。
2. **工具调用权限与凭证隔离**：
   - 工具执行适配器：`internal/execution/adapter.go`（`Adapter.Execute(ctx, Proposal)`）。
   - 权限评估：`internal/permissions/evaluate.go`（`Evaluate(effective EffectiveProfile, call ProposedCall)` 返回 `allow` / `ask` / `deny`；内建 `IsReadOnlyTool`、`IsReadOnlyCommand`、`DangerousSegments` 检测，且在最窄作用域下 `ask` 优先于 `allow`）。
   - 凭证边界：`internal/credentials/credential_broker.go`（`CredentialBroker.Configure`/`Verify`/`Replace`/`Revoke`），配合独立 Vault/Keychain，不把长效密钥明文写入事件流或沙箱环境。
3. **沙箱准入与受控执行（`Loopback` 与 `Docker`）**：
   - 准入门控：`internal/execution/sandbox_gate.go`（`BackendGate.ResolvePolicy` + `BackendAvailable`）。当策略要求 `Required: true` 且目标后端不可用或缺少 `exec` 能力时，fail-closed 拒绝执行，绝不回退宿主机直接执行。
   - 治理控制器：`internal/sandbox/reconcile.go`（`Controller.Create` / `Exec` / `Cancel` / `Destroy` / `Reconcile`）：
     - Event Journal（`internal/journal/store.go`：`AppendBatchIfStreamHeads` CAS 写入）为唯一状态权威；
     - 创建失败时记录 `SandboxCreateFailed` 并确认清理完成后才写 `SandboxDestroyed`（Q10）；
     - 执行输出经 `internal/sandbox/output_tail.go`（`outputTail.Write` / `Digest`）实时截断为固定 64 KiB 尾部 SHA-256，防大输出撑爆内存（Q09）。
   - 两个已实现后端（能力矩阵见 `internal/sandbox/docker_boundary.go` 的 `SandboxCapabilityMatrix()`）：
     - **`LoopbackBackend`**（`internal/sandbox/loopback.go`）：宿主机进程 + 有序控制管道（支持 `create`/`exec`/`cancel`/`pause`/`resume`/`destroy`），用于无 Docker 的确定性测试，**非安全隔离边界**；
     - **`DockerBackend`**（`internal/sandbox/docker_backend.go` + `docker_cli_client.go` + `docker_contract.go`）：遵循 `docker-sandbox-v1`（`--pull never`、`--network none`、非 root `65532:65532`、`--read-only`、`--cap-drop ALL`、`no-new-privileges`、cgroup v2 资源限额、规范工作区白名单挂载、受管标签零接管），支持 `create`/`exec`/`cancel`/`destroy`，`Pause`/`Resume` 显式返回 `ErrCapabilityUnsupported`，**共享内核容器隔离，非 VM 级或生产多租户隔离**。

### 阶段五：证据落盘、验收审查与诊断导出

1. **不可变事件日志与查询投影**：
   - 所有生命周期事实持久化在 `internal/journal/store.go`（SQLite WAL + 幂等键 `IdempotencyKey` + 流头 CAS）；
   - `internal/projection/` 仅作为可从 Journal 重建的只读查询视图，供桌面端快照与时间线（`LocalIPCClient.snapshot` / `timeline`）展示。
2. **证据产物与确定性验收**：
   - 产物落盘：`internal/evidence/store.go`（`Store.Publish` 按内容 SHA-256 分片原子发布，校验摘要防篡改）；
   - 验收判断：`internal/verification/acceptance.go`（`NewAcceptanceContract`、`VerifyDeterministic`、`DecideAcceptance`）对照确定性证据输出接受/拒绝结论，支持失败或阻塞时人工介入审查与继续。
3. **运维诊断导出与脱敏**：
   - `apps/macos/Sources/LoomLocalAppCore/LocalDiagnosticBundle.swift` 与 `LocalOperationalDiagnostics.swift` 仅按闭集安全阶段白名单导出脱敏诊断包（`0600` 权限，拒绝未知阶段、敏感字段与非法记录，Q12）。

---

## 3. 真实源码定位速查表（区分继承、ZoriDesk 增量与未来方向）

| 领域 | 真实路径与关键入口 | 归属与当前验证状态 |
| --- | --- | --- |
| 桌面壳、连接与服务生命周期 | `apps/macos/Sources/LoomLocalApp/LoomLocalApp.swift`、`LocalServiceBootstrap.swift`、`LocalProductPaths.swift` | 继承基础上完成 Q06 品牌统一、Q07 卸载/注销状态机与 macOS 95 项 XCTest 门禁 |
| 显式设置迁移（无凭证） | `internal/settingsmigration/migration.go`、`LocalSettingsMigration.swift`、`testdata/settings-migration-v1.json` | ZoriDesk Q08 新增，Go/Swift 摘要逐字节一致（仅夹具/契约范围，未做 GUI 向导） |
| 安装/回退/卸载文件事务 | `scripts/install-loom-local-app.sh`、`scripts/lib/desktop-install-transaction.sh` | ZoriDesk Q07 新增共享事务与恢复收据（未做真实 Developer ID 签名与宿主 `SMAppService` 实装） |
| 模式隔离与对话 API | `internal/mode/router.go`、`internal/api/local_product_chat.go`、`internal/provider/` | 继承架构 + ZoriDesk Q12 Provider 凭证回显脱敏与错误文案统一 |
| 团队草案、确认与授权 | `internal/teams/draft*.go`、`internal/authorization/authority.go`、`internal/app/local_product_*.go` | 继承核心治理链路，保留原不变量（未执行真实模型 E2E） |
| Harness Gateway & 可选运行工具 | `internal/harnessgateway/gateway.go`、`internal/runtime/`、`cmd/loomd/` | 继承网关 + ZoriDesk Q11 首次启动与 Pi/Node 解耦及闭集健康码 |
| 权限、凭证与证据存储 | `internal/permissions/evaluate.go`、`internal/credentials/credential_broker.go`、`internal/evidence/store.go`、`internal/journal/store.go` | 继承基础设施，由启动/Provider/Sandbox 回归覆盖核心不变量 |
| Sandbox 控制器、Loopback 与 Docker 后端 | `internal/sandbox/{backend,reconcile,output_tail,loopback,docker_contract,docker_backend,docker_cli_client,docker_boundary}.go`、`cmd/docker-sandbox-demo/main.go` | ZoriDesk Q05/Q09/Q10/Q13/Q14/Q15 独立交付与复验（182 条离线普通/race + Colima/Docker `28.4.0` 真容器实测零残留） |
| 可重复验证基线与 CI | `scripts/verify-sandbox.sh`、`scripts/verify-startup.sh`、`scripts/verify-startup-ui.sh`、`internal/testreport/` | ZoriDesk Q05/Q11/Q07/Q08 建立的零跳过结构化校验与双平台 GitHub Actions CI |
| Kubernetes 远端沙箱 | [ADR-0025](adr/0025-kubernetes-sandbox-evaluation.md) | 仅评估文档（Q16），当前阶段明确暂不实现，待维护者按前提确认 |

## 4. 延伸阅读

- [STATUS.md](../STATUS.md)：当前已验证状态、能力边界与历史验收记录
- [TASKS.md](../TASKS.md)：完整维护任务队列（Q00–Q16）与每项验收标准
- [VERIFICATION.md](../VERIFICATION.md)：无账号本地验证命令、回归覆盖范围与未覆盖项
- [docs/DOCKER-SANDBOX-DEMO.md](DOCKER-SANDBOX-DEMO.md)：免模型凭据的 Docker 沙箱最小运行样例与实测数据
- [docs/adr/0024-docker-sandbox-backend-contract.md](adr/0024-docker-sandbox-backend-contract.md) 与 [docs/adr/0025-kubernetes-sandbox-evaluation.md](adr/0025-kubernetes-sandbox-evaluation.md)：容器沙箱契约与 Kubernetes 评估
