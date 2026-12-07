# ZoriDesk 路线与里程碑总览

更新日期：2026-12-07。第一阶段 17 项核心工程任务（`Q00`–`Q16`）已全部按有界验收标准完成并合入 `main`；详细的过程验收记录已归档至 [docs/archive/maintenance-log/TASKS-history.md](docs/archive/maintenance-log/TASKS-history.md)。

## 第一阶段完成清单（17 / 17 `done`）

| 编号 | 主题 | 状态 | 核心交付与验收证据 |
| --- | --- | --- | --- |
| Q00 | 开发环境与依赖校验 | done | 独立仓库、锁定公开 Go 依赖校验与 Swift 清单核验 |
| Q01 | 仓库规则与安全边界 | done | [AGENTS.md](AGENTS.md) 保留 8 项安全不变量与 Apache-2.0 来源说明 |
| Q02 | 状态与路线入口 | done | [README.md](README.md)、[STATUS.md](STATUS.md) 与本文 |
| Q03 | 贡献指南与模板 | done | [CONTRIBUTING.md](CONTRIBUTING.md) 与 `.github/` 模板 |
| Q04 | 全链路架构与源码导航 | done | [ZORIDESK-ARCHITECTURE-GUIDE.md](docs/ZORIDESK-ARCHITECTURE-GUIDE.md) 覆盖 5 阶段路径与 6 条信任边界（`e55dcd5`，[CI 47803363443](https://github.com/ggggggtm/ZoriDesk/actions/runs/47803363443)） |
| Q05 | 无账号零跳过测试基线与 CI | done | `internal/testreport` 结构化校验器 + `scripts/verify-sandbox.sh` + GitHub Actions 双平台流水线 |
| Q06 | 用户可见品牌统一 | done | 窗口、侧栏、隔离原生菜单、设置/错误/Mission 文案统一（`68e6ce2`，[CI 43842215266](https://github.com/ggggggtm/ZoriDesk/actions/runs/43842215266)） |
| Q07 | 并存安装、卸载与服务标识 | done | [ADR-0023](docs/adr/0023-zoridesk-side-by-side-installation.md)、身份隔离（`dc8c4c9`）、可恢复安装事务（`e486e58`）、卸载与 `SMAppService` 注销（`d259508`，[CI 47741901862](https://github.com/ggggggtm/ZoriDesk/actions/runs/47741901862)） |
| Q08 | 数据隔离与显式设置迁移 | done | `zoridesk-settings-export-v1` 5 键非授权设置迁移契约与 Go/Swift 一致事务（`f7bcf3c`，[CI 47744519368](https://github.com/ggggggtm/ZoriDesk/actions/runs/47744519368)） |
| Q09 | 64 KiB 实时有界输出 | done | `internal/sandbox/output_tail.go` 固定环形缓冲 + 零分配写入与重放回归 |
| Q10 | 取消、超时与创建失败回收 | done | 有序控制管道暂停/恢复、独立进程组回收与 `SandboxCreateFailed` 清理围栏（`98181f6`，[CI 40870981799](https://github.com/ggggggtm/ZoriDesk/actions/runs/40870981799)） |
| Q11 | 可选运行工具与启动解耦 | done | 缺失/错误配置 Pi/Node 降级启动与 API/Swift 闭集健康码（[CI 40996224960](https://github.com/ggggggtm/ZoriDesk/actions/runs/40996224960)） |
| Q12 | 可操作诊断与凭据脱敏 | done | 调试日志、Provider 错误码凭证回显封堵与 `0600` 闭集诊断导出（[CI 41408923302](https://github.com/ggggggtm/ZoriDesk/actions/runs/41408923302)） |
| Q13 | Docker 沙箱后端契约 | done | [ADR-0024](docs/adr/0024-docker-sandbox-backend-contract.md) 与 `internal/sandbox/docker_contract.go`（`22f07d4`，[CI 47765051477](https://github.com/ggggggtm/ZoriDesk/actions/runs/47765051477)） |
| Q14 | Docker 最小执行闭环 | done | `DockerBackend` + `DockerCLIClient` + 受控真容器集成测试（`e60692c`，[CI 47770402191](https://github.com/ggggggtm/ZoriDesk/actions/runs/47770402191)） |
| Q15 | Docker 边界实测与免凭据样例 | done | `SandboxCapabilityMatrix()`、cgroup v2/断网/降权/只读/零凭据/取消真容器实测与 `cmd/docker-sandbox-demo`（`6557a52`，[CI 47796566827](https://github.com/ggggggtm/ZoriDesk/actions/runs/47796566827)） |
| Q16 | Kubernetes 接入评估 | done | [ADR-0025](docs/adr/0025-kubernetes-sandbox-evaluation.md) 评估文档收口，当前结论暂不实现（`e55dcd5`，[CI 47803363443](https://github.com/ggggggtm/ZoriDesk/actions/runs/47803363443)） |

## 后续候选方向（第二阶段，待按需排期）

- 将 `DockerBackend` 接入 `cmd/loomd` 的 `BackendGate` 及 SwiftUI 设置/执行面板，支持在桌面端直接切换容器后端；
- 为 `internal/settingsmigration` 补齐 SwiftUI 显式导入向导弹窗；
- 执行真实 Developer ID 代码签名打包、宿主 `SMAppService` 实装与首个预览版（`v0.1.0-alpha`）发布准备；
- 仅在出现强隔离 `RuntimeClass`（Kata/gVisor）或远端算力卸载需求时，按 [ADR-0025](docs/adr/0025-kubernetes-sandbox-evaluation.md) 前提另行立项 Kubernetes 后端。
