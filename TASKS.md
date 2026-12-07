# ZoriDesk 维护任务队列

更新日期：2026-12-07。此处列的是可验收的工作，不是按日期凑提交的日历。

## 执行方式

- 按维护者 2026-10-28 最新要求，随机间隔 1～2 个自然日、北京时间 19:30–20:30 维护（包括周末），不是每日固定提交。先处理当前任务、检查失败和审查反馈，再选择一个依赖已满足的小任务；测试、代码和必要说明一起交付，不为凑频率制造提交。
- 最新优先级（维护者 2026-10-13 调整）：Q05 验证基线 → Q09 输出限制 → Q10 取消回收 → Q11 可选工具解耦 → Q12 诊断；随后处理 Q06、Q07/Q08 品牌与兼容性，再按依赖推进 Q13–Q16。任务编号不代表执行顺序，原有验收与安全前置不变。
- Q04 随相关代码和测试同步补充，不作为 Q05/Q09 的前置，也不先占用一次维护只写通用架构说明。每次仅补本次涉及的路径、关键函数、输入输出和边界，最终连成完整用户流程。
- 后续优先交付可执行的检查脚本、测试、CI 配置或经过回归验证的行为改进，而不只是追加计划、状态或架构文档。已有能力符合要求时补必要测试，不为“代码数量”重写正确实现。
- 每项开始前核对实际代码和上游变化。已有能力就补证据或回归覆盖，不重复实现；方向发生重大变化先请维护者确认。
- 新分支采用 `<类型>/<简短英文主题>`，类型为 feat、fix、docs、refactor、test、chore 或 perf，主题小写、单词用连字符，例如 `fix/runtime-diagnostics`。不再使用 codex/ 前缀或 qxx 队列编号；编号只用于本文任务跟踪。历史分支名/链接保留，不据此命名新分支，也不擅自重命名或删除旧分支。不自动合并 main；已有未合并的相关工作先继续，不堆叠大量待审分支。
- 2026-10-30：`chore/branch-naming` 经明确授权复核合入main，命名规则与CI匹配已同步；分支CI40998659868成功，合并CI单独核验。存量旧分支已按另一次授权改名且提交不变；旧名仅作历史记录。下一任务仍为Q12，命名维护不消耗或重复业务队列。

状态：ready 可开始；backlog 等待依赖；in_progress 开发中；review 待验收；blocked 缺少明确前置条件；done 已验收并进入 main。任务状态不等于运行时 WorkItem 状态。

## 队列总览

| ID | 工作 | 当前状态 | 前置条件 |
| --- | --- | --- | --- |
| Q00 | 开发环境与提交通路核验 | done | 2026-10-13 按维护者授权复核并合入 main；11 项包测试、依赖校验与 Swift 清单通过 |
| Q01 | 维护规则与仓库边界 | done | AGENTS.md 已更新并复核，提交 8bba855 |
| Q02 | 当前状态与详细任务队列 | done | STATUS.md、本文及 README 导航 |
| Q03 | 贡献指南与反馈模板 | done | 2026-10-13 按维护者授权复核并合入 main；不改变 Issues 设置 |
| Q04 | 架构、用户路径与源码导航 | done | 2026-12-07按授权复核`1876201`合入main（分支[CI47798634532](https://github.com/ggggggtm/ZoriDesk/actions/runs/47798634532)成功，合并CI另验）：[ZORIDESK-ARCHITECTURE-GUIDE.md](docs/ZORIDESK-ARCHITECTURE-GUIDE.md)完整5阶段路径、6条信任边界与实查源码入口，不重写上游历史设计 |
| Q05 | 无真实账号的测试基线与 CI | done | 2026-10-28 按授权复核 0b9e1ff 并合入 main；本地与分支 CI 普通/race 各 55 个事件通过，无跳过；限定 sandbox/testreport 基线 |
| Q06 | 用户可见品牌统一 | done | 2026-11-16：隔离原生菜单已验，Mission摘要收尾合入main `68e6ce2`；[合并CI43842215266](https://github.com/ggggggtm/ZoriDesk/actions/runs/43842215266)普通/race及72项XCTest通过，无跳过 |
| Q07 | 安装与服务标识迁移 | done | 2026-12-07按有界夹具契约收口：隔离批(`dc8c4c9`)、可恢复安装事务(`e486e58`)与卸载/服务注销(`d259508`)均已合main且合并CI通过；真实签名包/宿主`SMAppService`实测保留为未覆盖边界 |
| Q08 | 数据路径、凭证与兼容策略 | done | 2026-12-07按授权复核`90acaea`合入main `f7bcf3c`且合并[CI47744519368](https://github.com/ggggggtm/ZoriDesk/actions/runs/47744519368)成功：新根/Vault隔离与显式非授权设置迁移契约/事务均已覆盖；GUI迁移向导与真实旧数据保留为未覆盖边界 |
| Q09 | 执行输出限制与回归测试 | done | 2026-10-28 按明确授权复核 b40a0fe 并合入 main；本地与分支 CI 普通/race 各 91 条记录通过无跳过，仅验收 Loopback 有界输出 |
| Q10 | 取消、超时与资源回收 | done | 2026-10-29 对照下方矩阵确认既定范围已覆盖；main 98181f6 与 CI40870981799，普通/race各107条无跳过 |
| Q11 | 可选运行工具与启动解耦 | done | 2026-10-30按明确授权复核3516dad并合入main；CI40996224960启动普通/race各449条、Sandbox各107条、macOS六项通过无跳过；合并CI另行确认 |
| Q12 | 可操作的诊断与脱敏 | done | dcc3aa6经授权再次review并合入main；分支CI41408923302普通/race各625条、Sandbox各107条及macOS28项无skip，本次合并CI另验；仅关闭下方既定有界验收 |
| Q13 | Docker 后端契约设计 | done | 2026-12-07按授权复核`523720c`合入main `22f07d4`且合并[CI47765051477](https://github.com/ggggggtm/ZoriDesk/actions/runs/47765051477)成功：ADR-0024与45条契约普通/race回归入库 |
| Q14 | Docker 最小执行闭环 | done | 2026-12-07按授权复核`e439d79`合入main `e60692c`且合并[CI47770402191](https://github.com/ggggggtm/ZoriDesk/actions/runs/47770402191)成功：fake client普通/race（163条无跳过）+ Colima/Docker 28.4.0受控真容器实测通过且零残留 |
| Q15 | Docker 资源边界与故障验证 | done | 2026-12-07按授权复核`5499c33`合入main `6557a52`且合并[CI47796566827](https://github.com/ggggggtm/ZoriDesk/actions/runs/47796566827)成功：能力矩阵+182条普通/race无跳过+Colima/Docker 28.4.0 cgroup v2/断网/降权/只读/零凭据/取消实测与免凭据Demo零残留 |
| Q16 | Kubernetes 接入评估 | done | 2026-12-07按授权复核`1876201`合入main（分支[CI47798634532](https://github.com/ggggggtm/ZoriDesk/actions/runs/47798634532)成功，合并CI另验）：[ADR-0025](docs/adr/0025-kubernetes-sandbox-evaluation.md)评估文档收口（明确结论当前暂不实现，未连集群/零代码改动） |

Q01、Q02 为 2026-10-13 初始化文档交付；只代表维护文档，不代表运行能力验证。后续任务更新应填分支/提交、检查结果、未覆盖项及下一步，不只改勾选框。

## 每项具体做什么

### Q00：核实开发与写入环境

目的：防止改错仓库、使用错误账号或把没有运行过的检查当作通过。

- 确认实际 checkout、remote、分支、未提交改动、相关待审工作和 Git 提交身份；缺少专用 checkout 时只在确认位置创建，不复用无关仓库。
- 核实 Go、Swift/macOS、Node/Pi 和 Docker 哪些已安装、哪些只是可选。先读脚本再执行，避免安装或启动外部服务。
- GitHub 连接器身份与网页身份分别检查；一个已登录不代表另一个有正确写入权限。
- 验收：记录可用通路与缺口；需要安装、凭证或新授权则报告，不绕过。不要为探测权限制造空提交。

2026-10-13 核验记录：见 [STATUS.md 的 Q00 记录](STATUS.md#q00-环境核验2026-10-13)。原分支 `codex/q00-environment-check` 的 `1ee63aa`、`0e9257b` 经复核，按维护者明确授权合入 main。锁定公开 Go 依赖下载及校验已完成；合并前复验 sandbox 包 11 项现有测试通过，go.mod/go.sum 未改变，全仓测试和应用构建留待 Q05。不重复环境初始化。

### Q01：维护规则

目的：让后续维护始终落在 ZoriDesk，保留工程与安全约束。

- 根 AGENTS.md 指向本项目 STATUS/TASKS，修正上游 Issue 操作目标。
- 保留执行授权、事件日志、凭证等核心不变量；明确维护分支、真实提交、审查与验证规则。
- 验收：当前仓库身份明确，历史文档不会指挥后续任务写入上游；许可证和来源保留。

### Q02：状态、队列与入口

- STATUS 区分继承、当前验证与计划；本文写背景、范围、依赖和验收。
- README 加入口，不把计划功能勾成完成。
- 验收：链接可达、任务依赖无死循环、下一步明确；不虚构测试和版本。

### Q03：贡献指南与反馈模板

- 新增或补齐 CONTRIBUTING、缺陷/功能请求模板和 PR 模板；与现有规则去重。
- 缺陷要求复现步骤、预期/实际、环境、脱敏日志；PR 要求变化原因、验证、兼容影响与未覆盖项。
- 先检查本 fork 是否启用 Issues，未启用时文档说明限制，不自动修改仓库设置或去上游提 Issue。
- 验收：模板路径和语法正确；提交目标为本仓库；命令有依据，不承诺未测的平台。

2026-10-13：独立分支 [codex/q03-contribution-guide](https://github.com/ggggggtm/ZoriDesk/tree/codex/q03-contribution-guide) 的 `b871df3` 增加 CONTRIBUTING、缺陷/功能请求和 PR 模板及 README 导航，经复核按维护者授权合入 main。Issues 尚未启用，未验证网页提报，不修改设置；此项完成指文档与模板交付，不代表网页交互或运行功能验收。合并已保留 Q00 完整证据，见 STATUS.md。

### Q04：从用户流程讲清架构

**最新结论（2026-12-07）：done。** 完整复核 `6557a52..1876201` 全部 7 份文档、校验 160 个相对链接与 63 处实查源码路径存在性、确认零敏感泄露及准确分支 [CI47798634532](https://github.com/ggggggtm/ZoriDesk/actions/runs/47798634532)（`sandbox` 2m 43s、`startup-ui` 1m 41s）成功后，按维护者明确授权保留历史合入 main（合并 CI 单独核验）。

2026-12-07 完整收口候选：在 `docs/k8s-evaluation-and-architecture` 交付 [ZORIDESK-ARCHITECTURE-GUIDE.md](docs/ZORIDESK-ARCHITECTURE-GUIDE.md) 并更新 [README.md](README.md) 导航。完整沿“对话 → 明确执行意图 → 团队确认 → 任务执行 → 证据与审查”绘制 SwiftUI、Go 服务、Harness Gateway、权限/凭证、Event Journal、Loopback/Docker Sandbox 的调用与 6 条核心信任边界；直接定位 `internal/mode/router.go` (`Route`)、`internal/api/local_product_chat.go` (`SendMessage`)、`internal/teams/draft*.go`、`internal/authorization/authority.go` 等真实入口解释普通对话为何绝不自动执行；清晰区分上游继承实现、ZoriDesk 已实测增量与未覆盖未来方向，保留上游历史 `docs/ARCHITECTURE.md` 未重写。

- 以伴随工作方式执行：Q05 同步说明测试入口与覆盖边界，Q09 同步说明执行请求到输出回传路径，后续任务补对应链路。完整用户流程尚未覆盖时保持未完成，不能因为一段说明就标 done。
- 沿“对话 → 明确执行意图 → 团队确认 → 任务执行 → 证据与审查”讲一条完整路径。
- 画出 SwiftUI、Go 服务、Harness、策略/凭证、事件存储、Sandbox 的调用和信任边界。
- 标注真实入口与关键函数、输入/输出和失败分支；继承实现与未来设计分开。
- 验收：读者能按图定位代码，解释普通对话为何不自动执行；不重写无关历史设计。

### Q05：建立可重复验证基线

2026-10-24：新增 [可执行验证入口与源码导航](VERIFICATION.md)、`internal/testreport` 结构化测试结果校验器及最小 Linux CI。此切片覆盖 sandbox 与校验器，不运行真实模型/应用；先继续本分支收集 CI 证据和完成审查，未验收合入前不推进 Q09。具体命令与结果见 STATUS.md。

2026-10-27：首次 CI 因 runner Go 版本不足在依赖阶段失败。已按授权推送 `129da79`，运行 [40497053197](https://github.com/ggggggtm/ZoriDesk/actions/runs/40497053197) 成功准备 Go 1.25.5 并执行测试，但 `TestLoopbackCancelTerminatesLongCommand` 在 Linux 失败。随后维护者明确授权提前修复该 Q10 切片；在原分支补回归并验证，保持原测试，不以本地通过代替 CI 验收。没有合并 main。

- 后续已按授权完成有序暂停恢复协议：提交 [335f6f5](https://github.com/ggggggtm/ZoriDesk/commit/335f6f54562302927f39a6fab80fab0d90b9e6a6)，[Linux CI 40511027334](https://github.com/ggggggtm/ZoriDesk/actions/runs/40511027334) 普通/race 各 55 个事件通过、无跳过。2026-10-28 已再次复核最新分支 `0b9e1ff` 及其 CI，重跑本地普通/race 与 7 项调用方回归，按维护者授权合入 main；Q05 此有界基线验收完成，不重复已有入口，下次维护进入 Q09。
- 盘点已有测试和脚本，区分纯单测、平台依赖和真实模型 E2E；整理无需真实凭证的最小命令集。
- Go 检查与 macOS/Swift 检查分开；CI 最小权限，不引入真实密钥，不把跳过记为通过。
- 覆盖格式、编译及目标单测；依据支持情况选择 race 等检查，而非宣称所有平台都可运行。
- 验收：有实际结果和环境记录；失败定位到依赖还是代码；CI 配置有可追溯运行证据才算通过。
- CI 权限或运行环境不足时明确记录缺口，不擅自开启 Actions、设置密钥或安装新工具；继续同一任务内可验证的工作，不绕过验收直接进入 Q09。

### Q06：统一用户可见品牌

摘要收尾验收（2026-11-16）：`fix/mission-summary-branding` 的 `379a564` 经复核按明确授权保留历史合入main `68e6ce2`。只在卡片、读屏标签与结果页转换两条固定理由，原字段、审批、历史及其他提示不变。[独立合并CI43842215266](https://github.com/ggggggtm/ZoriDesk/actions/runs/43842215266)的Go普通/race、macOS构建及72项XCTest全部通过，无跳过。定向回归见[验证记录](VERIFICATION.md#mission-摘要只改显示2026-11-16)；未重做预检与菜单。

整项验收：窗口及侧栏有离屏渲染，原生菜单有[隔离实测](VERIFICATION.md#只映射组合提示与隔离原生菜单2026-11-16)，设置、聊天、错误与Mission提示有显示回归和构建证据。复核了当前应用的旧名用法，已知兼容标识、原始记录和来源版权保持原样。Q06关闭；未验真实安装、全桌面/VoiceOver或模型E2E。

预检收尾验收（2026-11-16）：`fix/fallback-preflight-branding`的 `ba1e5c0` 经复核、按明确授权保留历史合main。只映射`Approved fallback is unavailable. `加已知旧理由的预检显示，不改Go、原始原因或审批。原测试体先红22/23、普通及ThreadSanitizer修后各23/23；[分支CI43830977594](https://github.com/ggggggtm/ZoriDesk/actions/runs/43830977594)普通/race及71项XCTest通过无跳过，合并CI独立核验。隔离原生菜单的旧/新对照和边界已实测，安装及完整GUI未验证。证据见[VERIFICATION.md](VERIFICATION.md#只映射组合提示与隔离原生菜单2026-11-16)。

最新验收（2026-11-16）：`fix/desktop-branding-cleanup`的 d9e27bd 复核无合并阻断，按明确授权保留历史合main。四类展示先补回归，旧UI/Core与接线/元数据4/11、修后11/11；普通/ThreadSanitizer探针各146/146，Swift构建通过。[分支CI42958216100](https://github.com/ggggggtm/ZoriDesk/actions/runs/42958216100)准确对应 d9e27bd，Go普通/race各107条Sandbox、626条启动/Provider，macOS编译及71项XCTest全部通过，无跳过；合并CI独立核验。未重做已验收展示，也不改原始数据、审批或安装标识。

最新验收（2026-11-11）：`fix/mission-governance-copy`的34f892b经再次及独立只读复核无阻断，按明确授权保留历史合main。只换7条固定治理说明中的产品词，结构化请求者及权限/审批/恢复逻辑不动。分支CI42355719150准确SHA与原始日志核实：Go普通/race各107条Sandbox、626条启动/Provider，macOS编译及67项XCTest通过，含两项新增、无跳过；合并CI另验。既有RED→GREEN及定向ThreadSanitizer证据保留，不重复实现，不宣称真实审批/恢复E2E已验。

最新验收（2026-11-07）：`fix/vault-page-branding`的d85d8e0经再次及新的独立只读复核无阻断，按授权保留历史合main。只换7处文案中的8个产品词，授权、口令、凭证和导出建议名不动。分支CI42353510745准确SHA及原始日志核实：Go普通/race各107条Sandbox、626条启动/Provider，macOS编译和65项XCTest通过，两项新增逐项通过，无跳过；合并CI另验。既有RED→GREEN及普通/ThreadSanitizer探针证据保留，不伪称本轮重跑或真实导入E2E。该切片不再待审，不重复实现。

最新验收（2026-11-07）：`fix/export-filename-branding`的396cba2经再次及独立只读复核无阻断，按授权保留历史合main。仅统一两个保存建议名，不改文件类型、所选目的地、口令/权限或导出。分支CI42349742248准确对应396cba2，Go普通/race各107条Sandbox、626条启动/Provider与macOS编译、63项XCTest通过无跳过；合并CI另验。该切片不再待审，不重复默认文件名或顺带改Vault页面。

最新验收（2026-11-06）：`fix/roundtable-session-copy`的1bcb257经再次及独立只读复核无阻断，按授权保留历史合main。创建引导只换一处产品名，创建、流转、权限不变。分支CI42174092042准确对应1bcb257，Go普通/race各107条Sandbox、626条启动/Provider，macOS编译和60项XCTest通过、无跳过；合并CI另验。该引导不再待审、不重复实现。

最新验收（2026-11-05）：`fix/route-disclosure-branding`的4bb61a4经再次及独立只读复核无阻断，按授权保留历史合main。`ConversationRouteTransitionSheet`只换「Start clean」详情和披露回执说明两处产品名，披露、权限及审批不变。分支CI42030392545对应准确SHA，Go普通/race各107条Sandbox、626条启动/Provider及macOS编译、58项XCTest均通过，无跳过；合并CI单独核验。两条文案不再待审，不重复实现。

最新验收（2026-11-05）：`fix/provider-response-branding`的1b49591经再次完整及独立只读复核无阻断，按授权保留历史合main。仅改`conversationFailureUserMessage`的`invalid_response`固定产品词；四个旧版品牌失败场景修复后均通过，分类、安全与非重试保持。对应分支CI42022223574与原始日志复核：启动/Provider普通/race各626条、Sandbox各107条、macOS编译及55项XCTest通过无跳过，新增跨组件用例在普通/race均实际运行。合并CI独立核验；不重复本切片或顺带实施余项。

最新验收（2026-11-05）：`fix/failure-recovery-branding`的c30d7be经再次完整与独立复核无阻断，按维护者授权保留历史合main。仅将61条桌面固定故障和恢复提示的Loom产品词替换为`LocalProductCopy.productName`；状态判断、分类、权限、重试/恢复和传入安全消息保留。旧探针10项品牌失败，修复后17项全过，Swift构建与本地Go普通/race通过。分支CI42003275772准确SHA及原始日志复核：Go普通/race启动各625条、Sandbox各107条，macOS编译及55项XCTest通过无跳过（原43项+4新+8既有）。本次合并CI另验；不重复本切片、不把GUI或真实恢复E2E当作已验。

最新验收（2026-11-04）：`fix/connection-status-branding`的d91923e基于main e7562c7，只替换四条连接detail和Mission连接标题/loading横幅，复用productName。三项回归先行、旧Core真实探针RED→GREEN，应用构建和12场景探针/Mission常量检查通过；除六处展示引用外，Core映射与Mission其余源码逐字不变。原38门禁保留加三新、受影响旧文案与原恢复顺序检查，共43项。完整八文件经再次及新的独立review无阻断，按授权保留历史合main；准确分支CI41769618780普通/race启动各625条、Sandbox各107条及43项macOS无skip，合并CI另验。本轮未重跑未变化本地基线；CLT无XCTest，不称本地XCTest或实际恢复E2E通过。六处展示不再待审、不重复开发，Q06整体仍in_progress。

最新验收（2026-11-04）：聊天展示2be683d完整八文件经再次及新的独立只读review无阻断，按明确授权保留历史合main；分支CI41765715150普通/race启动各625条、Sandbox各107条及38项macOS无skip，本次合并CI另验。真实旧转录RED→GREEN及本地标签函数探针/编译证据保留，不伪称本轮重跑或实际VoiceOver验收。角色、消息与安全/交互语义未变。该切片不再待审，不重复输入/说话人/回复中/读屏和复制前缀；Q06整体仍in_progress，剩余核验仅记录、未实现。

最新验收（2026-11-03）：窗口/两处侧栏/相关无障碍标签切片b722a1c经再次完整及新的独立只读review无阻断，按明确授权保留历史合main；准确分支CI41630842954普通/race及31项XCTest无skip，合并CI单独确认。原源码契约RED→GREEN、应用编译及四种离屏图证据保留，本轮不重复本地同一基线。首切片不再待审，不重复这些名称；Q06整体仍in_progress，不重开Q12。本次只盘点其余范围，没有顺带实现。

| 本次合入的展示范围（非全部界面实测） | 位置与边界 |
| --- | --- |
| 远程工具兼容性预检 | Mission主/回退节点仅对原句及已批准备用路由不可用的固定组合做精确展示映射。原`block_reason`/`fallback_block_reason`、其他理由、摘要及审批不变 |
| 结构化请求者展示 | 只读Review Gate及已准备备用路由的两个已知固定标签在视图层映射，其他请求者原样展示；原`requester`、决策ID/摘要、权限和执行逻辑不变，不重复Mission七句 |
| 工具形态安全警告正文 | 保留原Core过滤及Go固定回复；聊天显示、非用户读屏和复制统一呈现“ZoriDesk未执行”，含历史固定警告，原消息、用户原文和Mission目标草稿保持原样 |
| 应用包显示名称 | `Resources/Info.plist`只改CFBundleDisplayName/CFBundleName；元数据检查和隔离原生菜单已验，保留bundle ID、可执行文件、安装位置与服务标识。未运行会签名或启动真实应用的包测试 |

摘要显示边界：`TeamNodeInitiallyBlocked`的两种固定原因经`block_reason`进入摘要；仅在三处显示转换，不改源字段或其他文本。原句与已批准备用路由的固定组合均有回归，配置、权限及历史不扩展。

不要机械替换协议角色`"loom"`、Harness ID `loom-native`、模块/服务/通知/环境变量、socket/数据库/Vault路径、来源版权或历史证据。`Loom Native`是可见的运行时名，Go的兼容校验也比对该名称，不当作应用品牌错误。`InteractionContinuity.primaryFlow`未发现生产引用，不列为活跃界面遗漏；继承的TUI不并入本次macOS盘点。后续仍按分支审查，不自动合main、不提前Q07/Q08迁移。

- 盘点窗口、菜单、设置和错误提示的 Loom 名称，分辨产品文案与必须保留的协议/版权标识。
- 小批量修改并核对 UI；暂不全局替换模块名、数据库路径和凭证标识。
- 验收：对应构建/测试和界面检查有证据；历史来源及兼容标识未误改。

### Q07 + Q08：安装标识与数据兼容

这两项先做共同方案，再拆小实现；不要求彼此先完成，避免循环依赖。

**最新结论（2026-12-07）：Q07 与 Q08 按有界夹具与契约范围收口为 done，并进入 Q13 Docker 后端契约。** 按维护者“合入 Q08 并切入 Q13 Docker 容器沙箱后端”的明确授权，完整复核 `d259508..90acaea` 全部 11 文件、本地重跑 `internal/settingsmigration` 普通/race 回归与准确分支 [CI47743238950](https://github.com/ggggggtm/ZoriDesk/actions/runs/47743238950)（Linux 8 包普通/race + macOS 95 项 XCTest）成功后，保留历史合入 main（合并 CI 另行独立确认）：

| 原验收要求 | 已合入 main 的有界回归与契约证据 | 结果 |
| --- | --- | --- |
| 干净安装、已有旧数据与跨产品隔离 | `dc8c4c9`（Go/Swift 共享身份夹具、私有根、`--zoridesk-app-service`、Build ID 串连保护、拒绝旧名与别名，Loom 哨兵不变） | 已覆盖 |
| 重复执行、失败与回退、中断恢复与卸载 | `e486e58` + `d259508`（共享安装/回退/卸载事务、0600 闭集收据、SIGTERM/SIGKILL 恢复、受阻重试、`LocalServiceBootstrapper.unregister()`，保留用户数据与 Loom） | 已覆盖 |
| 不自动搬迁旧数据；显式迁移具备预览、冲突、备份、回执与恢复 | `90acaea`（`zoridesk-settings-export-v1` 5 类非授权设置白名单、拒绝凭证/授权/软链、零写入只读预览、目标锁、默认 `keep_target`、可验证备份、精确代次幂等重放、失败回滚与中断恢复，Go/Swift 摘要一致） | 已覆盖 |

完成边界：以上 `done` 仅覆盖受控夹具、共享事务库、Go 普通/race 与 macOS XCTest 门禁；真实 Developer ID 签名打包、宿主系统 `SMAppService` 实装、GUI 迁移向导弹窗、真实旧数据读取与全仓 E2E 仍明确列为未覆盖边界。以下历史记录保留作为过程证据。

2026-12-07继续代码：确认main `d259508`自己的[合并CI47741901862](https://github.com/ggggggtm/ZoriDesk/actions/runs/47741901862)（`sandbox`与`startup-ui` 92项XCTest）成功后，独立创建`feat/explicit-settings-migration`推进Q08显式非授权设置迁移。先补Go/Swift回归取得真实RED（缺少`internal/settingsmigration`与`LocalSettingsMigration`），再实现版本化导出契约`zoridesk-settings-export-v1`（仅允许5类非授权界面/诊断设置，拒绝未知字段、凭证、授权、会话句柄、不支持版本与软链，绝不扫描旧Loom根或打开数据库）：Go端交付`Preview`（零写入、确定性`PreviewDigest`与冲突清单）、`Commit`（绑定确认摘要、目标互斥锁、默认`keep_target`冲突保留与可选显式覆盖、可验证目标备份、暂存校验后原子替换、`0600`无路径/无原文完成回执、精确代次幂等重放、提交前自动回滚）与`Recover`（提交前还原备份、提交后收尾清理、损坏回执/备份零写入拒绝）；Swift端交付`LocalSettingsMigration`与Go逐字节一致的`canonicalPreviewDigest`及只读预览，并用共享夹具`testdata/settings-migration-v1.json`跨语言核对。本地`verify-startup.sh`普通/race各749条（8包，新增22条迁移测试/子测试）、`verify-sandbox.sh`各107条通过无跳过；Swift编译及真实`LoomLocalAppCore`普通/TSan探针各8/8通过且跨语言摘要一致；macOS门禁保留原92项并追加3项共95项交由分支CI执行。详见[验证记录](VERIFICATION.md#q08显式非授权设置迁移契约与事务2026-12-07)。本批待审不合main，Q07/Q08暂保持in_progress。

2026-12-07授权合并：完整复核`e486e58..6df10b2`全部12文件差异，确认`validate_bundle`逐字不变，本地重跑`bash -n`、`git diff --check`及`internal/productidentity`普通/race测试通过无阻断；准确分支[CI47647722214](https://github.com/ggggggtm/ZoriDesk/actions/runs/47647722214)（`sandbox`与`startup-ui` 92项XCTest）已成功。按维护者明确授权保留历史合入main，已审源码、测试、脚本与锁文件不变；合并提交CI须另行独立核验，确认绿灯后再推进Q08显式非授权设置迁移切片。不执行真实签名安装、系统服务注册或读取真实用户数据，Q07/Q08保持in_progress。

2026-12-06继续代码：确认main `e486e58`自己的[合并CI47646699632](https://github.com/ggggggtm/ZoriDesk/actions/runs/47646699632)（`sandbox`与`startup-ui`）成功后，独立创建`feat/recoverable-app-uninstall`。回归先复现共享库缺少`desktop_uninstall`与Swift缺少`SystemLocalServiceRegistration.defaultPlistName`/`unregister()`；随后扩展共享事务支持`uninstall:active`/`uninstall:committed`收据、阶段暂存、可选服务注销钩子、中断后`--recover`（提交前还原双包，提交后完成清理不复活旧包），在安装器接入`--uninstall`（含`--dry-run`、`validate_bundle`逐字不变），并在`LocalServiceBootstrapper`补齐`unregister()`闭集结果（仅绑定`io.github.ggggggtm.zoridesk.local.daemon.plist`，不触碰Loom服务或用户数据）。本地普通/race启动与事务基线各727条（新增17条卸载测试/子测试）、Sandbox各107条通过无跳过；Swift应用构建及真实`LoomLocalAppCore`普通/TSan探针各9/9通过；macOS门禁保留原81项并追加11项（2项卸载夹具+9项服务注册/注销）共92项，交由分支CI实际执行。详细链路与边界见[验证记录](VERIFICATION.md#q07可恢复的应用卸载与服务注销生命周期2026-12-06)。本批待审不合main，Q07/Q08保持in_progress。

2026-12-06授权合并：完整复核`dc8c4c9..f4bf6cd`全部10文件差异，本地重跑`bash -n`、`git diff --check`及`internal/productidentity`普通/race测试通过无阻断；准确分支[CI45347800652](https://github.com/ggggggtm/ZoriDesk/actions/runs/45347800652)（`sandbox`与`startup-ui`）已成功。按维护者明确授权保留历史合入main，已审源码、测试、脚本与锁文件不变；合并提交CI须另行独立核验，确认绿灯后再继续推进Q07/Q08下一代码切片。不执行真实签名安装、服务注册或读取真实用户数据，Q07/Q08保持in_progress。

2026-11-24继续代码：先确认main `dc8c4c9`自己的[合并CI45344890401](https://github.com/ggggggtm/ZoriDesk/actions/runs/45344890401)普通/race各679条启动、107条Sandbox及macOS80项通过无跳过，再独立创建`feat/recoverable-app-installation`。定向回归先复现旧恢复逻辑忽略移动失败后删除原包备份；最小边界为安装/回退的共享文件事务、收据和同目标互斥，签名/架构/包归属校验逐字保留，没有增加跳过校验的正式入口。共享事务使用临时假应用，覆盖升级/重复、失败/信号、被杀进程、明确恢复、并发和非法输入，保护Loom及新旧数据哨兵；这不是签名安装或迁移验收。冻结后普通/race各710条启动/安装事务、107条Sandbox通过无跳过；macOS原80项完整保留、增加一项真实共享事务夹具成81项，必须由CI实际执行。学习说明、检查与剩余门槛见[验证记录](VERIFICATION.md#q07q08可恢复的应用安装事务2026-11-24)。本批待审不合main，Q07/Q08继续in_progress。

2026-11-24授权合并：完整复核`02dfa07`的33文件差异，重跑隔离定向普通/race通过，脚本语法与差异检查通过；准确分支[CI45185394649](https://github.com/ggggggtm/ZoriDesk/actions/runs/45185394649)原始日志确认启动/Provider各679条、Sandbox各107条及macOS80项全部通过无跳过。本次保留历史合main，合并提交CI另验；没有重写已验代码，也没有执行真实安装、签名、注册或访问用户数据。此有界隔离批不再待审；合并CI成功后才继续剩余代码，Q07/Q08不标done。

2026-11-23：维护者要求集中推进代码。本轮从main `fc09c8f`独立创建`feat/product-identity-isolation`，联合方案见[ADR-0023](docs/adr/0023-zoridesk-side-by-side-installation.md)，不自动合并旧设计分支。新包/服务身份、新私有根、后台/客户端就绪校验与安装目标约束同批接入；保留旧通用daemon入口，不迁移旧数据。先回归复现再实现，本地普通/race启动679条（含15项装配检查）、Sandbox107条通过；macOS80项待分支CI。学习链路及边界见[验证记录](VERIFICATION.md#q07q08产品身份与数据隔离代码批2026-11-23)。这些不是安装/迁移整项done。

- Q07 盘点 bundle ID、服务名、launch agent、安装/构建脚本和卸载范围；不得覆盖现有 Loom 安装。
- Q08 盘点数据库、配置、日志、socket、凭证存储 namespace；新旧实例数据分离。
- 默认不自动搬迁用户数据。迁移需显式选择、备份、冲突处理、失败恢复和可重复执行策略；不直接读取或复制真实凭证做测试。
- 验收：干净安装、已有旧数据、重复执行、失败与回退分别有测试/证据；修改范围不跨入旧应用目录。

### Q09：限制执行输出

2026-10-28：基于 main `8f1935a` 开始 `codex/q09-bounded-output`。已确认原实现先全量缓存、退出后才取尾部，改为 `outputTail.Write` 在运行中保持固定容量并持续排空管道；`Digest` 保持原有合并输出尾部 64 KiB 的 SHA-256。接口只返回摘要，不新增原始输出或改变 journal schema；因此不伪造截断提示字段。覆盖边界与实际检查见 STATUS/VERIFICATION。只处理 Loopback，不把默认 `SandboxExecutor.Run` 或其他 CLI 适配器算作已改造。

同日按维护者明确授权再次复核全部差异、本地普通/race 与实际分支 CI，保留历史合入 main，状态 done。此授权只适用于 Q09；后续仍在 codex/ 分支交付待审，先核验 Q10 余项，不重复 Q09。

- Q05 验收合入后优先处理；先以代码与回归测试证实缺口，再改运行行为，不等待品牌迁移或整篇架构文档完成。
- 核对 internal/sandbox 及调用方的输出收集，确认是否在执行过程中限制内存，而不是结束后才截断。
- 设计 stdout/stderr 上限、截断提示和错误语义，保留必要诊断但不无限缓存。
- 回归：小输出、大输出、并发输出、失败退出；验证上限行为，不捏造内存下降百分比。
- 验收：测试可复现并通过，现有调用方仍兼容；已满足部分只补必要测试。

### Q10：取消、超时与回收

**最新结论（2026-10-29）：done。**维护者要求已覆盖即关闭，下轮直接 Q11。主审与独立只读复核按下面三条原定验收逐项对照 main `98181f6`，无需追加实现。下方早期的 in_progress/待核验是历史过程，不覆盖本结论；不再每轮重复盘点或重写已完成代码。

| 原验收要求 | 已合入回归证据 | 结果 |
| --- | --- | --- |
| context 取消到执行/清理，区分主进程退出与子进程残留 | `TestLoopbackCancellationReclaimsChildren`：显式取消、context、deadline、暂停中取消/超时，检查子进程停止；`TestLoopbackCompletionReclaimsBackgroundChild`：正常退出0/7后后台进程清理 | 已覆盖 |
| 超时、用户取消、重复 Destroy、部分创建失败，避免误伤 | 取消矩阵中重复Destroy；`TestLoopbackPartialCreateCleanupRetry`、`TestCreateFailureRequiresConfirmedCleanup`；`TestLoopbackExecutionOwnership`、`TestLoopbackDestroyFailureFencesExecAndPreservesOtherInstance`、既有/替换目录保护测试 | 已覆盖 |
| 正常完成、取消竞态、超时、重复清理回归，限定平台语义 | 启动取消、Resume/Cancel竞争、有序暂停恢复及确认重试；`TestRedSB6_ReconcileCleansUndestroyedWithoutReexec` 和创建失败后重建/重复清理 | 已覆盖 |

证据源码：[loopback_test.go](internal/sandbox/loopback_test.go)、[reconcile_test.go](internal/sandbox/reconcile_test.go)。合并提交 [98181f6](https://github.com/ggggggtm/ZoriDesk/commit/98181f6c3796479afa7307450c2d7b27099def16) 的 [CI40870981799](https://github.com/ggggggtm/ZoriDesk/actions/runs/40870981799) 已实际成功，普通/race各107条记录无跳过；本地及7项调用方回归见STATUS。本轮未改源码，不把引用证据写成新跑测试。

验收仅覆盖当前受控 Loopback/Controller：同组后代停止与直接子进程回收不等于任意逃逸进程树全部回收；跨全新后端持久恢复、恶意文件系统安全隔离、全仓E2E和旧版本回退限制保留。除非有具体新失败，不以这些范围外能力重新打开 Q10。

2026-10-29 后续授权验收：维护者要求再次审查该分支并合并。全部差异经独立复核、本轮普通/race各107条记录无跳过及7项调用方回归通过，分支CI40870069154成功；保留历史合入main，合并CI需单独核验。本次切片不再待审、不重复实现。下次只检查 Q10 尚未覆盖的验收条目，必须先给出具体缺口与证据再开发，不能机械重跑已完成修复；已有验收覆盖则记录后进入 Q11。全新Loopback后端的持久所有权恢复、恶意进程/文件系统隔离不属于当前承诺，不为这些未承诺能力无限扩展Q10。整体任务未完成完整核验前仍保持in_progress。

2026-10-29：基于已合入 Q09 的 main `c95bd60`，本轮仅推进 `codex/q10-create-cleanup`：部分创建失败的清理确认、失败状态与重试、既有路径/其他实例保护。回归先复现旧行为问题，随后实现并完成本地普通/race、7 项调用方检查与独立审查；基线现含 107 条 test/subtest 记录，无跳过。远端 CI 在推送后单独核验，未获取结果不能称通过；本分支仍需维护者审查，不自动合并。不重复取消/暂停恢复；这不是整个 Q10 的最终验收，也不承诺跨全新 Loopback 后端恢复目录所有权。

2026-10-27：维护者明确授权在原 `codex/q05-sandbox-verification` 分支提前修复取消与子进程回收、补充回归并核验 CI，不跳过测试、不合并 main。此授权解除该阻塞切片的排期限制，不表示 Q10 全部完成，也不提前启动 Q09 或其他任务。

历史首轮候选复验（已被后续方案替代）：race 基线 49 个 test/subtest 事件通过，但普通测试 `TestLoopbackPauseResumeStopsWorkload` 在快速恢复时未收到确认。该失败候选未提交/推送，当时依照连续修复失败停止规则等待维护者方向，不重复重跑直到偶然通过。完整证据见 STATUS.md。

后续维护者明确授权继续重新设计确认机制。新的验收要求不变：普通测试与 race 均通过后才推送原分支，再核验 GitHub CI，不跳过测试、不合并 main。旧信号协议的独立普通回归 20 轮中实际失败 8 轮；这是重设计前的失败证据，不作为最终实现结果。

有序管道新方案与回归已随 `335f6f5` 推送，本地普通/race 和 Linux CI 均通过；2026-10-28 经再次复核按维护者授权合入 main。此取消/同组子进程清理切片已验收，不等于整个 Q10 完成；任意逃逸进程树、生产安全隔离与 Q09 输出内存约束没有因此完成。

- 沿 context 取消到执行进程/后端清理检查链路，区分主进程退出与子进程残留。
- 检查超时、用户取消、重复 Destroy 和部分创建失败；防止清理误伤其他任务。
- 验收：对正常完成、取消竞态、超时及重复清理有回归；仅声明已验证平台的进程树语义。

### Q11：首次启动与可选运行工具解耦

**最新结论（2026-10-30）：done。**全分支21文件经主审和独立只读复核，无阻断项，按明确授权保留历史合入main。`3516dad`对应CI40996224960的Linux普通/race与macOS六项测试均成功、无跳过；合并CI单独确认。下列待审表述为历史过程，不重复执行本任务。

验收覆盖：缺少/已安装Pi与Node、显式错误配置、首次目录安全校验；禁用Pi后IPC和其他已配置后端保留原授权装配；历史Pi从当前目录过滤但journal不改写；单一已知Pi错误降级且API/Swift一致、分页不掩盖错误。未覆盖自动热恢复、任意其他CLI错误隔离、真实桌面E2E与安装/签名。

2026-10-30：实现及本地 Go 回归已完成，交付分支待审；新增 API/Swift 固定健康原因码与分页回归，Swift 测试因本机缺 XCTest 交由 macOS CI 实际验证。详细结果与限制见 STATUS；不以本地编译代替 XCTest，不自动合并，待验收进入 main 后再推进 Q12。

2026-10-29：维护者要求直接实现，基于 main `d5ab925` 建立 `codex/q11-optional-runtime`。回归先复现桌面参数、命令行解析和执行服务装配三处阻断，以及三类 Pi 元数据格式错误会连带停止 IPC 的问题。实现与验证范围见 [VERIFICATION 的 Q11 说明](VERIFICATION.md#q11可选-pi-与启动解耦)。本分支不修改 Q09/Q10，不自动合入 main；未验收合入前不推进依赖 Q11 的 Q12。

- 核对服务装配和 runtime 发现，确认 Pi/Node 是否被不必要地当成全局必需依赖。
- 单个工具缺失只影响其可用性，展示安装/配置建议；不自动安装，不偷偷切换到付费工具。
- 验收：缺失可选工具、配置错误和已安装工具三种路径有测试，其他可用后端不被阻断。

### Q12：让诊断可理解、可操作

整项验收（2026-11-02，覆盖后续历史中的in_progress/待审/下一次修复）：维护者授权再次完整review Provider分支后合main。新的独立只读review及原验收有界审计均无阻断；准确分支CI41408923302已成功，本次合并提交CI另验，若失败先修同一任务，不宣称最终通过。Q12在本次授权合入main后按以下范围标done，既有代码与测试不重复开发。

| 原定验收 | 已核对实现及回归 |
| --- | --- |
| 区分缺工具、配置、认证、超时及运行失败 | `daemonBuildFailureReason`/`daemonFailureMessage`闭集原因、Q11健康原因码；`TestRunPublishesSafeBuildFailureReason`、`TestQ11RuntimeHealthUsesClosedPiReasonSet`及`TestOpenAICompatibleConversationClassifiesSafeProviderFailures` |
| 操作建议与必要上下文 | `LocalProductStore`为Profile/Vault/权限/凭证/限流提供不同提示，保留HTTP、阶段、重试时间；`roundtableErrorMessage`未知错误固定恢复提示，四项Roundtable XCTest验证安全输出与类型化兼容 |
| 已确认日志与诊断隐私缺口关闭 | `TestRunDebugBuildFailureDoesNotDiscloseDetails`覆盖路径/授权/环境值/格式化；本次`safeConversationProviderCode`排除完整请求凭证，`TestConversationProfileRouterExcludesCredentialEchoFromPersistedDiagnostics`实际验证API、回复及两个持久出口、正常码/重试与租约清零 |
| 支持的诊断阶段进入导出，非法/敏感记录拒绝 | `LocalDiagnosticBundleExporter`原字段/结果/网关规则保留；Vault及恢复App/Daemon预览与JSON回归、非法组合和未知阶段负向测试、0600文件规则，均在28项macOS门禁内 |
| 取消与超时语义不回退 | 不修改已验收Q10；`TestRunTreatsSignalCancellationAsGracefulBoundedOutput`及Provider超时分类回归，原Sandbox普通/race各107条继续通过 |

完成边界：关闭既定诊断分类、操作建议及已证实脱敏/导出缺口，不等同全应用安全审计、任意编码/截断/其他秘密识别或真实GUI/模型E2E通过。Agent Input非Gateway segment现有拒绝契约保持，完整导出未承诺，不作为Q12必修缺口。下列旧“下一次补恢复/Provider/Vault”等是历史过程，不再触发重复开发。合并CI核验后下次直接按原队列核对Q06真实用户可见品牌，Q04随实现同步；未来分支仍不得自动合main。

当前切片（2026-11-02，优先于下方历史记录）：`fix/provider-error-credential-redaction`基于main184a68d，只修实际请求凭证回显到Provider诊断码。回归先在旧生产实现失败，随后在解码候选进入API前排除包含完整本次凭证的值，逐项继续原候选回退，无可用值则留空；正常字符串/数字码、未知但格式合法码、HTTP分类与重试不改。OpenAI兼容和Anthropic共享路径均覆盖，不持久保存凭证或改诊断字段。

实际夹具覆盖Provider→租约/Router→持久Chat API→用户回复/聊天JSON/运维JSONL，凭证不进入这些出口且租约副本清零；正常429、Retry-After18秒和安全码保留。本地启动/Provider普通与race各625条、Sandbox各107条通过无skip，原CI入口追加第六个Provider包，旧选择不删。分支须独立复核、推送后实际CI成功再交付，等待用户审查，不合main。范围不含任意编码/截断/其他秘密扫描；Agent Input仍仅支持范围待确认，不作为本切片必修项，不重复已验收的恢复/Vault/圆桌/启动日志或Q09/Q10/Q11。

最新验收（2026-11-02）：恢复诊断`2a8b0b3`完整六文件再次及独立review无阻断，分支CI41406327459成功后，按明确授权保留历史合入main；合并CI另行确认。本节后续“待审/下一次补恢复”均为历史过程，不再重复两阶段、Vault、圆桌、启动日志或Q09/Q10/Q11。Q12暂仍in_progress。

下一有界验收：隔离Git副本中用实际Provider与API接口、假HTTP及虚构请求密钥已复现：401的error.code回填该值，ProviderCode和API安全字段仍接受它；固定Error()/UserMessage并未泄露。先补此回显回归，定义未知码安全回退，至少不透传已知请求凭据；保留合法Provider/数值码、HTTP分类、retry与固定提示。证据不是线上事件，动态仅到Provider/API，GUI与日志路径是源码核对；新切片实现前补相应出口验证，不顺带全应用扫描。

Agent Input导出不列作本轮必须补完缺陷：现有规则和测试明确禁止非Gateway segment，尚未确认完整导出的支持承诺。若有需求，另定有限导出模型，不全局放开字段；不要因未承诺阶段无限延长Q12。以上本轮仅核验/记录，下一实现仍新分支、先回归、测试/独立review/实际CI后待审，不自动合main。

当前切片（2026-11-02）：`fix/recovery-diagnostic-export`基于main504c415，测试先行、一行补两个恢复阶段；预览/JSON、正常对照与21种负向记录有三项新XCTest，保留原25项共28项。本地实际Core普通/ThreadSanitizer探针通过，CLT无XCTest，正式XCTest和既有Go普通/race由CI实际执行。先核验本分支结果与审查反馈，不合main、不重复已验收修复；下方“下一次补恢复”属于本次修复前审计。Provider/AgentInput仅是待核验线索，先明确支持契约与实际复现，不能据此机械扩大白名单或宣称整项done。

最新验收与下一项（2026-11-02）：`9df31e7`全部六文件经再次完整及独立review无阻断，分支CI41383116299第二次运行成功；按维护者明确授权保留历史合入main，合并CI另行确认。Vault15阶段不再待审、不重复实现；本节后续待审/下一次补Vault属于历史记录。Q12仍in_progress。

下一有界范围：实际Core探针写入1条provider对照与4条Agent/工具恢复成功失败记录，预览及JSON只保留对照、跳过4条。先补`agent_attempt_reconcile`/`tool_recovery`两阶段的生产者→预览→JSON回归，最小补覆盖并保留未知/非法/敏感记录拒绝；不机械放开整个枚举。`recovery_operation`不是当前导出模型的保证，不顺带新增字段；Provider外部code语义仍是待核验线索。此次只核验和记录，未实现下一项；后续类型/主题分支、测试/独立review/实际CI成功后待用户审查，不自动合main。

更低优先级的Agent Input格式线索：生产者带非空segment_id，非Gateway导出规则拒绝它，且缺agent_input_admission；先明确是否应支持该类型并实际复现，不当作本次恢复两阶段修复的一部分，也不能全局放开字段。

当前切片（2026-11-02）：`fix/diagnostic-bundle-stages`先补三项XCTest，再仅给`safeStage`补15个既有Vault/租约/迁移阶段。预览/JSON保留合法事件，未知阶段、非法结果组合和敏感字段继续拒绝；已有12项导出与10项界面回归保留，合计25项逐项核验。本地实际Core探针先红后绿、Swift编译通过；CLT无XCTest，推送后须核验macOS实际XCTest与既有Linux普通/race。分支待审，不合main，Q12仍in_progress；下次先处理本切片反馈，旧启动日志/圆桌/可选工具不重复开发。下方“下一次补Vault”是本次修复前的核验记录。

最新验收（2026-11-02）：圆桌分支06bca11经再次完整及独立review无阻断，按明确授权保留历史合入main；分支CI41380833279普通/race与macOS十项无跳过通过，合并CI单独确认。本切片不再待审，不重复启动日志与圆桌脱敏。

剩余真实缺口：`LocalDiagnosticBundleExporter.safeStage`遗漏生产者已有Vault阶段。真实Swift存储写入两条合法provider_connect/vault_open事件，实际预览只保留前者、跳过Vault；下一次先补“合法Vault记录保留、未知/非法阶段仍拒绝”的预览/导出JSON回归，再作最小修复，并核对租约/迁移阶段的实际生产者覆盖。Provider error.code的语义过滤仅是待核验协议线索，不将其说成已复现泄露。Q12仍in_progress，后续类型/主题分支待审，不自动合并或直接跳下一大项。

最新切片（2026-11-02）：`fix/roundtable-error-redaction`仅将未知错误的localizedDescription改固定可操作提示，保留类型化远端code/safeMessage/stage和成功清错流程。真实Core探针先红后绿，新增四项XCTest接入原六项入口，必须由macOS CI实际执行。先核验本分支CI及审查反馈，不重复启动日志或再次开发同一界面出口；Q12仍in_progress，不宣称全应用日志已安全、不自动合并。

最新状态（2026-10-30）：启动日志切片已按维护者明确授权再次完整review并保留历史合入main；分支CI41001765215成功（启动普通/race各498条、Sandbox各107条、macOS六项，无跳过），合并CI单独确认。下列待审描述属于交付时历史状态。整项仍in_progress，下一轮直接定向复现`roundtableErrorMessage`非远端错误原文路径；先补回归，再修真实缺口，不重写已有安全分类/提示或启动脱敏，不自动合并后续分支。

2026-10-30：已盘点既有闭集错误、操作建议、结构化诊断与导出过滤，不重复Q11。分支`fix/daemon-diagnostic-redaction`仅移除builder失败时debug原始对象日志，补三种开关值、包装/Join/格式化、nil与14类构建原因回归，先红后绿；本地启动普通/race各498条、Sandbox各107条无跳过。优先完成该切片远端CI核验与待审反馈，不自动合并或标整项done。另有`LocalProductStore.roundtableErrorMessage`非远端错误原文展示路径待定向复现，不能宣称全应用日志/界面已经脱敏。

下一次维护先盘点现有诊断到API/Swift展示链路：复用Q11已交付的11类固定健康原因码、缺工具提示与分页处理，核对配置/认证/超时/失败的具体遗漏，再选择一个可验收切片。不得为了任务编号重写已满足的代码；补针对性回归、普通/race和受影响的macOS验证，通过分支CI后待审，不自动合并。

- 在已有诊断入口上区分工具缺失、模型配置、认证、超时与执行失败，不平行新造一套状态。
- 返回建议操作与必要上下文；密钥、环境变量和用户路径按风险脱敏。
- 验收：错误映射有测试；日志无凭证明文；取消和超时状态与 Q10 一致。

### Q13：Docker 后端契约

**最新结论（2026-12-07）：done。** 完整复核 `f7bcf3c..523720c` 全部 7 文件、本地重跑 `internal/sandbox` 普通/race（152 条记录无跳过）及准确分支 [CI47745369297](https://github.com/ggggggtm/ZoriDesk/actions/runs/47745369297) 成功后，按维护者明确授权保留历史合入 main（合并 CI 另行独立确认，绿灯后直接开始 Q14）。

2026-12-07 契约与可执行校验候选：确认 main `f7bcf3c` 自己的[合并CI47744519368](https://github.com/ggggggtm/ZoriDesk/actions/runs/47744519368)（`sandbox` 与 `startup-ui` 95 项 XCTest）通过后，独立创建 `feat/docker-sandbox-contract`。先写 `internal/sandbox/docker_contract_test.go` 取得真实编译 RED，再交付 [ADR-0024](docs/adr/0024-docker-sandbox-backend-contract.md) 与可执行契约/校验 [docker_contract.go](internal/sandbox/docker_contract.go)：明确 7 能力接口映射、逻辑 ID 与 `zoridesk-sb-<16hex>` 受管归属标签零接管不变量、`Pause`/`Resume` 在 `DockerCapabilities()` 中显式缺省且必须返回 `ErrCapabilityUnsupported`（禁止伪装成功或静默回退宿主机）、仓库白名单 + `@sha256` 镜像钉死、CPU/内存/PIDs/tmpfs 非零限额、非 root + 只读根 + 全降权、工作区白名单挂载防越界/防软链逃逸、默认 `none` 断网、凭证/密钥环境变量零继承拦截、复用 Q09 64 KiB `outputTail` 与 Q14 `DockerClient` 窄接口边界。本地 `verify-sandbox.sh` 普通与 race 各 **152** 条（新增 45 条契约测试/子测试）通过无跳过；本批未连接真实 Docker daemon 执行容器，待评审合入后进入 Q14。详见[验证记录](VERIFICATION.md#q13docker-容器沙箱后端契约与静态校验2026-12-07)。

- 对照现有接口设计 Create/Exec/Cancel/Destroy 的输入输出、逻辑沙箱 ID 与容器 ID 映射、并发与幂等。
- 明确镜像来源、资源限制、挂载允许范围、网络默认策略、凭证注入和输出限制。
- 用能力表明确 Pause/Resume 是否支持、语义是什么；不支持必须明确返回，不能伪装成功或静默回退到宿主机。
- 验收：包含正常/失败/回收流程、威胁边界和测试计划，方案审查完成再实现。

### Q14：Docker 最小执行闭环

**最新结论（2026-12-07）：done。** 完整复核 `22f07d4..e439d79` 全部 7 文件、本地重跑 `internal/sandbox` 普通/race（163 条记录无跳过）、本机 Colima/Docker 28.4.0 受控真容器集成测试（`-race`，1.52s 零残留）及准确分支 [CI47766272037](https://github.com/ggggggtm/ZoriDesk/actions/runs/47766272037) 成功后，按维护者明确授权保留历史合入 main `e60692c`，独立合并 [CI47770402191](https://github.com/ggggggtm/ZoriDesk/actions/runs/47770402191)（`sandbox` 3m 16s、`startup-ui` 2m 13s）已通过。

2026-12-07 最小执行闭环候选：确认 main `22f07d4` 自己的[合并CI47765051477](https://github.com/ggggggtm/ZoriDesk/actions/runs/47765051477)（`sandbox` 与 `startup-ui` 95 项 XCTest）成功后，独立创建 `feat/docker-minimal-execution`。先写 `internal/sandbox/docker_backend_test.go` 取得真实编译 RED，再实现 [docker_backend.go](internal/sandbox/docker_backend.go)（完整 7 能力 `DockerBackend`：复用 64 KiB `outputTail`、处理镜像/daemon 不可用、半途启动失败自动清理与 `Controller.Reconcile` 重试、超时返回 124 与取消清理、并发执行拒绝、外源容器零接管与零误删、`Pause`/`Resume` 返回 `ErrCapabilityUnsupported`）、[docker_cli_client.go](internal/sandbox/docker_cli_client.go)（零三方依赖、`--pull never` 与全部 Q13 安全标志直传 `docker` 参数切片）及受控真容器集成测试 [docker_integration_test.go](internal/sandbox/docker_integration_test.go)（`//go:build docker_integration`）。本地 `verify-sandbox.sh` 普通与 race 各 **163** 条（新增 11 条 `DockerBackend`/`DockerCLIClient` test/subtest）通过无跳过；本地 Colima/Docker 28.4.0（`arm64/linux`，本地缓存公开镜像 `alpine@sha256:28bd5fe8...`，未拉取网络镜像）实跑 `-tags=docker_integration -race` 1.52s 通过，验证非 root UID `65532`、只读工作区挂载、退出码 0/7、`Pause` 拒绝、超时 124、`Controller.Reconcile` 销毁及全局 `docker ps -aq` 零残留。详见[验证记录](VERIFICATION.md#q14docker-最小执行闭环与受控容器集成2026-12-07)。本批待审不合 main，审查合入后进入 Q15。

- 先做单沙箱创建、执行命令、取消和销毁，复用输出上限和错误语义。
- 处理镜像不可用、daemon 不可用、创建到一半失败、超时、重试和清理。
- 验收：fake client 单测 + 可用 Docker 环境中的受控集成测试；容器无残留；不得只凭 mock 宣称可运行。

### Q15：Docker 边界与可展示样例

**最新结论（2026-12-07）：done。** 完整复核 `e60692c..5499c33` 全部 8 文件、重跑定向 `-race` 单测与 `cmd/docker-sandbox-demo` 编译/`go vet`、保留既有本机 Colima/Docker `28.4.0` 实测（两项集成 `-race` + 文本/JSON Demo 零残留）及准确分支 [CI47772492038](https://github.com/ggggggtm/ZoriDesk/actions/runs/47772492038)（`sandbox` 3m 20s、`startup-ui` 1m 55s）成功后，按维护者明确授权保留历史合入 main `6557a52`，独立合并 [CI47796566827](https://github.com/ggggggtm/ZoriDesk/actions/runs/47796566827)（`sandbox` 3m 27s、`startup-ui` 2m 6s）已通过。

2026-12-07 边界实测与免凭据样例候选：确认 main `e60692c` 自己的[合并CI47770402191](https://github.com/ggggggtm/ZoriDesk/actions/runs/47770402191)通过后，独立创建 `feat/docker-boundary-verification`。先写 [docker_boundary_test.go](internal/sandbox/docker_boundary_test.go) 取得真实编译 RED，再实现可执行能力/隔离矩阵 [docker_boundary.go](internal/sandbox/docker_boundary.go)（显式声明 `IsVMLevelIsolation=false`、`IsProductionMultiTenant=false` 与 `Pause`/`Resume` 不支持）、真容器边界实测集成套件 [docker_boundary_integration_test.go](internal/sandbox/docker_boundary_integration_test.go)（`//go:build docker_integration`）、免凭据可运行最小样例 [cmd/docker-sandbox-demo/main.go](cmd/docker-sandbox-demo/main.go) 及指南 [DOCKER-SANDBOX-DEMO.md](docs/DOCKER-SANDBOX-DEMO.md)。本地 `verify-sandbox.sh` 普通与 race 各 **182** 条（新增 19 条边界/矩阵/挂载越界/资源限额 test/subtest）通过无跳过，调用方 `TestSandboxWire*` 与 `TestRedSB2*` 通过，`cmd/docker-sandbox-demo` 编译与 `go vet` 通过；本机 Colima/Docker 28.4.0（`arm64/linux`，cgroup v2，本地缓存公开镜像 `alpine@sha256:28bd5fe8...`）实跑 `-tags=docker_integration -race`（两项 1.53s + 1.34s）与 Demo 文本/JSON 模式全部通过，实测非 root `65532:65532`、`CapEff=0`、`NoNewPrivs=1`、只读根与 `/tmp` `noexec`、仅 `lo` 断网、cgroup v2 `memory.max=33554432`/`memory.swap.max=0`/`pids.max=32`/`cpu.max="50000 100000"`、`/tmp` 8 MiB 超限拒绝、64 KiB 输出尾截断、宿主密钥零泄漏、中途 `Cancel` 返回 `context.Canceled` 与全局 `docker ps -aq` 零残留。详见[验证记录](VERIFICATION.md#q15docker-资源边界实测与免凭据可运行样例2026-12-07)。

- 验证 CPU/内存限制、挂载越界、默认网络、凭证泄漏、非特权运行与资源回收。
- 提供无真实模型凭证的最小样例、执行步骤、预期结果和已知限制。
- 验收：测试证据和能力矩阵完整，数据来自实际测量；不宣称 VM 级或生产级隔离。

### Q16：Kubernetes 接入评估（不自动实现）

**最新结论（2026-12-07）：done。** 完整复核 `6557a52..1876201` 全部 7 份文档、确认零运行代码与零依赖改动及准确分支 [CI47798634532](https://github.com/ggggggtm/ZoriDesk/actions/runs/47798634532)（`sandbox` 2m 43s、`startup-ui` 1m 41s）成功后，按维护者明确授权保留历史合入 main（合并 CI 单独核验）。Q16 以评估文档收口，当前结论暂不实现 Kubernetes 后端，后续如需立项须另行获得维护者确认。

2026-12-07 评估文档候选：确认 main `6557a52` 自己的[合并CI47796566827](https://github.com/ggggggtm/ZoriDesk/actions/runs/47796566827)通过后，在 `docs/k8s-evaluation-and-architecture` 交付 [ADR-0025](docs/adr/0025-kubernetes-sandbox-evaluation.md) 并更新 [ADR 索引](docs/adr/README.md)。仅基于公开 Kubernetes API 与开源社区 Agent Sandbox 方案，从生命周期、调度延迟、鉴权与凭证、网络策略、日志/工作区同步及孤儿回收 6 个维度对比直接 `Job`/`Pod` 与公开 Agent Sandbox CRD，给出最小可行方案边界、环境/成本与风险表，明确结论为**当前阶段暂不投入 Kubernetes 实现**（保持本地 `DockerBackend` 为默认容器后端，满足强隔离 `RuntimeClass`/远端卸载与工作区同步前提并经维护者确认后再决定是否立项）。未连接任何集群、未使用私有/公司代码、未修改运行代码或 `go.mod`/`go.sum`。

- 对比直接 Job/Pod 与公开 Agent Sandbox 的生命周期、调度、鉴权、网络、日志和清理模型。
- 输出最小方案、成本/环境要求和风险；不连接工作集群、不使用公司代码。
- 验收：明确是否值得做及下一阶段边界，维护者确认后才能进入实现。

## 每次维护的固定检查

1. 阅读 AGENTS、STATUS、TASKS 和目标子目录规则，核实身份/分支/已有工作。
2. 选择一个任务或其小切片，写清本次验收条件，先补测试再改行为。
3. 执行与风险相称的检查，审查差异、敏感信息、许可证与兼容影响。
4. 有真实改动才提交到授权分支，保持实际作者与时间；不为了绿格拆碎已有工作或造空提交。
5. 更新状态与证据，说明未执行检查和阻碍。提交不等于合并；依赖项未验收不继续叠加。
6. 向维护者说明改了什么、为什么、验证结果、分支/提交、下一步；代码任务补充关键函数和学习要点。

## 阶段完成标准与时间预估

- 仓库规范：Q01–Q03 已交付；Q04 在代码任务中逐步补齐架构入口，不设为阻塞运行改进的独立文档阶段。
- 可展示首版：Q05–Q12 中经核验确有必要的工作完成，关键流程可重复验证，有独立改动与学习说明。此前按每周两次维护暂估 4–6 周；频率提高后按实际验收重估，不把维护次数直接换算为交付日期，环境或审查等待会顺延。
- Docker 扩展：Q13–Q15 完成并通过集成验证，额外预留 3–6 周；总计约 7–12 周是规划区间，不是自动交付承诺。
- Kubernetes 单独评估；发布版本、部署、安装依赖、付费调用及权限变更需相应授权。
