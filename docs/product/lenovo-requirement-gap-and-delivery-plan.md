# 联想需求映射与交付状态

日期：2026-05-24  
工作区：`D:\opc\WorkstationCFN`  
分析来源：`D:\project_info\联想workstation\联想算力调度平台需求说明书-0509.docx`

## 1. 文档目的

这份文档用于把联想 `0509` 需求说明书里与当前阶段最相关的诉求，和 WorkstationCFN 当前已落地的方案、前后端实现与验证证据对齐。

本轮只聚焦目标范围内的五块：

1. 节点发现（Linux / Windows）
2. 节点状态管理
3. 一键化部署能力
4. 告警中心
5. 集中日志与运维工作台

不把文档里更大范围的“智能调度、任务队列、账号体系对接、离线包体系”等内容误记为当前已完成项。

## 2. 联想原始需求摘录

从 `0509.docx` 中，和当前目标最相关的原始表述如下：

### 2.1 节点发现与纳管

- 同一子网内节点自动发现
- 手动添加远程节点
- 管理员通过 Web 界面完成节点加入
- 节点在线状态、资源使用情况、健康状态可见
- 支持节点标记、隔离和移除

### 2.2 一键化部署

- 至少支持单台工作站/算力盒子的一键化部署
- 同时支持 Windows 和 Linux
- 部署脚本自动检测环境、安装依赖
- 首次部署时提供界面配置向导
- 安装完成后自动执行健康检查

### 2.3 监控与状态

- CPU / GPU / 内存 / 磁盘等资源监控
- 服务维度资源监控
- 系统健康、失败率、日志与关键指标可见

### 2.4 售后运维与问题定位

- 异常节点、异常服务和失败任务需要集中查看
- 关键告警需要统一确认、恢复和跟踪
- 日志需要跨节点、跨服务统一检索

## 3. 当前阶段的收口原则

联想原始需求面向的是“完整算力调度平台”。当前 MVP 实际收口为：

- 多设备纳管
- 推理服务模板化部署
- 基础状态可视化
- 平台安装/节点接入向导化

因此本轮判断标准不是“是否完成完整调度平台”，而是：

1. 相关能力是否已有明确方案设计
2. 是否已有后端 API 和数据模型支撑
3. 是否已有前端页面可操作
4. 是否已有自动化验证覆盖

## 4. 节点发现方案与实现

### 4.1 方案设计

节点发现采用“两段式”闭环：

1. 候选节点发现
   - 自动扫描：同网段轻量 TCP 探测
   - 手动录入：直接登记远程节点
2. 候选节点转正式节点
   - 为候选节点生成一次性 invite / join 命令
   - 节点执行接入命令后完成 Agent 注册
   - 注册成功后，候选节点状态自动变为 `registered`

这样做的原因：

- 保留“自动发现”和“手动添加”两条联想要求
- 避免在 MVP 阶段引入复杂远程执行或探针协议
- 让 Linux / Windows 都能走统一的候选 -> invite -> 注册闭环

### 4.2 后端实现

已落地接口：

- `POST /api/v1/nodes/discovery/scan`
- `GET /api/v1/nodes/discovery/candidates`
- `POST /api/v1/nodes/discovery/candidates`
- `POST /api/v1/nodes/discovery/candidates/:id/invite`

已落地后端文件：

- `cmd/workstation-server/node_discovery.go`
- `cmd/workstation-server/server.go`

已落地的数据字段：

- `source`
- `hostname`
- `ip`
- `os_type`
- `node_type`
- `status`
- `reachability`
- `notes`
- `last_join_token_id`
- `registered_node_id`

### 4.3 前端实现

已落地页面：

- `#/nodes/discovery`

页面能力：

- 输入 CIDR 网段执行扫描
- 手动录入 Linux / Windows 候选节点
- 查看候选节点状态
- 生成接入命令
- 已注册节点跳转到详情页

已落地前端文件：

- `frontend/src/pages/NodeDiscoveryPage.tsx`
- `frontend/src/api/client.ts`

### 4.4 验证证据

已通过：

- `TestNodeDiscoveryScanManualInviteAndRegisterFlow`
- `TestViewerCannotJoinDeleteOrDeploy`
- `npm test`
- `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./...`

### 4.5 当前结论

节点发现这一项，在当前 MVP 范围内可判定为：

**已完成方案设计 + 已完成前后端实现 + 已通过自动化验证**

## 5. 节点状态管理方案与实现

### 5.1 方案设计

节点状态管理分成两层：

1. 基础运行状态
   - online / offline
   - CPU / 内存 / 磁盘
   - GPU / NPU 摘要
   - runtime / diagnostics
2. 调度可用状态
   - active / isolated
   - 隔离原因
   - 隔离时间
   - 隔离操作人

这对应联想需求里“在线状态、资源使用情况、健康状态、标记、隔离、移除”几项。

### 5.2 后端实现

已落地节点状态能力：

- Agent 心跳刷新在线状态
- 指标上报刷新资源摘要
- 诊断上报刷新 runtime / diagnostics
- 支持节点删除
- 支持节点隔离 / 恢复
- 部署校验会阻止对隔离节点发起新部署

已落地接口：

- `GET /api/v1/nodes`
- `GET /api/v1/nodes/:id`
- `PATCH /api/v1/nodes/:id/labels`
- `DELETE /api/v1/nodes/:id`
- `POST /api/v1/nodes/:id/isolate`
- `POST /api/v1/nodes/:id/restore`

已落地权限：

- `nodes:view`
- `nodes:labels:update`
- `nodes:isolate`
- `nodes:delete`

关键新增字段：

- `scheduling_state`
- `isolation_reason`
- `isolated_at`
- `isolated_by`

相关文件：

- `cmd/workstation-server/full.go`
- `cmd/workstation-server/permissions.go`
- `migrations/0003_node_discovery_and_isolation.sql`

### 5.3 前端实现

已落地页面能力：

- 节点列表显示在线状态、资源摘要、调度状态
- 节点详情显示资源、诊断、服务、隔离信息
- 节点列表支持删除
- 节点列表和详情支持隔离 / 恢复
- 节点详情支持手动刷新

相关前端文件：

- `frontend/src/pages/NodesPage.tsx`
- `frontend/src/pages/NodeDetailPage.tsx`
- `frontend/src/utils/permissions.ts`

### 5.4 验证证据

已通过：

- `TestNodeIsolationBlocksDeployUntilRestored`
- `TestDeleteNodeRemovesNodeFromListAndDetail`
- `TestGoControlPlaneAgentNodeAndServiceLifecycle`
- `npm test`
- `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./...`

### 5.5 当前结论

节点状态管理这一项，在当前 MVP 范围内可判定为：

**已完成方案设计 + 已完成前后端实现 + 已通过自动化验证**

## 6. 一键化部署方案与实现

### 6.1 方案设计

这里拆成两条能力：

1. 平台级安装 / 接入向导
   - 控制面预检、安装、卸载
   - Agent 预检、安装、升级、卸载
   - Linux / Windows 双系统覆盖
2. 推理服务模板化部署
   - Ollama / OpenWebUI / Embedding / Rerank
   - 选择节点、填参数、部署、状态追踪

MVP 方案不是直接在控制面远程 SSH 执行所有安装动作，而是：

- 由平台生成标准化命令与执行计划
- 暴露统一脚本入口
- 通过 Web 向导把原来零散脚本组合成产品化流程

这样可以满足联想“Windows + Linux、一键化、带预检和健康验证”的核心意图，同时避免在第一版引入高风险远程执行链路。

### 6.2 后端实现

#### 平台部署向导 API

已落地接口：

- `GET /api/v1/platform/deploy/options`
- `POST /api/v1/platform/deploy/plan`

已落地能力：

- 返回支持的目标类型：`control-plane`、`agent`
- 返回 Linux / Windows 支持矩阵
- 返回可执行动作：`preflight / install / upgrade / uninstall`
- 生成控制面与 Agent 的命令计划
- Agent 安装计划自动生成 join token
- 返回报告文件、步骤说明、脚本 URL、复制命令

已落地后端文件：

- `cmd/workstation-server/platform_deployment.go`
- `cmd/workstation-server/server.go`

#### 统一脚本出口

控制面已暴露标准脚本路由：

- `/install-control-plane.sh`
- `/install-control-plane.ps1`
- `/uninstall-control-plane.sh`
- `/p0-site-preflight.sh`
- `/p0-windows-preflight.ps1`
- `/preflight-agent.sh`
- `/install-agent.sh`
- `/upgrade-agent.sh`
- `/uninstall-agent.sh`
- `/preflight-agent.ps1`
- `/install-agent.ps1`
- `/upgrade-agent.ps1`
- `/uninstall-agent.ps1`

#### 推理服务部署

已落地模板：

- Ollama
- OpenWebUI
- BGE-M3 Embedding
- BGE Reranker v2 M3

已落地部署前校验：

- 模板存在
- 节点存在
- 节点在线
- Agent 在线
- 节点可调度
- 端口未冲突
- k3s API 可用
- OpenWebUI 外部模型地址连通性

### 6.3 前端实现

#### 平台部署向导页面

已落地页面：

- `#/platform/deploy`

页面能力：

- 目标类型切换：主控节点 / 节点 Agent
- 操作系统切换：Linux / Windows
- 动作切换：预检 / 安装 / 升级 / 卸载
- 填写端口、目录、配置路径、日志路径、token 有效期等参数
- 生成部署计划
- 查看执行步骤
- 复制命令
- 查看脚本入口与证据文件

相关前端文件：

- `frontend/src/pages/PlatformDeploymentPage.tsx`
- `frontend/src/App.tsx`
- `frontend/src/api/client.ts`
- `frontend/src/types.ts`

#### 服务部署页面

已落地页面：

- `#/services/deploy`

页面能力：

- 选择模板
- 选择目标节点
- 填写模板参数
- 执行部署前检查
- 正式发起部署

### 6.4 验证证据

已通过：

- `TestPlatformDeploymentWizardOptionsAndPlans`
- `TestLifecycleScriptRoutesServeCanonicalAssets`
- `TestJoinCommandGeneratesSafeCommandsForAllSupportedNodeTypes`
- `TestGoControlPlaneAgentNodeAndServiceLifecycle`
- `npm test`
- `npm run frontend:build`
- `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./...`

### 6.5 当前结论

一键化部署这一项，在当前 MVP 范围内可判定为：

**已完成方案设计 + 已完成前后端实现 + 已通过自动化验证**

但要注意：

- 当前是“平台生成并组织执行计划”，不是“控制面主动远程登录目标主机替用户执行全部命令”
- 离线安装包体系和更完整的首次部署配置向导（管理员/网络/存储/安全策略）仍未做到完整商用形态

## 7. 告警、日志与运维工作台方案与实现

### 7.1 方案设计

P1 新增了一条“发现 -> 告警 -> 日志 -> 运维工作台”的售后运维闭环：

1. 告警中心统一承接节点离线、服务异常、部署失败等异常信号
2. 日志中心统一聚合服务日志、服务事件、节点诊断和告警快照
3. 运维工作台面向售后工程师集中展示待处理异常和最近关键线索

这部分对应联想需求中“系统健康、失败率、日志与关键指标可见”的直接诉求，也让控制台从“能部署”进一步提升为“能定位问题”。

### 7.2 后端实现

已落地接口：

- `GET /api/v1/alerts`
- `GET /api/v1/alerts/:id`
- `POST /api/v1/alerts/:id/ack`
- `POST /api/v1/alerts/:id/resolve`
- `GET /api/v1/logs`
- `GET /api/v1/logs/summary`
- `GET /api/v1/ops/workbench`

已落地数据模型：

- `discovery_scan_jobs`
- `alerts`
- `platform_logs`
- 扩展后的 `node_discovery_candidates`

已落地权限：

- `alerts:view`
- `alerts:ack`
- `alerts:resolve`
- `logs:view`
- `ops:view`

相关后端文件：

- `cmd/workstation-server/observability.go`
- `cmd/workstation-server/node_discovery.go`
- `cmd/workstation-server/permissions.go`
- `migrations/0005_p1_observability_ops.sql`

### 7.3 前端实现

已落地页面：

- `#/alerts`
- `#/logs`
- `#/ops`
- 增强后的 `#/nodes/discovery`

页面能力：

- 告警列表、状态筛选、详情抽屉、确认/恢复操作
- 统一日志检索、来源筛选、级别筛选、分页和摘要卡片
- 运维工作台汇总未处理告警、异常节点、异常服务、失败任务和关键日志
- 发现页展示扫描任务历史、候选节点证据、管理协议、开放端口和置信度

相关前端文件：

- `frontend/src/pages/AlertsPage.tsx`
- `frontend/src/pages/LogsPage.tsx`
- `frontend/src/pages/OpsWorkbenchPage.tsx`
- `frontend/src/pages/NodeDiscoveryPage.tsx`
- `frontend/src/App.tsx`

### 7.4 验证证据

已通过：

- `TestP1DiscoveryStoresEvidenceAndJobHistory`
- `TestP1AlertCenterAggregatesAndAllowsAckResolve`
- `TestP1PlatformLogSearchCombinesServiceAndDiagnosticSources`
- `TestP1OpsWorkbenchSummarizesAlertsTasksAndEntities`
- `npm test`
- `corepack pnpm build`
- `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./...`

### 7.5 当前结论

就 P1-01、P1-04、P1-05、P1-09 而言，当前版本已经具备：

**已完成方案设计 + 已完成前后端实现 + 已通过自动化验证**

## 8. 与联想需求的映射结论

| 需求域 | 当前状态 | 说明 |
|---|---|---|
| 节点发现 | 已补齐 MVP 版 | 已有扫描、手动录入、invite、注册闭环 |
| 节点状态管理 | 已补齐 MVP 版 | 已有隔离/恢复、状态展示、部署阻断 |
| 一键化部署 | 已补齐 MVP 版 | 已有平台部署向导 API + 页面 + 标准脚本出口 |
| 服务模板部署 | 已可演示 | 已有模板、部署、日志、健康、启停删 |
| 告警中心 | 已补齐 P1 版 | 已有统一告警聚合、确认、恢复和详情查看 |
| 日志中心 | 已补齐 P1 版 | 已有统一日志聚合、检索、摘要和分页 |
| 运维工作台 | 已补齐 P1 版 | 已有异常汇总、关键日志和售后排障入口 |
| 资源采集 Phase 2 | 已补齐 P1 版 | 已有 network_rx_bytes/network_tx_bytes、fan_speed_percent、power_limit_watts、pci_bus_id、node_hardware_topology_snapshots、hardware topology 展示和风险摘要 |
| 操作审计 | 已补齐 P1 版 | 已有 audit_events、操作人、访问客户端、IP、模块动作、对象、结果、详情查看和 CSV 导出 |
| 智能调度 / 队列 | 未做 | 不在当前目标范围 |
| Team AI 账号对接 | 未做 | 当前仍是本地账号体系 |
| 全量离线安装体系 | 未做 | 当前仍以在线脚本/发布包为主 |

### 8.1 资源采集 Phase 2 对标更新

针对联想需求中“CPU/GPU/内存/磁盘等资源监控、关键指标可视、售后问题定位”的要求，当前资源采集 Phase 2 已完成最小闭环：

- Agent 快速指标已补齐网络收发：`network_rx_bytes`、`network_tx_bytes`。
- NVIDIA GPU 指标已扩展：`fan_speed_percent`、`power_limit_watts`、`energy_joules`，并保留温度、功耗、显存、利用率。
- 加速器 inventory 已扩展：`pci_bus_id`、`numa_node`、`vbios_version`、`compute_mode`、`mig_mode`。
- 后端新增硬件拓扑快照表 `node_hardware_topology_snapshots`，并配套 `node_network_interfaces`、`node_device_links` 保存网卡画像和设备关系。
- 节点详情、资源拓扑、算力池资源模型和首页总览已展示 hardware topology readiness、RDMA/高速网卡、温度/功耗风险和拓扑采集状态。
- 当前只把硬件拓扑作为展示、运维告警信号和调度预留数据，不做基于 NUMA/PCIe/GPU-NIC 距离的硬调度、抢占或自动迁移。

这意味着资源采集已经从“基础监控面板”推进到“可解释硬件资源画像”的 P1 水平，满足后续联想算力调度能力继续演进的数据基础。

### 8.2 操作审计对标更新

针对联想交付、售后和客户管理员常见的“谁改了配置、谁删除了节点、谁导出了记录、失败发生在哪个客户端”问题，当前版本新增操作审计能力。

- 后端以 `audit_events` 作为唯一事实来源，记录平台管理操作的操作人、访问客户端、IP、模块、动作、对象、结果、失败原因和脱敏变更摘要。
- 前端在“运维管理 > 操作审计”提供筛选、分页、详情抽屉和 CSV 导出。
- 权限使用 `audit:view` 和 `audit:export`，默认管理员拥有查看和导出能力，操作员仅查看，普通只读角色默认不可见。
- 控制台请求通过 `X-Workstation-Client` 标识访问客户端，审计详情中展示客户端类型与客户端名称。
- 第一版只记录平台管理操作，不记录 Agent 心跳、资源指标、硬件拓扑上报、健康轮询和后台同步，避免把运维观测数据膨胀成审计噪声。

这部分把运维闭环从“发现问题和看日志”进一步补齐到“可追溯管理行为”，满足私有化交付中常见的安全追责和售后复盘诉求。

## 9. 当前仍保留的明确差距

虽然目标范围内三项已落地，但和联想整份需求书相比，仍保留以下差距：

1. 默认自动发现仍是轻量 TCP 探测，不是更深度的资产识别探针
2. Windows 节点当前侧重纳管、安装、基础采集，完整 Linux/k3s worker 能力仍以 Linux 为主
3. 平台尚未实现真正的任务调度、排队、优先级、资源预留、ETA 估算
4. 尚未实现外部账号体系对接、组织/项目级权限隔离
5. 尚未交付完整离线安装闭环

这些不是当前目标未完成，而是联想原始需求超出当前 MVP 收口范围的部分。

## 10. 本轮结论

就当前目标要求而言：

- 节点发现：已完成方案设计、前后端实现与验证
- 节点状态管理：已完成方案设计、前后端实现与验证
- 一键化部署能力：已完成方案设计、前后端实现与验证
- 告警中心：已完成方案设计、前后端实现与验证
- 集中日志与运维工作台：已完成方案设计、前后端实现与验证

因此，这五项现在已经不再是“缺口待做”，而是“已交付、可验收，但仍属于 MVP 范围内的第一版实现”。
