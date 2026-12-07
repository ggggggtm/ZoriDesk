# ZoriDesk

[![CI](https://github.com/ggggggtm/ZoriDesk/actions/workflows/sandbox-baseline.yml/badge.svg)](https://github.com/ggggggtm/ZoriDesk/actions/workflows/sandbox-baseline.yml)
[![Go 1.25.5](https://img.shields.io/badge/Go-1.25.5-00ADD8?logo=go&logoColor=white)](go.mod)
[![macOS SwiftUI](https://img.shields.io/badge/macOS-14%2B%20SwiftUI-000000?logo=apple&logoColor=white)](apps/macos/Package.swift)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

**本地优先的多 Agent 协作与沙箱执行工作台（Go + SwiftUI）。**

ZoriDesk 将多 Agent 对话、显式团队确认、权限与凭证隔离、事件日志审计和可切换沙箱后端统一在本地工作台中。项目重点解决 **Agent 执行可靠性**（大输出有界控制、取消与孤儿进程回收、创建失败清理）、**受控 Docker 容器沙箱隔离**、**凭据安全脱敏** 与 **无账号跨平台 CI 回归验证**。

[架构与用户路径](docs/ZORIDESK-ARCHITECTURE-GUIDE.md) · [Docker 沙箱样例与实测](docs/DOCKER-SANDBOX-DEMO.md) · [验证指南](VERIFICATION.md) · [项目状态](STATUS.md) · [路线总览](TASKS.md) · [K8s 接入评估](docs/adr/0025-kubernetes-sandbox-evaluation.md)

---

## 核心工程实践与技术亮点

### 1. 沙箱生命周期可靠性与有界资源控制
- **统一 7 能力沙箱契约与单一事实源**：`SandboxBackend`（`Create`/`Exec`/`Cancel`/`Pause`/`Resume`/`Destroy`/`InspectCapabilities`）由 `sandbox.Controller` 统一驱动，所有状态流转落盘到 SQLite WAL Event Journal（[backend.go](internal/sandbox/backend.go)、[reconcile.go](internal/sandbox/reconcile.go)）。
- **固定 64 KiB 零分配环形尾缓冲**：`outputTail` 在命令执行过程中实时排空 `stdout`/`stderr` 并仅保留末尾 64 KiB 计算 SHA-256 摘要，避免大输出撑爆内存或触发 OOM（[output_tail.go](internal/sandbox/output_tail.go)）。
- **取消、孤儿进程组回收与有序暂停/恢复**：`LoopbackBackend` 为每次执行建立独立进程组与有序控制管道协议，解决任务取消或正常退出后的后台子进程残留问题（[loopback.go](internal/sandbox/loopback.go)）。
- **创建失败清理围栏与幂等回收**：创建失败时先写入 `SandboxCreateFailed`，仅在确认后端清理成功后写入 `SandboxDestroyed`；异常残留支持 `Controller.Reconcile` 重试清理，不误伤外源目录或其他实例。

### 2. 受控 Docker 容器沙箱后端（`docker-sandbox-v1`）与边界实测
- **Fail-Closed 安全契约**（[ADR-0024](docs/adr/0024-docker-sandbox-backend-contract.md)、[docker_contract.go](internal/sandbox/docker_contract.go)）：
  - 镜像强制白名单仓库 + `@sha256:<64-hex>` 摘要钉死 + `--pull never`；
  - 默认 `--network none` 断网、`--read-only` 根文件系统、`/tmp` 有界 `noexec,nosuid,nodev` tmpfs、`--cap-drop ALL`、`no-new-privileges:true`、非 root 数值 UID/GID（`65532:65532`）；
  - 规范工作区路径白名单校验（拦截 `/`、`/etc`、`docker.sock`、`.ssh`、应用数据根与软链逃逸，错误不泄露宿主路径）；
  - 6 项受管标签（`io.github.ggggggtm.zoridesk.*`）防接管外源容器；`Pause`/`Resume` 显式返回 `ErrCapabilityUnsupported`，绝不静默回退宿主机。
- **零第三方依赖实现、双后端策略切换与真容器实测**（[docker_backend.go](internal/sandbox/docker_backend.go)、[docker_cli_client.go](internal/sandbox/docker_cli_client.go)、[docker_boundary.go](internal/sandbox/docker_boundary.go)、[sandbox_gate.go](internal/execution/sandbox_gate.go)）：
  - `execution.NewMultiBackendGate` 支持按任务策略在 `loopback` 与 `docker` 后端之间路由切换，目标后端不可用时严格 fail-closed，绝不跨后端静默回退；
  - 在 Colima / Docker Engine `28.4.0`（Linux `6.8.0-64-generic`，cgroup v2）上通过 `-tags=docker_integration -race` 实测 `memory.max`、`memory.swap.max=0`、`pids.max`、`cpu.max`、`/tmp` 超限拒绝、断网、零宿主凭据继承、中途 `Cancel` 与全局 `docker ps -aq` 零残留。
  - 提供免模型凭据、可一键复现的治理演示程序 [cmd/docker-sandbox-demo](cmd/docker-sandbox-demo/main.go) 与实测指南 [DOCKER-SANDBOX-DEMO.md](docs/DOCKER-SANDBOX-DEMO.md)。
- **远端 Kubernetes 沙箱评估**（[ADR-0025](docs/adr/0025-kubernetes-sandbox-evaluation.md)）：从生命周期、调度延迟、RBAC/凭证、CNI `NetworkPolicy`、工作区同步与孤儿清理 6 个维度对比直接 `Job`/`Pod` 与开源 Agent Sandbox CRD，明确当前阶段暂不实现的前提边界。

### 3. 凭据安全、降级启动与并存迁移事务
- **凭据防泄露与诊断脱敏**：排查并封堵调试日志、Provider 错误码回显及诊断导出中的密钥泄露路径；诊断包采用闭集安全阶段白名单与 `0600` 权限落盘（[LocalDiagnosticBundle.swift](apps/macos/Sources/LoomLocalAppCore/LocalDiagnosticBundle.swift)）。
- **可选运行工具启动解耦**：首次启动不再强依赖可选运行工具（Pi/Node），缺失或配置异常时降级暴露闭集健康码，不阻断后台 IPC 与其他已配置后端。
- **可恢复并存安装与显式设置迁移**：实现共享安装/回退/卸载文件事务（含 `SIGTERM`/`SIGKILL` 中断恢复与 `0600` 闭集收据，[desktop-install-transaction.sh](scripts/lib/desktop-install-transaction.sh)）及 5 键白名单非授权设置迁移引擎，Go 与 Swift 计算的 `PreviewDigest` 逐字节一致（[internal/settingsmigration](internal/settingsmigration/migration.go)、[LocalSettingsMigration.swift](apps/macos/Sources/LoomLocalAppCore/LocalSettingsMigration.swift)）。

### 4. 无账号、零跳过双平台 CI 回归流水线
- 自建结构化测试校验器 [internal/testreport](internal/testreport/main.go) 逐条解析 `go test -json`，强制要求全包执行且拒绝任何 `skip`、空测试集或损坏输出。
- GitHub Actions（[.github/workflows/sandbox-baseline.yml](.github/workflows/sandbox-baseline.yml)）双平台持续运行：
  - **Linux (`sandbox`)**：Sandbox 基线 **182** 条 + 启动/Provider/安装/迁移基线 **749** 条，普通与 `-race` 竞态检测全量通过，零跳过；
  - **macOS (`startup-ui`)**：Swift 应用编译 + **95** 项 XCTest 逐项通过，零跳过。

---

## 系统架构与信任边界

```mermaid
flowchart LR
    UI["macOS SwiftUI 工作台<br/>LoomLocalApp / LocalProductStore"]
    IPC["私有 UDS IPC + PeerCred<br/>cmd/loomd + internal/localipc"]
    Mode["模式路由 internal/mode<br/>普通输入恒返 conversation"]
    Team["团队草案与确认<br/>internal/teams + authorization"]
    Exec["执行与权限门控<br/>internal/execution + permissions + credentials"]
    Journal["单一事实源<br/>SQLite WAL Event Journal"]
    SB["sandbox.Controller<br/>64 KiB outputTail + Reconcile"]
    LB["LoopbackBackend<br/>独立进程组 + 有序管道"]
    DK["DockerBackend (docker-sandbox-v1)<br/>断网 · 非 root · 只读根 · cgroup v2"]

    UI --> IPC --> Mode
    Mode -- "普通对话（绝不自动建队/执行）" --> UI
    Mode -- "显式 Agent/Team 触发" --> Team --> Exec --> SB
    SB --> LB
    SB --> DK
    Team --> Journal
    Exec --> Journal
    SB --> Journal
```

- 普通对话经 `internal/mode/router.go` (`Route`) 强制保持在 `ModeConversation`；模型输出只是建议，只有经用户确认草案并签发短期代次授权令牌后，才能进入工具与沙箱执行链路。完整 5 阶段源码导航见 [ZORIDESK-ARCHITECTURE-GUIDE.md](docs/ZORIDESK-ARCHITECTURE-GUIDE.md)。

---

## 快速复现（无需任何模型 API 密钥或云账号）

### 1. 运行离线 Go 回归基线（普通 + `-race`）

```sh
git clone https://github.com/ggggggtm/ZoriDesk.git
cd ZoriDesk

# Sandbox 契约、有界输出、取消回收与 Docker fake client 基线（182 条，零跳过）
bash scripts/verify-sandbox.sh
bash scripts/verify-sandbox.sh --race

# 启动解耦、Provider 脱敏、并存安装事务与设置迁移基线（749 条，零跳过）
bash scripts/verify-startup.sh
bash scripts/verify-startup.sh --race
```

### 2. 运行免凭据 Docker 容器沙箱样例（需本地 Docker / Colima）

```sh
ws_root=$(mktemp -d "${HOME}/.cache/zoridesk-demo.XXXXXX")
trap 'rm -rf -- "$ws_root"' EXIT
chmod 755 "$ws_root"
printf 'zoridesk-demo-fixture\n' > "$ws_root/README.txt" && chmod 644 "$ws_root/README.txt"

# 使用本机已缓存的公开 @sha256 摘要钉死镜像（--pull never，绝不隐式拉网）
go run -mod=readonly ./cmd/docker-sandbox-demo \
  --image 'alpine@sha256:28bd5fe8b56d1bd048e5babf5b10710ebe0bae67db86916198a6eec434943f8b' \
  --workspace "$ws_root"
```

实测输出摘要（Colima / Docker `28.4.0`，cgroup v2，退出后受管容器零残留）：

```text
ZoriDesk Docker Sandbox Demo (docker-sandbox-v1)
Caps:       create, exec, cancel, destroy

Measured Demo Steps:
  [PASS] boundary_self_check    exit=0 (uid/gid=65532, CapEff=0, NoNewPrivs=1, network=lo-only, memory=64MiB(no-swap), cpu=0.5, pids=64)
  [PASS] readonly_enforcement   exit=1 (writes to /etc and /workspace rejected with non-zero exit code)
  [PASS] pause_fail_closed      (Pause returned ErrCapabilityUnsupported without host fallback)
  [PASS] destroy_and_reconcile  (container destroyed via Controller, Reconcile confirmed destroyed=true, docker inspect confirmed absent)
```

更多真容器边界实测命令（`-tags=docker_integration -race`）见 [docs/DOCKER-SANDBOX-DEMO.md](docs/DOCKER-SANDBOX-DEMO.md)。

---

## 核心目录导览

| 路径 | 说明 |
| --- | --- |
| `internal/sandbox/` | 7 能力沙箱接口、`Controller`、64 KiB `outputTail`、`LoopbackBackend` 与 `DockerBackend` |
| `cmd/docker-sandbox-demo/` | 免模型凭据的 Docker 沙箱治理与边界演示程序 |
| `internal/testreport/` | `go test -json` 结构化零跳过结果校验器 |
| `internal/settingsmigration/` | 闭集非授权设置迁移契约与原子事务引擎（Go） |
| `internal/productidentity/` | 并存产品身份、私有数据根与防串连校验 |
| `internal/execution/` | 工具执行适配器与 `SandboxGate` 准入控制 |
| `internal/mode/` · `internal/teams/` · `internal/authorization/` | 对话/执行模式隔离、团队草案确认与短期代次授权 |
| `internal/journal/` · `internal/evidence/` | SQLite WAL Append-Only 事件日志与内容寻址证据存储 |
| `apps/macos/` | macOS 14+ SwiftUI 工作台、诊断脱敏导出与服务生命周期状态机 |
| `scripts/` | 离线验证脚本（`verify-sandbox.sh` / `verify-startup.sh` / `verify-startup-ui.sh`）与安装/卸载共享事务 |
| `docs/adr/` | 架构决策记录（含 ZoriDesk 新增 [ADR-0023](docs/adr/0023-zoridesk-side-by-side-installation.md)、[ADR-0024](docs/adr/0024-docker-sandbox-backend-contract.md)、[ADR-0025](docs/adr/0025-kubernetes-sandbox-evaluation.md)） |

---

## 上游来源、独立演进边界与已知限制

ZoriDesk 基于开源项目 [tttboy123/loom](https://github.com/tttboy123/loom)（Apache-2.0，初始化基线 `dae84547`）独立演进，保留完整上游历史与版权说明。为避免误解，下表明确划清边界：

| 类别 | 具体范围 |
| --- | --- |
| **上游继承基础** | 桌面壳与本地 UDS IPC 框架、Harness Gateway 协议、团队编排/权限/事件日志核心模型与 `SandboxBackend` 7 能力接口（为保持升级兼容，沿用 `cmd/loomd` 与 Go module 名，详见 [ADR-0023](docs/adr/0023-zoridesk-side-by-side-installation.md)）。上游历史文档已归档在 [docs/archive/upstream/](docs/archive/upstream/)。 |
| **ZoriDesk 独立演进** | 基于基线完成 **80+ 次独立提交（`+14.7k` 行代码与测试）**：零跳过双平台 CI 与 `internal/testreport`、64 KiB 环形尾缓冲 `outputTail`、有序管道暂停/恢复与进程组回收、创建失败清理重试、可选运行工具降级启动、日志/Provider 凭证脱敏与诊断导出加固、桌面品牌统一、可恢复安装/卸载事务与 Go/Swift 设置迁移引擎、完整 `DockerBackend` + 真容器边界实测与免凭据 Demo、Kubernetes 接入评估与端到端架构指南。 |
| **当前明确边界（未覆盖）** | ① `LoopbackBackend` 为宿主机进程，**非安全隔离**；`DockerBackend` 为共享 Linux/Colima 内核的容器级隔离，**不宣称 VM 级或生产多租户内核逃逸隔离**；② `BackendGate` 已支持 `loopback`/`docker` 按策略路由切换，但 macOS SwiftUI 设置界面尚未提供图形化切换开关；③ 真实 Developer ID 代码签名打包、宿主系统 `SMAppService` 实装、GUI 设置迁移向导与真实模型 API 端到端测试尚未执行；④ 尚未发布正式 Release 版本。 |

## License

[Apache-2.0](LICENSE)
