# 节点接入现场验收闭环设计

更新时间：2026-06-02

## 1. 背景

WorkstationCFN 的 MVP 核心承诺是：用 1 台主节点 + 3 到 10 台 GPU/NPU/CPU 子节点，在控制台完成设备接入、资源查看、推理服务部署与基础运维。

当前系统已经具备 Linux/Windows 接入命令、Go Agent 注册、心跳、资源上报、节点发现候选、预检/安装/升级/卸载脚本、k3s join 参数生成等基础能力。下一步不应优先扩大“扫描资产”范围，而应把节点从“发现”到“可调度”的现场验收闭环做扎实。

## 2. 目标

本阶段目标是把节点接入做成售后/交付工程师可判断、可追踪、可排障的流程：

- 用户能看清一个候选节点处于哪个接入阶段。
- 安装失败时，控制台能看到安装报告和关键失败原因。
- Linux worker 能明确展示 Agent 在线、k3s Ready、runtime 可用、GPU/NPU 采集状态。
- Windows 节点能力边界清晰，避免用户误以为 Windows 节点默认可作为 k3s worker 承载推理服务。
- 节点发现扫描不会混入上一次结果，扫描进度和本次结果可追踪。

## 3. 非目标

本阶段不做以下内容：

- 不做跨网段主动穿透。
- 不做凭据型远程安装。
- 不做自动批量接入所有扫描结果。
- 不做 Windows Kubernetes worker 完整支持。
- 不做资产管理平台式的深度 CMDB。

## 4. 功能设计

### 4.1 节点接入状态机

为发现候选和已注册节点建立统一的接入阶段展示：

| 阶段 | 含义 | 主要判断来源 |
|---|---|---|
| discovered | 扫描或手工录入后形成候选 | `node_discovery_candidates.status` |
| invited | 已生成接入令牌 | `last_join_token_id` |
| installing | 安装脚本已开始执行 | 安装报告上传事件 |
| registered | Agent 注册完成 | `/api/agent/v1/register` |
| agent_online | 最近 60 秒有心跳 | `last_heartbeat_at` |
| scheduler_joining | Linux 节点正在加入 k3s | 安装报告或 Agent 诊断 |
| scheduler_ready | k3s 节点 Ready | control plane k3s checker |
| schedulable | Agent 在线、非隔离、非 control-plane、k3s Ready | 现有调度校验 |
| failed | 安装、注册或 k3s join 失败 | 安装报告/诊断错误 |

页面需要在候选节点列表、候选节点详情、节点详情中展示当前阶段和下一步建议。

### 4.2 安装报告回传

安装脚本已经能在本地生成 evidence/report。下一步增加控制台侧持久化：

- 新增安装报告 API，由安装脚本或 Agent 上传。
- 报告至少包含：节点 IP、hostname、OS、node_type、安装阶段、检查项、失败原因、日志摘要、生成时间。
- 安装报告按 join token、candidate、node 关联。
- 控制台候选详情和节点详情展示最近报告。

失败时不吞掉错误，报告里必须保留明确失败项，例如：

- 下载 Agent 失败。
- 注册失败。
- Windows Service 创建失败。
- systemd service 创建失败。
- k3s-agent 启动失败。
- k3s API 不可达。
- GPU runtime 预检失败。

### 4.3 异步发现任务增强

发现扫描应该从“同步返回结果”升级为可追踪任务：

- 创建扫描任务后立即返回 job id。
- 后端异步扫描 CIDR。
- 页面展示扫描中、已扫描 IP 数、候选数量、失败数量、开始/结束时间。
- 候选列表支持按 scan_job_id 过滤，扫描完成后默认展示本次任务结果。
- 支持取消 running 状态扫描任务。
- 候选结果按 IP 去重，重复发现时更新 last_seen_at、evidence 和 confidence。

### 4.4 Linux Worker 验收增强

Linux 是服务部署的主要 worker 类型。节点详情需要明确展示：

- Agent service：`workstation-cfn-agent.service`
- k3s agent service：`k3s-agent.service`
- k3s 节点名和 Ready 状态
- containerd/docker runtime 状态
- GPU/NPU 检测状态
- NVIDIA device plugin 或 GPU runtime 预检状态
- 最近一次安装报告

调度下拉和部署校验继续以 `schedulable` 作为核心准入，避免用户选择“在线但不可调度”的节点。

### 4.5 Windows 节点定位

Windows 节点本阶段定位为：

- 可接入、可采集基础资源、可展示 Docker Desktop 检测结果。
- 作为工作站资产和基础运行状态节点纳管。
- 默认不作为 k3s worker 承载推理服务。

页面与安装说明需要明确：

- Windows 节点支持 Agent Windows Service。
- Windows 节点可展示 CPU/内存/磁盘、Docker Desktop 可达性、GPU 工具检测。
- Windows 节点在服务部署/任务调度中默认不可选，除非后续单独开启 Windows worker 支持。

## 5. 数据模型建议

### 5.1 agent_install_reports

新增表用于保存安装报告：

- `id`
- `node_id`
- `candidate_id`
- `join_token_id`
- `hostname`
- `ip`
- `os_type`
- `node_type`
- `phase`
- `status`
- `summary`
- `checks_json`
- `logs_excerpt`
- `remediation`
- `started_at`
- `finished_at`
- `created_at`

### 5.2 discovery_scan_jobs 增强字段

建议补充：

- `scanned_count`
- `failed_count`
- `cancel_requested_at`
- `progress_percent`

### 5.3 node_discovery_candidates 增强字段

建议补充或明确使用：

- `onboarding_stage`
- `last_install_report_id`
- `last_error`
- `next_action`

## 6. API 设计建议

- `POST /api/v1/nodes/discovery/scan-jobs`
  创建异步扫描任务。

- `GET /api/v1/nodes/discovery/scan-jobs`
  查询扫描任务列表。

- `GET /api/v1/nodes/discovery/scan-jobs/{id}`
  查询单个扫描任务和进度。

- `POST /api/v1/nodes/discovery/scan-jobs/{id}/cancel`
  请求取消扫描任务。

- `GET /api/v1/nodes/discovery/candidates?scan_job_id=...`
  按扫描任务过滤候选结果。

- `POST /api/agent/v1/install-reports`
  上报安装报告。认证方式支持 join token 或 agent token。

- `GET /api/v1/nodes/{id}/install-reports`
  查询节点安装报告。

- `GET /api/v1/nodes/discovery/candidates/{id}/install-reports`
  查询候选节点安装报告。

## 7. 页面设计建议

### 7.1 节点发现页

保留现有扫描和手工录入能力，增加：

- 当前扫描任务进度条。
- 本次扫描结果筛选。
- 扫描取消按钮。
- 候选节点“接入阶段”列。
- 候选节点“下一步”列。

### 7.2 候选节点详情抽屉

增加：

- 接入时间线。
- 识别证据。
- 最近安装报告。
- 失败项和修复建议。
- 生成命令/复制命令/查看已注册节点。

### 7.3 节点详情页

增加：

- 接入阶段。
- 最近安装报告。
- Linux worker 验收区。
- Windows 能力说明区。

## 8. 验收标准

本阶段完成后，至少满足：

- 扫描一个网段后，页面能展示扫描任务进度和本次扫描结果。
- 候选节点生成命令后状态变为 invited。
- 安装脚本开始后，控制台能看到 installing 或 install report。
- Agent 注册后状态变为 registered/agent_online。
- Linux worker 加入 k3s 后展示 scheduler_ready/schedulable。
- k3s join 失败时，控制台能看到失败阶段和修复建议。
- Windows 节点详情明确标识“基础采集节点”，不会被误选为默认部署 worker。

