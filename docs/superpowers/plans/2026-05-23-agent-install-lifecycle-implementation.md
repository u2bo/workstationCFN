# Agent Install Lifecycle Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 为 Linux 与 Windows Agent 增加正式的预检、安装、升级、卸载脚本链路，并让控制台、发布包与自动化测试完整支持这套生命周期能力。

**Architecture:** 保持当前 Go 控制面与 Go Agent 主体不变，在 `scripts/` 下补齐 Linux/Windows 生命周期脚本，并由控制面通过静态路由直接分发这些脚本。安装与升级脚本统一写入 Markdown/JSON 报告，安装后在本地目录保留 `upgrade` 与 `uninstall` 维护脚本；控制台生成的接入命令切换为调用正式脚本入口。

**Tech Stack:** Go, PowerShell, Bash, systemd, Windows Service, Node.js built-in test runner, existing release packaging scripts.

---

## File Structure

### New files

- `scripts/preflight-agent.sh`：Linux Agent 独立预检入口，负责参数检查、环境检查、报告输出。
- `scripts/upgrade-agent.sh`：Linux Agent 升级入口，读取现有配置、刷新二进制与本地维护脚本、输出升级报告。
- `scripts/preflight-agent.ps1`：Windows Agent 独立预检入口，负责管理员权限、目录、网络、服务能力等检查与报告输出。
- `scripts/install-agent.ps1`：Windows Agent 正式安装入口，替代控制台拼接的长 `EncodedCommand`。
- `scripts/upgrade-agent.ps1`：Windows Agent 升级入口，复用现有配置，刷新程序与维护脚本。
- `scripts/uninstall-agent.ps1`：Windows Agent 卸载入口，停止并删除服务，按开关决定是否保留配置和日志。

### Modified files

- `scripts/install-agent.sh`：从“单体安装脚本”调整为“安装编排脚本”，复用预检/报告约定，安装后落地本地维护脚本。
- `scripts/uninstall-agent.sh`：补齐正式卸载参数、默认保留配置/日志、卸载报告、可选删除 k3s agent。
- `cmd/workstation-server/server.go`：新增 `.sh` / `.ps1` 生命周期脚本静态路由。
- `cmd/workstation-server/full.go`：更新 Windows/Linux 接入命令生成逻辑，Windows 改为下载并执行 `install-agent.ps1`。
- `cmd/workstation-server/main_test.go`：更新 join command 与静态路由测试，覆盖新脚本路径与命令格式。
- `scripts/acceptance.static.test.cjs`：增加新脚本存在性、关键参数、报告路径、本地维护脚本刷新等静态断言。
- `scripts/package-release.ps1`：确认发布包包含所有新增脚本；如有缺失则补齐 manifest 字段或复制逻辑。
- `README.md`、`docs/operations/pilot-deployment-guide.md`、`docs/product/mvp-acceptance-checklist-and-gap-plan.md`：同步新的 Agent 生命周期入口与验收说明。

### Existing files referenced during execution

- `cmd/workstation-server/main.go`
- `cmd/workstation-server/p0_test.go`
- `scripts/build-agents.ps1`
- `docs/superpowers/specs/2026-05-23-agent-install-preflight-report-design.md`

## Implementation Notes

- 统一只使用 `upgrade` 命名，不保留 `update-agent.*` 别名。
- Linux 默认落地：
  - `/opt/workstation-cfn/upgrade-agent.sh`
  - `/opt/workstation-cfn/uninstall-agent.sh`
- Windows 默认落地：
  - `C:\ProgramData\WorkstationCFN\upgrade-agent.ps1`
  - `C:\ProgramData\WorkstationCFN\uninstall-agent.ps1`
- 安装、升级、卸载、预检都必须输出 Markdown 与 JSON 报告。
- 失败时也要尽量生成报告，且不得把 token 明文写入报告。
- 当前工作区不是 Git 仓库；下面任务中的 commit 步骤仅在后续进入 Git 工作树时执行。

### Task 1: Add Static Tests for the New Lifecycle Contract

**Files:**
- Modify: `scripts/acceptance.static.test.cjs`
- Test: `scripts/acceptance.static.test.cjs`

- [ ] **Step 1: 为脚本矩阵写失败测试**

在 `scripts/acceptance.static.test.cjs` 新增断言，要求以下文件必须存在并可读取：

- `scripts/preflight-agent.sh`
- `scripts/install-agent.sh`
- `scripts/upgrade-agent.sh`
- `scripts/uninstall-agent.sh`
- `scripts/preflight-agent.ps1`
- `scripts/install-agent.ps1`
- `scripts/upgrade-agent.ps1`
- `scripts/uninstall-agent.ps1`

同时断言：

- Linux 脚本包含 `/opt/workstation-cfn/upgrade-agent.sh`
- Linux 脚本包含 `/opt/workstation-cfn/uninstall-agent.sh`
- Windows 脚本包含 `C:\\ProgramData\\WorkstationCFN\\upgrade-agent.ps1`
- Windows 脚本包含 `C:\\ProgramData\\WorkstationCFN\\uninstall-agent.ps1`
- 不允许出现 `update-agent.sh` 或 `update-agent.ps1`

- [ ] **Step 2: 运行测试确认先失败**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: FAIL，报错缺少新增脚本或缺少新断言要求的内容。

- [ ] **Step 3: 用最小改动保留失败状态并提交测试壳**

只提交测试，不创建占位脚本；保持测试仍失败，确保后续实现有真实驱动力。

- [ ] **Step 4: 再跑一次测试确认失败稳定**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: FAIL，失败点与新增生命周期脚本相关。

- [ ] **Step 5: Commit**

```bash
git add scripts/acceptance.static.test.cjs
git commit -m "test: define agent lifecycle script contract"
```

### Task 2: Refactor Linux Install Script Around Shared Lifecycle Behavior

**Files:**
- Modify: `scripts/install-agent.sh`
- Test: `scripts/acceptance.static.test.cjs`

- [ ] **Step 1: 扩展失败测试覆盖 Linux 安装新行为**

在 `scripts/acceptance.static.test.cjs` 为 `scripts/install-agent.sh` 增加断言，要求脚本显式包含：

- 预检入口调用，例如 `preflight-agent.sh`
- 本地维护脚本复制或下载逻辑：`upgrade-agent.sh`、`uninstall-agent.sh`
- 报告目录：`/var/lib/workstation-cfn/agent-install-evidence`
- 同时产出 `agent-install-report.md` 与 `agent-install-report.json`
- 首次安装 `--once` 注册
- `systemctl enable --now workstation-cfn-agent.service`

- [ ] **Step 2: 运行单测确认失败**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: FAIL，提示 Linux 安装脚本尚未具备预检/JSON 报告/维护脚本落地能力。

- [ ] **Step 3: 以最小实现改造 `scripts/install-agent.sh`**

实现要点：

- 保留现有基础参数：`--server`、`--token`、`--node-type`、`--skip-k3s`、`--config`、`--log-file`；k3s join 配置由平台接口下发，不再放入接入命令。
- 安装开始即初始化时间戳、报告目录、退出 trap
- 调用 `scripts/preflight-agent.sh` 或内嵌统一预检函数并保存结果
- 下载 Agent 二进制后，把 `upgrade-agent.sh` 与 `uninstall-agent.sh` 放入 `/opt/workstation-cfn/`
- 首次安装调用 `--once` 完成注册
- 刷新并启动 systemd 服务
- 输出 Markdown + JSON 安装报告

- [ ] **Step 4: 运行静态测试验证通过**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: PASS（与 Linux 安装脚本新增断言相关部分）。

- [ ] **Step 5: 做一次 Bash 语法检查**

Run: `bash -n scripts/install-agent.sh`

Expected: 无输出，退出码 0。

- [ ] **Step 6: Commit**

```bash
git add scripts/install-agent.sh scripts/acceptance.static.test.cjs
git commit -m "feat: refactor linux agent install lifecycle"
```

### Task 3: Add Linux Preflight and Upgrade Scripts

**Files:**
- Create: `scripts/preflight-agent.sh`
- Create: `scripts/upgrade-agent.sh`
- Modify: `scripts/install-agent.sh`
- Test: `scripts/acceptance.static.test.cjs`

- [ ] **Step 1: 为 Linux 预检/升级增加失败测试**

在 `scripts/acceptance.static.test.cjs` 增加断言，要求：

- `preflight-agent.sh` 包含 root/systemd/curl/目录可写性检查
- `preflight-agent.sh` 支持 `gpu|npu|cpu`
- `preflight-agent.sh` 输出 `agent-preflight-report.md` 和 `agent-preflight-report.json`
- `upgrade-agent.sh` 从现有 `agent.json` 读取 `server`
- `upgrade-agent.sh` 刷新 `upgrade-agent.sh` 与 `uninstall-agent.sh`
- `upgrade-agent.sh` 重启 `workstation-cfn-agent.service`
- `upgrade-agent.sh` 输出 `agent-upgrade-report.md` 和 `agent-upgrade-report.json`

- [ ] **Step 2: 运行测试确认失败**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: FAIL，提示 Linux 预检/升级脚本不存在或缺少关键结构。

- [ ] **Step 3: 创建 `scripts/preflight-agent.sh` 最小实现**

实现要点：

- 解析通用参数：`--server`、`--token`、`--node-type`、`--config`、`--log-file`、`--report-dir`
- 检查 root 权限、`systemctl`、`journalctl`、`curl`、安装/配置/日志/报告目录可写
- 检查控制面 `/healthz`
- 视 `node-type` 执行 GPU/NPU/k3s 相关 warning/failed 级别检查
- 输出 Markdown + JSON 报告

- [ ] **Step 4: 创建 `scripts/upgrade-agent.sh` 最小实现**

实现要点：

- 不要求重新输入 token
- 从现有配置读取 `server`、`node_type`
- 下载新二进制到临时文件后原子替换
- 刷新本地 `upgrade-agent.sh` 与 `uninstall-agent.sh`
- 重启服务并写升级报告

- [ ] **Step 5: 跑静态测试验证通过**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: PASS（Linux 预检/升级相关断言）。

- [ ] **Step 6: 做 Bash 语法检查**

Run: `bash -n scripts/preflight-agent.sh`

Expected: 无输出，退出码 0。

Run: `bash -n scripts/upgrade-agent.sh`

Expected: 无输出，退出码 0。

- [ ] **Step 7: Commit**

```bash
git add scripts/preflight-agent.sh scripts/upgrade-agent.sh scripts/install-agent.sh scripts/acceptance.static.test.cjs
git commit -m "feat: add linux agent preflight and upgrade scripts"
```

### Task 4: Formalize Linux Uninstall Behavior and Reports

**Files:**
- Modify: `scripts/uninstall-agent.sh`
- Test: `scripts/acceptance.static.test.cjs`

- [ ] **Step 1: 为 Linux 卸载脚本补失败测试**

在 `scripts/acceptance.static.test.cjs` 增加断言，要求 `scripts/uninstall-agent.sh` 包含：

- 停止并禁用 `workstation-cfn-agent.service`
- 默认保留配置与日志
- `PRESERVE_CONFIG`
- `REMOVE_K3S_AGENT`
- `agent-uninstall-report.md`
- `agent-uninstall-report.json`
- 彻底清理模式下删除本地 `upgrade-agent.sh` 与 `uninstall-agent.sh`

- [ ] **Step 2: 运行测试确认失败**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: FAIL，提示 Linux 卸载脚本未满足正式报告与保留策略。

- [ ] **Step 3: 实现 `scripts/uninstall-agent.sh` 最小改造**

实现要点：

- 幂等停止服务；服务不存在时继续
- 默认保留 `agent.json`、日志、证据目录
- 支持 `PRESERVE_CONFIG=0` 删除配置
- 支持 `REMOVE_K3S_AGENT=1` 卸载 k3s agent
- 写 Markdown + JSON 卸载报告
- 仅在彻底清理时删除本地维护脚本

- [ ] **Step 4: 跑静态测试验证通过**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: PASS（Linux 卸载相关断言）。

- [ ] **Step 5: 做 Bash 语法检查**

Run: `bash -n scripts/uninstall-agent.sh`

Expected: 无输出，退出码 0。

- [ ] **Step 6: Commit**

```bash
git add scripts/uninstall-agent.sh scripts/acceptance.static.test.cjs
git commit -m "feat: formalize linux agent uninstall lifecycle"
```

### Task 5: Add Windows Preflight and Install Scripts

**Files:**
- Create: `scripts/preflight-agent.ps1`
- Create: `scripts/install-agent.ps1`
- Modify: `scripts/acceptance.static.test.cjs`
- Test: `scripts/acceptance.static.test.cjs`

- [ ] **Step 1: 为 Windows 预检/安装增加失败测试**

在 `scripts/acceptance.static.test.cjs` 增加断言，要求：

- `preflight-agent.ps1` 使用 `#Requires -Version 5.1` 或等价 PowerShell 版本门槛
- `preflight-agent.ps1` 检查管理员权限、`ProgramData` 可写、`Get-Service`、`sc.exe`、`Invoke-WebRequest`
- `preflight-agent.ps1` 输出 `agent-preflight-report.md` 与 `agent-preflight-report.json`
- `install-agent.ps1` 下载 `workstation-agent-windows-amd64.exe`
- `install-agent.ps1` 首次执行 `--once`
- `install-agent.ps1` 创建或更新 `WorkstationCFNAgent`
- `install-agent.ps1` 落地 `upgrade-agent.ps1` 与 `uninstall-agent.ps1`
- `install-agent.ps1` 输出 `agent-install-report.md` 与 `agent-install-report.json`

- [ ] **Step 2: 运行测试确认失败**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: FAIL，提示 Windows 生命周期脚本尚不存在。

- [ ] **Step 3: 创建 `scripts/preflight-agent.ps1` 最小实现**

实现要点：

- 参数：`-Server`、`-Token`、`-NodeType`、`-ConfigPath`、`-LogPath`、`-InstallDir`、`-ReportDir`
- 检查管理员权限、PowerShell 版本、目录可写、网络连通、控制面 `/healthz`
- 检查旧 Scheduled Task 残留
- 输出 Markdown + JSON 预检报告

- [ ] **Step 4: 创建 `scripts/install-agent.ps1` 最小实现**

实现要点：

- 创建 `C:\ProgramData\WorkstationCFN`、`logs`、`install-evidence`
- 先执行预检
- 下载 Agent exe
- 下载或写入本地 `upgrade-agent.ps1`、`uninstall-agent.ps1`
- 首次运行 `--once`
- 创建/更新 `WorkstationCFNAgent` Windows Service
- 启动服务并输出安装报告

- [ ] **Step 5: 使用 PowerShell 语法解析器检查脚本**

Run:

```powershell
powershell -NoProfile -Command "[void][System.Management.Automation.Language.Parser]::ParseFile('scripts/preflight-agent.ps1',[ref]$null,[ref]$null)"
```

Expected: 无输出，退出码 0。

Run:

```powershell
powershell -NoProfile -Command "[void][System.Management.Automation.Language.Parser]::ParseFile('scripts/install-agent.ps1',[ref]$null,[ref]$null)"
```

Expected: 无输出，退出码 0。

- [ ] **Step 6: 跑静态测试验证通过**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: PASS（Windows 预检/安装相关断言）。

- [ ] **Step 7: Commit**

```bash
git add scripts/preflight-agent.ps1 scripts/install-agent.ps1 scripts/acceptance.static.test.cjs
git commit -m "feat: add windows agent preflight and install scripts"
```

### Task 6: Add Windows Upgrade and Uninstall Scripts

**Files:**
- Create: `scripts/upgrade-agent.ps1`
- Create: `scripts/uninstall-agent.ps1`
- Modify: `scripts/install-agent.ps1`
- Modify: `scripts/acceptance.static.test.cjs`
- Test: `scripts/acceptance.static.test.cjs`

- [ ] **Step 1: 为 Windows 升级/卸载增加失败测试**

在 `scripts/acceptance.static.test.cjs` 增加断言，要求：

- `upgrade-agent.ps1` 从现有 `agent.json` 读取 `server`
- `upgrade-agent.ps1` 刷新 `upgrade-agent.ps1` 与 `uninstall-agent.ps1`
- `upgrade-agent.ps1` 停止并启动 `WorkstationCFNAgent`
- `upgrade-agent.ps1` 输出 `agent-upgrade-report.md` 与 `agent-upgrade-report.json`
- `uninstall-agent.ps1` 支持 `-PreserveConfig`、`-PreserveLogs`、`-RemoveServiceOnly`
- `uninstall-agent.ps1` 删除 Windows Service 而不是 Scheduled Task
- `uninstall-agent.ps1` 输出 `agent-uninstall-report.md` 与 `agent-uninstall-report.json`

- [ ] **Step 2: 运行测试确认失败**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: FAIL，提示 Windows 升级/卸载脚本尚未满足约束。

- [ ] **Step 3: 创建 `scripts/upgrade-agent.ps1` 最小实现**

实现要点：

- 读取现有配置，不要求重新提供 token
- 下载新 exe 到临时路径后替换
- 刷新本地 `upgrade-agent.ps1` 与 `uninstall-agent.ps1`
- 重启服务并输出升级报告

- [ ] **Step 4: 创建 `scripts/uninstall-agent.ps1` 最小实现**

实现要点：

- 停止并删除 `WorkstationCFNAgent`
- 允许保留配置、日志、证据目录
- `-RemoveServiceOnly` 场景下只清服务，不删程序目录
- 彻底删除场景下再清本地维护脚本
- 输出 Markdown + JSON 卸载报告

- [ ] **Step 5: 用 PowerShell 解析器检查脚本**

Run:

```powershell
powershell -NoProfile -Command "[void][System.Management.Automation.Language.Parser]::ParseFile('scripts/upgrade-agent.ps1',[ref]$null,[ref]$null)"
```

Expected: 无输出，退出码 0。

Run:

```powershell
powershell -NoProfile -Command "[void][System.Management.Automation.Language.Parser]::ParseFile('scripts/uninstall-agent.ps1',[ref]$null,[ref]$null)"
```

Expected: 无输出，退出码 0。

- [ ] **Step 6: 跑静态测试验证通过**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: PASS（Windows 升级/卸载相关断言）。

- [ ] **Step 7: Commit**

```bash
git add scripts/upgrade-agent.ps1 scripts/uninstall-agent.ps1 scripts/install-agent.ps1 scripts/acceptance.static.test.cjs
git commit -m "feat: add windows agent upgrade and uninstall scripts"
```

### Task 7: Serve Lifecycle Scripts from the Go Control Plane

**Files:**
- Modify: `cmd/workstation-server/server.go`
- Modify: `cmd/workstation-server/main_test.go`
- Test: `cmd/workstation-server/main_test.go`

- [ ] **Step 1: 为静态脚本路由补失败测试**

在 `cmd/workstation-server/main_test.go` 新增测试，向以下路由发起 `GET`，要求返回 `200`：

- `/install-agent.sh`
- `/preflight-agent.sh`
- `/upgrade-agent.sh`
- `/uninstall-agent.sh`
- `/install-agent.ps1`
- `/preflight-agent.ps1`
- `/upgrade-agent.ps1`
- `/uninstall-agent.ps1`

并断言内容类型分别为 `text/x-shellscript` 或 `text/plain` / `text/x-powershell`（按现有 `fileHandler` 实现选择一个统一值即可）。

- [ ] **Step 2: 运行 Go 测试确认失败**

Run: `npm run go:test -- ./cmd/workstation-server`

Expected: FAIL，提示新增脚本路由不存在。

- [ ] **Step 3: 在 `cmd/workstation-server/server.go` 添加最小路由实现**

实现要点：

- 复用 `fileHandler(firstExistingFile(...))`
- 兼容开发态脚本目录与发布包内脚本目录
- PowerShell 脚本与 Shell 脚本分别设置稳定的 `Content-Type`

- [ ] **Step 4: 运行 Go 测试验证通过**

Run: `npm run go:test -- ./cmd/workstation-server`

Expected: PASS（新增路由相关测试）。

- [ ] **Step 5: Commit**

```bash
git add cmd/workstation-server/server.go cmd/workstation-server/main_test.go
git commit -m "feat: serve agent lifecycle scripts from control plane"
```

### Task 8: Replace Windows Join Command with Formal Install Script

**Files:**
- Modify: `cmd/workstation-server/full.go`
- Modify: `cmd/workstation-server/main_test.go`
- Test: `cmd/workstation-server/main_test.go`

- [ ] **Step 1: 先把 join command 测试改成失败状态**

更新 `cmd/workstation-server/main_test.go` 现有 Windows join command 断言，要求：

- 不再包含 `-EncodedCommand`
- 包含下载 `install-agent.ps1` 的 `Invoke-WebRequest`
- 包含执行 `-File $script`
- 包含 `-Server`
- 包含 `-Token`
- 包含 `-NodeType`
- 不再直接内嵌 `New-Service`、`Start-Service`、`workstation-agent-windows-amd64.exe`

Linux 断言继续要求使用 `install-agent.sh` 并传递 `--node-type`

- [ ] **Step 2: 运行 Go 测试确认失败**

Run: `npm run go:test -- ./cmd/workstation-server`

Expected: FAIL，提示 Windows join command 仍是旧的内嵌编码脚本。

- [ ] **Step 3: 在 `cmd/workstation-server/full.go` 实现最小改造**

实现要点：

- Linux 继续输出 `curl | bash` 形式
- Windows 改为两步：
  1. 下载 `/install-agent.ps1` 到临时路径
  2. `powershell -NoProfile -ExecutionPolicy Bypass -File $script -Server ... -Token ... -NodeType ...`
- 参数值必须做 PowerShell 安全转义

- [ ] **Step 4: 跑 Go 测试验证通过**

Run: `npm run go:test -- ./cmd/workstation-server`

Expected: PASS（join command 相关测试）。

- [ ] **Step 5: Commit**

```bash
git add cmd/workstation-server/full.go cmd/workstation-server/main_test.go
git commit -m "feat: switch windows join command to install script"
```

### Task 9: Ensure Release Packaging Includes All Lifecycle Assets

**Files:**
- Modify: `scripts/package-release.ps1`
- Modify: `scripts/acceptance.static.test.cjs`
- Test: `scripts/acceptance.static.test.cjs`

- [ ] **Step 1: 为发布包内容增加失败测试**

在 `scripts/acceptance.static.test.cjs` 的发布包断言中增加以下检查：

- manifest 或脚本中能找到 `preflight-agent.sh`
- manifest 或脚本中能找到 `upgrade-agent.sh`
- manifest 或脚本中能找到 `uninstall-agent.sh`
- manifest 或脚本中能找到 `preflight-agent.ps1`
- manifest 或脚本中能找到 `install-agent.ps1`
- manifest 或脚本中能找到 `upgrade-agent.ps1`
- manifest 或脚本中能找到 `uninstall-agent.ps1`

- [ ] **Step 2: 运行静态测试确认失败**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: FAIL，提示发布包描述未覆盖新增脚本。

- [ ] **Step 3: 以最小改动更新 `scripts/package-release.ps1`**

实现要点：

- 若 `Copy-Item scripts` 已足够，则至少更新 `release.json` manifest，让安装/维护脚本入口可见
- 若复制逻辑有过滤，则补齐所有新增脚本
- 不改变现有二进制与 frontend 打包流程

- [ ] **Step 4: 跑静态测试验证通过**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: PASS（发布包相关断言）。

- [ ] **Step 5: 运行打包命令做一次真实验证**

Run: `npm run release:package`

Expected: PASS，并在 `exports/workstation-cfn-<version>/scripts/` 中包含全部生命周期脚本。

- [ ] **Step 6: Commit**

```bash
git add scripts/package-release.ps1 scripts/acceptance.static.test.cjs
git commit -m "build: package agent lifecycle scripts in release"
```

### Task 10: Update Operator Docs and Acceptance References

**Files:**
- Modify: `README.md`
- Modify: `docs/operations/pilot-deployment-guide.md`
- Modify: `docs/product/mvp-acceptance-checklist-and-gap-plan.md`
- Modify: `docs/superpowers/specs/2026-05-23-agent-install-preflight-report-design.md`

- [ ] **Step 1: 列出文档失败点并先做关键词检查**

先在文档中补充以下内容：

- Linux / Windows 安装入口
- 预检、升级、卸载命令
- 安装后本地 `upgrade`、`uninstall` 脚本位置
- Windows 已改为 Windows Service，不再使用 Scheduled Task
- 验收项覆盖预检/安装/升级/卸载报告

如果已有静态测试覆盖这些文档条目，就先补测试；如果没有，新增最小关键词断言到 `scripts/acceptance.static.test.cjs`。

- [ ] **Step 2: 运行静态测试确认先失败**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: FAIL（如果增加了新的文档关键词断言）。

- [ ] **Step 3: 更新文档最小实现**

写清楚：

- Linux:
  - `curl -fsSL http://<server>:63382/install-agent.sh | sudo bash -s -- ...`
  - `/opt/workstation-cfn/upgrade-agent.sh`
  - `/opt/workstation-cfn/uninstall-agent.sh`
- Windows:
  - 下载并执行 `install-agent.ps1`
  - `C:\ProgramData\WorkstationCFN\upgrade-agent.ps1`
  - `C:\ProgramData\WorkstationCFN\uninstall-agent.ps1`
- 报告目录与典型排障入口

- [ ] **Step 4: 重新运行静态测试**

Run: `npm test -- scripts/acceptance.static.test.cjs`

Expected: PASS（文档相关断言）。

- [ ] **Step 5: Commit**

```bash
git add README.md docs/operations/pilot-deployment-guide.md docs/product/mvp-acceptance-checklist-and-gap-plan.md docs/superpowers/specs/2026-05-23-agent-install-preflight-report-design.md scripts/acceptance.static.test.cjs
git commit -m "docs: document agent lifecycle operations"
```

### Task 11: Final Verification Sweep

**Files:**
- Verify only: `scripts/*.sh`
- Verify only: `scripts/*.ps1`
- Verify only: `cmd/workstation-server/*.go`

- [ ] **Step 1: 运行完整静态测试**

Run: `npm test`

Expected: PASS。

- [ ] **Step 2: 运行完整 Go 测试**

Run: `npm run go:test`

Expected: PASS。

- [ ] **Step 3: 运行前端构建回归检查**

Run: `npm run frontend:build`

Expected: PASS。

- [ ] **Step 4: 做 Shell 语法回归**

Run:

```bash
bash -n scripts/install-agent.sh scripts/preflight-agent.sh scripts/upgrade-agent.sh scripts/uninstall-agent.sh
```

Expected: 无输出，退出码 0。

- [ ] **Step 5: 做 PowerShell 语法回归**

Run:

```powershell
powershell -NoProfile -Command "$files=@('scripts/preflight-agent.ps1','scripts/install-agent.ps1','scripts/upgrade-agent.ps1','scripts/uninstall-agent.ps1'); foreach($file in $files){ [void][System.Management.Automation.Language.Parser]::ParseFile($file,[ref]$null,[ref]$null) }"
```

Expected: 无输出，退出码 0。

- [ ] **Step 6: 运行发布包验证**

Run: `npm run release:package`

Expected: PASS，且导出包脚本目录与 manifest 字段完整。

- [ ] **Step 7: 手动 spot-check 加入命令**

Run:

```powershell
npm run go:test -- ./cmd/workstation-server
```

随后人工确认测试覆盖：

- Linux join command 仍使用 `install-agent.sh`
- Windows join command 已改为 `install-agent.ps1`
- node type 仍正确传递 `gpu|npu|cpu`

- [ ] **Step 8: Commit**

```bash
git add .
git commit -m "chore: finalize agent lifecycle implementation"
```

## Handoff Notes

- 执行本计划时，优先按 Task 顺序推进；Task 7 依赖前面脚本已存在，Task 8 依赖路由已补齐。
- 如果执行环境依旧不是 Git 仓库，可跳过每个 Task 的 commit 步骤，但不要跳过测试与语法验证步骤。
- 如果后续决定把 Linux/Windows 报告写入共享 helper，允许在实现阶段新增 `scripts/lib/` 目录，但应在执行前先补充该变更对计划的微调说明。
