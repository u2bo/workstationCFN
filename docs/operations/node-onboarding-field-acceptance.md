# 节点接入现场验收手册

更新时间：2026-06-02

本文用于验收节点从“发现/生成接入命令”到“Agent 在线、安装报告可见、Linux worker 调度就绪或 Windows 基础采集可用”的完整闭环。

## 1. 验收目标

节点接入验收需要确认以下事实：

- 节点发现任务有进度、可取消，并且候选节点列表只展示当前扫描批次的数据。
- 接入命令执行后，安装脚本会上传开始、运行中、成功或失败报告。
- 节点注册后，控制台能展示 Agent 在线状态、最近心跳、资源采集和接入阶段。
- Linux worker 接入 k3s 后，调度器状态变为可用时才允许作为工作负载节点使用。
- Windows 节点默认作为基础采集节点，不默认承诺 k3s worker 能力。

## 2. 接入阶段定义

候选节点阶段：

| 阶段 | 含义 | 下一步 |
|---|---|---|
| discovered | 已发现但未发起接入 | 生成接入令牌和安装命令 |
| invited | 已生成接入令牌 | 在目标机器执行命令 |
| installing | 已收到安装开始或运行中报告 | 等待安装结束或查看报告 |
| installed | 安装脚本成功结束 | 等待 Agent 注册和心跳 |
| install_failed | 安装脚本失败 | 查看安装报告和修复建议 |
| registered | 节点已注册 | 进入节点详情检查运行状态 |

节点阶段：

| 阶段 | 含义 | 适用场景 |
|---|---|---|
| control_plane | 控制节点 | 平台主控或 k3s server 所在节点 |
| agent_offline | Agent 离线 | Agent 未上报或心跳超时 |
| isolated | 节点被隔离 | 运维隔离，不参与调度 |
| basic_collection | 基础采集可用 | Windows 节点或非调度节点 |
| scheduler_not_ready | 调度器未就绪 | Linux worker Agent 在线但 k3s 未 Ready |
| schedulable | 可调度 | Linux worker 调度器 Ready 且未隔离 |

## 3. Linux Worker 验收步骤

1. 在控制台进入 `节点管理 / 接入节点`，选择 Linux 和目标节点类型。
2. 生成接入命令并在目标 Linux 机器上执行。
3. 在控制台候选节点详情查看安装报告，确认至少存在开始报告和最终报告。
4. 在目标机器检查 Agent：

```bash
sudo systemctl status workstation-cfn-agent.service --no-pager
sudo tail -n 200 /var/log/workstation-cfn/agent.log
```

5. 如果启用了 k3s worker，继续检查：

```bash
sudo systemctl status k3s-agent.service --no-pager
sudo journalctl -u k3s-agent.service -n 200 --no-pager
```

6. 在控制台节点详情确认：

- Agent 状态为在线。
- 接入验收卡片显示最近安装报告。
- 调度器状态为可用后，接入阶段应为 `schedulable`。
- 调度器未就绪时，接入阶段应为 `scheduler_not_ready`，不能误判为可调度。

## 4. Windows 节点验收步骤

1. 使用管理员权限打开 PowerShell。
2. 在控制台生成 Windows 接入命令并执行。
3. 在目标机器检查 Windows Service：

```powershell
Get-Service -Name "WorkstationCFNAgent"
Get-Content "$env:ProgramData\WorkstationCFN\logs\agent.log" -Tail 200
```

4. 在控制台节点详情确认：

- Agent 状态为在线。
- OS、IP、CPU、内存、磁盘、Docker/runtime 基础信息可见。
- 接入阶段显示 `basic_collection`。
- 页面应明确 Windows 当前定位为基础采集节点，不默认作为 k3s worker。

## 5. 安装报告

安装脚本会调用：

```text
POST /api/agent/v1/install-reports
```

核心字段：

| 字段 | 说明 |
|---|---|
| registration_token | 节点接入令牌，注册前报告用它关联候选节点 |
| node_id | 节点注册后的 ID |
| phase | 阶段，例如 preflight、install、service、k3s |
| status | started、running、succeeded、failed |
| summary | 简短结论 |
| checks | 预检或安装检查项 |
| remediation | 失败时的修复建议 |

上传失败不应中断本地安装。现场仍可查看本地证据目录：

- Linux：`/var/lib/workstation-cfn/agent-install-evidence`
- Windows：`C:\ProgramData\WorkstationCFN\install-evidence`

## 6. 节点发现验收

1. 触发扫描后，扫描任务应展示进度、已扫描数量、失败数量和状态。
2. 候选节点列表应按当前 `scan_job_id` 过滤，避免继续展示上一次扫描结果。
3. 扫描中的任务可以点击取消。取消是请求式取消，已发出的探测可能会自然结束。
4. 候选节点详情可查看安装报告，方便把“发现、邀请、安装、注册”串起来。

## 7. Go/No-Go 判定

Go 条件：

- Linux worker 能从安装命令执行到 Agent 在线。
- 安装报告在候选详情和节点详情可见。
- k3s Ready 前不展示为可调度，Ready 后展示为可调度。
- Windows 节点能稳定作为基础采集节点上线。
- 失败安装能看到失败报告、日志摘要或修复建议。

No-Go 条件：

- 安装脚本失败但控制台没有报告。
- Windows 节点被误判为默认可调度 worker。
- Linux worker k3s 未 Ready 却被服务或任务下拉框当作可调度节点。
- 扫描候选列表展示旧扫描批次数据，导致现场误选节点。
