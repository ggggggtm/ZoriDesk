# ZoriDesk 无账号验证与实测指南

本文说明如何在**不配置任何模型 API 密钥或云账号**的前提下本地复现 ZoriDesk 的全部自动化校验、真容器边界测试与免凭据 Demo。完整的逐阶段历史测试记录见 [docs/archive/maintenance-log/VERIFICATION-history.md](docs/archive/maintenance-log/VERIFICATION-history.md)。

## 1. 离线验证命令（零网络、零跳过）

所有脚本默认强制 `GOTOOLCHAIN=local`、`GOWORK=off`、`GOFLAGS=-mod=readonly`、`GOPROXY=off`，并通过 [internal/testreport](internal/testreport/main.go) 解析 `go test -json` 拒绝任何 `skip`、缺包、空测或损坏输出。

```sh
# 1. Sandbox 契约、64 KiB 环形尾缓冲、取消回收与 Docker fake client（182 条）
bash scripts/verify-sandbox.sh
bash scripts/verify-sandbox.sh --race

# 2. 启动解耦、Provider 脱敏、产品隔离、安装/卸载事务与设置迁移（749 条）
bash scripts/verify-startup.sh
bash scripts/verify-startup.sh --race

# 3. macOS SwiftUI 构建与 95 项 XCTest 门禁（需带完整 Xcode 的 macOS 环境）
bash scripts/verify-startup-ui.sh
```

## 2. 受控真容器边界测试与免凭据样例（需本地 Docker / Colima）

默认 CI 为离线无跳过基线，不连接 Docker daemon；在具备本地 Docker / Colima 与本地缓存公开摘要钉死镜像（`--pull never`）的环境中，可运行完整真容器实测：

```sh
ws_root=$(mktemp -d "${HOME}/.cache/zoridesk-verify.XXXXXX")
trap 'rm -rf -- "$ws_root"' EXIT
chmod 755 "$ws_root"

# 真容器执行与边界实测（-race）
ZORIDESK_DOCKER_TEST_IMAGE='alpine@sha256:28bd5fe8b56d1bd048e5babf5b10710ebe0bae67db86916198a6eec434943f8b' \
ZORIDESK_DOCKER_TEST_WORKSPACE_ROOT="$ws_root" \
GOTOOLCHAIN=local GOWORK=off GOPROXY=off \
  go test -mod=readonly -tags=docker_integration -race -v -count=1 \
  ./internal/sandbox -run '^TestDockerLive'

# 免凭据治理样例（文本与 --json 模式）
GOTOOLCHAIN=local GOWORK=off GOPROXY=off \
  go run -mod=readonly ./cmd/docker-sandbox-demo \
  --image 'alpine@sha256:28bd5fe8b56d1bd048e5babf5b10710ebe0bae67db86916198a6eec434943f8b' \
  --workspace "$ws_root"

# 校验零容器残留
docker ps -aq --filter 'label=io.github.ggggggtm.zoridesk.managed=true'
```

## 3. 最近一次实测结果汇总（2026-12-07）

| 检查项 | 运行环境 | 实测结果 |
| --- | --- | --- |
| `verify-sandbox.sh`（普通 & `--race`） | macOS arm64 (Go 1.26.2) & Ubuntu CI (Go 1.25.5) | 各 **182** 条 test/subtest 通过，零跳过 |
| `verify-startup.sh`（普通 & `--race`） | macOS arm64 & Ubuntu CI | 各 **749** 条 test/subtest（8 包）通过，零跳过 |
| `verify-startup-ui.sh` | macOS GitHub Actions runner | Swift 编译 + **95** 项 XCTest 逐项通过，零跳过 |
| `TestDockerLive*`（`-tags=docker_integration -race`） | 本机 Colima / Docker `28.4.0`（`arm64/linux`，cgroup v2） | 两项均通过（1.53s + 1.34s）：实证 `uid/gid=65532`、`CapEff=0`、`NoNewPrivs=1`、只读 `/etc` 与 `/workspace`、`/tmp` `noexec` 且写 `12 MiB` 超 `8 MiB` 被拒、仅 `lo` 断网、`memory.max=33554432`/`memory.swap.max=0`/`pids.max=32`/`cpu.max="50000 100000"`、`128 KiB` 流精确收敛为 `64 KiB` 尾摘要、宿主注入虚构密钥零继承、中途 `Cancel` 返回 `context.Canceled`、全局受管容器零残留 |
| `cmd/docker-sandbox-demo`（文本 & `--json`） | 本机 Colima / Docker `28.4.0` | 全部 4 步 `PASS`，退出后 `leftover_managed_containers=none` |

## 4. 明确未覆盖范围

- 未执行真实 Developer ID 代码签名打包、宿主系统 `SMAppService` 实装、GUI 设置迁移向导与真实旧 Loom 数据读取；
- 未执行真实付费模型 API 与完整桌面 GUI 端到端测试；
- `DockerBackend` 仅提供共享内核容器级隔离，不宣称 VM 级或生产多租户内核逃逸防护；详情见 [docs/DOCKER-SANDBOX-DEMO.md](docs/DOCKER-SANDBOX-DEMO.md)。
