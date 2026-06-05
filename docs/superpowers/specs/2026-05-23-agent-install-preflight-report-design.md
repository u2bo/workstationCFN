# Agent 安装预检与报告能力设计

日期：2026-05-23

## 背景

WorkstationCFN 的 MVP 定位是面向 AI 工作站、一体机和边缘盒子的轻量私有化 AI 部署与纳管平台。当前 Agent 已具备 Linux systemd 安装、Windows Service 安装、节点注册、心跳、资源采集和基础日志能力，但安装链路仍偏“工程脚本”，缺少正式的跨平台预检、升级、卸载和安装证据报告。

这会影响集成商、硬件厂商和私有化交付团队的现场交付效率：失败时不知道卡在哪一步，售后排障需要手动收集日志，Windows 节点体验也不够产品化。

## 目标

本阶段补齐 Linux + Windows Agent 的安装交付闭环：

- 支持安装前预检。
- 支持正式安装脚本。
- 支持正式升级脚本。
- 支持正式卸载脚本。
- 每个生命周期动作生成 Markdown 和 JSON 报告。
- 控制台生成的接入命令使用正式脚本入口。
- 脚本可重复执行，失败时也尽量生成可用于售后的证据。

## 非目标

本阶段不做：

- SSH 批量安装。
- Windows 域控/GPO 分发。
- Agent 自升级守护进程。
- 多节点远程并发安装。
- 复杂补丁管理。
- 自动修复 GPU/NPU 驱动和容器运行时。
- 离线镜像仓库完整闭环。

## 脚本范围

### Linux

- `scripts/preflight-agent.sh`
- `scripts/install-agent.sh`
- `scripts/upgrade-agent.sh`
- `scripts/uninstall-agent.sh`

现有 `install-agent.sh` 和 `uninstall-agent.sh` 保留并增强；新增独立预检和升级脚本。

### Windows

- `scripts/preflight-agent.ps1`
- `scripts/install-agent.ps1`
- `scripts/upgrade-agent.ps1`
- `scripts/uninstall-agent.ps1`

Windows 控制台接入命令不再内嵌超长 EncodedCommand，而是下载并执行 `install-agent.ps1`。

## 目录约定

### Linux 默认路径

- 安装目录：`/opt/workstation-cfn`
- 配置文件：`/etc/workstation-cfn/agent.json`
- 日志文件：`/var/log/workstation-cfn/agent.log`
- 报告目录：`/var/lib/workstation-cfn/agent-install-evidence`
- 服务名：`workstation-cfn-agent.service`
- 本地升级脚本：`/opt/workstation-cfn/upgrade-agent.sh`
- 本地卸载脚本：`/opt/workstation-cfn/uninstall-agent.sh`

### Windows 默认路径

- 安装目录：`C:\ProgramData\WorkstationCFN`
- 配置文件：`C:\ProgramData\WorkstationCFN\agent.json`
- 日志文件：`C:\ProgramData\WorkstationCFN\logs\agent.log`
- 报告目录：`C:\ProgramData\WorkstationCFN\install-evidence`
- 服务名：`WorkstationCFNAgent`
- 本地升级脚本：`C:\ProgramData\WorkstationCFN\upgrade-agent.ps1`
- 本地卸载脚本：`C:\ProgramData\WorkstationCFN\uninstall-agent.ps1`

## 参数设计

### 通用参数

- `server`：主控地址，例如 `http://10.1.1.10:63382`。
- `token`：节点接入 token，首次安装必填。
- `node-type` / `NodeType`：`gpu`、`npu`、`cpu`。
- `config` / `ConfigPath`：Agent 配置路径。
- `log-file` / `LogPath`：Agent 日志路径。
- `install-dir` / `InstallDir`：Agent 安装目录。
- `report-dir` / `ReportDir`：报告输出目录。

### Linux k3s 参数

- `k3s-server`
- `k3s-token`
- `skip-k3s`

### 生命周期参数

- 安装脚本支持首次安装和幂等重装。
- 升级脚本优先读取已有配置，不要求重新传 token。
- 卸载脚本默认保留配置和日志。
- Linux 卸载可通过 `PRESERVE_CONFIG=0` 删除配置。
- Linux 卸载可通过 `REMOVE_K3S_AGENT=1` 移除 k3s agent。
- Windows 卸载提供 `-PreserveConfig`、`-PreserveLogs`、`-RemoveServiceOnly` 等显式开关。

## 预检能力

### 预检结果级别

预检项分为三类：

- `failed`：阻断项，脚本必须退出非零状态码，例如无管理员/root 权限、主控不可达、Agent 二进制不可下载、目录不可写、节点类型非法。
- `warning`：非阻断项，脚本继续执行但报告中标黄，例如 Docker 未安装、`nvidia-smi` 不存在、`npu-smi` 不存在、k3s 参数未配置。
- `skipped`：明确跳过项，例如传入 `skip-k3s` 后跳过 k3s join 检查。

安装脚本默认只因 `failed` 阻断退出。GPU/NPU 工具缺失默认是 warning，因为 CPU 节点和基础采集仍可工作；如果用户选择 `gpu` 且后续需要 GPU 推理部署，控制台部署校验再把 GPU runtime 不可用视为阻断。

### 通用预检项

- 主控地址格式是否合法。
- 主控 `/healthz` 是否可访问。
- Agent 二进制下载地址是否可访问。
- token 是否存在，首次安装时必填。
- 节点类型是否合法。
- 当前 OS 和 CPU 架构是否支持。
- 安装目录是否可创建/写入。
- 配置目录是否可创建/写入。
- 日志目录是否可创建/写入。
- 报告目录是否可创建/写入。
- 当前是否已安装 Agent。
- 当前 Agent 服务是否存在。
- 当前 Agent 服务状态。
- Docker 命令是否存在。
- NVIDIA 工具 `nvidia-smi` 是否存在。
- NPU 工具 `npu-smi` 是否存在。

### Linux 专属预检项

- 是否 root。
- `systemctl` 是否可用。
- `journalctl` 是否可用。
- `curl` 是否可用。
- systemd 是否为当前服务管理器。
- 如未跳过 k3s，检查 k3s server/token 参数是否完整。
- 如已有 `k3s-agent`，检查状态。
- 如选择 GPU，检查 NVIDIA container runtime 的可见信号。

### Windows 专属预检项

- 是否管理员权限。
- PowerShell 版本。
- `ProgramData` 是否可写。
- `Get-Service` 是否可用。
- `sc.exe` 是否可用。
- 是否存在旧版 Scheduled Task：`WorkstationCFN Agent`。
- 是否存在旧 Agent 进程。
- Windows Service 创建/更新权限。
- 如选择 GPU，检查 `nvidia-smi`。

## 报告设计

每个脚本动作输出 Markdown 和 JSON 两份报告。

### 报告文件

Linux：

- `agent-preflight-report.md`
- `agent-preflight-report.json`
- `agent-install-report.md`
- `agent-install-report.json`
- `agent-upgrade-report.md`
- `agent-upgrade-report.json`
- `agent-uninstall-report.md`
- `agent-uninstall-report.json`

Windows 同名输出到 `C:\ProgramData\WorkstationCFN\install-evidence`。

### 报告字段

JSON 报告建议结构：

```json
{
  "action": "preflight|install|upgrade|uninstall",
  "result": "passed|failed|warning",
  "started_at": "RFC3339",
  "finished_at": "RFC3339",
  "elapsed_seconds": 0,
  "node": {
    "hostname": "",
    "os": "",
    "arch": "",
    "node_type": ""
  },
  "paths": {
    "install_dir": "",
    "config_path": "",
    "log_path": "",
    "report_dir": "",
    "upgrade_script": "",
    "uninstall_script": ""
  },
  "control_plane": {
    "server": "",
    "healthz_ok": false
  },
  "service": {
    "name": "",
    "exists": false,
    "status": ""
  },
  "checks": [
    {
      "key": "",
      "name": "",
      "status": "passed|failed|warning|skipped",
      "message": "",
      "remediation": ""
    }
  ]
}
```

Markdown 报告面向交付工程师阅读，包含：

- 摘要。
- 节点信息。
- 参数与路径。
- 服务状态。
- 检查结果表。
- 失败项。
- 建议修复动作。
- 关键证据文件清单。

## 安装流程

### 幂等策略

脚本需要支持重复执行：

- 目录已存在时继续使用。
- Agent 二进制已存在时覆盖更新。
- systemd service 或 Windows Service 已存在时更新服务定义，而不是创建重复服务。
- 旧 Scheduled Task 存在时清理。
- 首次安装已有 `agent.json` 时优先按升级/修复路径处理，除非用户显式提供新 token 并要求重新注册。
- 卸载时服务不存在、二进制不存在、配置不存在都不应导致整体失败。

### Linux 安装

1. 解析参数。
2. 执行预检。
3. 如预检存在阻断错误，则生成失败报告并退出。
4. 如需要，执行 k3s worker join。
5. 下载 Linux Agent 二进制。
6. 下载或写入本地维护脚本：`upgrade-agent.sh`、`uninstall-agent.sh`。
7. 首次运行 `--once` 完成注册。
8. 写入 systemd service。
9. `systemctl daemon-reload`。
10. `systemctl enable --now workstation-cfn-agent.service`。
11. 收集服务状态、journal、Agent 日志尾部。
12. 写入安装报告，报告中展示本地升级和卸载命令。

### Windows 安装

1. 解析参数。
2. 执行预检。
3. 如预检存在阻断错误，则生成失败报告并退出。
4. 创建安装、日志、报告目录。
5. 停止旧服务或旧进程。
6. 清理旧 Scheduled Task。
7. 下载 Windows Agent exe。
8. 下载或写入本地维护脚本：`upgrade-agent.ps1`、`uninstall-agent.ps1`。
9. 首次运行 `--once` 完成注册。
10. 创建或更新 `WorkstationCFNAgent` Windows Service。
11. 启动服务。
12. 收集服务状态、Agent 日志尾部。
13. 写入安装报告，报告中展示本地升级和卸载命令。

## 升级流程

### 共同原则

- 不要求重新输入 token。
- 优先读取已有 `agent.json` 中的 server、node_id、agent_token、node_type。
- 保留配置和日志。
- 升级失败时保留旧配置。

### Linux

1. 检查已有配置。
2. 下载新 Agent 到临时文件。
3. 刷新本地维护脚本，确保升级脚本和卸载脚本也同步到最新版本。
4. 停止服务。
5. 替换二进制。
6. 启动服务。
7. 校验服务状态和最近日志。
8. 写入升级报告。

### Windows

1. 检查已有配置。
2. 下载新 Agent exe 到临时文件。
3. 刷新本地维护脚本，确保升级脚本和卸载脚本也同步到最新版本。
4. 停止 `WorkstationCFNAgent`。
5. 替换二进制。
6. 确认 service binary path。
7. 启动服务。
8. 校验服务状态和最近日志。
9. 写入升级报告。

## 卸载流程

### Linux

1. 停止并禁用 systemd service。
2. 删除 service 文件。
3. 删除 Agent 二进制。
4. 默认保留配置、日志、报告和本地维护脚本，方便追溯和二次修复。
5. 如用户选择彻底清理安装目录，则在报告写入后删除本地维护脚本。
6. 可选移除 k3s agent。
7. 写入卸载报告。

### Windows

1. 停止 `WorkstationCFNAgent`。
2. 删除 Windows Service。
3. 停止残留 Agent 进程。
4. 默认保留配置、日志、报告和本地维护脚本，方便追溯和二次修复。
5. 如用户选择彻底清理安装目录，则在报告写入后删除本地维护脚本。
6. 可选删除安装目录。
7. 写入卸载报告。

## 控制台命令调整

Linux 保持管道安装入口：

```bash
curl -fsSL http://<server>:63382/install-agent.sh | sudo bash -s -- --server http://<server>:63382 --token <token> --node-type <gpu|npu|cpu>
```

Windows 改为正式脚本入口：

```powershell
$script=Join-Path $env:TEMP 'install-agent.ps1'
Invoke-WebRequest -UseBasicParsing 'http://<server>:63382/install-agent.ps1' -OutFile $script
powershell -NoProfile -ExecutionPolicy Bypass -File $script -Server 'http://<server>:63382' -Token '<token>' -NodeType '<gpu|npu|cpu>'
```

服务端需要新增静态文件路由：

- `/install-agent.ps1`
- `/preflight-agent.ps1`
- `/upgrade-agent.ps1`
- `/uninstall-agent.ps1`

Linux 也可以暴露：

- `/preflight-agent.sh`
- `/upgrade-agent.sh`
- `/uninstall-agent.sh`

## 错误处理

- 脚本遇到阻断错误时退出非零状态码。
- 退出前尽量写入报告。
- token 不写入报告明文。
- 输出中需要避免泄露 Authorization、agent_token、join token。
- 下载失败、注册失败、服务启动失败、k3s join 失败需要有明确 remediation。
- 卸载脚本不能因为服务不存在而失败，应视为可继续。
- 升级失败不能删除现有配置。

## 测试策略

### 静态测试

新增或更新 Node 静态测试，覆盖：

- 脚本文件存在。
- 脚本包含关键参数。
- 脚本包含报告路径。
- 脚本包含服务名。
- 脚本包含预检项。
- 控制台 join command 指向正式 Windows install script。
- release package 包含全部脚本。

### Go 测试

更新服务端测试，覆盖：

- Windows join command 下载并执行 `install-agent.ps1`。
- Linux join command 保持 `install-agent.sh`。
- 静态路由能服务新增脚本。
- node type 参数仍正确传递。

### 脚本语法测试

- Linux：`bash -n scripts/*.sh`
- Windows：通过 PowerShell Parser 检查 `.ps1` 脚本语法。

### 手动验收

Linux：

- 预检成功和失败场景。
- 首次安装成功。
- 升级成功且配置保留。
- 卸载成功且默认保留配置。

Windows：

- 管理员权限预检。
- 首次安装 Windows Service。
- 升级保留配置。
- 卸载服务。
- 报告生成。

## 验收标准

- Linux 和 Windows 均有预检、安装、升级、卸载脚本。
- 控制台 Windows 接入命令不再使用内嵌超长 EncodedCommand。
- 安装失败也能生成报告。
- 升级不会丢失配置。
- 卸载默认保留配置和日志。
- 安装成功后，Linux 安装目录包含 `upgrade-agent.sh`、`uninstall-agent.sh`。
- 安装成功后，Windows 安装目录包含 `upgrade-agent.ps1`、`uninstall-agent.ps1`。
- 升级成功后，本地升级和卸载脚本也会刷新到最新版本。
- Windows Agent 最终以 `WorkstationCFNAgent` 服务运行。
- Linux Agent 最终以 `workstation-cfn-agent.service` 运行。
- 发布包包含所有新增脚本。
- 自动化测试覆盖新增脚本和接入命令变化。

## 推荐实施顺序

1. 提取 Linux 报告/预检结构，增强现有 `install-agent.sh`。
2. 新增 Linux `preflight-agent.sh`、`upgrade-agent.sh`。
3. 新增 Windows 四个正式脚本。
4. 修改服务端静态路由和 Windows join command。
5. 更新 release package。
6. 补测试。
7. 运行完整验证。
