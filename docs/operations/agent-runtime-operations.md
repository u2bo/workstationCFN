# Agent 运行与运维说明

本文说明 WorkstationCFN Agent 在 Linux 与 Windows 节点上的运行形态、日志位置和常用运维命令。

## 1. Linux Agent

### 运行形态

Linux Agent 使用同一个 Go 二进制：

```bash
/opt/workstation-cfn/workstation-agent
```

安装脚本会将它注册为 systemd daemon：

```bash
workstation-cfn-agent.service
```

默认配置文件：

```bash
/etc/workstation-cfn/agent.json
```

默认日志文件：

```bash
/var/log/workstation-cfn/agent.log
```

systemd 启动命令形态：

```bash
/opt/workstation-cfn/workstation-agent --config /etc/workstation-cfn/agent.json --log-file /var/log/workstation-cfn/agent.log
```

### 查看状态

```bash
sudo systemctl status workstation-cfn-agent.service --no-pager
```

### 重启

```bash
sudo systemctl restart workstation-cfn-agent.service
```

### 查看日志

```bash
sudo tail -n 200 /var/log/workstation-cfn/agent.log
sudo journalctl -u workstation-cfn-agent.service -n 200 --no-pager
```

### 停止与启动

```bash
sudo systemctl stop workstation-cfn-agent.service
sudo systemctl start workstation-cfn-agent.service
```

## 2. Windows Agent

### 运行形态

Windows Agent 使用同一个 Go 二进制：

```powershell
C:\ProgramData\WorkstationCFN\workstation-agent-windows-amd64.exe
```

接入命令会先执行一次注册，然后创建 Windows Service：

```powershell
Name: WorkstationCFNAgent
DisplayName: WorkstationCFN Agent
```

默认配置文件：

```powershell
C:\ProgramData\WorkstationCFN\agent.json
```

默认日志文件：

```powershell
C:\ProgramData\WorkstationCFN\logs\agent.log
```

服务启动命令形态：

```powershell
"C:\ProgramData\WorkstationCFN\workstation-agent-windows-amd64.exe" --config "C:\ProgramData\WorkstationCFN\agent.json" --log-file "C:\ProgramData\WorkstationCFN\logs\agent.log"
```

### 查看状态

```powershell
Get-Service -Name "WorkstationCFNAgent"

Get-CimInstance Win32_Service -Filter "Name='WorkstationCFNAgent'" |
  Format-List Name,DisplayName,State,StartMode,PathName,ProcessId
```

### 重启

```powershell
Restart-Service -Name "WorkstationCFNAgent" -Force
```

### 查看日志

```powershell
Get-Content "$env:ProgramData\WorkstationCFN\logs\agent.log" -Tail 200
```

### 停止与启动

```powershell
Stop-Service -Name "WorkstationCFNAgent" -Force
Start-Service -Name "WorkstationCFNAgent"
```

## 3. Agent 上报行为

Agent 启动后会读取配置文件。如果配置文件里没有 `node_id` 和 `agent_token`，第一次运行必须提供接入令牌完成注册。

注册完成后，Agent 会周期性上报：

- 心跳
- CPU / 内存 / 磁盘指标
- GPU / NPU 指标
- 基础诊断信息

控制台超过约 60 秒没有收到心跳，会将节点显示为离线。
## 4. 安装报告与接入验收

自 2026-06-02 起，Linux 与 Windows 安装脚本会在安装开始、运行中和结束时向控制台上传安装报告：

```text
POST /api/agent/v1/install-reports
```

上传失败不会中断本地安装。现场仍可查看：

- Linux：`/var/lib/workstation-cfn/agent-install-evidence`
- Windows：`C:\ProgramData\WorkstationCFN\install-evidence`

控制台入口：

- `节点管理 / 节点发现` 的候选节点详情
- `节点管理 / 节点详情` 的接入验收区域

Windows 节点当前定位为基础采集节点；Linux worker 是默认 k3s workload 承载节点。调度器未就绪时，控制台应展示 `scheduler_not_ready`，不能把节点误判为可调度。
