# ZoriDesk

**本地优先的多 Agent 协作与执行工作台。**

Local-first multi-agent workspace, built with Go and SwiftUI.

ZoriDesk 将 Agent 对话、任务协作、执行审批和结果追踪放在同一个桌面工作台中。面向开发者，逐步探索更清晰的运行工具接入、更可靠的任务执行和可切换的沙箱后端。

> **项目状态：持续建设（未发布版本）。** 已建立零跳过的双平台验证基线与 CI（Sandbox 182 条、启动/Provider/迁移 749 条 Go 普通/race 与 macOS 95 项 XCTest），完成有界范围内的品牌统一、并存安装/卸载/显式非授权设置迁移契约，以及受控 Docker 容器沙箱后端（`docker-sandbox-v1`）与免凭据可运行样例；真实 Developer ID 签名打包、宿主 `SMAppService` 实装、GUI 迁移向导与真实模型端到端运行仍未验证。

[当前状态](STATUS.md) · [详细任务队列](TASKS.md) · [架构与用户路径](docs/ZORIDESK-ARCHITECTURE-GUIDE.md) · [验证入口](VERIFICATION.md) · [Docker 样例](docs/DOCKER-SANDBOX-DEMO.md) · [K8s 评估](docs/adr/0025-kubernetes-sandbox-evaluation.md) · [维护规则](AGENTS.md) · [贡献指南](CONTRIBUTING.md) · [历史架构参考](docs/ARCHITECTURE.md) · [许可证](LICENSE)

## 解决什么问题

使用多个 Agent 工具完成开发任务时，对话、执行环境、权限和结果容易分散。ZoriDesk 希望让这些环节保持可理解、可干预和可追踪：

1. 在桌面端开始对话，选择运行工具和模型服务。
2. 将明确目标组织为 Mission（任务），审核 Agent 团队与执行配置。
3. 在受控权限下执行，查看各 Agent 的状态与输出。
4. 检查结果与执行记录，在失败或阻塞时提供指导并继续。

普通对话不会自动创建团队；模型输出是建议，不是执行授权。

## 已有代码基础

以下能力继承自上游实现，不代表 ZoriDesk 新增，也不代表已在当前环境验证：

| 模块 | 作用 |
| --- | --- |
| macOS 工作台 | SwiftUI 对话、Mission 与运行工具配置界面 |
| Go 后台服务 | 本地接口、任务协调、权限判断和执行管理 |
| Harness 适配 | 对接 Codex、Claude Code、OpenCode、Pi 等 Agent 工具 |
| 任务与验收 | 团队任务组织、执行状态、结果证据和人工干预 |
| 本地状态 | SQLite 事件记录，以及可重建的查询视图 |
| 凭证管理 | 凭证存储、短期使用授权和本地通信边界 |
| 沙箱接口 | 创建、执行、取消、暂停、恢复、销毁的后端抽象 |

**沙箱边界：** 当前 `LoopbackBackend` 通过本机进程执行，不是安全隔离环境；新增的 `DockerBackend`（`docker-sandbox-v1`，详见 [Docker 样例与能力矩阵](docs/DOCKER-SANDBOX-DEMO.md)）提供共享内核的受控容器隔离（默认断网、只读根、非 root、资源上限与零残留回收），**不宣称 VM 级或生产多租户内核逃逸隔离**；Kubernetes 接入已完成评估并暂缓实现，详见 [ADR-0025](docs/adr/0025-kubernetes-sandbox-evaluation.md)。

## 改进路线

按小范围、可验证的变化逐步推进，不以提交数量作为目标。

- [x] 建立 ZoriDesk 仓库，保留既有代码与提交历史（Q00–Q03）。
- [x] 整理项目定位、源码导航与完整用户路径边界（Q04，详见 [ZORIDESK-ARCHITECTURE-GUIDE.md](docs/ZORIDESK-ARCHITECTURE-GUIDE.md)）。
- [x] 统一用户可见品牌与有界并存安装/卸载/显式非授权设置迁移契约（Q06–Q08；真实签名安装、宿主 `SMAppService` 与 GUI 向导仍为未覆盖边界）。
- [x] 建立无需真实模型账号的双平台测试基线、CI 与结构化零跳过校验（Q05）。
- [x] 解耦首次启动与可选运行工具（Pi/Node）的依赖，完善闭集诊断与凭证脱敏（Q11–Q12）。
- [x] 落地 64 KiB 实时有界输出、取消、超时与创建失败清理回归（Q09–Q10）。
- [x] 实现受控 Docker 容器沙箱后端（`docker-sandbox-v1`）、真容器边界实测与免凭据可运行样例（Q13–Q15）。
- [x] 完成远端 Kubernetes 沙箱接入评估（Q16，详见 [ADR-0025](docs/adr/0025-kubernetes-sandbox-evaluation.md)；当前结论暂不实现，待维护者按前提确认后再决定是否立项）。

每项计划在实现和验证后再标记完成；性能数字、兼容性和安全性结论以实际测试为准。

## 源码导航

| 路径 | 内容 |
| --- | --- |
| `apps/macos/` | 桌面应用与 SwiftUI 界面 |
| `cmd/loomd/` | 后台服务入口与组件装配 |
| `internal/app/` | 任务和配置协调 |
| `internal/harnessgateway/` | Agent 工具会话与生命周期管理 |
| `internal/runtime/` | 运行工具发现与适配 |
| `internal/execution/` | 工具执行与策略检查 |
| `cmd/docker-sandbox-demo/` | 免模型凭据的 Docker 沙箱治理样例 |
| `internal/sandbox/` | 沙箱接口、控制器、`LoopbackBackend` 与 `DockerBackend` |
| `internal/settingsmigration/` | 显式非授权设置迁移契约与事务 |
| `internal/credentials/` | 凭证管理 |
| `internal/journal/` | 事件持久化 |
| `internal/projection/` | 状态查询视图 |

建议先阅读 [ZORIDESK-ARCHITECTURE-GUIDE.md](docs/ZORIDESK-ARCHITECTURE-GUIDE.md)，再沿“对话 → 明确执行意图 → 团队确认 → 任务执行 → 证据与审查”链路定位源码。

## 开发起点

当前 macOS 应用面向 macOS 14+、Apple silicon；Swift 工具链要求见 `apps/macos/Package.swift`，Go 版本要求见 `go.mod`（当前声明 Go 1.25.5）。运行工具及其依赖需要单独配置。

```sh
git clone https://github.com/ggggggtm/ZoriDesk.git
cd ZoriDesk
bash scripts/verify-sandbox.sh
bash scripts/verify-startup.sh
```

修改前阅读 [AGENTS.md](AGENTS.md)、[STATUS.md](STATUS.md) 与 [VERIFICATION.md](VERIFICATION.md)；历史架构和开发文档可辅助理解。`docs/CURRENT.md`、`CHANGELOG.md` 和 `.loom-evidence/` 中的既有验收记录属于上游历史，不代表本项目已经复验或发布；未经明确授权不消耗模型额度。

## 来源与许可

ZoriDesk 基于 [Loom](https://github.com/tttboy123/loom) 演进，初始化基线为 `dae84547bba0b9a429e5ad5dfd12b85505f94bc4`。保留上游提交历史及必要版权说明，使用 [Apache-2.0](LICENSE) 许可证。

本 README 由 ZoriDesk 维护者于 2026-10-13 为项目初始化改写；后续独立改动以本仓库的实际提交和验证记录为准。
