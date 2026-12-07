# ZoriDesk 项目状态

更新日期：2026-12-07。本文汇总 ZoriDesk 当前已验证的工程事实与能力边界；详细的历史迭代记录保存在 [docs/archive/maintenance-log/STATUS-history.md](docs/archive/maintenance-log/STATUS-history.md)。

## 当前已验证能力

| 模块 | 状态 | 实测证据 |
| --- | --- | --- |
| **双平台零跳过 CI** | 已验证 | `main` (`e55dcd5`) [CI 47803363443](https://github.com/ggggggtm/ZoriDesk/actions/runs/47803363443)：Linux `sandbox`（2m 50s）与 macOS `startup-ui`（2m 0s）均通过，零跳过 |
| **Sandbox 可靠性（Q05 / Q09 / Q10）** | 已验证 | `scripts/verify-sandbox.sh` 普通与 `-race` 各 **182** 条记录无跳过；覆盖 64 KiB `outputTail` 零分配环形缓冲、进程组回收、有序管道暂停/恢复、创建失败清理围栏与 `Reconcile` |
| **Docker 容器沙箱（Q13 / Q14 / Q15）** | 已验证 | [ADR-0024](docs/adr/0024-docker-sandbox-backend-contract.md)、`DockerBackend` + `DockerCLIClient` + 能力矩阵；Colima/Docker `28.4.0`（`arm64/linux`，cgroup v2）实跑 `-tags=docker_integration -race` 与 `cmd/docker-sandbox-demo` 全过且全局受管容器零残留 |
| **启动解耦与凭据脱敏（Q11 / Q12）** | 已验证 | `scripts/verify-startup.sh` 普通与 `-race` 各 **749** 条记录无跳过；覆盖 Pi/Node 缺失降级启动、闭集健康码、调试日志与 Provider 凭证回显脱敏及 `0600` 安全诊断导出 |
| **品牌、并存安装与设置迁移（Q06 / Q07 / Q08）** | 有界验证 | macOS 95 项 XCTest 门禁通过；共享安装/回退/卸载文件事务、Swift `SMAppService` 注销状态机与 Go/Swift 摘要逐字节一致的 5 键非授权设置迁移事务均已覆盖 |
| **Kubernetes 接入评估（Q16）** | 评估收口 | [ADR-0025](docs/adr/0025-kubernetes-sandbox-evaluation.md) 完成直接 `Job`/`Pod` vs 开源 Agent Sandbox CRD 6 维度对比，结论为当前阶段暂不实现 |
| **全链路架构与源码导航（Q04）** | 已交付 | [ZORIDESK-ARCHITECTURE-GUIDE.md](docs/ZORIDESK-ARCHITECTURE-GUIDE.md) 与 [README.md](README.md) 完整映射 5 阶段用户路径与 6 条信任边界 |

## 明确的能力边界（未覆盖范围）

1. **隔离层级**：`LoopbackBackend` 是宿主机进程，非安全隔离边界；`DockerBackend` 提供共享内核的容器级隔离，**不宣称 VM 级硬件隔离或生产多租户内核逃逸防护**。
2. **桌面端 UI 边界**：`execution.NewMultiBackendGate` 已支持在 `loopback` 与 `docker` 之间按任务策略路由切换并严格 fail-closed，但 macOS SwiftUI 设置面板尚未提供图形化后端切换开关；设置迁移引擎尚未接入 SwiftUI 向导弹窗。
3. **打包签名与真实环境 E2E**：尚未执行真实 Developer ID 代码签名打包、宿主系统 `SMAppService` 实装、真实旧 Loom 数据读取与真实模型 API 端到端测试；尚未发布正式版本。

## 历史记录归档

- ZoriDesk 完整迭代与验收流水账：[docs/archive/maintenance-log/STATUS-history.md](docs/archive/maintenance-log/STATUS-history.md)
- 上游 Loom（基线 `dae84547`）历史文档：[docs/archive/upstream/](docs/archive/upstream/)
