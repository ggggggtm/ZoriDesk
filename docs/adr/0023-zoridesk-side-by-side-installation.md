# ADR-0023：ZoriDesk 并存安装与数据隔离

**Date**: 2026-11-16
**Status**: ACCEPTED（有界夹具与契约范围于 2026-12-07 全部合入 main；真实签名安装、宿主 `SMAppService` 与 GUI 向导仍为未覆盖边界）
**Deciders**: ZoriDesk 维护者（本次仅验收身份与数据根隔离批）

## Context

**基线 CURRENT（实现前）**：Q06 统一了显示名，不改变安装、后台服务或数据归属。现有 ZoriDesk 构建仍与 Loom 共享默认位置；不能把这个构建当作可与旧 Loom 并存的交付。以下盘点来自 `fc09c8f` 的源码，不是本机现有安装调查。

| 边界 | 当前默认值与调用方 | 候选 ZoriDesk 值（未注册、未启用） |
| --- | --- | --- |
| 应用安装 | `Loom.app`、`com.earendilworks.loom.local`；[构建](../../scripts/build-loom-local-app.sh)和[安装/回退](../../scripts/install-loom-local-app.sh)验证包名、标识和签名 | `~/Applications/ZoriDesk.app`、`io.github.ggggggtm.zoridesk.local`；不接管旧包或安装收据 |
| 随包用户服务 | [基线 LaunchAgent](https://github.com/ggggggtm/ZoriDesk/blob/fc09c8f1eaea82053807b5f417b8abbceae35023/apps/macos/Resources/com.earendilworks.loom.local.daemon.plist) 的文件名/Label、[SMAppService](../../apps/macos/Sources/LoomLocalAppCore/LocalServiceBootstrap.swift) 与[前台回退](../../apps/macos/Sources/LoomLocalApp/LocalServiceProcessHost.swift) 都认 `com.earendilworks.loom.local.daemon`；helper 为包内 `loomd` | `io.github.ggggggtm.zoridesk.local.daemon`；注册与回退使用同一新身份，只运行匹配的包内 helper |
| 状态、执行、运行时 | [随包 daemon](../../cmd/loomd/local_app_service.go) 在 `~/Library/Application Support/Loom` 下派生 `state/loom.db`、`isolation/`、`run/loomd.sock` 和可选 `runtimes/pi/`；[IPC 锁](../../internal/localipc/socket.go) 随 socket 派生 | 同一组相对位置放在 `~/Library/Application Support/ZoriDesk` 下；不沿用旧 Pi 缓存、锁、活动进程或 socket |
| 界面和诊断 | [IPC 客户端](../../apps/macos/Sources/LoomLocalAppCore/LocalIPCClient.swift)、服务探测使用相同旧 socket；[界面存储](../../apps/macos/Sources/LoomLocalAppCore/LocalProductStore.swift)默认写 `chat-sessions.json`、`mission-presentations.json`；[导出器](../../apps/macos/Sources/LoomLocalAppCore/LocalDiagnosticBundle.swift)与[后台](../../cmd/loomd/operational_diagnostics.go)访问 `diagnostics/` | 客户端、探测、界面数据、日志及导出统一使用新根；不能把旧 socket 或旧日志当作新产品的健康和诊断证据 |
| 独立配置/激活入口 | [生产路由装配](../../cmd/loomd/product_composition_work.go)另选 `Application Support/Loom` 与 `LaunchAgents`；[配置写入](../../internal/production/config.go)使用 `daemon.json`，生成另一个 Label `com.loom.local.daemon`，传入 `run/loomd.db`。[传统安装器](../../scripts/install-loom-local-product.sh)另写 `bin/loom{,d}`、`Loom.command` | 首个隔离包不开放旧激活写入口，不投放旧 CLI/启动器；若以后交付，先设计独立配置、标识和明确的单一服务所有权 |
| 凭证及加密数据 | [Vault 路径派生](../../cmd/loomd/product_credential_vault.go)使用 `state/credential-vault.db`、`private/vault.key` 及待轮转文件。历史 [Keychain 服务名](../../internal/credentials/keychain_darwin.go)为 `com.earendilworks.loom.provider`，不是普通运行后端 | 只在新根创建新 Vault/密钥；不复用旧密钥、Keychain 服务或遗留发现。加密格式、协议角色、模块名与来源许可保留 |

两个易漏的接线：`LocalServiceProcessHost.start` 会先检查 socket 是否可达，**成功连接不是产品身份**；`expandLocalAppServiceArgs` 仍会检查 `~/.cc-switch/cc-switch.db` 是否存在以提供导入候选（不等于自动导入）。因此只改 plist、只换 socket 或只换数据库根，都不能提供并存保证。

## Decision（TARGET）

1. **同一个产品身份**决定包、服务和私有数据根。候选 ID 评审后冻结；构建时将同一声明落到 plist、Swift 与 Go（或用同一清单校验三者）。签名/目录安装/服务注册另行授权。保留包内 helper 名、现有 IPC、Vault AAD/HKDF 域及 `.loomvault` 格式，不全局替换历史标识。
2. **随包服务、前台回退、客户端同时切换**。固定绑定匹配的安装身份、当前用户与同一规范化根；目录、锁和跨产品重叠检查失败就停止。在连接前检查 socket 路径字节上限；不退到 Loom、公共临时目录或自动连接用户环境指定的旧服务。就绪需新根上的 IPC 读探针核对产品身份与协议兼容性；这用于辨认串连，不替代现有认证或声称同账户内强隔离。测试仍可显式注入虚构 home/socket，默认发行路径不借此绕过检查。
3. **旧文件和旧进程不归新安装器管理**。只在验证归属的 ZoriDesk 安装目标暂存、验证、替换或回退，未知已有目标、符号链接和身份冲突拒绝。卸载仅取消本产品注册和移除经验证的包，默认保留用户数据；禁止停用其他服务。新 daemon 不启用仍能写到旧 Loom 路径的独立激活路由，不能只改 `SMAppService` 标签就视为安全。
4. **首个隔离包为空数据启动**。不寻找或复制 Loom、CC Switch 或 Keychain；凭证需用户重新输入到新 Vault。加密对话/Vault、授权、活动任务、会话句柄以及执行历史不是首批迁移对象。普通启动不得触发跨产品导入，也不得改写旧库。旧安装保留为独立读取途径，不通过共享数据库实现回退。

### 后续显式导入设计

- **预览**：只读取用户选择的、版本可识别的导出，先审核允许导入的非授权设置类型；不打开运行中的旧数据库、不复制 WAL/密钥/凭证、不扫旧根。生成范围、来源版本、目标冲突和摘要，不将秘密或全路径写入状态记录。类型不明确时拒绝，不将旧授权解释成新授权。
- **确认并提交**：用户明确确认绑定到预览摘要的选择；持目标锁，复检源摘要、目标版本和归属。冲突默认不覆盖，显示可跳过项；先保存可验证的 ZoriDesk 目标备份和预备回执，在本产品的私有暂存区校验再提交。回执绑定来源、选项、目标身份与代次；提交与完成标记须可一起判定，只有匹配的完成回执才使重放成为无操作。
- **失败/回退**：预览变化、备份失败或校验失败均零提交；提交中断须能用回执和备份判定继续或恢复，失败提示不泄露路径、原始记录或凭证。保留旧源不变，只回退新目标；不能把新版数据直接交给不兼容的旧二进制。基于现有 Vault 格式的显式恢复若要支持，另行评审密钥与加密会话边界，不靠复制旧目录。

### 实现顺序与验收

2026-11-23 按用户集中推进代码的要求，将身份、路径、随包服务、客户端与构建/安装目标约束作为同一代码批提交待审；不自动合 main。默认发行代码仅使用新身份和新根，保留显式旧 daemon 入口以兼容既有契约；不运行旧安装器。真实并存安装/注册/失败回退尚未验收，显式导入需后续设计和测试。

| 场景 | 实施后必须证明（均先用夹具） |
| --- | --- |
| 干净与已有 Loom | 同一虚构 home 下旧包/配置/库/锁/日志存在；新旧实例的受管数据各在本产品根。前台与注册路径对新身份一致；只提供旧 socket 时不能进入已连接。长路径、重叠目录、非预期链接或旧标签拒绝，旧哨兵内容和模式不变 |
| 重复安装与失败 | 目标相同且归属匹配才升级；注入暂存、提交和注册失败，复核旧包/旧服务未操作，新包回退且数据保留。重复执行不注册第二份，卸载不动 Loom |
| 预览、冲突与重试 | 预览零写入，变动源/不支持版本拒绝；确认后冲突默认保留目标。重放同一收据不重复导入。注入提交前后失败，验证目标备份恢复、旧源不变且无凭证流转 |
| 核验方式 | Go 普通/race 跑私有临时路径、故障和回执；macOS 核对构建、端点与包标识；真实注册/签名、已有旧安装与用户数据的验证不能用模拟结果替代，需获准的隔离环境 |

**最初方案的基线证据（2026-11-16）**：定向执行 8 个现有 daemon 路径测试，普通/race 均通过、无跳过。`TestExpandLocalAppServiceArgsUsesStableUserPathsAndInstalledRuntime`、`TestExpandLocalAppServiceArgsCarriesExistingCredentialImportSource` 和 `TestQ11ExpandLocalAppServiceArgsWithoutPi` 使用夹具确认当前参数来源；另外验证软链拒绝、显式导入源校验与固定启动参数。两份 plist 通过语法检查。未运行安装、真实 daemon/GUI、注册、签名、迁移或凭证读写；这不是 TARGET 验收。关联基础：[随包生命周期](0016-bundled-local-service-lifecycle.md)、[Vault 边界](0020-loom-owned-credential-vault.md)。

## Alternatives Considered

- **仅改包名/Bundle ID**：改动少，但探测、恢复和配置写入仍可能串到 Loom；拒绝。
- **共享旧根或第一次启动复制整个目录**：看似省迁移步骤，却会共享锁/授权、复制敏感材料或得到不一致的库，失去独立回退；拒绝。

## Consequences

- 两套安装可独立交付和回退，代价是要一起检查各启动入口、首次需重新设置且不会自动带入历史。
- 安装器事务和 Vault 恢复原有约束不变；兼容性需要真实隔离证据。用户名路径长度、身份漂移、两个服务管理入口是实现回归门槛，不宣称任一问题已修复。

## 本批实现与限制（PARTIAL，2026-11-23）

- [Go 路径契约](../../internal/productidentity/paths.go)与 [Swift 路径契约](../../apps/macos/Sources/LoomLocalAppCore/LocalProductPaths.swift)用同一份[虚构身份夹具](../../testdata/product-identity.json)核对产品、包、服务、状态、Vault、密钥和诊断。拒绝非规范 home、NUL 与超长 socket；准备目录时拒绝链接或不安全权限，不借旧目录兜底。
- 新 `--zoridesk-app-service` 入口保留固定参数和父进程生命周期，将 `--product-id zoridesk`、状态、socket 和执行根一致地传入真正后台。新根不寻找 CC Switch；已有 `--local-app-service` 的旧行为不重写。
- 新配置的后台返回固定产品 Build ID，Swift 默认客户端在产品读写请求前先核对现有 ping 的版本、可用性与该 ID；前台回退的就绪探测也如此。Build ID 只是串连保护，不是抵御同账户恶意进程的认证。只有空连接成功不算就绪。
- plist、注册描述、日志与后台宿主同时指向新身份。客户端、界面注册表、Vault 和诊断跟随新根；注册表在创建文件前拒绝软链父目录。原协议、角色、密文格式、审批和任务历史不改，不访问真实旧目录。
- 新产品装配不构造旧生产激活写入器；这个显式不可用状态不让其他工作入口降级。通用旧配置仍保留原路由。构建/安装脚本只接受 `ZoriDesk.app`，拒绝应用包内部目标；安装前也核对已有当前包和回退包，未知目标不替换、不删除。脚本保留原事务，不将源码检查或拒绝路径测试当作真正安装回退通过。
- 本地启动/Provider 普通与 race 各679条、Sandbox各107条无跳过；其中15条为受影响装配回归。实际 Swift 应用编译通过；普通/ThreadSanitizer 编译实际 Core 的探针覆盖身份、路径、链接拒绝和真实 UDS mock。早期探针暴露临时目录别名问题，改用真实路径判定后通过。本机无 XCTest，正式80项测试以本分支CI为准，不把 probe 当作 XCTest。
- 此批没有自动迁移、导入事务、完整安装/签名/注册/卸载验收，也没有模型或全仓 E2E。旧[方案分支](https://github.com/ggggggtm/ZoriDesk/tree/docs/side-by-side-installation)保留；本实现分支独立基于 main，不要求先合设计文档来堆叠未验收依赖。

## 安装事务后续代码（PARTIAL，2026-11-24）

隔离批已按明确授权合main `dc8c4c9`，其独立[合并CI45344890401](https://github.com/ggggggtm/ZoriDesk/actions/runs/45344890401)普通/race与80项macOS测试实际通过后，继续`feat/recoverable-app-installation`。本批只补安装文件事务，不扩大导入类型或读取旧数据。原签名/架构/归属验证保留；共享事务增加同目标互斥、私有闭集收据、原包目录身份验证和显式`--recover`。恢复受阻必须保留备份，不能因为清理而丢包；未提交恢复旧状态，已提交只完成清理。

Go和macOS夹具使用真实文件操作及中断/并发，但签名验证为明确替身；生产安装器没有跳过签名的选项。这些结果不能代替完整签名安装、服务注册或卸载。旧残留格式、损坏收据、复用PID及恢复过程中被SIGKILL遗留的互斥标记拒绝自动处理，保留证据交由检查；不承诺电源故障安全。详细错误路径、测试和剩余迁移门槛见[验证记录](../../VERIFICATION.md#q07q08可恢复的应用安装事务2026-11-24)。2026-12-06经复核及分支[CI45347800652](https://github.com/ggggggtm/ZoriDesk/actions/runs/45347800652)核验，按维护者明确授权保留历史合入main `e486e58`，其独立合并[CI47646699632](https://github.com/ggggggtm/ZoriDesk/actions/runs/47646699632)通过；Q07/Q08仍未整项验收。

## 卸载与服务注销后续代码（PARTIAL，2026-12-06）

在main `e486e58`合并CI通过后继续`feat/recoverable-app-uninstall`：共享事务新增`desktop_uninstall`与`uninstall:active`/`uninstall:committed`收据，安装器新增`[--dry-run] --uninstall`并逐字保留`validate_bundle`，默认保留用户数据根、拒绝外源/符号链接目标，支持提交前中断恢复原双包与提交后中断收尾清理；Swift侧在`LocalServiceBootstrapper`补齐`unregister()`闭集结果并绑定`io.github.ggggggtm.zoridesk.local.daemon.plist`，不触碰旧Loom服务且保持零`launchctl`/shell依赖。详细检查与限制见[验证记录](../../VERIFICATION.md#q07可恢复的应用卸载与服务注销生命周期2026-12-06)。2026-12-07经复核及分支[CI47647722214](https://github.com/ggggggtm/ZoriDesk/actions/runs/47647722214)核验，按维护者明确授权保留历史合入main `d259508`，其独立合并[CI47741901862](https://github.com/ggggggtm/ZoriDesk/actions/runs/47741901862)通过；真实签名包与系统级`SMAppService`仍未验收。

## 显式非授权设置迁移后续代码（PARTIAL，2026-12-07）

在main `d259508`合并CI通过后继续`feat/explicit-settings-migration`：以共享夹具[settings-migration-v1.json](../../testdata/settings-migration-v1.json)冻结`zoridesk-settings-export-v1`闭集非授权设置契约（5类界面/诊断偏好，严格拒绝凭证、授权、会话句柄与未知字段）；Go端[internal/settingsmigration](../../internal/settingsmigration/migration.go)实现只读`Preview`（确定性`PreviewDigest`与冲突清单）、受目标锁/备份/暂存校验/`0600`无原文回执保护的`Commit`（默认`keep_target`、代次绑定幂等重放、失败自动回滚）及`Recover`（提交前还原备份、提交后清理暂存）；Swift端[LocalSettingsMigration.swift](../../apps/macos/Sources/LoomLocalAppCore/LocalSettingsMigration.swift)实现跨语言摘要一致的只读预览。详细检查与边界见[验证记录](../../VERIFICATION.md#q08显式非授权设置迁移契约与事务2026-12-07)。2026-12-07经复核及分支[CI47743238950](https://github.com/ggggggtm/ZoriDesk/actions/runs/47743238950)核验，按维护者明确授权保留历史合入main，合并提交CI另行独立确认；Q07/Q08按有界夹具契约范围收口为`done`，真实签名打包/系统服务/GUI向导与真实旧数据仍未验收。
