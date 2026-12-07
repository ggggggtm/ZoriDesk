# ZoriDesk 当前状态

更新日期：2026-12-07。本文只记录 ZoriDesk 的事实，不把上游验收记录当作本项目复验结果。

## 项目身份与阅读顺序

- 维护仓库：[ggggggtm/ZoriDesk](https://github.com/ggggggtm/ZoriDesk)，默认分支 main。
- 产品定位：本地优先的多 Agent 协作与执行工作台，Go 后台 + macOS SwiftUI 客户端。
- 上游基础：tttboy123/loom，初始化基线 dae84547bba0b9a429e5ad5dfd12b85505f94bc4；保留 Apache-2.0、必要版权与提交历史。
- 先读本文，再读 [TASKS.md](TASKS.md) 选择任务，按 [AGENTS.md](AGENTS.md) 执行。
- docs/CURRENT.md、PROGRESS.md、CHANGELOG.md、.loom-evidence/ 中继承的进度、工作区、版本和验收记录属于上游历史；不得用于认定 ZoriDesk 的本地目录、开发状态或发布状态。

## 当前已确认

| 事项 | 状态与证据 |
| --- | --- |
| 公开仓库初始化 | 已完成；2026-11-02通过GitHub原生操作脱离Fork网络，地址/ID、12分支SHA及320个可达提交未变，必要来源与许可保留 |
| 项目介绍 | 已发布 README，提交 510fdc956d74e533eb6b43551e1fffc3d10d24ef |
| 运行时代码 | Provider凭证回显修复dcc3aa6经再次完整及独立复核，按维护者授权保留历史合入main；Q12按下方既定有界验收关闭，不代表全应用安全审计完成 |
| 构建、测试、端到端验证 | main `6557a52` 的[合并CI47796566827](https://github.com/ggggggtm/ZoriDesk/actions/runs/47796566827)通过（`sandbox` 3m 27s 与 `startup-ui` 2m 6s 均成功）。完整签名安装、GUI/模型E2E及全仓未验证 |
| 用户可见品牌 | Q06已验收并进入main（`done`）。窗口/侧栏离屏渲染、隔离原生菜单与设置/错误文案回归均有证据；Mission卡片、读屏标签及结果页的两个固定阻塞理由已收尾。原始记录、审批、安装与服务标识不变 |
| 安装/数据隔离代码 | `02dfa07`经2026-11-24完整复核，按明确授权保留历史合入main `dc8c4c9`；新身份、私有根、后台/客户端与安装目标约束同批接通，合并CI独立通过。未安装，Q07/Q08仍未完成 |
| 安装事务代码 | `f4bf6cd`经2026-12-06完整复核并按授权合入main `e486e58`，独立合并[CI47646699632](https://github.com/ggggggtm/ZoriDesk/actions/runs/47646699632)通过；未执行真实签名安装，Q07/Q08仍未完成 |
| 卸载与服务注销代码 | `6df10b2`经2026-12-07完整复核并按授权合入main `d259508`，独立合并[CI47741901862](https://github.com/ggggggtm/ZoriDesk/actions/runs/47741901862)通过；未执行真实签名安装或系统服务实测，Q07仍未整项完成 |
| 显式设置迁移代码 | `90acaea`经2026-12-07完整复核并按授权合入main `f7bcf3c`，独立合并[CI47744519368](https://github.com/ggggggtm/ZoriDesk/actions/runs/47744519368)通过；Q07/Q08按有界夹具契约范围收口为`done`（真实签名安装、系统`SMAppService`、GUI向导及真实旧数据仍为未覆盖边界） |
| 本地开发与提交环境 | 已建立独立 checkout；SSH 认证到正确所有者，仓库级个人提交身份已配置；Q00 记录已真实推送并核对远端 SHA |
| Docker / Kubernetes 后端 | Q13契约（`22f07d4`）、Q14最小执行闭环（`e60692c`）与Q15边界实测及免凭据样例（`6557a52`，合并[CI47796566827](https://github.com/ggggggtm/ZoriDesk/actions/runs/47796566827)通过；离线普通/race各182条无跳过 + Colima/Docker 28.4.0实测与Demo零残留）均已`done`；Q16 Kubernetes评估文档（[ADR-0025](docs/adr/0025-kubernetes-sandbox-evaluation.md)，结论：当前暂不实现）与Q04完整架构用户路径指南（[ZORIDESK-ARCHITECTURE-GUIDE.md](docs/ZORIDESK-ARCHITECTURE-GUIDE.md)）已在`docs/k8s-evaluation-and-architecture`交付待审 |
| 发布版本 | 尚未发布 ZoriDesk 版本 |

## 能力边界

继承的代码包含 macOS 工作台、Go 服务、Harness 适配、任务治理、本地事件记录、凭证管理和沙箱接口。源码存在不等于当前环境可用；逐项运行结果应追加到下面的验证记录。

当前 Loopback 使用宿主机进程，不能作为运行任意不可信代码的安全隔离。容器后端也不能仅凭使用 Docker 就宣称生产级强隔离。

不要把改名、导入源码或上游测试结果描述为本项目独立实现。独立成果由真实差异、测试证据和提交记录共同证明。

## 下一步

1. Q00、Q03 经复核并按维护者明确授权合入 main，状态 done；不重复初始化或创建模板。此授权仅针对这两个任务，不改变以后定时维护的分支审查规则。
2. Q00–Q03、Q05–Q15共15/17项均已`done`（main `6557a52` 合并[CI47796566827](https://github.com/ggggggtm/ZoriDesk/actions/runs/47796566827)已绿灯）；最后两项**Q16 Kubernetes接入评估（不自动实现）**与**Q04完整用户路径与源码架构导航收口**已在`docs/k8s-evaluation-and-architecture`交付待审（不自动合main），核验分支CI并经维护者确认合入后即可完成本轮 17 项主路线收口。
3. Q04 随代码和测试同步补充真实路径与关键函数；原有验收、安全边界和分支审查规则保持不变。
4. 执行前检查实际分支、未提交改动和待审查工作；有未完成任务先收尾，不机械开始新任务。

## 验证记录

| 日期 | 范围 | 结果 | 未覆盖 |
| --- | --- | --- | --- |
| 2026-10-13 | 仓库与 README 初始化 | GitHub 页面可见，README 提交如上 | 构建、单元测试、真实模型调用、安装、端到端运行 |
| 2026-10-13 | Q00 开发与提交通路 | 独立 checkout、正确 SSH 身份、仓库级提交身份、推送 dry-run；最小 Go 接口测试及 Swift 清单解析通过 | 完整 Go 包测试受依赖缓存阻塞；未执行应用构建、安装、真实模型 E2E 或 Docker 容器启动 |
| 2026-10-13 | Q00 授权后依赖补齐与复验 | 锁定公开 Go 依赖下载及校验成功；sandbox 包 11 项现有测试通过；go.mod/go.sum 哈希不变 | 未执行全仓测试、race 检查、应用构建、安装或真实模型 E2E；单包通过不等于后续可靠性任务已完成 |

后续每次记录：任务 ID、基准提交、改动分支/提交链接、环境、实际检查命令、通过/失败/跳过、未覆盖范围及原因。只记录完成的检查，不补写未执行的结果；无需为重复且无变化的检查制造提交。

## Q00 环境核验：2026-10-13

基准提交：`47a0717e57ca9704dbe37ca76e154c30d1e6c81c`。核验分支：[codex/q00-environment-check](https://github.com/ggggggtm/ZoriDesk/tree/codex/q00-environment-check)。本地绝对路径仅保存在私有调度配置，不公开到仓库。

| 检查 | 结果与限制 |
| --- | --- |
| 操作系统 | macOS 15.6.1 / arm64 |
| Git | 2.50.1；从本仓库建立独立副本，初始工作树干净；检查时无开放 PR |
| 身份与远端 | `origin` 为 `git@github.com:ggggggtm/ZoriDesk.git`；SSH 明确认证为 ggggggtm；仅设置仓库级个人姓名/邮箱，没有修改全局身份或凭据 |
| 推送预检查 | `git push --dry-run origin HEAD:refs/heads/codex/q00-environment-check` 通过；dry-run 本身不等于真实推送，需在记录提交后核对远端分支 SHA |
| 真实推送 | Q00 初始提交 `1ee63aa4309fb16ddc4a45e418f2a9dc27828990`、补齐依赖记录 `0e9257b302714bb47d24d13c97f18630fc2dfbdf` 已推送同名分支，远端 SHA 已核对；初次推送时未合并，后续授权审查与合并见下文 |
| Go | 已安装 1.26.2；go.mod 声明 1.25.5，未下载新工具链 |
| Swift | 6.2.4；包要求 tools 6.0、macOS 14，清单解析通过；不等于整个应用可编译 |
| Xcode | 当前选择 Command Line Tools，`xcodebuild -version` 不可用；现有构建脚本使用 SwiftPM，不能据此断言一定需要完整 Xcode，也不能宣称应用构建已通过 |
| Node / npm | 20.20.2 / 10.8.2；来自用户版本管理器，后台任务需确认 PATH，不能假定服务进程继承相同环境 |
| Pi / gh | 核验时 PATH 未找到；不能据此断言整台机器未安装。Git 已有 SSH 通路，不依赖 gh；Pi 是否为特定功能必需留待 Q11 核验 |
| Docker | CLI 28.3.3、服务端 28.4.0，当前 Colima context 可连接；只查询状态，未拉取镜像或创建容器 |

实际执行的最小检查：

```sh
# 仓库根目录；禁用下载，只用现有工具链与缓存。
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -mod=readonly ./internal/sandbox -run '^TestRedSB1_SevenOpsRecorded$' -count=1
# 结果：setup failed，缺少 modernc.org/sqlite v1.35.0 缓存；没有执行到目标测试。

GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -mod=readonly internal/sandbox/backend.go internal/sandbox/backend_test.go -run '^TestRedSB1_SevenOpsRecorded$' -count=1
# 结果：通过。仅为这两个文件的接口冒烟测试，不覆盖 sandbox 包其他代码。

swift package --package-path apps/macos dump-package
# 结果：通过。仅验证包清单可解析，不是应用构建或 UI 测试。
```

### 授权后的依赖补齐与包级复验

2026-10-13 获准下载 go.mod/go.sum 锁定的公开 Go 依赖；不升级版本、不安装其他工具、不调用模型。以下命令均在仓库根目录执行：

```sh
GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOPROXY=https://proxy.golang.org,direct GOSUMDB=sum.golang.org go mod download
# 成功；保持现有本地工具链，启用公开校验服务。

GOPROXY=off GOTOOLCHAIN=local go mod verify
# all modules verified

GOPROXY=off GOTOOLCHAIN=local go test -mod=readonly ./internal/sandbox -count=1 -timeout=90s -v
# PASS：11 项现有测试，无跳过；包括接口、Loopback 执行/取消/清理及基于 SQLite 的状态记录与重建。

git diff --exit-code -- go.mod go.sum
# 无差异；下载前后 SHA-256 也一致。
```

- go.mod SHA-256：`c6705b2b06382d4461bb2c17116336033350d18a02f617efa67a88162a0ec09e`
- go.sum SHA-256：`cd0727970dad12df40a570b1332f05d8cadde2cdaaffbfe5e4dc88db5d20d7af`

此前缺失 SQLite 缓存的阻碍已解除。后续 Q05 仍需建立更广的验证基线；这次没有执行全仓测试、race 检查或应用构建，也不代表 Q09/Q10 的边界场景已经覆盖。本轮只补齐 Go 依赖和记录实际验证，没有安装额外工具、启动应用、消耗模型额度或修改运行代码。不要通过删除测试、伪造成功或关闭既有安全钩子绕过后续阻碍。

## Q03 贡献流程与模板：2026-10-13

基准：`47a0717e57ca9704dbe37ca76e154c30d1e6c81c`（main）。原始分支：[codex/q03-contribution-guide](https://github.com/ggggggtm/ZoriDesk/tree/codex/q03-contribution-guide)，提交 [b871df3](https://github.com/ggggggtm/ZoriDesk/commit/b871df3c084f4562f2edc880f20b076296f2fbc9)。最初独立开发，未叠加 Q00；后经授权审查合入 main，状态 `done`。

- 新增贡献指南、缺陷/功能请求模板、PR 模板和 README 导航，明确复现、验证、兼容、脱敏与本仓库目标。
- 公共 GitHub API 只读核验：Issues 和 Discussions 未启用，无开放 PR。模板作为源码交付；需合入默认分支且启用相应功能后才能验证网页呈现。本轮未开启功能、创建 PR 或修改权限。
- 静态检查通过：Ruby `YAML.safe_load` 解析两份 Issue 模板并校验 name/about/title；Node 检查 7 份 Markdown、20 个相对文件链接、必需栏目与代码围栏，并做限定敏感模式扫描；`git diff --cached --check` 检查完整暂存差异。另人工复核目标仓库、来源及权限边界；模式扫描不是完整安全审计。本轮不修改运行代码，不重复执行应用构建或真实模型测试。
- Q03 首次交付引用 Q00 提交 [0e9257b](https://github.com/ggggggtm/ZoriDesk/commit/0e9257b302714bb47d24d13c97f18630fc2dfbdf) 的 11 项测试证据，当时未重跑；随后授权合并审查确实重新执行，见下节。保留这一区别，避免把引用证据当成本轮测试。
- 合并保留了 Q00 环境与失败/复验记录、Q03 模板交付记录；没有整份覆盖任一分支。网页模板交互未验证，Issues 仍不自动启用，也没有 CI 运行证据。

## Q00 / Q03 授权合并审查：2026-10-13

维护者明确要求重新 review，确认无问题后合并 main。审查范围为 Q00 的 `1ee63aa`、`0e9257b` 与 Q03 的 `b871df3`，不含后续功能开发。

- 重新核对专用 checkout、干净工作树、origin、个人提交身份和 SSH 所有者；仅使用已验证的 Git 通道，不使用其他账号的连接器写入。
- 使用上述离线命令重新执行 `go mod verify`、sandbox 包测试及 Swift 清单解析：全部通过，11 项测试无跳过；go.mod/go.sum SHA-256 与原记录一致，没有下载、升级或修改运行代码。
- 再次检查两份 Issue 模板 YAML、贡献/反馈/审查栏目、文档链接和完整差异；修正“PATH 未找到等于未安装”的不准确措辞及 README 已过期的验证状态。
- 解决 STATUS.md 的合并冲突，保留两分支全部有效证据；Q00、Q03 按本次授权合入 main 后完成。Q05 仅解除前置依赖，未执行其任务。
- 未覆盖：全仓测试、race、应用构建/安装、真实模型 E2E、网页模板交互；Q00/Q03 的完成不代表这些能力已通过。

## Q05 首个验证切片：2026-10-24

基准：main `b582039c51e8a145802f1295ac2704b10b38abf4`。分支：[codex/q05-sandbox-verification](https://github.com/ggggggtm/ZoriDesk/tree/codex/q05-sandbox-verification)。此处日期是实际执行日期，不回填计划触发日期。

- 新增 `scripts/verify-sandbox.sh`、`internal/testreport` 与只读权限的最小 GitHub Actions 工作流；同步 [VERIFICATION.md](VERIFICATION.md) 解释输入、执行顺序、失败路径和覆盖边界。没有修改 sandbox 的运行逻辑、依赖锁文件或继承的上游历史。
- 先新增结果校验回归，实际获得 `undefined: validate` 编译失败，再实现校验器。22 个表驱动子用例覆盖成功、多包、并行事件、skip/fail、无测试、缺包、未结束测试、重复事件和损坏 JSON；输出中的 SKIP 文字不冒充结构化 skip 事件。
- 本地 macOS/arm64、Go 1.26.2：`bash scripts/verify-sandbox.sh` 与 `bash scripts/verify-sandbox.sh --race` 均通过；目标格式检查、`go mod verify`、sandbox 包编译、两包 vet 通过。每轮共 34 个成功 test/subtest 事件，具体为 sandbox 11 个顶层测试 + 校验器 1 个顶层测试及 22 个子测试；无跳过，不把子测试计数称为 34 个顶层测试。
- `bash -n`、不支持参数返回退出码 2、工作流 YAML 解析/权限检查、`git diff --check` 与 go.mod/go.sum 无变化检查通过。整个验证入口离线使用缓存，未下载工具/依赖、调用模型、启动应用或安装服务。
- 工作流使用固定 checkout SHA，runner 现有 Go、锁定公开依赖和相同 race 入口。尚无本切片的 GitHub CI 成功证据，不自动开启 Actions，不称 CI 已通过；推送后单独核验运行结果。
- Q05 仍 `in_progress`，本切片供审查；Q04 仅补验证路径，完整架构未完成。未运行全仓测试、Swift 应用构建、真实模型 E2E 或 Docker。Q09 等待 Q05 验收合入，不因本地测试通过提前执行。

## Q05 CI 工具链修复：2026-10-27

- 已确认 [首次运行 40056339209](https://github.com/ggggggtm/ZoriDesk/actions/runs/40056339209) 在依赖下载阶段失败：runner 的 Go 1.24.13 低于 go.mod 要求的 1.25.5，且 `GOTOOLCHAIN=local` 禁止隐式升级；race 步骤被跳过，不是测试通过或业务断言失败。
- 用户明确授权 GitHub CI 下载对应 Go 工具链。原分支补上固定 SHA 的 `actions/setup-go`，先从 go.mod 准备 Go，再下载锁定依赖；不改本机工具链、依赖版本、权限或测试覆盖。
- 修复提交 `129da7910e3189a7fc76526504ad89bfc2a6ee0e` 已推送原分支；配置顺序、固定 SHA、只读权限检查及本地 race 基线通过，依赖锁文件未变。
- [运行 40497053197](https://github.com/ggggggtm/ZoriDesk/actions/runs/40497053197) 已在 Linux/amd64 成功下载并使用 Go 1.25.5，依赖下载成功，实际执行了 race 基线；最终仍失败，不能标 CI 通过。唯一失败用例为 `TestLoopbackCancelTerminatesLongCommand`：`loopback_test.go:98: cancel did not terminate the command`，5 秒内未收到取消后的执行结果。
- 源码核验：`Exec` 使用 `sh -c` 并收集输出，`Cancel` 只对主进程调用 `Process.Kill`。未清理子进程及其继承的管道是与日志一致的原因推断，尚未逐进程观测；测试自身还以固定 300ms 等待进程启动，后续需排除启动竞态。不能用放宽超时或跳过测试掩盖问题。
- 此次工具链提交没有改进程运行逻辑；随后维护者明确授权在原分支提前修复取消/子进程回收，并要求真实 CI 通过、不跳过测试、不合并 main。后续记录见下节；全仓、Swift 应用与真实 E2E 仍未验证。

## Q05 阻塞修复首轮记录：取消与同组子进程清理（2026-10-27）

维护者明确授权提前修复本切片，原分支继续开发，不合并 main。以下记录被后续有序管道方案替代的失败候选，保留失败证据而非当前完成声明。修复前先将取消测试改为等待真实子进程就绪、启动长于断言期限的复合命令；旧实现本地也复现“取消后仍未返回”，排除了只等待固定 300ms 的不确定性。

- `LoopbackBackend.Exec` 使用独立进程组和监督 shell。取消由仍存活的监督进程终止自身进程组，Go 只操作已持有的进程句柄，不用可能已复用的组编号清理。正常结束也清理遗留后台进程，并保留子命令退出码；清理异常不能伪装成功。
- 暂停/恢复尝试通过确认管道处理“恢复信号先到、随后才暂停”的竞态，但最终复验仍有间歇失败，不能认定问题已解决。同实例并发执行拒绝覆盖归属，`Destroy` 等待执行清理后移除目录，上下文取消不等待启动阶段持有的全局锁。
- 新增受控子进程就绪/状态检查，覆盖显式取消、context 取消/超时、暂停后取消、正常退出 0/7 的后台进程清理、重复取消/销毁、实例间隔离、启动取消、连续暂停恢复和恢复后退出码。没有新增 skip、降低 CI 检查要求或修改依赖锁文件。
- 独立审查发现并修正初版的暂停回归、清理状态校验遗漏；额外只读分析确认信号竞态及确认协议。最终本地检查与远端结果在下列记录中区分，不将本地成功当成 CI 成功。
- 本地 macOS/arm64、Go 1.26.2：最终 `bash scripts/verify-sandbox.sh --race` 通过，49 个 test/subtest 事件、无跳过；加入最后一个退出码测试前，Loopback race 回归连续 10 轮通过。调用方影响检查 `TestSandboxWire*` 3 项、`TestRedSB2*` 4 项通过，均无跳过。
- **最终普通测试失败**：`GOPROXY=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly go test ./internal/sandbox ./internal/testreport -count=1 -timeout=90s` 在 `TestLoopbackPauseResumeStopsWorkload` 的快速暂停/恢复循环失败，`loopback_test.go:402: loopback: supervisor did not acknowledge resume`；sandbox 包失败，testreport 包通过。race 成功不能覆盖此反例。
- 按开发流程的连续修复失败停止规则，保留本地候选和证据、请求维护者决定下一步；不跳过测试、不提交或推送失败实现。本轮没有触发新 CI，远端仍为 `d9da3dc`，Q05/Q10 未验收，Q09 不开展。源码路径和候选机制见 [VERIFICATION.md](VERIFICATION.md#本次取消修复从执行到清理)。

边界：Loopback 仍为可信测试命令的宿主机执行后端；主动逃离进程组不在保证内。直接子进程由 Go 等待，孤儿后代的僵尸回收由操作系统负责；“不再运行”不等于已由 Go 回收全部后代。启动取消循环是竞态回归，不宣称精确覆盖启动中的每一条调度路径。未验证全仓、Swift 应用、真实模型 E2E 或 Docker；运行期输出内存约束仍属于 Q09。

## Q05 确认协议重设计：2026-10-27

维护者在首轮停止后明确允许继续重设计、补回归、通过普通/race 后推送原分支，再验证真实 CI；仍不合并 main。基准仍为 `d9da3dc`，没有改写远端历史。

- 原信号确认方案的普通重复回归 20 轮实际失败 8 轮。静态分析发现：确认发在 `USR1` 处理器内部，下一次请求可能先于处理器退出；普通信号不是可靠请求队列。此处不声称已通过系统信号跟踪证明某个 shell 的具体丢信号位置。
- 删除重复 `USR1` 控制，改为监督进程主循环读取 `pause <序号>` 与包装进程发出的 `exit <退出码>`；完整短记录通过同一管道排队。恢复后返回 `resumed <序号>`，只有匹配当前待确认编号才能完成；错误/未来编号拒绝，旧编号不能确认新请求。恢复中断保留待确认状态以便重试。
- 实际用户命令关闭全部控制描述符。取消仍通过存活监督进程自清理所属进程组，不在 Go 父进程中用旧 PGID 发信号；子命令正常退出码仍保留。源码、协议和限制见 [VERIFICATION.md](VERIFICATION.md#本次取消修复从执行到清理)。
- 新增协议格式/序号校验、一次排入两条暂停消息并验证确认顺序、恢复失败后重试，以及暂停期间取消/超时和恢复取消并发的回归；保留原失败测试，没有放宽确认时限或跳过断言。
- 本地最终普通/race 基线均通过，每轮 55 个 test/subtest 成功事件、无跳过；包含格式、依赖校验、编译及 vet。Loopback 全部回归普通模式连续 20 轮通过、race 连续 10 轮通过；后补三种取消交错场景后，完整取消用例另连续 10 轮普通测试通过，源码未再变更。调用方 `TestSandboxWire*` 3 项及 `TestRedSB2*` 4 项通过。
- CI 增加普通基线步骤，保留 race、结构化零跳过校验、固定工具版本、只读权限和依赖锁不变检查。工作流 YAML/步骤检查及 `git diff --check` 通过，go.mod/go.sum 未变。本机不安装工具、不调用模型或启动真实服务。
- 独立只读审查未发现当前协议的阻断问题。修复已提交并推送原分支：[335f6f5](https://github.com/ggggggtm/ZoriDesk/commit/335f6f54562302927f39a6fab80fab0d90b9e6a6)。远端 SHA 与本地一致；main 仍为 `b582039c51e8a145802f1295ac2704b10b38abf4`，没有合并。
- **实际 CI 成功**：[运行 40511027334](https://github.com/ggggggtm/ZoriDesk/actions/runs/40511027334)，作业 `122212667649`，Linux/amd64、Go 1.25.5，总时长 1m21s。已查看成功状态和完整日志：普通模式、race 模式各输出 `Verified 55 passing test/subtest records across 2 packages; no skips.`，依赖锁检查通过。不是仅确认工具链安装成功。
- Q05 本切片状态 `review`，未合入 main 不记 done；Q10 只交付本次授权的取消/清理切片，其余验收仍待后续。Q09 等待 Q05 经用户审查合入，不自动推进。此后的纯状态文档提交会触发新 CI，其对应状态必须另外核验，不能借用上述代码提交结果。

## Q05 授权合并复核：2026-10-28

维护者明确要求再次 review，无阻断问题后合并 main。复核目标为分支最新提交 `0b9e1ffa6afb99ce0a9c514544b84aece4fa354b`，main 基准为 `b582039c51e8a145802f1295ac2704b10b38abf4`；以保留原提交历史的合并交付，本节取代前文历史记录中的待审状态。

- 完整检查 10 个变更文件，并经独立只读审查，未发现阻断合并的问题。合并附带修改仅为本文、TASKS 与 VERIFICATION 的验收状态；运行代码、测试与 CI 保持已审查分支版本。
- 本轮本地重新执行普通及 race 验证入口：各 55 个成功 test/subtest 事件、无跳过，格式、依赖校验、编译与 vet 通过。调用方 `TestSandboxWire*` 3 项及 `TestRedSB2*` 4 项回归通过；完整差异空白检查通过。
- 最新分支 HEAD 的实际 [CI 40511384968](https://github.com/ggggggtm/ZoriDesk/actions/runs/40511384968) 成功；普通与 race 各 55 个事件、无跳过。合并提交会另触发 [main 的 CI](https://github.com/ggggggtm/ZoriDesk/actions?query=branch%3Amain)，不能拿分支结果冒充合并提交结果。
- CI 存在 Node.js 20 action 运行时弃用及 ubuntu-latest 镜像迁移提醒，当前运行成功；作为后续兼容性维护事项，不在本次合并中未经验证升级工具。
- Q05 完成范围仅为可重复的 sandbox/testreport 基线与最小 CI。全仓、Swift 应用构建、真实模型 E2E、Docker、运行期输出限制仍未完成；Loopback 仍不是不可信代码安全隔离边界。

## Q09：运行期输出有界化（2026-10-28）

基准为 main `8f1935a5df2968997455ca3934d887f1b03c4933`，原分支 `codex/q09-bounded-output`，提交 `b40a0fe45aaba224d782cf01ead8f9ca97fb6b32`。仅修改 Loopback 输出收集及对应测试/说明，保留退出、取消、暂停恢复协议和接口。首次交付仅推送分支；随后维护者明确授权复核并合并，见下文。

- 原问题：`Exec` 使用 `bytes.Buffer` 收集全部 stdout/stderr，`digestBytes` 只在结束后取最后 64 KiB；摘要输入有上限，不代表运行时缓存有上限。
- 实现：固定数组环形缓冲 `outputTail`，写入覆盖最旧字节，始终返回完整写入长度并继续排空管道；最后按时间顺序计算尾部摘要。不缓存完整日志、不改变摘要范围或 journal schema，也不把溢出当作命令失败。
- 回归先得到 `undefined: outputTail` 编译失败，再实现；包含空/小/边界/超限输出、多种分块与绕回、写入零分配、并发写入/取摘要、真实 stdout/stderr 并发输出及退出码 7，另补大量输出后取消和真实 Loopback + 临时 journal 重放。
- 本地普通/race 验证入口各通过 91 个 test/subtest 成功事件、无跳过，包含格式、依赖校验、编译、vet；新输出相关回归连续 5 轮通过。另已执行 `TestSandboxWire*` 3 项与 `TestRedSB2*` 4 项门控/调用方回归，不把它们当作真实 Loopback 端到端路由验证。依赖锁文件不变。
- 完整候选差异经独立只读复核，无阻断问题。[分支 CI 40646252693](https://github.com/ggggggtm/ZoriDesk/actions/runs/40646252693) 实际成功，完整日志中普通/race 各 91 个事件通过、无跳过，不以本地结果代替远端验证。
- 边界：每次 Exec 的输出载荷缓冲固定 64 KiB，不等于整个进程 RSS、子进程内存或总 CPU 时间被限制；原始输出未对外返回。产品默认执行器与其他适配器不在本切片范围。全仓/Swift/真实模型 E2E/Docker 未验证。

### Q09 授权合并复核：2026-10-28

- 再次检查上述分支的全部 6 个文件，并经独立只读审查，未发现阻断问题；本轮重新执行普通/race 基线，各 91 条测试记录通过、无跳过，7 项门控/调用方回归通过，差异空白检查通过。
- 按维护者本次明确授权保留历史合并到 main，Q09 的 Loopback 有界输出切片状态 done。合并附带修改仅为 STATUS/TASKS/VERIFICATION 验收状态及覆盖说明，不改变已验证的代码、测试或工作流。
- 合并提交需另行检查 [main CI](https://github.com/ggggggtm/ZoriDesk/actions?query=branch%3Amain)，不能用分支通过替代。后续按既定随机间隔 1～2 天的调度核验 Q10 余项；本轮不顺带开发、不扩大自动合并权限。

## Q10 创建失败与清理重试：2026-10-29

基准 main `c95bd601bdcdb916032187d0e92bb5e7804b0b6b`；开发分支 `codex/q10-create-cleanup`。本轮不重复已验收的取消、同组子进程回收、暂停恢复和有界输出。

- 回归先行，已在临时目录和 fake backend 中复现：创建失败时未调用后端清理便记录 Destroyed，重建后跳过残留资源；同代 Create 重放再次触达后端；Loopback 接管已存在目录/符号链接，后续 Destroy 会删除未拥有的路径。
- 已实现：只有确认清理成功才写 Destroyed；用新增 SandboxCreateFailed 事实及两个投影中的 sticky 标记阻止失败实例继续执行，保留原始错误和清理重试入口；只清理请求推导的可信实例 ID，绝不跟随后端错误返回的其他实例 ID。Loopback 原子分配目录，拒绝接管既有路径；初始化全部完成才 ready，清理失败保留归属，文件身份不符时拒绝删除。
- 本地 macOS/arm64 Go 1.26.2：定向回归通过；最终 `bash scripts/verify-sandbox.sh && bash scripts/verify-sandbox.sh --race` 成功，无跳过，新增用例后基线含 107 条 test/subtest 记录；覆盖既有路径、目录被替换、部分初始化、清理失败重试、其他实例保护、journal 记录失败、重建和 sticky fence。另 7 项门控/调用方回归通过；格式、依赖校验、编译、vet、差异检查通过。go.mod/go.sum 与工作流未改，没有本地下载、安装或真实模型调用。
- 候选经独立只读审查，并按反馈补充目录被替换时的身份保护回归与旧版本回退限制。远端 CI 需推送后单独核验，不能以本地通过替代；本提交不宣称尚未发生的远端结果。当前不表示 Q10 全部完成，也不改变 main；真实应用、Docker、跨全新 Loopback 后端的目录所有权恢复不在本切片内。

### Q10 切片授权合并复核：2026-10-29

- 维护者明确要求再次 review `codex/q10-create-cleanup` 并在无阻断问题时合入 main。重新检查 `c95bd60..44f37c6` 全部 8 文件，经独立只读审查未发现阻断问题；没有再次修改运行逻辑。
- 本轮重新执行普通/race 验证入口，各 107 条 test/subtest 记录通过且无跳过，7 项门控/调用方回归通过；依赖锁文件和工作流未变。[分支 CI 40870069154](https://github.com/ggggggtm/ZoriDesk/actions/runs/40870069154) 已实际成功。
- 保留分支历史合并到 main，合并附带变更仅为 STATUS/TASKS/VERIFICATION 的验收状态和后续去重说明。创建失败/清理重试切片验收完成，不等于整个 Q10 或完整应用已完成；旧版本回退及跨新后端所有权恢复等限制继续有效。
- 合并提交须另行核验 [main CI](https://github.com/ggggggtm/ZoriDesk/actions?query=branch%3Amain)，不以分支成功替代。此次授权只针对该分支，后续定时维护仍不得自动合并；不在本轮顺带执行下一任务。

### Q10 整项验收关闭：2026-10-29

- 按维护者“已覆盖就标记完成、下轮直接 Q11”的明确要求，对照原定三条验收逐项核对 main `98181f6` 的代码和回归，另经独立只读复核，确认没有原定范围内尚缺的必做项。完成矩阵见 TASKS.md 的 Q10 开头，状态更新为 done。
- [main CI 40870981799](https://github.com/ggggggtm/ZoriDesk/actions/runs/40870981799) 已读取成功状态及普通/race各107条记录无跳过的日志；本次只更新验收状态和后续队列，引用同一未变化源码的已确认结果，没有再次运行测试或修改运行代码。
- done 仅指现有 Loopback/Controller 的取消、超时、同组回收、重复清理与部分失败可靠性。跨全新后端持久恢复、恶意进程/文件系统隔离、完整应用 E2E 和旧版本回退限制仍然保留，不作为重复开发或无限延长 Q10 的理由。

## Q11 可选运行工具与启动解耦：2026-10-30

基准 main `d5ab925`，分支 [codex/q11-optional-runtime](https://github.com/ggggggtm/ZoriDesk/tree/codex/q11-optional-runtime)。本轮仅实现已核实的 Pi/Node 启动耦合，不重复 Q09/Q10。

- 桌面自动探测缺少 Pi/Node 时生成明确的 `--disable-pi`，输出固定修复建议；保留真实状态库、锁、IPC 和其他已配置后端的原授权装配。不伪造 Pi 身份、不自动安装或切换模型；显式矛盾配置、共享存储异常仍拒绝。
- 禁用 Pi 时从当前可选目录过滤历史 Pi，保留 journal；已知的单一 Pi 元数据错误降级为固定健康原因码，混合/未知/公共系统错误仍失败。API 与 Swift 状态判断同步，分页不能掩盖 Pi 异常。
- 回归先复现入口/参数/服务装配阻断、元数据错误连带停止 IPC、健康原因码拒绝与命令/错误不匹配问题，再修复。普通/race 启动验证各 **447** 条 test/subtest 记录、原 Sandbox 各 **107** 条记录通过，无跳过；格式、依赖校验、目标包编译与 vet 通过，依赖锁未变。
- 本机 macOS/arm64、Go 1.26.2、Swift 6.2.4。`swift build --package-path apps/macos --disable-automatic-resolution --jobs 2` 已通过；为解除既有编译器类型推断瓶颈，等价拆分一处长视图表达式，没有改布局或修饰顺序。本机 `swift test` 因 Command Line Tools 缺少 XCTest 未执行到测试，不能记通过；新增独立 macOS CI 执行 6 项状态/分页回归，禁止空选或跳过。
- 本提交尚不宣称远端 CI 成功，推送后必须读取对应 SHA 的 Linux 普通/race 与 macOS XCTest 结果。未合入 main，Q11 不记 done；安装、签名、桌面操作、真实模型 E2E、自动热恢复及全仓 Go 测试不在已验证范围。

### Q11 首轮 CI 与跨平台测试修正

- 首次提交 `f980af5` 的 [CI 40995171382](https://github.com/ggggggtm/ZoriDesk/actions/runs/40995171382)：macOS/arm64、Swift 6.1.2 实际完成 6 项 XCTest，零失败、无跳过；Linux 的 Sandbox 普通/race各107条通过，但启动普通测试失败，后续启动 race 未执行，整体不能称成功。
- 唯一远端失败为 `TestPiLocalRuntimeProbeFactoryCarriesCatalogThroughRealParser`。继承的测试夹具通过 `$(BSD stat || GNU stat)` 读取权限，GNU 的失败尝试仍可输出文件系统信息，与后备输出混合。改为分支独立赋值，保留 700/600 精确权限、真实进程与目录清理断言；生产 runner 未改。把另两项使用同一夹具的元数据/目录测试加入验证集合，没有排除失败项。
- 本地重跑另一次触发新畸形输出用例的 1 秒进程超时，而单独原预算连续10轮通过；不能只凭结果认定 CPU 负载是唯一原因。此用例验证解析错误而非一秒性能，改用现有同类 IPC 测试的10秒预算、15秒观察窗口，任何其他非空原因立即失败，仍精确要求 `observer_version_output`。修改后普通、race各连续10轮通过；没有修改生产超时或现有超时用例。
- 修正后本地完整启动入口普通/race各 **449** 条记录通过、无跳过；范围扩充了上述两项真实夹具回归。增量经独立只读复核，无阻断项。最新提交 CI 推送后单独核验，不以首次 macOS 成功代表后续提交成功；Q11 保持待审分支，不合并 main。

### Q11 授权合并复核：2026-10-30

- 按维护者明确授权，重新审查 `d5ab925..3516dad` 全部21文件，另经独立只读复核，未发现阻断问题。重点核对禁用Pi的装配/目录/执行边界、已知错误降级与未知错误拒绝、API/Swift原因码一致性、测试夹具和CI入口。
- 最新分支 [3516dad](https://github.com/ggggggtm/ZoriDesk/commit/3516dad567043462e2b6189207fc6859f309c1f6) 的 [CI40996224960](https://github.com/ggggggtm/ZoriDesk/actions/runs/40996224960) 已实际成功：Linux Sandbox普通/race各107条、启动普通/race各449条记录，macOS六项XCTest通过，无跳过。此次引用同一未变化源码的已验证结果，没有冒充新跑本地测试。
- 保留两个开发提交的历史合入main；合并附带变化仅为STATUS/TASKS/VERIFICATION验收与去重说明。合并提交需单独检查 [main CI](https://github.com/ggggggtm/ZoriDesk/actions?query=branch%3Amain)，不能用分支成功替代。若失败先修本任务，不推进Q12。
- Q11既定范围验收完成；历史记录中的“待审/最新CI待核验”描述的是当时状态，不覆盖本节。自动热恢复、其他CLI任意错误隔离、完整桌面E2E、安装/签名及全仓Go测试未纳入本次完成声明。
- 下一任务Q12只补具体诊断与脱敏缺口，复用本次11类健康原因码、分页处理和缺工具提示，不重复Q09/Q10/Q11。未来合并仍需单独授权。

## 分支命名规范授权合并：2026-10-30

- 维护者授权复核并合并 `chore/branch-naming`（`85055fb`）。完整4文件差异无阻断问题：新分支统一采用feat/fix/docs/refactor/test/chore/perf加简短主题，不带工具前缀或qxx编号；CI增加对应推送匹配，测试步骤、只读权限、依赖与固定action SHA均未变。
- [分支CI40998659868](https://github.com/ggggggtm/ZoriDesk/actions/runs/40998659868) 的Linux与macOS作业已实际成功。按本次授权保留历史合入main，合并附带仅更新STATUS/TASKS验收记录；合并提交CI另行核验，不以分支结果替代。
- 存量7个远端分支已按另一次明确授权通过GitHub原生rename改名，本地跟踪同步，提交SHA全部保持不变；历史记录中的旧名只作当时证据。后续查询使用新名，例如 `fix/optional-runtime-startup`、`fix/sandbox-create-cleanup`、`feat/bounded-execution-output`、`test/sandbox-verification`。
- 后续定时维护继续Q12的真实诊断缺口，不重复已完成任务；只推送按新规范命名的待审分支，不自动合并main。此次合并不扩大后续授权，调度频率不变。

## Q12 首个真实缺口：调试日志原文泄露（2026-10-30）

基准main `9a2f1b6`；分支 [fix/daemon-diagnostic-redaction](https://github.com/ggggggtm/ZoriDesk/tree/fix/daemon-diagnostic-redaction)。本次不是完整Q12验收，不重复Q11的固定健康原因码、分页与缺工具提示，也不改Q10的取消/超时。

- 先盘点已有实现：`daemonBuildFailureReason`、`daemonFailureMessage`提供闭集原因码；`productOperationalDiagnosticStore`与Swift诊断存储使用结构化字段，导出前有字段过滤；`LocalProductStore`已有配置、凭证、认证、超时与重试建议。不另造日志体系或重新开发这些能力。
- 确认缺口：`run`在builder失败且`LOOM_DEBUG_DAEMON=1`时，用`%#v`把底层error对象写stderr；错误字段和文本可能带路径、环境值、授权信息。默认输出安全不代表调试输出也安全。
- 回归先行：新测试在旧实现上真实失败，集中于开启debug后的原文输出与格式化回调；关闭/非1开关和nil情况保留原有行为。修复仅删除原始错误日志分支，统一保留原闭集原因码与退出码，不用文本猜测错误类别、不调用未知错误格式化、不触及凭证存储/权限/模型调用。
- 本地macOS/arm64 Go1.26.2：定向新回归通过，`verify-startup.sh`普通/race各498条test/subtest记录、`verify-sandbox.sh`普通/race各107条通过，无跳过；目标格式、依赖校验、编译、vet通过，锁文件和CI工作流未变。新增测试由既有`TestRun.*`自然选入CI，未删除或跳过测试。
- 完整切片经独立只读review无阻断，并修正文档示例归类边界。远端CI需推送后核验，不能把本地通过写成远端成功。未改Swift代码，macOS CI仍运行既有六项；本轮未新增本地Swift运行证据，未验证真实GUI、全仓或模型E2E。
- 剩余待定向复现项：`LocalProductStore.roundtableErrorMessage`对非`LocalIPCRemoteError`拼接`localizedDescription`，可能显示原文。这是另一条输出路径，尚未修复或声称验证安全。Q12继续in_progress，本切片待审后按具体证据推进，不无界扩展或重新执行已完成任务。

## Q12 启动日志切片授权合并：2026-10-30

- 按维护者明确授权复核`9a2f1b6..052ad2e`全部5文件，并经独立只读审查，未发现阻断问题。原始error日志出口已关闭，原因分类/退出码/取消/授权均不变；严格输出回归仍纳入原测试集合。
- [分支CI41001765215](https://github.com/ggggggtm/ZoriDesk/actions/runs/41001765215)已实际成功：Linux Sandbox普通/race各107条、启动各498条记录及macOS六项XCTest通过，无跳过。本轮引用同一未变化源码的已验证结果，不冒充重新执行本地测试。
- 保留历史合入main；额外仅同步STATUS/TASKS/VERIFICATION验收记录，代码、测试与CI工作流保持已审查版本。合并提交须单独核验[main CI](https://github.com/ggggggtm/ZoriDesk/actions?query=branch%3Amain)，失败先修本任务。
- 本切片不再待审，但Q12整体继续in_progress；下一次核验并复现`LocalProductStore.roundtableErrorMessage`的非远端错误输出，再作独立小切片。只修真实缺口，不重复Q11或已验收的启动日志路径，不自动合并未来任务；全应用脱敏、真实GUI/模型E2E及全仓验证未完成。

## Q12 Roundtable 未知错误脱敏：2026-11-02

- 基准main`00d890f`，分支`fix/roundtable-error-redaction`。只修`runRoundtable`捕获异常后经`roundtableErrorMessage`写入界面的未知错误分支：原`localizedDescription`可包含路径、配置与授权值。类型化`LocalIPCRemoteError`的code、安全消息及stage规则、成功清空旧错误的流程不变，不改权限或状态事实。
- 用虚构NSError敏感值在真实已编译Core模块上调用该函数，旧实现实际退出失败；移除原文读取并返回固定的检查本地连接/重试提示后，同一探针通过，类型化错误兼容断言通过。不是对字符串做正则脱敏，也不按未知文本猜测认证原因。
- 新增四项XCTest覆盖未知错误、禁止求值LocalizedError描述、六类本地错误固定提示、类型化远端消息与stage兼容。原脚本保留六项并加入四项（合计十项），继续逐项要求passed、拒绝skip/failed/空选；未放宽测试、未改CI权限/依赖锁。
- 本地Swift6.2.4编译通过，真实Core模块探针先红后绿，脚本语法和差异检查通过；本机CLT无XCTest，不能称本地XCTest通过。当前没有Go改动，不机械重跑未变化Go基线；远端既有普通/race与十项XCTest必须实际成功后才能交付。未验证真实桌面、全应用脱敏或模型E2E。
- Q12整体in_progress，本切片待审不等于done，推送后单独核验对应SHA的CI；下一次先处理本分支反馈，不重做启动日志或本次已修路径，不自动合并main。

## 圆桌切片授权合并与Q12剩余核验：2026-11-02

- 维护者明确授权复核`fix/roundtable-error-redaction`并无阻断后合并main。主审及独立只读review检查`00d890f..06bca11`全部六文件，无阻断问题；只关闭未知错误描述出口，类型化远端消息/阶段、成功清错、权限均不变，原六项和新四项测试都保留。
- [分支CI41380833279](https://github.com/ggggggtm/ZoriDesk/actions/runs/41380833279)的实际Linux普通/race（Sandbox各107条、启动各498条）及macOS十项XCTest已成功、无跳过。本轮引用未变化源码的既有结果，不重复本地测试或宣称新跑XCTest。保留历史合并，额外仅STATUS/TASKS/VERIFICATION验收与下一项说明；合并提交需单独核验[main CI](https://github.com/ggggggtm/ZoriDesk/actions?query=branch%3Amain)。
- 已复现的剩余缺口：`LocalDiagnosticBundleExporter.safeEvent`在`safeStage`检查时拒绝合法`vault_*`阶段，而Go与Swift诊断生产者能够写出Vault事件。用真实Core模块中的Swift诊断存储分别写入合法`provider_connect`、`vault_open`记录，再调用实际exporter.preview，只导出前者、跳过一条。非纯代码猜测，也不是圆桌修复引入。
- 下一有界验收：保留合法Vault故障的incidentID/stage/闭集错误码到预览及导出JSON，同时继续拒绝未知stage、错误字段组合与原文；对照实际生产者盘点租约/迁移阶段是否同样被漏掉。不能直接放开全部字符串或绕过脱敏检查。
- 外部Provider的`error.code`目前主要通过长度/字符校验，是否需要进一步收紧属于后续协议/边界核验线索，尚未在真实调用链复现凭据泄露，不当作已确认事故。本次只列证据与下一步，没有修改相关实现；不宣称全应用诊断已验收或Q12 done。后续分支仍待审，不自动合并。

## Q12 凭证诊断导出阶段覆盖：2026-11-02

- 基于已验收main`567bafc`创建`fix/diagnostic-bundle-stages`；此前圆桌合并[CI41381793280](https://github.com/ggggggtm/ZoriDesk/actions/runs/41381793280)已实际成功，不再待审。本分支仅修复`LocalDiagnosticBundleExporter.safeStage`漏列Go凭证broker和Swift类型已支持的15个Vault/租约/迁移阶段，不扩展其他模块或凭证访问权限。
- 先补三项XCTest：App真实`recordCredential`写入、Daemon形状日志各覆盖15阶段×成功/失败；检查预览字段、导出JSON往返及0600权限。负向矩阵21种包含未知阶段、非法结果/错误组合、schema/耗时/runtime异常、混合网关记录、敏感原文和嵌套字段。原12项诊断导出与10项界面测试全部保留，验证入口逐项要求25项实际通过，拒绝skip/空选。
- 本地Swift6.2.4真实Core模块探针在旧实现退出1：60条合法记录保留0条，连同15条非法记录共跳过75条。最小补齐15个固定字符串后同一探针通过：保留60/60、拒绝15/15，JSON往返和0600检查通过；应用编译、测试源码语法检查、脚本语法与差异检查通过。本机CLT无XCTest，探针不代替XCTest；macOS CI须实际执行全部25项才能交付。
- 完整六文件经独立只读复核无阻断。Go源码、锁文件、工作流权限、凭证存储、过滤字段/网关组合规则均未改变；不机械重跑未变化的本地Go基线，既有远端普通/race仍需通过。整体Q12继续in_progress，本切片待审不是done；推送后单独核验对应提交CI，不自动合main，不宣称全应用脱敏/真实GUI或模型E2E通过。

## Vault切片授权合并与Q12剩余核验：2026-11-02

- 主审及新的独立只读review完整复核`567bafc..9df31e7`六文件，未发现阻断问题；生产仅补15个既有凭证阶段，原字段/网关/权限/上限与全部既有回归保留。[分支CI41383116299](https://github.com/ggggggtm/ZoriDesk/actions/runs/41383116299)在脱离Fork后的第二次运行实际成功：普通/race与macOS25项无跳过。引用同一源码已验证结果，不冒充本轮重新执行XCTest；按本次授权保留历史合入main，合并CI另验。本切片不再待审，下方及上文待审表述均为历史记录，Q12整项仍in_progress。
- 新确认遗漏不由本次凭证修复引入：`LocalIPCClient.recordAgentRecovery`/`recordToolRecovery`会分别记录`agent_attempt_reconcile`/`tool_recovery`；Go生产者也认可这两个阶段，但导出器尚未列入。真实已编译Core模块探针调用原诊断写入函数，写入1条provider对照与4条恢复成功/失败记录；实际预览/导出只保留对照、跳过4条。不是仅比较枚举或推测字段名称。
- 下一小切片先补App/Daemon的恢复阶段预览/JSON回归，再最小补齐这两个生产者已有阶段；保留incidentID、stage、result、error、retryability及正常provider/gateway行为，未知阶段/非法组合/敏感字段继续拒绝。`recovery_operation`目前不属于导出事件模型，不把保留它描述为既有保证；如有明确需求应另定类型化字段契约，不顺带扩展整个模型。
- Provider外部`error.code`仍是语法校验的协议/信任边界线索，尚无真实调用链泄露的复现，本轮不改、不把它列为已确认事故。另有Agent Input的stage/segment字段兼容线索，先确认导出格式契约与实际复现，不全局放开非网关segment字段。未执行新功能开发、全仓/E2E/真实模型验证；本次合并授权不适用于后续分支。

## Q12 Agent/工具恢复诊断导出：2026-11-02

- 基准main`504c415`，分支`fix/recovery-diagnostic-export`；只给`safeStage`补`agent_attempt_reconcile`、`tool_recovery`两个原生产者已有阶段，不修改恢复执行、权限、导出模型或旧Vault阶段。先补三项XCTest，再获实际RED后作一行生产修复。
- App通过原`recordAgentRecovery`/`recordToolRecovery`写四条成功/失败记录；Daemon形状四条并保留provider/Vault/gateway对照。逐项核对来源、ID、阶段、操作、耗时、结果/错误与retryability，JSON往返及0600不变；21项负向矩阵覆盖未知阶段、非法结果组合、非网关segment、混合网关与敏感/嵌套字段。原25项不删，CI入口新增三项，共28项逐项要求passed，拒绝skip/空选。
- 本地真实Core模块新探针先红后绿：修复前合法1/9保留、误拒19/11（八条恢复丢失）；修复后合法9/9保留、11/11负向拒绝，预览/JSON/结果/来源/权限断言通过。Swift6.2.4应用编译、测试源码parse、脚本语法/选择集合及差异检查通过。CLT无XCTest，不把探针当作XCTest；macOS CI必须实际执行28项。
- 额外用Swift内置ThreadSanitizer编译真实Core目标并链接探针，运行通过、未报告竞态，验证二进制确实链接TSan运行库；仅说明所覆盖路径，不宣称全应用线程安全。首次后台TSan构建因源码在构建期间变动而中止，源码冻结后重新构建并运行成功，不隐藏未完成记录。未安装工具、下载Swift包、调用模型或改CI权限；Go源码未变，既有远端普通/race仍保留并须实际成功。
- 完整六文件经独立只读review无阻断。本切片供审查、未合main，Q12整体继续in_progress；只推进本次已复现缺口，尚未核验的Provider/AgentInput不顺带处理。CI结果推送后单独确认，不以本地普通/TSan探针替代XCTest或远端CI。

## 恢复诊断切片授权合并与Q12边界核验：2026-11-02

- 完整`504c415..2a8b0b3`六文件经主审及新的独立只读review，无阻断项；只补两个恢复阶段，既有隐私/字段/网关/权限/容量边界与25项旧回归均保留。[分支CI41406327459](https://github.com/ggggggtm/ZoriDesk/actions/runs/41406327459)实际普通/race及macOS28项通过无skip。本轮引用未变化源码已有证据，不机械重跑相同本地检查；按本次明确授权保留历史合入main，合并CI须单独确认。本切片不再待审，历史待审说明保留。
- 新确认的条件性隐私缺口：在隔离的当前Git归档副本中，使用实际`NewDeepSeekConversationClient.Respond`与假HTTPDoer，把虚构请求凭据回填到401响应的`error.code`；实际`ConversationFailureDetails.ProviderCode`等于虚构凭据，`NewLocalProductConversationDispatchErrorWithDetails`也接受并保留。固定`Error()`/`UserMessage`没有该值，因此问题在不可信诊断元数据，不是所有安全提示都失效。没有真实网络、真实密钥、Vault或GUI操作，也不称线上泄露事件。
- 源码确认下游API会保存ProviderCode，daemon诊断和Swift错误详情有对应出口；本轮动态验证到Provider/API边界，未把源码追踪当作已执行GUI/日志出口。下一验收应先补上游回显虚构凭据回归，至少阻止已知请求凭据进入安全诊断码，同时明确未知码回退，保留合法字符串/数值码、HTTP分类和retry字段兼容；不能只按某个密钥前缀猜测，不扩展为全应用秘密扫描。
- Agent Input的stage/segment结构与当前导出规则不匹配，但现有测试明确拒绝非Gateway segment，限定核验中未找到必须完整导出Agent Input的支持承诺。因此只是范围待确认，不列为必须修完的既有缺陷，也不全局放开字段；若要支持，需另定有限类型与字段契约。Q12收口应对照原有分类/建议/脱敏验收，不因其他未承诺阶段无限扩白名单。本轮未实现上述下一切片，Q12暂仍in_progress，后续不自动合main。

## Q12 Provider请求凭证回显边界修复：2026-11-02

- 基准main`184a68d`；分支`fix/provider-error-credential-redaction`。先补实际HTTP夹具及持久API回归，在未修改生产代码时实际失败，再做最小修复。两个共享HTTP分类调用方（OpenAI兼容及Anthropic）传入本次借用凭证；候选JSON解码后、TrimSpace前排除包含完整本次凭证的值，再按原顺序选择安全候选，无可用候选则为空。
- 保留原HTTP分类、固定安全提示、Retryable/Retry-After、字符串/数字及未知但格式合法的错误码；不按sk-等前缀猜测，不存共享client状态，不扩展诊断模型或权限。四种Provider、四种候选字段、嵌入/JSON转义/数字凭证、正常码和安全候选回退均有测试。
- 集成回归使用真实Provider、凭证租约、Router、PersistentChat API及diagnostics.wrap，读取实际聊天JSON和operational.jsonl，核对回复、attempt、日志无回显凭证/原始message，保留429与18秒重试提示，并检查租约副本清零和无额外凭证读取。仅虚构凭证及内存假HTTP，无外网、模型或真实Vault。
- 本地Go1.26.2：定向RED→GREEN，`verify-startup.sh`普通/race各625条、`verify-sandbox.sh`普通/race各107条，无skip；格式、依赖校验、目标编译/vet、锁文件和差异检查通过。CI入口保留原五包和原测试，追加Provider第六包与定向控制，继续拒绝skip/空选。完整生产/测试/脚本差异已独立只读复核；远端CI需推送后实际核验，分支待审不是done。
- 边界是完整本次请求凭证的回显，包括JSON转义解码及嵌入；不声称过滤截断/任意编码/其他请求秘密或全应用日志。Swift源码未改，macOS原28项仍须由CI实际执行，不把本地Go通过当作XCTest通过。已验收的恢复、Vault、圆桌、启动日志及Q09/Q10/Q11不重复。

## Q12 授权合并与既定验收收口：2026-11-02

- 维护者明确要求重新review `fix/provider-error-credential-redaction`，无阻断后合main、确认合并CI并判断Q12完成。完整九文件再次及新的独立只读复核无阻断，另以独立有界审计对照原Q12验收；当前无已证实且未处理的范围内阻断项，验收矩阵见[TASKS.md](TASKS.md#q12让诊断可理解可操作)。这不是全仓秘密扫描或真实GUI/模型E2E验收。
- 已重新读取dcc3aa6的[分支CI41408923302](https://github.com/ggggggtm/ZoriDesk/actions/runs/41408923302)准确SHA、成功状态及原始日志：Linux普通/race启动与Provider各625条、Sandbox各107条；macOS28项XCTest，无skip。本轮引用未变化源码的既有本地证据，不伪称重新运行；本次合并提交CI另验，不能借用分支成功替代。
- 按本次明确授权保留历史合并。相对已review的dcc3aa6额外只有三份根文档验收/队列说明，运行代码、测试、脚本、锁文件及CI工作流不再改变。Q12完成仅表示原定诊断分类、操作建议与已确认隐私/导出缺口已验收；后续若出现具体回归再单独修复，不每轮重新盘点或无界扩白名单。
- 下方及前文“Q12仍in_progress”“下一次补Provider/恢复/Vault”“分支待审”均保留为当时历史，由本节和队列总览覆盖。Agent Input完整导出、任意编码/截断/其他秘密检测不属于当前保证。下一定时任务按原顺序核对Q06真实品牌遗留，仍先回归/检查、按类型主题分支交付，等待用户审查；本次合并授权不延伸到未来分支。

## Q06 首个品牌切片：窗口与侧栏（2026-11-03）

最新验收：维护者要求再次review、无阻断后合main并核验合并CI。完整九文件及新的独立只读review无阻断；b722a1c分支CI41630842954准确SHA、成功状态及原始日志已再次读取，普通/race和31项XCTest无skip。按本次授权保留历史合入main，额外仅三份根文档验收/剩余说明；源码/测试/脚本不再改，合并CI单独核验。本节旧“待审/推送后核验”是交付时历史，不再重复窗口或侧栏实现，也不机械重跑未变化的本地基线。

- 基准main`ada3266`，分支`feat/workspace-branding`；只更新原生WindowGroup标题、工作区与Mission侧栏头部、相关无障碍标签为ZoriDesk，不改其余对话/设置/错误提示，不改菜单安装标识、模块、服务、协议、数据路径、凭证namespace或来源许可。
- 先补三项XCTest，再用实际生产源码契约检查取得RED（窗口标题仍为Loom）；这是源码接线失败，不冒充修改前GUI或XCTest运行。最小实现以`LocalProductCopy`集中展示名称，共享无服务/状态依赖的`WorkspaceBrandHeader`，保留图标、间距、字体、内边距与52点高度。
- 本地Swift6.2.4应用编译及同一源码检查GREEN；链接实际Core/UI模块的隔离探针在宽192/紧凑64、明/暗四种组合生成PNG，均有界且逐张目视确认宽版名称完整、紧凑图标正常。未实例化LocalProductStore、启动服务或读取用户数据/凭证；不等同安装后整窗/菜单或真实桌面E2E。CLT实际缺XCTest，未称本地XCTest通过。
- `verify-startup-ui.sh`保留原28项并追加品牌文案/接线兼容/真实NSHostingView渲染三项，共31项，仍逐项要求passed并拒绝skip/空选。生产/测试/脚本已独立只读复核无阻断；远端CI推送后核验，既有Go普通/race仍需实际通过，不机械重跑未变化的本地Go基线。
- Q06整体仍in_progress，首切片验收不等于全品牌完成。独立有界源码审计确认聊天输入/说话人/回复中/读屏/复制前缀、连接和故障建议、Vault页面与导出建议名、Info.plist显示名称仍含Loom，清单见TASKS。包显示元数据由构建脚本复制，但本轮未运行安装后菜单，不能称菜单实测。下一项优先聊天展示，不改角色协议值或文本内容；服务/数据标识、Harness含义及历史来源不机械替换。

## Q06 聊天展示品牌切片（2026-11-04）

最新验收：完整八文件再次及新的独立只读review无阻断；分支2be683d的CI41765715150准确SHA、成功状态和原始日志重新核对，普通/race与38项macOS无skip。按维护者明确授权保留历史合入main，额外仅三根文档验收/剩余说明，源码/测试/脚本不再改；合并提交CI另验，不借用分支成功，不伪称重跑同一本地基线。本节原“待审/推送后验证”保留为交付时历史，不再重写聊天前缀。

- 基准main`cbead8a`，分支`fix/chat-presentation-branding`。先补四项回归并同步两处旧品牌期望，再最小统一输入占位、助手/proposal说话人、回复中、读屏与复制前缀；原31项门禁完整保留，加入四新、两处受影响旧测试与原Stop控制，共38项逐项要求passed、拒skip/空选。
- `LocalProductCopy`复用productName；`conversationSpeakerLabel`和`conversationMessageAccessibilityLabel`只负责展示。实际timeline、输入框、回复中和`conversationTranscriptText`引用它们，保留user/loom/proposal/confirmation协议值、原消息内容/JSON、多行Unicode/空白、空转录与段落分隔。proposal按角色保留untrusted提示，不按tentative猜身份；用户读屏仍用原文，其他角色用原displayContent，工具形态安全警告不改。
- 新真实探针链接修改前的Core/UI，调用原`conversationTranscriptText`期望ZoriDesk前缀时实际RED退出1；最小修改后同探针GREEN，另一个实际展示/读屏标签函数探针通过，涵盖confirmation/未知角色原fallback、proposal true/false和工具形态内容。Swift6.2.4修改后应用构建14.47秒通过；发送/复制/Profile切换处理函数与main逐字对照未变，输入绑定、取消及按钮状态也有源接线/原行为回归。
- 本机CLT实际无法导入XCTest，不把编译/探针当作XCTest；正式38项由对应提交macOS CI执行，Go普通/race门禁保留。未启动产品、读取用户数据/Vault或调用模型；未修改窗口/侧栏、协议模型、存储、服务、Harness、警告正文或其他页面，不声称真实GUI/全仓/E2E验收。
- 当前聊天前缀切片已按授权验收，Q06整体仍in_progress。独立剩余源码审计另确认路由披露/权限/恢复说明、Roundtable创建引导，以及工具形态警告正文中的旧名；警告正文是本切片刻意未改，不是合并阻断。后续只评估显示词，必须保留“未执行”与不可信/权限/披露语义，不改安全规则或重开Q12。余下连接/故障、Vault及包显示名仍按TASKS小清单处理；本次未顺带实现。

## Q06 连接状态展示切片（2026-11-04）

验收更新：d91923e完整八文件经再次及新的独立只读review无阻断，按维护者明确授权保留历史合main。准确分支CI41769618780及原始日志已核验：普通/race启动各625条、Sandbox各107条，macOS编译及43项XCTest通过无skip；本次合并CI另验。下方“待审/须CI执行”是交付时记录，不再代表当前状态，也不能冒充本轮重跑。Q06整体仍in_progress，剩余清单已排除这六处展示，不顺带实现下一项。

- 基准main`e7562c7`，分支`fix/connection-status-branding`；只把四条Core连接detail和Mission连接标题、loading启动横幅改为引用六个LocalProductCopy展示常量，统一产品名，不改其他故障建议或已验收界面。
- 三项回归先行，旧离线文案期望同步但私有reason拒显断言保留，原ContentView刷新/恢复顺序检查加入门禁；原38项完整保留，扩为43项，逐项要求passed、拒skip/空选。覆盖nil/空/非空快照、状态/标题/图标/offersRefresh、内容保留和未改文案，另验证两个真实Mission接线与原刷新/恢复调用。
- 实际旧Core编译后调用LocalProductExperience的探针RED退出1；最小修复后同探针在nil/保留快照的12个状态场景GREEN，另实际Mission标题/启动提示常量检查通过。Swift6.2.4修改后应用构建15.48秒通过；逐字源码对照证明除4+2处展示引用外，Core映射和整个Mission文件与main相同，状态判断/刷新/恢复逻辑未改。
- 未实例化Store、连接服务或触发真实恢复，不是安装后界面或网络恢复E2E。CLT缺XCTest，探针/parse不代替正式测试；43项macOS及原Go普通/race须对应提交CI实际执行。生产/测试/脚本独立只读复核无阻断，当前待审、不合main；Q06整体未完成，不顺带其他文案或兼容迁移。

## Q06 故障与恢复提示切片（2026-11-05）

- 验收更新：c30d7be完整10文件经再次完整与独立只读复核无阻断，按维护者明确授权保留历史合main。对应分支CI42003275772及原始日志已核验，Go普通/race和55项XCTest通过无跳过；合并提交CI另验。本轮不重跑未变化的本地基线。
- `fix/failure-recovery-branding`基于main 513af61，统一61条本地固定提示（Store 48、Mission 11、侧栏Runtime 2），复用`LocalProductCopy.productName`。逐字对照仅73处旧品牌词变化；错误分类、阶段、事件号、权限、重试/恢复、后端安全消息、数据路径与协议不动。
- 先补回归；实际编译旧Core/UI探针10项品牌断言失败、7项行为对照通过，修复后同探针17/17通过，Swift应用构建通过。Go Sandbox与启动/Provider普通/race分别各107及625条记录通过，无跳过。探针使用假客户端和临时会话文件，不启动服务或读真实凭证。
- 保留原43项XCTest，追加4项新测试及8项既有回归，门禁逐项验55项、拒绝跳过/空选。本机CLT缺XCTest，正式XCTest由GitHub macOS作业验证；不宣称安装后GUI、实际网络/恢复或真实模型E2E通过。此切片不再待审，Q06整体不标done。

## Q06 后端 Provider 无效响应提示（2026-11-05）

- 验收更新：1b49591完整8文件经再次完整与独立只读复核无阻断，按维护者明确授权保留历史合main；分支CI42022223574准确SHA与原始日志已核验，Go普通/race及55项XCTest通过无跳过，合并CI另验。没有重复执行未变化的本地测试。
- `fix/provider-response-branding`基于main 01269c2；只替换`conversationFailureUserMessage`在`invalid_response`分支的固定产品名。后端的新回复和失败详情使用ZoriDesk，分类、阶段、HTTP/Provider码、事件号、重试字段和凭证处理不变；不改Swift、安全消息传递、历史会话或预检摘要。
- 先补回归：OpenAI兼容一例、Anthropic两子例及真实路由/临时聊天API一例在旧品牌上失败，修复后均通过。虚构HTTP 200空内容仍拒绝且不重试；聊天回复与Attempt详情用同一安全句，API和临时存储不含原始响应标记或假凭证。没有外网Provider、真实账号或模型调用。
- 本地Go启动/Provider普通与race各626条、Sandbox各107条通过，无跳过；原CI选择全保留，只追加一个跨组件回归用例，不改工作流。此切片不再待审，Q06整体不标done；测试夹具不是安装版GUI或真实模型E2E。

## Q06 对话路由披露展示（2026-11-05）

- 4bb61a4完整六文件经再次及独立只读复核无阻断，按维护者授权保留历史合入main。分支CI42030392545与原始日志已核对：Go普通/race分别各107条Sandbox、626条启动/Provider，macOS编译及58项XCTest通过，三项路由测试逐项通过，无跳过。合并CI独立核验；本轮未重跑未变的本地源码和测试。
- `fix/route-disclosure-branding`基于main b70bb2b。`ConversationRouteTransitionSheet`的「Start clean」说明和披露回执提示改用`LocalProductCopy.productName`；除此之外生产源码逐字不变。上下文选项、信任边界确认、权限、审批和回执规则不变。
- 交付时先补源码回归，旧源码0/2、新源码2/2通过，本地Swift构建及有界Go普通/race通过。离屏渲染和确认门槛测试不等于安装后GUI或真实派发。两条文案不重复实现；Q06的治理、警告、导出、包显示名和兼容性预检余项见TASKS，未顺带修改。

## Q06 Roundtable 创建引导（2026-11-06）

- 1bcb257完整六文件经再次及独立只读复核无阻断，按维护者授权保留历史合入main。对应分支CI42174092042原始日志核对：Go普通/race各107条Sandbox、626条启动/Provider，macOS编译及60项XCTest通过，新增选入的两项均执行，无跳过。合并提交CI另验；本轮不重复执行未变化的本地基线。
- `fix/roundtable-session-copy`基于main 48a26f0，仅把`RoundtableWorkbench.createSessionForm`的一句引导中的产品词改为`LocalProductCopy.productName`。完整生产文件对照仅此一处变化；创建、席位、五步流转与权限逻辑不变。
- 交付时先补文案回归，旧源码8/9通过、仅品牌断言失败，修复后9/9；本地Swift构建、Go Roundtable普通/race各13条无跳过。未做安装后GUI或真实消息派发；此切片不再待审，不重复实现。Q06其余范围见TASKS，未顺带修改。

## Q06 导出保存窗口建议名（2026-11-07）

- 396cba2完整七文件经再次及独立只读复核无阻断，按维护者授权保留历史合入main。分支CI42349742248准确SHA和原始日志核对：Go普通/race各107条Sandbox、626条启动/Provider，macOS编译及63项XCTest通过，三项新选入检查逐项通过，无跳过。合并CI另验，本轮不机械重跑相同本地基线。
- `fix/export-filename-branding`基于main 810df65。仅新增两条`LocalProductCopy`展示常量，并替换两个`NSSavePanel.nameFieldStringValue`引用，建议名为`ZoriDesk-Credential-Vault.loomvault`及`zoridesk-diagnostics.json`。文件类型、用户选定路径、口令/权限、导出内容和诊断过滤不变。
- 交付时旧源码接线仅两条品牌断言失败，修改后14/14；展示值普通/ThreadSanitizer探针各8/8、本地构建和Go Sandbox普通/race通过。未打开真实保存面板或访问用户Vault；该切片不再待审，不重复默认文件名。其余Q06仍见TASKS，本轮未顺带实现。

## Q06 Vault 页面文案（2026-11-07）

- d85d8e0完整六文件经再次及新的独立只读复核无阻断，按明确授权保留历史合main。分支CI42353510745准确SHA及原始日志核实：Go普通/race各107条Sandbox、626条启动/Provider，macOS编译及65项XCTest通过，两项新增逐项通过，无跳过。合并CI另验；源码、测试和脚本沿用已审版本，不机械重跑未变化本地基线。
- `fix/vault-page-branding`基于main 467d0bd，仅替换`MissionWorkbench.swift`的7处固定显示文案、8个品牌词，引用`LocalProductCopy.productName`。完整生产文件除此之外逐字不变；标题、迁移和一次性导入说明、按钮及帮助的其余措辞保留，已验收的导出建议名不动。
- 交付时先补两项回归。旧源码只有7条品牌断言失败、26条授权/口令源码检查通过；修改后33/33。七条实际显示表达式普通/ThreadSanitizer探针各7/7，Swift构建和Go Sandbox普通/race各107条无跳过。原63项macOS门禁完整保留。未操作真实导入界面、用户Vault或口令，不将这些探针当作GUI/凭证E2E。该切片不再待审，余项只盘点、未实现。

## Q06 Mission 固定权限与治理文案（2026-11-07）

- 2026-11-11：34f892b完整六文件经再次及新的独立只读复核无阻断，按明确授权保留历史合main。分支CI42355719150准确SHA及原始日志核实：Go普通/race各107条Sandbox、626条启动/Provider，macOS编译及67项XCTest通过，两项新增逐项通过，无跳过。合并CI另验，源码/测试/脚本沿用已审版本。
- `fix/mission-governance-copy`基于main b8befee，仅将Mission中7条固定说明的产品词换为`LocalProductCopy.productName`：账号策略1、端点审批1、工具恢复确认2、权限模式1、子运行1、备用路由审批1。完整生产文件除此之外逐字不变；结构化请求者、权限/审批/恢复和此前Vault文案均未改。
- 交付时先补两项回归，旧源码19/26通过、仅7条品牌断言失败；修改后同一测试体普通及ThreadSanitizer检查均26/26。七条实际显示表达式及现有产品名普通/ThreadSanitizer探针各7/7，Swift应用构建11.43秒；Go Sandbox普通/race各107条无跳过，语法/脚本/精确范围检查通过。原65项macOS门禁完整保留。源码检查与探针不是正式XCTest、真实审批/恢复或GUI E2E；本切片不再待审，不重复实现。

## Q06 剩余展示合批（2026-11-11）

- `fix/desktop-branding-cleanup`基于main dc0fef2。聊天警告仅在显示、读屏和复制出口换品牌；Mission请求者仅映射两类已知来源的固定标签，兼容预检仅映射主/回退节点的同一精确旧理由；Info.plist仅改两个显示名。原始消息、草稿、结构化请求者、摘要、权限、审批与安装标识不动。
- 四项回归先行。实际编译的旧UI/Core与源码/元数据混合检查4/11通过、7处目标展示失败；修改后同一检查11/11。八个新增及受影响的测试体链接实际UI/Core，普通和ThreadSanitizer各146/146；Swift应用构建、plist及脚本/Swift语法检查通过。未启动、签名或安装应用，未验证真实菜单、模型/审批E2E。
- 2026-11-16：复核 `dc0fef2..d9e27bd` 无合并阻断，按明确授权保留分支历史合入 main。分支CI实跑原67项加4项，共71项XCTest；Go普通/race各107条Sandbox与626条启动/Provider均通过无跳过。额外核对仅两个plist显示键改变，既有测试未删除；不重复跑本地相同基线。
- 合并时未关闭Q06：Go已批准备用路由不可用路径会在精确旧理由前加固定前缀，定向Swift探针证实组合仍显示旧产品名；包元数据已验证，系统菜单需隔离验证。两项收尾见下节。

## Q06 组合提示与隔离菜单收尾（2026-11-16）

- `fix/fallback-preflight-branding`基于main `2549851`。`missionPreflightBlockReasonText`仅新增一个固定组合的展示映射；前缀、原始原因、绑定摘要、审批状态和动作不变。此前已经合入的文字、元数据和安装流程未改。
- 先扩展原`testMissionPreflightBlockReasonBrandingIsExact`，链接实际Core/UI的测试体旧版22/23、仅新文案失败；修后普通及ThreadSanitizer各23/23。Swift应用编译通过。本机Command Line Tools没有XCTest模块，探针不是正式XCTest；原71项CI测试选择不变。离线Go普通/race各107条Sandbox、626条启动/Provider，无跳过。
- macOS 15.6.1实际启动临时SwiftUI包并读取AppKit菜单。保留真实窗口/命令及打包名称，替换工作区内容，不链接产品模块或服务；使用临时身份与目录，禁用联网，应用数据路径不可读、目录外不可写，并以独立虚构文件验证边界。旧包对照显示Loom，当前显示`ZoriDesk`及`About/Hide/Quit ZoriDesk`，保留`Open Folder…`快捷键。未签名、安装或启动真实应用，未触碰其服务、凭证或数据；非完整安装或GUI E2E。
- 再次复核`2549851..ba1e5c0`完整差异及分支CI，无预检范围的合并阻断，按维护者授权保留历史合入main `e2f55e3`；[合并CI43837953022](https://github.com/ggggggtm/ZoriDesk/actions/runs/43837953022)通过（Go普通/race及71项XCTest，无跳过）。没有修改已审源码或重复运行相同本地基线及菜单。
- 当时的剩余出口：真实Go `buildLocalProductMission` 读取虚构初始阻塞投影，两个固定理由（无前缀、已批准备用路由不可用前缀）均原样进入摘要。实际Swift Core解码及UI格式函数确认：预检显示ZoriDesk，Mission卡片、读屏和Outcome仍显示Loom。该独立路径见下节收尾，未实测真实任务。

## Q06 Mission 摘要阻塞理由（2026-11-16）

- `fix/mission-summary-branding`基于main `e2f55e3`。`missionSummaryBlockReasonText`仅在卡片、读屏标签和Outcome复用两条固定理由的精确映射。保留其他字词的标题格式、Outcome空白处理、原始摘要及审批和历史；预检、菜单和包元数据不动。
- 先增加一项回归，旧实际Core/UI的测试体28/36，四条品牌与四条显示接线断言失败。修后普通及ThreadSanitizer各36/36，Swift应用构建通过；本机定向探针不是正式XCTest。离线Go普通/race各107条Sandbox、626条启动/Provider，无跳过。
- 复核`379a564`及其[分支CI43840277248](https://github.com/ggggggtm/ZoriDesk/actions/runs/43840277248)，按维护者授权保留历史合入main `68e6ce2`。该合并提交的[独立CI43842215266](https://github.com/ggggggtm/ZoriDesk/actions/runs/43842215266)重复执行Go普通/race和macOS构建，原71项加摘要回归共72项XCTest全部通过，无跳过。据[Q06验收](TASKS.md#q06统一用户可见品牌)关闭任务。
- 仅用虚构摘要核对两个固定理由、原始数据序列化、其他理由格式及三处接线；不启动真实任务或VoiceOver，不重复隔离菜单或安装检查。

## 状态维护约定

- 实现写在分支，不表示已进入 main；待审查和已合并必须区分。
- 代码验收至少包含目标行为、异常路径和回归检查。未具备运行条件时标记 blocked 或 review，不能标记 done。
- 发现既有能力已经满足需求时，先给证据，再缩小任务或提出跳过建议，不重复实现。
- 不在本文件放个人目录、账号凭据、内部工作材料或完整敏感日志。
