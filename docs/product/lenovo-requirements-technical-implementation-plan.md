---
artifact: technical-implementation-plan
title: 联想需求技术实现方案与功能规划
version: "1.0"
created: 2026-05-29
status: draft
---

# 联想需求技术实现方案与功能规划

## 1. 文档目标

本文基于当前 `WorkstationCFN` 项目已经落地的工程能力，结合联想需求说明书中仍未完全实现、未达到试点验收口径或仍处于第一版待增强的功能，整理下一阶段需求技术实现方案和功能规划。

本文重点回答三个问题：

1. 当前项目已经具备哪些可复用能力。
2. 对照联想需求，哪些仍是缺口、哪些只是缺现场证据、哪些已实现但需要产品化增强。
3. 后续应如何按 P0 试点闭环、P1 产品化增强、P2 平台化演进分阶段建设。

本文不把“本地代码已实现”直接等同于“联想现场试点已通过”。凡依赖真实 `1 主 + 3 子`、GPU/NPU 硬件、Windows 机器、离线网络、真实模型调用和签核报告的能力，均单独标记为“待现场验证”。

## 2. 当前项目能力基线

### 2.1 技术栈与架构基线

| 领域 | 当前实现 | 说明 |
|---|---|---|
| 控制面后端 | Go 控制面 | 统一承载认证、节点、服务、任务、告警、日志、运维 API |
| 前端控制台 | React + TypeScript + Vite + Ant Design | 已有总览、节点、服务、平台部署、任务、告警、日志、运维、用户、角色页面 |
| 数据库 | SQLite | 通过 `migrations/0001` 到 `0008` 管理演进 |
| 数据访问 | sqlc + 显式 SQL | 领域查询位于 `internal/db/queries` |
| 编排底座 | k3s/Kubernetes | 服务部署与算力任务执行通过 Kubernetes 资源落地 |
| 节点 Agent | Go 单二进制 | 支持 Linux/Windows amd64 构建与分发 |
| 状态推送 | SSE | 提供 `/api/v1/events/stream` |
| 发布交付 | Dockerfile、compose、发布包脚本、现场验收脚本 | 已支持 `release:package`、P0 evidence verifier 与 field runner |

### 2.2 已实现产品能力

| 能力域 | 当前状态 | 关键实现 |
|---|---|---|
| 管理员初始化与登录 | 已实现 | `/api/v1/auth/bootstrap`、`login`、`refresh`、`logout`、`me` |
| 用户与角色权限 | 已实现第一版 | 用户、角色、权限目录、基于 permission 的前后端访问控制 |
| 首页总览 | 已实现 | 节点健康、服务健康、任务和异常摘要 |
| 节点接入 | 已实现 | join token、Linux/Windows 接入命令、Agent 注册、心跳、指标、诊断 |
| 节点发现 | 已实现 MVP 增强版 | 扫描任务、候选节点、手动录入、发现证据、置信度、invite |
| 节点状态管理 | 已实现 | 标签、删除、隔离、恢复、部署阻断、详情诊断 |
| 平台部署向导 | 已实现 | 控制面/Agent、Linux/Windows、预检/安装/升级/卸载计划 |
| 生命周期脚本出口 | 已实现 | control-plane 与 Agent 的 Linux/Windows 预检、安装、升级、卸载脚本 |
| 推理服务模板部署 | 已实现 | Ollama、OpenWebUI、BGE Embedding、BGE Rerank |
| 服务生命周期 | 已实现 | 部署前校验、创建、启停、重启、删除、日志、事件、健康 |
| 告警中心 | 已实现第一版 | 告警列表、详情、确认、恢复、快照聚合 |
| 日志中心 | 已实现第一版 | 服务日志、服务事件、节点诊断、告警快照聚合检索 |
| 运维工作台 | 已实现第一版 | 未处理告警、异常节点、异常服务、失败任务、关键日志 |
| 算力任务管理 | 已实现第一版并完成 Phase 2/2.1/2.3/2.4 | 任务模板、队列、资源预留、并发治理、超时回收、用户级额度、k3s Job Runner、任务 UI |
| P0 现场证据门禁 | 已实现工具链 | evidence collector、failure drill、troubleshooting bundle、strict-site verifier |

### 2.3 当前实现边界

当前项目已经不是“单纯演示原型”，而是具备较完整的演示 MVP 与部分 P1 平台能力。但它仍不应对外宣称为“完整联想算力调度平台”，主要原因如下：

- 真实联想试点环境的 `1 主 + 3 子` 闭环、GPU/NPU runtime、服务真实部署和签核证据尚未在仓库中形成通过记录。
- Windows 能力与 Linux 能力不等价，Windows 目前更偏控制台/Agent 接入、预检和基础采集。
- 算力任务管理已有轻量队列、资源预留和用户级任务额度；尚未实现项目级配额、公平性、抢占、DAG、周期任务或 Kueue/Volcano 集成。
- 告警、日志和运维工作台是第一版快照聚合，不是完整规则引擎、通知中心和长期日志平台。
- 离线交付、升级回滚、企业账号对接、多租户、多站点/多集群等仍未完成。

## 3. 联想需求对标总览

| 联想需求域 | 当前状态 | 缺口类型 | 下一步策略 |
|---|---|---|---|
| 多设备纳管 | 已实现 MVP | 待现场证据 | P0 完成真实 1+3 节点验收 |
| 同网段自动发现 | 已实现轻量版 | 产品增强 | P1 增强资产识别、协议探测、批量过滤 |
| 手动添加远程节点 | 已实现 | 待现场证据 | P0 用真实 Linux/Windows 节点验收 |
| 节点在线、资源、健康可见 | 已实现 | 待硬件验证 | P0 验 GPU/NPU/Windows 指标完整性 |
| 节点标记、隔离、移除 | 已实现 | 低风险增强 | P1 增加批量操作和操作审计 |
| 一键化部署 | 已实现计划生成与脚本出口 | 能力边界 | P0 跑通发布包；P1 评估远程代执行 |
| Windows + Linux | 已实现双系统接入路径 | 能力不等价 | P1 定义 Windows 支持矩阵并补齐采集 |
| 推理服务部署 | 已实现 | 待真实部署 | P0 验 Ollama/OpenWebUI/BGE 真实调用 |
| 监控与状态 | 已实现基础和第一版运维视图 | 产品增强 | P1 增加规则、通知、趋势和留存策略 |
| 告警中心 | 已实现第一版 | 产品增强 | P1 做规则配置、批量处理、通知渠道 |
| 集中日志 | 已实现第一版 | 产品增强 | P1 做持久化留存、导出、全文检索 |
| 算力任务调度 | 已实现轻量队列 + 用户级额度第一版 | 平台增强 | P1/P2 继续做项目级配额、ETA、公平性、抢占和成熟批调度 |
| ETA 估算 | 未完整实现 | 功能缺口 | P1 先做粗略等待估算，P2 用历史数据优化 |
| 企业账号体系 | 未实现 | 功能缺口 | P1/P2 接入 LDAP/AD/SSO |
| 多租户/项目隔离 | 未实现 | 架构缺口 | P2 引入 workspace/project/resource quota |
| 完整离线交付 | 未实现完整闭环 | 交付缺口 | P1 做镜像、模型、k3s、脚本、校验清单 |
| 升级与回滚 | 未实现完整平台版本管理 | 运维缺口 | P1 做版本清单、迁移校验、回滚策略 |
| 多站点/多集群 | 未实现 | 后续演进 | P2/P3 规划，不阻塞试点 |

## 4. 总体实施原则

### 4.1 产品边界

短期对外定位建议保持为：

> 面向 AI 工作站、一体机和边缘盒子的轻量私有化 AI 部署、纳管、服务上线和批处理任务管理平台。

短期不建议使用以下口径：

- 完整智能调度平台。
- 完整训练平台。
- 完整多租户算力云平台。
- Linux/Windows 能力完全等价。
- 已完成全离线企业级私有化交付。

### 4.2 架构不变量

后续实现应保持以下不变量：

1. 产品对象是唯一用户心智，不直接暴露 Kubernetes YAML。
2. 节点状态以 Agent 上报、k3s 状态和控制面诊断聚合为准。
3. 服务实例和算力任务分离：服务是长期在线，任务是一次性或批处理 Job。
4. 调度占用需要有唯一资源预留事实来源，避免重复分配。
5. 现场试点验收必须以证据包和 strict-site 门禁为准，不以“页面能打开”替代。
6. Windows/NPU/离线等能力必须有明确支持矩阵，不能按“理论支持”承诺。

### 4.3 总体技术演进图

```mermaid
flowchart LR
  UI["React 控制台"] --> API["Go Control Plane API"]
  API --> DB["SQLite 当前库"]
  API --> Auth["用户/角色/权限"]
  API --> Node["节点/Agent 管理"]
  API --> Service["服务模板与实例"]
  API --> Task["算力任务与队列"]
  API --> Obs["告警/日志/运维"]
  Node --> Agent["Go Agent"]
  Agent --> HW["CPU/GPU/NPU/Runtime"]
  Service --> K3S["k3s/Kubernetes"]
  Task --> Scheduler["轻量调度器"]
  Scheduler --> Reservation["资源预留"]
  Scheduler --> Runner["k3s Job Runner"]
  Runner --> K3S
  Obs --> Evidence["现场证据包与门禁"]
```

## 5. P0：联想试点闭环补齐

P0 的核心目标不是继续扩大量功能，而是把当前已实现能力在真实现场跑成可签核证据。只有 P0 通过后，才建议对外宣称“联想小规模试点 MVP 成立”。

### 5.1 P0-01 真实 1 主 + 3 子现场闭环

**当前状态**

- 发布包、安装脚本、Agent、k3s 接入、证据采集和门禁脚本已具备。
- 仓库内尚未包含真实联想现场 `1 master + 3 workers` 通过证据。

**实施方案**

- 使用 `exports/workstation-cfn-0.1.0` 发布包而不是源码目录完成试点部署。
- 主节点优先使用 Ubuntu 22.04。
- 子节点至少 3 台，其中至少 1 台 NVIDIA GPU Linux 节点；如本次包含 NPU，追加 1 台 Huawei Ascend 或联想指定 NPU 节点。
- 所有子节点通过控制台生成的 join 命令接入，并完成 Agent 注册和 k3s Ready。

**交付物**

- `kubectl-nodes-wide.txt`
- `api-nodes.json`
- `api-dashboard-overview.json`
- 主控 `install-report.md`
- 3 份不同 `Node name` 的 Agent 安装报告
- 控制台截图：总览、节点列表、服务列表、异常演练

**验收标准**

- `EXPECTED_NODES=4` 时 strict-site 通过。
- `kubectl get nodes -o wide` 至少 1 个 control-plane/master 和 3 个 Ready worker。
- 控制台 API 中节点名与 Agent 安装报告、k3s Ready 节点一致。

### 5.2 P0-02 GPU/NPU 硬件与 runtime 验收

**当前状态**

- Agent 已支持 NVIDIA GPU 和 Huawei Ascend NPU 试点采集路径。
- `scripts/gpu-runtime-preflight.sh`、`scripts/npu-runtime-preflight.sh` 和 evidence verifier 已包含 GPU/NPU 门禁。
- 真实硬件通过记录仍待补。

**实施方案**

- GPU 节点执行 site preflight 和 runtime preflight。
- 确认 NVIDIA driver、container runtime、device plugin、k3s capacity 和 API 节点指标一致。
- 如包含 NPU，执行 NPU site preflight、`npu-smi info`、NPU capacity 校验和 API 指标校验。

**验收标准**

- `gpu-runtime-preflight.txt` failure 数为 0。
- `api-nodes.json` 至少包含 1 个完整 GPU 指标：型号、显存总量、已用显存、利用率、温度、驱动版本。
- 如设置 `EXPECTED_NPU_NODES>0`，`npu-runtime-preflight.txt` failure 数为 0，且 API 可见 NPU 型号、内存/显存、利用率、温度。

### 5.3 P0-03 推理服务真实部署闭环

**当前状态**

- Ollama、OpenWebUI、Embedding、Rerank 模板已实现。
- k3s manifest 渲染、部署前检查、服务状态和日志已实现。
- 真实集群 rollout、模型调用和资源占用证据待补。

**实施方案**

- 在 GPU 节点部署 Ollama，并完成 `/api/tags` 和一次 `/api/generate`。
- 部署 OpenWebUI，默认连接平台内 Ollama，并完成一次真实对话或 API 调用证据。
- 部署至少一个 BGE 服务，建议 Embedding 与 Rerank 都跑，至少保证一个返回有效响应。
- 采集 Deployment rollout、Service、Pod、资源占用和控制台服务 API。

**验收标准**

- `api-services.json` 包含 Ollama、OpenWebUI、BGE 三类服务。
- 每个服务有运行状态、健康状态、所属节点、镜像和端口。
- 所属节点同时出现在 Ready 节点和 Agent 安装报告中。
- `service-resource-usage.txt` 包含服务 CPU/内存指标，GPU 场景下包含 `nvidia.com/gpu` 分配线索。

### 5.4 P0-04 异常演练和售后定位闭环

**当前状态**

- 告警中心、日志中心、运维工作台和 failure drill 脚本已具备。
- 真实异常演练证据待补。

**实施方案**

- 节点离线：停止某个子节点 Agent 或模拟网络中断。
- 部署失败：制造镜像错误、端口冲突或 k3s API 不可用。
- 服务健康失败：让已部署服务健康检查失败。
- 采集 UI、API、日志、告警和排障包。

**验收标准**

- 首页、节点/服务详情、告警中心、日志中心、运维工作台均可看到对应异常线索。
- `failure-drill-report.md` 覆盖节点离线、部署失败、服务健康失败。
- `node-offline-evidence.txt` 包含节点名和离线证据。
- `troubleshooting-report.md` 生成且不泄漏 token。

### 5.5 P0-05 strict-site 最终门禁与签核

**当前状态**

- `scripts/verify-p0-evidence.cjs` 已实现严格门禁。
- 验收报告模板已存在。

**实施方案**

- 现场负责人填写 `p0-acceptance-report.md` 或外部签核报告。
- 所有 Go/No-Go 手工判定项必须改为已勾选。
- 写入真实签核人、签核日期和 `试点 MVP Go/No-Go：Go`。
- 使用 `p0-field-runner.sh` 串联或单独执行 `npm run p0:verify -- --strict-site`。

**验收标准**

- strict-site exit 0。
- gap report 无 P0 阻塞项。
- 签核报告无 `待填写`、`TBD`、`N/A` 等占位值。

## 6. P1：产品化增强技术方案

P1 面向“联想试点后能否复制交付和正式评估”。这些能力不一定阻塞第一次试点，但会决定产品能否从现场样机走向可持续交付。

### 6.1 深度自动发现与资产识别

**当前状态**

- 已有同网段轻量 TCP 探测、手动候选节点、扫描任务历史、开放端口和证据字段。
- 尚未实现深度资产画像、远程管理协议识别、批量可信筛选和资产去重策略。

**目标**

把节点发现从“可发现 IP”升级为“可识别资产、可判断接入路径、可批量转纳管”。

**技术方案**

- 后端新增资产指纹归一化服务，统一解析 hostname、OS 线索、MAC、开放端口、管理协议、硬件摘要。
- 扩展 `discovery_scan_jobs` 和 `node_discovery_candidates`：
  - `asset_fingerprint`
  - `mac_address`
  - `vendor`
  - `detected_os`
  - `management_endpoints_json`
  - `risk_flags_json`
  - `duplicate_of_candidate_id`
- 探测层按插件拆分：
  - TCP 端口探测。
  - HTTP banner 识别。
  - SSH/WinRM 可达性探测。
  - 可选 SNMP 或厂商管理口探测。
- 前端发现页增加：
  - 候选可信度解释。
  - 批量忽略、批量生成 invite。
  - 重复候选合并提示。
  - 发现证据详情抽屉。

**验收标准**

- 同一资产重复扫描不会产生多个待处理候选。
- Linux/Windows 候选能展示差异化接入建议。
- 低可信候选不会默认推荐批量接入。

### 6.2 Windows 能力等价化

**当前状态**

- Windows Agent 安装、预检、服务运行和基础接入路径已具备。
- Windows 还不是与 Linux 等价的 k3s worker 和服务承载节点。

**目标**

明确 Windows 能力边界，并补齐联想工作站场景最需要的 Windows 基础资源可视化和排障信息。

**技术方案**

- 定义 Windows 支持矩阵：
  - P1 必保：Agent 接入、心跳、CPU/内存/磁盘、网络、服务状态、日志、预检报告。
  - P1 增强：NVIDIA GPU 指标、Windows Service 管理、基础故障自检。
  - P2 再评估：Windows 承载 k3s worker 或通过远程容器/WSL 路径承载任务。
- Agent Windows 采集层拆分：
  - 系统资源：WMI/PowerShell/cross-platform Go API。
  - GPU：优先 `nvidia-smi`，补充驱动和 CUDA 线索。
  - 服务状态：Windows Service query。
- 控制台节点详情增加 Windows 专属诊断区：
  - 服务安装路径。
  - 最近 Agent 日志路径。
  - 防火墙/端口提示。
  - PowerShell 执行策略提示。

**验收标准**

- Windows 节点 10 分钟内完成接入并出现在控制台。
- 节点详情展示 CPU、内存、磁盘、Agent 版本、服务状态和最近心跳。
- 如有 NVIDIA GPU，展示型号、显存和驱动版本。

### 6.3 完整离线交付体系

**当前状态**

- 已有发布包生成、Dockerfile、compose、脚本和证据门禁。
- 尚未形成完整离线镜像包、模型包、k3s 组件包、内网 registry 和离线升级策略。

**目标**

支持联想现场弱网或内网环境，无需访问公网即可完成控制面安装、Agent 接入、服务部署和验收。

**技术方案**

- 发布包拆成四类清单：
  - `software-manifest.json`：server、agent、frontend、scripts、migrations。
  - `image-manifest.json`：Ollama、OpenWebUI、BGE、任务镜像、基础镜像。
  - `model-manifest.json`：LLM、Embedding、Rerank 模型文件、校验和、大小。
  - `k3s-manifest.json`：k3s 二进制、container runtime、device plugin、离线安装资源。
- 新增离线导入脚本：
  - `import-images.sh`
  - `import-models.sh`
  - `seed-registry.sh`
  - `verify-offline-bundle.sh`
- 控制台平台部署向导支持离线模式：
  - 选择内网 registry。
  - 显示缺失镜像/模型。
  - 生成离线预检报告。

**验收标准**

- 在无公网环境可以安装控制面、接入节点、部署 Ollama/OpenWebUI/BGE。
- 离线包内所有文件可通过 checksum 校验。
- 缺失镜像或模型时预检阶段失败，不能部署中途才失败。

### 6.4 升级与回滚体系

**当前状态**

- Agent 升级脚本存在。
- 平台整体版本升级、数据库迁移前检查、失败回滚和版本可观测仍未完整实现。

**目标**

让试点环境可以安全从一个版本升级到下一个版本，并在失败时回滚到可用状态。

**技术方案**

- 新增版本元数据：
  - `platform_version`
  - `db_schema_version`
  - `agent_version`
  - `bundle_version`
- 数据库新增 `upgrade_runs` 和 `upgrade_steps`：
  - 记录升级前版本、目标版本、步骤、状态、错误、备份路径。
- 升级流程：
  1. 预检：磁盘、进程、端口、数据库可备份、k3s 可用。
  2. 备份：SQLite、配置、证据目录、关键 manifest。
  3. 停服务。
  4. 替换二进制和前端资源。
  5. 执行迁移。
  6. 启动并健康检查。
  7. 失败则回滚二进制、数据库和配置。
- UI 增加“系统版本与升级”页面。

**验收标准**

- 升级失败时系统可回到升级前版本并通过 `/healthz`。
- 升级记录可在 UI 查看。
- 数据库迁移失败不会破坏原库，必须有备份。

### 6.5 告警、日志和运维工作台 2.0

**当前状态**

- 告警与日志中心已有第一版快照聚合。
- 规则配置、通知渠道、日志留存、导出、全文检索、批量处理仍未实现。

**目标**

从“异常可见”升级到“规则可配置、处理可追踪、证据可导出”。

**技术方案**

- 告警规则表：
  - `alert_rules`
  - `alert_notifications`
  - `alert_history`
- 规则类型：
  - 节点离线超过 N 分钟。
  - CPU/内存/GPU 利用率超过阈值。
  - 服务健康失败。
  - 任务失败或长时间 blocked。
  - 证据门禁失败。
- 通知渠道：
  - Web 控制台内通知。
  - Webhook。
  - 邮件或企业 IM 后续接入。
- 日志增强：
  - 平台日志保留策略。
  - 导出 zip。
  - 按节点、服务、任务、时间范围过滤。
  - 重要日志加入排障包。
- 运维工作台增强：
  - 告警批量确认/恢复。
  - 诊断建议动作。
  - 一键生成现场报告。

**验收标准**

- 用户可配置节点离线阈值并触发告警。
- 告警处理动作记录操作者和时间。
- 日志可以按服务/节点/任务导出，导出包不包含明文 token。

### 6.6 算力任务调度增强

**当前状态**

- 已有任务模板、排队、优先级、资源预留、全局/节点并发治理、超时回收、用户级任务额度和 k3s Job Runner。
- 尚未实现项目级配额、公平性、抢占、DAG、周期任务、成熟批调度系统集成。

**目标**

把当前“轻量任务管理”增强为联想可以评估的“轻量算力调度平台”，同时不把第一版复杂化为完整训练平台。

**技术方案**

#### Phase 1：配额与公平性

- 已落地队列与用户级额度模型：
  - `compute_queues`
  - `compute_task_reservations`
  - `compute_quota_policies`
- 后续仍需补齐：
  - 项目/组织维度额度
  - 公平性策略
  - 抢占策略
- 调度器读取：
  - 当前 active reservation。
  - 队列并发限制。
  - 用户 GPU/NPU/CPU/内存占用。
  - 优先级与等待时间。
- UI 增加：
  - 队列视图。
  - 用户额度与占用。
  - 阻塞原因解释。

#### Phase 2：ETA 粗略估算

- 基于同模板历史任务耗时、当前队列位置、资源类型和 active 任务数量计算。
- 先展示“预计等待区间”，不承诺精准 ETA。
- 增加字段：
  - `estimated_wait_seconds`
  - `estimated_run_seconds`
  - `eta_calculated_at`

#### Phase 3：批调度集成评估

- 保留当前自管轻量队列作为默认路径。
- 对 Kueue、Volcano、Slurm 做技术 spike：
  - 资源模型是否匹配小规模工作站。
  - 私有化安装复杂度。
  - UI 心智是否可隐藏。
  - 与现有 reservation 表的一致性边界。

**验收标准**

- 同一用户超过 GPU 配额时任务保持排队或 blocked，不错误启动。
- 队列阻塞原因可解释到用户、节点或资源维度；项目维度仍是后续扩展。
- ETA 标注为粗略估算，并随队列变化刷新。

### 6.7 企业账号与权限边界

**当前状态**

- 本地用户、角色、权限已实现。
- 未接入 LDAP/AD/SSO。
- 未实现组织、项目、资源空间和多租户隔离。

**目标**

满足联想企业环境对账号接入、权限分层和审计的基本要求。

**技术方案**

- P1 先做外部身份只读映射：
  - LDAP/AD 登录。
  - 本地 role 映射。
  - 外部用户首次登录自动创建本地影子用户。
- P2 引入组织/项目：
  - `organizations`
  - `projects`
  - `project_members`
  - `resource_bindings`
- 权限从全局权限扩展到资源范围：
  - global
  - project
  - node group
  - service/task owner
- 增加审计日志：
  - 登录、登出、失败登录。
  - 节点隔离/恢复。
  - 服务部署/删除。
  - 任务取消/重试。
  - 权限变更。

**验收标准**

- LDAP 用户可以登录并映射到指定角色。
- 禁用外部账号后无法继续登录。
- 关键操作能在审计日志中查到操作者、时间、对象和结果。

### 6.8 应用模板生态扩展

**当前状态**

- 服务模板集中在 Ollama、OpenWebUI、Embedding、Rerank。
- 算力任务模板已有 LLM Batch、Embedding、Rerank、OCR Batch。
- 尚未形成模板版本管理、模板导入导出或更丰富 AI 应用目录。

**目标**

让联想硬件方案能展示更多真实 AI 负载，同时保持模板受控，不变成通用 Kubernetes 控制台。

**技术方案**

- 模板版本化：
  - `template_version`
  - `compatibility_matrix`
  - `required_images`
  - `required_models`
- 新增模板类别：
  - vLLM 或轻量 LLM API 服务。
  - OCR 服务。
  - ASR/TTS 服务。
  - 向量库。
  - 模型网关。
  - 监控组件。
- 模板校验：
  - 参数 schema 校验。
  - 镜像和模型依赖校验。
  - 端口冲突校验。
  - GPU/NPU 资源名校验。
- UI 增加模板详情和兼容性提示。

**验收标准**

- 每个模板可声明支持 OS、设备类型、镜像、模型和默认健康检查。
- 不满足支持矩阵时部署前检查阻断。
- 模板升级不会破坏已部署服务实例。

## 7. P2：平台化演进规划

P2 不建议进入当前试点阻塞范围。它用于定义联想后续正式产品化或规模化复制时的演进方向。

| 方向 | 建设内容 | 触发条件 |
|---|---|---|
| 多租户/项目空间 | 组织、项目、成员、资源配额、隔离视图 | 联想要求部门/项目独立使用 |
| 多站点/多集群 | 多控制面注册、集群健康、跨站点资源总览 | 试点扩展到多地点 |
| 高可用控制面 | PostgreSQL、备份恢复、主备/HA、对象存储 | 需要生产级 SLA |
| 成熟批调度 | Kueue/Volcano/Slurm 集成、抢占、公平性 | 任务规模或调度复杂度超过轻量队列 |
| 训练任务 | 数据集、镜像、分布式训练、日志与产物 | 明确进入训练平台需求 |
| 成本与计量 | GPU 小时、任务耗时、用户/项目用量报表 | 需要资源核算或内部结算 |
| 插件生态 | 第三方模板、审核、签名、版本兼容 | 需要开放生态 |

## 8. 分阶段路线图

### 8.1 P0：试点验收闭环，建议 1 到 2 周

| 编号 | 任务 | 输出物 | 优先级 |
|---|---|---|---|
| P0-01 | 真实 1 主 + 3 子部署 | 安装报告、Agent 报告、k3s Ready 证据 | P0 |
| P0-02 | GPU runtime 与指标验收 | `gpu-runtime-preflight.txt`、`api-nodes.json` | P0 |
| P0-03 | NPU 试点验收，如本次包含 | `npu-runtime-preflight.txt`、NPU API 指标 | P0 |
| P0-04 | Ollama/OpenWebUI/BGE 真实部署 | rollout、service、模型调用、资源占用 | P0 |
| P0-05 | 异常演练 | failure drill、日志、告警、UI 截图 | P0 |
| P0-06 | strict-site 门禁 | exit 0、gap report 无 P0 阻塞 | P0 |
| P0-07 | 签核报告 | Go 结论、签核人、签核日期 | P0 |

### 8.2 P1-A：交付可复制，建议 2 到 4 周

| 编号 | 任务 | 输出物 | 优先级 |
|---|---|---|---|
| P1-A01 | Windows 指标与诊断补强 | Windows 支持矩阵、节点详情增强 | P1 |
| P1-A02 | 离线包一期 | image/model/k3s manifest、导入校验脚本 | P1 |
| P1-A03 | 升级回滚一期 | upgrade run 记录、备份、健康回滚 | P1 |
| P1-A04 | 告警日志 2.0 一期 | 告警规则、日志导出、批量处理 | P1 |
| P1-A05 | 现场报告生成 | 证据包摘要和签核材料自动汇总 | P1 |

### 8.3 P1-B：轻量算力平台增强，建议 4 到 8 周

| 编号 | 任务 | 输出物 | 优先级 |
|---|---|---|---|
| P1-B01 | 队列与额度 | 已完成队列表、用户级额度、调度阻断原因；项目级额度后置 | P1 |
| P1-B02 | ETA 粗略估算 | 等待区间、历史耗时统计 | P1 |
| P1-B03 | 深度发现 | 资产指纹、重复合并、协议识别 | P1 |
| P1-B04 | 企业账号一期 | LDAP/AD 登录、角色映射、审计日志 | P1 |
| P1-B05 | 模板生态一期 | vLLM/OCR/ASR/向量库模板和兼容矩阵 | P1 |

### 8.4 P2：正式平台化，按联想后续采购/复制需求触发

| 编号 | 任务 | 输出物 | 优先级 |
|---|---|---|---|
| P2-01 | 多租户和项目空间 | 组织、项目、成员、资源隔离 | P2 |
| P2-02 | Kueue/Volcano/Slurm spike | 技术评估报告和 PoC | P2 |
| P2-03 | 多站点/多集群 | 站点注册、跨站点总览 | P2 |
| P2-04 | 高可用控制面 | PostgreSQL、备份恢复、HA 部署 | P2 |
| P2-05 | 资源计量报表 | GPU 小时、任务耗时、项目用量 | P2 |

## 9. 需求拆解与追踪矩阵

| 编号 | 类型 | 模块 | 名称 | 功能描述 | 优先级 | 分类 | 预估 |
|---|---|---|---|---|---|---|---|
| IR-001 | IR | 现场试点 | 联想小规模试点闭环 | 在真实 1 主 + 3 子环境中完成安装、节点接入、服务部署、异常演练和证据签核 | P0 | 需求 | 1-2 周 |
| IR-001-SR01 | SR | 现场试点 | 主控与节点真实安装 | 使用发布包完成主控安装和 3 台子节点接入，归档安装与 Agent 证据 | P0 | 系统 | 3 天 |
| IR-001-SR01-AR01 | AR | 现场试点 | 主控安装报告 | 在 Ubuntu 主节点执行预检和安装，生成 `install-report.md`、`healthz.json` 和服务状态证据 | P0 | 运维 | 1 天 |
| IR-001-SR01-AR02 | AR | 现场试点 | 三节点 Agent 接入 | 3 台子节点执行控制台生成命令，生成不同 `Node name` 的 Agent 安装报告 | P0 | 运维 | 1 天 |
| IR-001-SR01-AR03 | AR | 现场试点 | k3s Ready 验证 | 归档 `kubectl-nodes-wide.txt`，校验 1 个主节点和 3 个 worker Ready | P0 | 测试 | 0.5 天 |
| IR-001-SR02 | SR | 硬件验证 | GPU/NPU runtime 验收 | 对真实 GPU/NPU 节点完成 runtime、device plugin、API 指标和控制台展示验证 | P0 | 测试 | 2 天 |
| IR-001-SR02-AR01 | AR | 硬件验证 | GPU runtime 预检 | 执行 GPU preflight，确保 failure 为 0，并验证 API GPU 指标完整 | P0 | 测试 | 1 天 |
| IR-001-SR02-AR02 | AR | 硬件验证 | NPU runtime 预检 | 如包含 NPU，执行 NPU preflight，验证 NPU capacity 和 API 指标 | P0 | 测试 | 1 天 |
| IR-001-SR03 | SR | 服务部署 | 推理服务真实部署 | 部署 Ollama、OpenWebUI 和至少一个 BGE 服务，完成真实调用和资源证据 | P0 | 测试 | 2 天 |
| IR-001-SR04 | SR | 运维闭环 | 异常演练与证据门禁 | 执行节点离线、部署失败、服务健康失败演练并通过 strict-site | P0 | 测试 | 2 天 |
| IR-002 | IR | 产品增强 | 可复制交付能力 | 支撑联想现场复制部署、离线安装、升级回滚和售后排障 | P1 | 需求 | 2-4 周 |
| IR-002-SR01 | SR | Windows | Windows 能力等价化一期 | 补齐 Windows Agent 指标、诊断、服务状态和预检报告口径 | P1 | 后端/前端 | 1 周 |
| IR-002-SR02 | SR | 离线交付 | 离线安装包一期 | 打包镜像、模型、k3s 资源和 checksum，支持内网导入校验 | P1 | 运维 | 1-2 周 |
| IR-002-SR03 | SR | 升级回滚 | 版本升级和回滚一期 | 实现版本清单、升级记录、数据库备份和失败回滚 | P1 | 后端/运维 | 1-2 周 |
| IR-002-SR04 | SR | 运维 | 告警日志 2.0 | 增加规则配置、批量处理、通知接口、日志导出和报告生成 | P1 | 后端/前端 | 2 周 |
| IR-003 | IR | 算力调度 | 轻量算力平台增强 | 在现有任务队列和用户级额度基础上补齐项目级额度、公平性、ETA 和成熟批调度评估 | P1 | 需求 | 4-8 周 |
| IR-003-SR01 | SR | 算力调度 | 用户级任务额度 | 已新增队列、用户级额度和资源阻断原因；项目级配额后置到多租户/项目空间阶段 | P1 | 后端/前端 | 已完成第一版 |
| IR-003-SR02 | SR | 算力调度 | ETA 粗略估算 | 基于历史耗时和队列位置展示等待区间 | P1 | 后端/前端 | 1 周 |
| IR-003-SR03 | SR | 算力调度 | 批调度系统评估 | 对 Kueue、Volcano、Slurm 做 PoC 与取舍报告 | P2 | 调研 | 1-2 周 |
| IR-004 | IR | 企业化 | 账号、租户和审计 | 支持联想企业账号、组织项目隔离和关键操作审计 | P1/P2 | 需求 | 4-8 周 |
| IR-004-SR01 | SR | 账号 | LDAP/AD/SSO 一期 | 外部账号登录、角色映射、本地影子用户 | P1 | 后端/前端 | 2 周 |
| IR-004-SR02 | SR | 审计 | 操作审计 | 记录登录、节点、服务、任务和权限变更操作 | P1 | 后端/前端 | 1 周 |
| IR-004-SR03 | SR | 多租户 | 项目空间 | 引入组织、项目、成员和资源范围权限 | P2 | 架构 | 3-4 周 |

## 10. 关键 API 和数据模型规划

### 10.1 离线交付

新增文件和接口：

```text
exports/<version>/manifests/software-manifest.json
exports/<version>/manifests/image-manifest.json
exports/<version>/manifests/model-manifest.json
exports/<version>/manifests/k3s-manifest.json
scripts/verify-offline-bundle.sh
scripts/import-images.sh
scripts/import-models.sh
```

建议 API：

```http
GET /api/v1/offline/bundle/status
POST /api/v1/offline/bundle/verify
```

### 10.2 升级回滚

新增表：

```sql
upgrade_runs(
  id, from_version, to_version, status, backup_path,
  started_by, started_at, finished_at, error_message
)

upgrade_steps(
  id, run_id, step_key, status, started_at, finished_at, message
)
```

建议 API：

```http
GET /api/v1/system/version
GET /api/v1/system/upgrades
POST /api/v1/system/upgrades/plan
POST /api/v1/system/upgrades/run
POST /api/v1/system/upgrades/:id/rollback
```

### 10.3 告警规则

新增表：

```sql
alert_rules(
  id, name, rule_type, severity, condition_json,
  enabled, created_by, created_at, updated_at
)

alert_notifications(
  id, alert_id, channel, status, target, sent_at, error_message
)
```

建议 API：

```http
GET /api/v1/alert-rules
POST /api/v1/alert-rules
PATCH /api/v1/alert-rules/:id
POST /api/v1/alerts/:id/ack
POST /api/v1/alerts/:id/resolve
POST /api/v1/alerts/bulk-ack
```

### 10.4 队列与配额

新增表：

```sql
compute_queues(
  id, name, status, max_active_tasks,
  priority_weight, created_at, updated_at
)

compute_quota_policies(
  id, name, subject_type, subject_id, scope_type,
  queue_id, pool_id, max_active_tasks, max_queued_tasks,
  max_gpu_count, max_npu_count, max_cpu_milli,
  max_memory_bytes, status, created_by, created_at, updated_at
)

compute_project_quotas(
  id, project_id, queue_id, max_active_tasks,
  max_gpu_count, max_npu_count, max_cpu_milli,
  max_memory_bytes, created_at, updated_at
)
```

建议 API：

```http
GET /api/v1/compute-queues
GET /api/v1/compute-queues/summary
POST /api/v1/compute-queues
PATCH /api/v1/compute-queues/:id
GET /api/v1/compute-quotas
POST /api/v1/compute-quotas
PATCH /api/v1/compute-quotas/:id
DELETE /api/v1/compute-quotas/:id
```

### 10.5 企业账号和审计

新增表：

```sql
identity_providers(
  id, type, name, config_json, enabled, created_at, updated_at
)

external_identities(
  id, provider_id, external_subject, user_id,
  external_username, external_groups_json, last_login_at
)

audit_logs(
  id, actor_user_id, actor_name, action, object_type, object_id,
  result, ip_address, user_agent, payload_json, created_at
)
```

建议 API：

```http
GET /api/v1/identity-providers
POST /api/v1/identity-providers
PATCH /api/v1/identity-providers/:id
GET /api/v1/audit-logs
```

## 11. 验证策略

### 11.1 本地工程验证

文档之外的代码变更应继续按当前项目脚本验证：

```powershell
npm test
npm run go:test
npm run frontend:typecheck
npm run frontend:build
npm run services:check
npm run agent:build
npm run release:package
```

### 11.2 现场试点验证

P0 现场必须执行：

```bash
STRICT_SITE=1 \
EXPECTED_NODES=4 \
EXPECTED_GPU_NODES=1 \
EXPECTED_NPU_NODES=0 \
WORKSTATION_URL=http://<control-plane-ip>:63382 \
WORKSTATION_TOKEN=<admin-token> \
INSTALL_EVIDENCE_DIR=/var/lib/workstation-cfn/install-evidence \
AGENT_INSTALL_EVIDENCE_DIRS=/path/to/gpu-01-agent-evidence:/path/to/cpu-01-agent-evidence:/path/to/cpu-02-agent-evidence \
P0_ACCEPTANCE_REPORT_FILE=/path/to/signed-p0-acceptance-report.md \
bash scripts/p0-field-runner.sh
```

如包含 NPU：

```bash
EXPECTED_NPU_NODES=1 \
PREFLIGHT_ROLES=control-plane,gpu,npu \
bash scripts/p0-field-runner.sh
```

如包含 Windows 预检证据：

```bash
WINDOWS_PREFLIGHT_DIR=exports/p0-windows-preflight-<timestamp> \
bash scripts/p0-field-runner.sh
```

### 11.3 回归验证原则

- 节点、服务、任务、告警、日志、权限的公共行为变更必须补 Go 单元测试和前端页面测试。
- 数据模型变更必须补 migration 和 sqlc 查询验证。
- 部署、离线、升级、证据门禁变更必须补脚本静态测试或最小 smoke。
- 不允许通过静默 fallback 把现场失败伪装成成功。

## 12. 主要风险与缓解

| 风险 | 影响 | 缓解 |
|---|---|---|
| 现场硬件环境不可控 | GPU/NPU、网络、镜像拉取、驱动差异会导致验收失败 | 先跑 preflight，失败项清零后再进入正式验收 |
| Windows 能力被误解为 Linux 等价 | 联想可能要求 Windows 完整承载服务和任务 | 输出 Windows 支持矩阵，明确 P1/P2 边界 |
| 轻量队列被误解为成熟批调度系统 | 项目级配额、公平性、抢占能力不足 | 对外称轻量任务管理；用户级任务额度已完成第一版，P1/P2 再做项目级额度和 Kueue/Volcano 评估 |
| 离线交付低估复杂度 | 缺镜像、模型、k3s 资源会导致现场阻塞 | 以 manifest 和 checksum 为中心建设离线包 |
| 告警日志快照模式难以支撑长期运维 | 日志留存、检索和通知不足 | P1 建规则、留存、导出和通知渠道 |
| 多租户过早引入导致复杂度上升 | 影响当前试点稳定性 | P0/P1 先用单实例和 RBAC，P2 再引入项目空间 |
| 数据库仍是 SQLite | 高可用和多控制面受限 | MVP 继续 SQLite，P2 规划 PostgreSQL 迁移 |

## 13. 建议决策

### 13.1 近期最优先

近期不要继续无边界扩功能，应先完成 P0 现场闭环：

1. 真实 `1 主 + 3 子`。
2. GPU runtime 和服务真实部署。
3. NPU 仅在本次联想试点明确包含时进入 P0，否则放到 P1。
4. 异常演练、证据包和 strict-site。
5. 签核报告。

### 13.2 P1 排序建议

如果联想下一步重视“能否复制交付”，优先级为：

1. 离线交付。
2. 升级回滚。
3. Windows 指标与诊断。
4. 告警日志 2.0。

如果联想下一步重视“是否是算力调度平台”，优先级为：

1. 项目级额度与公平性。
2. ETA 粗略估算。
3. 队列/额度治理增强。
4. Kueue/Volcano/Slurm 技术评估。

如果联想下一步重视“企业化接入”，优先级为：

1. LDAP/AD/SSO。
2. 操作审计。
3. 项目空间。
4. 多租户资源隔离。

## 14. 最终结论

当前 `WorkstationCFN` 已经具备多设备纳管、节点发现、平台部署向导、服务模板部署、告警日志运维工作台和轻量算力任务管理的第一版能力。对照联想需求，主要缺口已经从“核心功能从 0 到 1 未实现”转为三类：

1. **P0 现场证据缺口**：真实 1 主 + 3 子、GPU/NPU runtime、服务真实调用、异常演练、strict-site 和签核。
2. **P1 产品化缺口**：Windows 等价化、离线交付、升级回滚、告警日志 2.0、深度发现、企业账号、项目级算力额度、公平性和 ETA。
3. **P2 平台化缺口**：多租户、多站点、高可用、成熟批调度、训练任务、资源计量和插件生态。

因此下一阶段最稳妥的推进方式是：

- 先用 P0 把“联想小规模试点 MVP”跑成可验收事实。
- 再按联想反馈选择 P1 的交付复制、算力调度或企业化方向。
- P2 保持规划，不进入当前试点承诺。
