---
artifact: data-model-api-spec
version: "1.0"
created: 2026-05-22
status: draft
---

# Workstation 小型算力管理调度软件 MVP 数据模型与 API 规格

## 1. 设计目标

本规格用于把已确认的 MVP 页面、k3s 架构和技术选型落到工程接口层。第一版目标不是覆盖完整平台能力，而是支撑以下闭环：

1. 管理员初始化与登录。
2. 首页总览。
3. 节点接入、节点列表、节点详情。
4. 服务列表、服务详情、服务部署、启停删。
5. Agent 心跳、指标、诊断上报。
6. SSE 状态事件推送。

## 2. 设计原则

- 前端使用产品领域模型，不直接操作 Kubernetes 原始资源。
- 后端内部负责把服务模板渲染为 Kubernetes 资源。
- Agent 主动上报，主控不要求主动访问子节点。
- SQLite 作为 MVP 数据库，字段设计保留后续迁移 PostgreSQL 的空间。
- 使用 `sqlc + goose/migrate`，表结构和 SQL 查询应显式、稳定、可迁移。
- API 返回统一 envelope，便于前端错误处理。
- P0 不做多租户，所有资源默认属于单主控实例。

## 3. 领域模型概览

核心领域对象：

| 对象 | 说明 |
|---|---|
| User | 管理员账号 |
| Session | 登录会话 |
| Node | 产品侧节点记录 |
| NodeHeartbeat | Agent 心跳 |
| NodeMetric | 节点近期资源指标 |
| Accelerator | GPU/NPU 设备信息 |
| NodeHardwareTopology | 节点硬件拓扑（hardware topology）快照、网卡和设备关系 |
| NodeDiagnostic | 节点环境和诊断结果 |
| ServiceTemplate | 内置服务模板 |
| ServiceInstance | 用户部署出的服务实例 |
| ServiceRuntimeStatus | 服务运行状态快照 |
| ServiceEvent | 服务事件和错误 |
| DeployTask | 部署、启停、删除等异步任务 |
| AgentRegistrationToken | 节点接入令牌 |
| SystemEvent | 首页异常、系统事件、审计摘要 |
| PlatformInstallation | Docker 首次安装初始化状态 |
| PlatformServerConfig | 控制台运行配置和待重启配置 |
| PlatformPreflightReport | 安装/运维预检报告 |
| ComputePool | 算力池、准入规则和异构资源映射 |

## 4. 枚举定义

### 4.1 NodeStatus

| 值 | 说明 |
|---|---|
| `joining` | 接入中 |
| `online` | 在线 |
| `offline` | 离线 |
| `abnormal` | 异常 |
| `high_load` | 高负载 |
| `unknown` | 未知 |

### 4.2 NodeType

| 值 | 说明 |
|---|---|
| `gpu` | GPU 节点 |
| `npu` | NPU 节点 |
| `cpu` | CPU 节点 |
| `mixed` | 混合节点 |
| `unknown` | 未知 |

### 4.3 AcceleratorType

| 值 | 说明 |
|---|---|
| `nvidia_gpu` | NVIDIA GPU |
| `npu` | NPU |
| `cpu` | CPU-only |
| `unknown` | 未知 |

### 4.4 ServiceStatus

| 值 | 说明 |
|---|---|
| `deploying` | 部署中 |
| `running` | 运行中 |
| `abnormal` | 异常 |
| `stopped` | 已停止 |
| `deleting` | 删除中 |
| `deleted` | 已删除 |
| `unknown` | 未知 |

### 4.5 HealthStatus

| 值 | 说明 |
|---|---|
| `passing` | 健康 |
| `failing` | 失败 |
| `checking` | 检查中 |
| `not_configured` | 未配置 |
| `unknown` | 未知 |

### 4.6 TaskStatus

| 值 | 说明 |
|---|---|
| `pending` | 等待中 |
| `running` | 执行中 |
| `succeeded` | 成功 |
| `failed` | 失败 |
| `cancelled` | 已取消 |

### 4.7 Severity

| 值 | 说明 |
|---|---|
| `info` | 信息 |
| `warning` | 警告 |
| `error` | 错误 |
| `critical` | 严重 |

### 4.8 PoolAdmissionReason

算力池准入失败时返回结构化原因码。任务创建、服务部署前检查和服务创建必须使用同一套原因码。

| 值 | 说明 |
|---|---|
| `POOL_NOT_FOUND` | 指定算力池不存在 |
| `POOL_DISABLED` | 算力池已禁用或状态不可用 |
| `POOL_NOT_SCHEDULABLE` | 算力池已关闭调度 |
| `POOL_IN_MAINTENANCE` | 当前处于维护窗口 |
| `TASK_TYPE_NOT_ALLOWED` | 当前任务或服务类型不在算力池允许列表内 |
| `DEFAULT_QUEUE_UNAVAILABLE` | 算力池绑定的默认队列不存在、禁用或暂停接收任务 |
| `INSUFFICIENT_RESOURCE` | 算力池资源不足，无法满足本次提交 |

## 5. 数据表草案

字段类型以 SQLite 为基准。已确认数据库内部时间字段统一使用 Unix 毫秒 `INTEGER`，API 对外返回 RFC3339 字符串。

选择理由：

- SQLite 对 `INTEGER` 范围查询、排序和清理过期指标更直接。
- 节点指标和加速器指标会产生较多时间序列数据，用 Unix 毫秒更适合保留周期清理。
- 后端 Go 层负责在数据库 Unix 毫秒和 API RFC3339 字符串之间转换。
- 所有数据库时间统一按 UTC Unix 毫秒存储，避免时区歧义。

### 5.1 users

管理员账号表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 用户 ID |
| username | TEXT | UNIQUE NOT NULL | 用户名 |
| password_hash | TEXT | NOT NULL | 密码哈希 |
| role | TEXT | NOT NULL | `admin`，后续可扩展 `readonly` |
| created_at | INTEGER | NOT NULL | 创建时间，Unix 毫秒 |
| updated_at | INTEGER | NOT NULL | 更新时间，Unix 毫秒 |
| last_login_at | INTEGER | NULL | 最近登录时间，Unix 毫秒 |

### 5.2 sessions

登录会话表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | session ID |
| user_id | TEXT | NOT NULL | 用户 ID |
| token_hash | TEXT | UNIQUE NOT NULL | token 哈希 |
| expires_at | INTEGER | NOT NULL | 过期时间 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| revoked_at | INTEGER | NULL | 失效时间 |

### 5.3 agent_registration_tokens

节点接入令牌表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | token ID |
| token_hash | TEXT | UNIQUE NOT NULL | token 哈希 |
| name | TEXT | NULL | 令牌说明 |
| expires_at | INTEGER | NOT NULL | 过期时间 |
| used_count | INTEGER | NOT NULL DEFAULT 0 | 使用次数 |
| max_uses | INTEGER | NULL | 最大使用次数，NULL 表示不限 |
| created_by | TEXT | NULL | 创建人 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| revoked_at | INTEGER | NULL | 吊销时间 |

### 5.4 nodes

产品侧节点主表。节点状态由 k3s Node 状态、Agent 心跳和诊断规则聚合生成。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 节点 ID |
| name | TEXT | NOT NULL | 产品侧节点名 |
| hostname | TEXT | NULL | 主机名 |
| ip | TEXT | NULL | 节点 IP |
| os | TEXT | NULL | OS 名称 |
| os_version | TEXT | NULL | OS 版本 |
| arch | TEXT | NULL | 架构 |
| node_type | TEXT | NOT NULL | `gpu/npu/cpu/mixed/unknown` |
| status | TEXT | NOT NULL | NodeStatus |
| labels_json | TEXT | NOT NULL DEFAULT '{}' | 手动标签 |
| k8s_node_name | TEXT | NULL | k3s 节点名 |
| k8s_ready | INTEGER | NOT NULL DEFAULT 0 | k8s Node Ready |
| agent_version | TEXT | NULL | Agent 版本 |
| agent_online | INTEGER | NOT NULL DEFAULT 0 | Agent 是否在线 |
| last_heartbeat_at | INTEGER | NULL | 最近心跳 |
| joined_at | INTEGER | NULL | 接入时间 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |

建议索引：

- `idx_nodes_status`
- `idx_nodes_node_type`
- `idx_nodes_k8s_node_name`
- `idx_nodes_last_heartbeat_at`

### 5.5 node_heartbeats

Agent 心跳流水表。MVP 可只保留近期数据，避免 SQLite 膨胀。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 心跳 ID |
| node_id | TEXT | NOT NULL | 节点 ID |
| agent_version | TEXT | NULL | Agent 版本 |
| reported_ip | TEXT | NULL | Agent 上报 IP |
| status | TEXT | NOT NULL | Agent 侧状态摘要 |
| payload_json | TEXT | NULL | 原始摘要 |
| created_at | INTEGER | NOT NULL | 上报时间 |

### 5.6 node_metrics

节点资源指标快照表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 指标 ID |
| node_id | TEXT | NOT NULL | 节点 ID |
| cpu_usage_percent | REAL | NULL | CPU 使用率 |
| memory_total_bytes | INTEGER | NULL | 内存总量 |
| memory_used_bytes | INTEGER | NULL | 内存使用量 |
| disk_total_bytes | INTEGER | NULL | 磁盘总量 |
| disk_used_bytes | INTEGER | NULL | 磁盘使用量 |
| network_rx_bytes | INTEGER | NULL | 网络接收，P0 可选 |
| network_tx_bytes | INTEGER | NULL | 网络发送，P0 可选 |
| collected_at | INTEGER | NOT NULL | 采集时间 |
| created_at | INTEGER | NOT NULL | 入库时间 |

建议索引：

- `idx_node_metrics_node_collected`

### 5.7 accelerators

加速器设备表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 设备 ID |
| node_id | TEXT | NOT NULL | 节点 ID |
| type | TEXT | NOT NULL | AcceleratorType |
| vendor | TEXT | NULL | 厂商 |
| model | TEXT | NULL | 型号 |
| device_index | INTEGER | NULL | 设备序号 |
| uuid | TEXT | NULL | GPU UUID/NPU ID |
| memory_total_bytes | INTEGER | NULL | 显存/设备内存总量 |
| pci_bus_id | TEXT | NULL | PCI Bus ID，用于硬件拓扑关联 |
| numa_node | INTEGER | NULL | 设备所在 NUMA node |
| vbios_version | TEXT | NULL | GPU VBIOS 版本 |
| compute_mode | TEXT | NULL | GPU compute mode |
| mig_mode | TEXT | NULL | MIG 模式 |
| topology_json | TEXT | NOT NULL DEFAULT '{}' | 厂商拓扑摘要，保留少量结构化扩展 |
| driver_version | TEXT | NULL | 驱动版本 |
| runtime_version | TEXT | NULL | runtime/CUDA/SDK 版本 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |

### 5.8 accelerator_metrics

加速器指标快照表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 指标 ID |
| accelerator_id | TEXT | NOT NULL | 加速器 ID |
| node_id | TEXT | NOT NULL | 节点 ID |
| utilization_percent | REAL | NULL | 利用率 |
| memory_used_bytes | INTEGER | NULL | 显存/设备内存使用量 |
| temperature_celsius | REAL | NULL | 温度 |
| power_watts | REAL | NULL | 功耗，能采集则填 |
| fan_speed_percent | REAL | NULL | 风扇转速百分比，能采集则填 |
| power_limit_watts | REAL | NULL | 功率上限，用于判断是否接近功耗墙 |
| energy_joules | REAL | NULL | 累计能耗，可选采集来源支持时填写 |
| collected_at | INTEGER | NOT NULL | 采集时间 |
| created_at | INTEGER | NOT NULL | 入库时间 |

### 5.8.1 resource collection phase 2 hardware topology tables

资源采集 Phase 2 新增硬件拓扑（hardware topology）闭环。目标是让 Agent 上报 NUMA、PCIe、网卡、GPU/NIC 关系和采集状态，后端保存结构化摘要，前端用于节点详情、资源拓扑、算力池资源模型和运维风险展示。

#### node_hardware_topology_snapshots

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 拓扑快照 ID |
| node_id | TEXT | NOT NULL | 节点 ID |
| status | TEXT | NOT NULL | `ok/partial/unsupported/permission_denied/command_missing/timeout/failed` |
| summary_json | TEXT | NOT NULL DEFAULT '{}' | 结构化摘要，例如 NUMA 数、PCIe 设备数、RDMA 能力、warnings |
| raw_json | TEXT | NOT NULL DEFAULT '{}' | 排障证据摘要，不存 token 和敏感信息 |
| collector_version | TEXT | NULL | Agent 采集器版本 |
| collected_at | INTEGER | NOT NULL | 采集时间 |
| created_at | INTEGER | NOT NULL | 入库时间 |

#### node_network_interfaces

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 网卡记录 ID |
| node_id | TEXT | NOT NULL | 节点 ID |
| name | TEXT | NOT NULL | 网卡名称 |
| mac_address | TEXT | NULL | MAC 地址 |
| ips_json | TEXT | NOT NULL DEFAULT '[]' | IP 列表 |
| status | TEXT | NOT NULL | up/down/unknown |
| speed_mbps | INTEGER | NULL | 链路速率 |
| duplex | TEXT | NULL | 双工模式 |
| mtu | INTEGER | NULL | MTU |
| driver | TEXT | NULL | 驱动 |
| pci_bus_id | TEXT | NULL | PCI Bus ID |
| numa_node | INTEGER | NULL | 网卡所在 NUMA node |
| rx_bytes | INTEGER | NULL | 接收字节 |
| tx_bytes | INTEGER | NULL | 发送字节 |
| rdma_capable | INTEGER | NOT NULL DEFAULT 0 | 是否具备 RDMA/RoCE/IB 能力 |
| capabilities_json | TEXT | NOT NULL DEFAULT '{}' | 扩展能力摘要 |
| collected_at | INTEGER | NOT NULL | 采集时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |

#### node_device_links

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 设备关系 ID |
| node_id | TEXT | NOT NULL | 节点 ID |
| source_type | TEXT | NOT NULL | 源设备类型，例如 gpu/nic/numa |
| source_id | TEXT | NOT NULL | 源设备标识 |
| target_type | TEXT | NOT NULL | 目标设备类型 |
| target_id | TEXT | NOT NULL | 目标设备标识 |
| relation_type | TEXT | NOT NULL | 关系类型，例如 same_numa/pci_distance |
| distance_score | INTEGER | NULL | 距离评分，越小越近 |
| status | TEXT | NOT NULL | ok/partial/unknown |
| evidence_json | TEXT | NOT NULL DEFAULT '{}' | 关系证据摘要 |
| collected_at | INTEGER | NOT NULL | 采集时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |

### 5.9 node_diagnostics

节点诊断结果表，存当前状态和最近诊断摘要。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 诊断 ID |
| node_id | TEXT | NOT NULL | 节点 ID |
| check_key | TEXT | NOT NULL | 检查项，例如 `agent.heartbeat` |
| status | TEXT | NOT NULL | `passing/warning/failing/unknown` |
| severity | TEXT | NOT NULL | Severity |
| message | TEXT | NOT NULL | 用户可读信息 |
| raw_json | TEXT | NULL | 原始诊断数据 |
| checked_at | INTEGER | NOT NULL | 检查时间 |
| created_at | INTEGER | NOT NULL | 入库时间 |

建议唯一约束：

- `(node_id, check_key)` 用于保存当前诊断快照；如需历史，另建 history 表。

### 5.10 service_templates

内置服务模板表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 模板 ID |
| name | TEXT | NOT NULL | 模板名称 |
| type | TEXT | NOT NULL | `ollama/openwebui/embedding/rerank` |
| version | TEXT | NOT NULL | 模板版本 |
| description | TEXT | NULL | 简介 |
| default_image | TEXT | NOT NULL | 默认镜像 |
| device_requirements_json | TEXT | NOT NULL | 设备要求 |
| parameters_schema_json | TEXT | NOT NULL | 参数 schema |
| default_values_json | TEXT | NOT NULL | 默认值 |
| healthcheck_json | TEXT | NULL | 健康检查定义 |
| enabled | INTEGER | NOT NULL DEFAULT 1 | 是否启用 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |

### 5.11 service_instances

用户部署出的服务实例表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 服务实例 ID |
| name | TEXT | NOT NULL | 服务名称 |
| template_id | TEXT | NOT NULL | 模板 ID |
| template_type | TEXT | NOT NULL | 模板类型 |
| node_id | TEXT | NOT NULL | 目标节点 |
| status | TEXT | NOT NULL | ServiceStatus |
| desired_status | TEXT | NOT NULL | `running/stopped/deleted` |
| image | TEXT | NOT NULL | 镜像 |
| version | TEXT | NULL | 镜像/服务版本 |
| ports_json | TEXT | NOT NULL | 端口配置 |
| volumes_json | TEXT | NOT NULL | 卷配置 |
| env_json | TEXT | NOT NULL | 环境变量摘要，敏感值脱敏或不入库 |
| parameters_json | TEXT | NOT NULL | 用户填写参数 |
| access_url | TEXT | NULL | 访问地址 |
| namespace | TEXT | NOT NULL | Kubernetes namespace |
| workload_kind | TEXT | NOT NULL | Deployment/StatefulSet |
| workload_name | TEXT | NOT NULL | Kubernetes workload name |
| service_name | TEXT | NULL | Kubernetes Service name |
| health_status | TEXT | NOT NULL | HealthStatus |
| last_error | TEXT | NULL | 最近错误摘要 |
| created_by | TEXT | NULL | 创建人 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |
| deleted_at | INTEGER | NULL | 删除时间 |

建议索引：

- `idx_service_instances_status`
- `idx_service_instances_node_id`
- `idx_service_instances_template_type`

### 5.12 service_runtime_status

服务运行状态快照表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 状态 ID |
| service_id | TEXT | NOT NULL | 服务 ID |
| pod_name | TEXT | NULL | Pod 名称，前端默认不展示 |
| phase | TEXT | NULL | Kubernetes Pod phase |
| ready | INTEGER | NOT NULL DEFAULT 0 | 是否 ready |
| restart_count | INTEGER | NOT NULL DEFAULT 0 | 重启次数 |
| cpu_usage_percent | REAL | NULL | CPU 使用率 |
| memory_used_bytes | INTEGER | NULL | 内存使用 |
| accelerator_usage_json | TEXT | NULL | GPU/NPU 使用摘要 |
| checked_at | INTEGER | NOT NULL | 检查时间 |
| created_at | INTEGER | NOT NULL | 入库时间 |

### 5.13 service_events

服务事件表，用于错误翻译和服务详情事件流。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 事件 ID |
| service_id | TEXT | NOT NULL | 服务 ID |
| node_id | TEXT | NULL | 关联节点 |
| severity | TEXT | NOT NULL | Severity |
| reason | TEXT | NOT NULL | 原始原因或产品原因 |
| message | TEXT | NOT NULL | 用户可读信息 |
| source | TEXT | NOT NULL | `product/kubernetes/agent` |
| raw_json | TEXT | NULL | 原始事件 |
| occurred_at | INTEGER | NOT NULL | 发生时间 |
| created_at | INTEGER | NOT NULL | 入库时间 |

### 5.14 deploy_tasks

异步任务表，覆盖部署、启动、停止、重启、删除等操作。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 任务 ID |
| type | TEXT | NOT NULL | `deploy/start/stop/restart/delete/join_node` |
| target_type | TEXT | NOT NULL | `service/node/system` |
| target_id | TEXT | NULL | 目标对象 |
| status | TEXT | NOT NULL | TaskStatus |
| progress_percent | INTEGER | NOT NULL DEFAULT 0 | 进度 |
| current_step | TEXT | NULL | 当前步骤 |
| request_json | TEXT | NULL | 请求摘要 |
| result_json | TEXT | NULL | 结果摘要 |
| error_code | TEXT | NULL | 错误码 |
| error_message | TEXT | NULL | 错误信息 |
| created_by | TEXT | NULL | 发起人 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| started_at | INTEGER | NULL | 开始时间 |
| finished_at | INTEGER | NULL | 完成时间 |

### 5.15 system_events

首页异常、系统事件、审计摘要。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 事件 ID |
| severity | TEXT | NOT NULL | Severity |
| category | TEXT | NOT NULL | `node/service/cluster/task/security` |
| object_type | TEXT | NULL | 关联对象类型 |
| object_id | TEXT | NULL | 关联对象 ID |
| title | TEXT | NOT NULL | 标题 |
| message | TEXT | NOT NULL | 说明 |
| resolved | INTEGER | NOT NULL DEFAULT 0 | 是否已恢复/解决 |
| occurred_at | INTEGER | NOT NULL | 发生时间 |
| created_at | INTEGER | NOT NULL | 入库时间 |

### 5.16 platform_installation

Docker 首次安装状态表。每个控制台实例只保留一条 `id = platform` 记录。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 固定为 `platform` |
| status | TEXT | NOT NULL | `uninitialized/initialized` |
| initialized_at | INTEGER | NULL | 初始化完成时间，Unix 毫秒 |
| initialized_by | TEXT | NULL | 初始化操作者 |
| install_mode | TEXT | NOT NULL | MVP 固定为 `docker` |
| admin_user_id | TEXT | NULL | 首个管理员用户 ID |
| last_preflight_status | TEXT | NULL | 最近预检结果 |
| last_preflight_at | INTEGER | NULL | 最近预检时间 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |

### 5.17 platform_server_config

控制台运行配置表。`editable = 0` 的配置只展示不允许通过控制台修改；`requires_restart = 1` 的配置修改后写入 `pending_value`，重启后再由运行时配置接管。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| key | TEXT | PK | 配置键 |
| value | TEXT | NOT NULL | 当前生效值 |
| pending_value | TEXT | NULL | 待重启生效值 |
| value_type | TEXT | NOT NULL | `string/number/boolean/json` |
| scope | TEXT | NOT NULL | `runtime/storage/source/logging/security` |
| editable | INTEGER | NOT NULL | 是否可编辑 |
| requires_restart | INTEGER | NOT NULL | 是否需要重启生效 |
| description | TEXT | NOT NULL | 配置说明 |
| updated_at | INTEGER | NOT NULL | 更新时间 |
| updated_by | TEXT | NULL | 更新人 |

### 5.18 platform_preflight_reports

安装向导和运维页面产生的预检报告表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 报告 ID |
| trigger | TEXT | NOT NULL | `install_wizard/manual/startup` |
| status | TEXT | NOT NULL | `passed/warning/blocked` |
| summary | TEXT | NOT NULL | 摘要 |
| checks_json | TEXT | NOT NULL | 预检项 JSON |
| config_snapshot_json | TEXT | NOT NULL | 当时配置快照 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| created_by | TEXT | NULL | 触发人 |

### 5.19 compute_pools

算力池表。算力池负责把节点集合、准入规则、默认队列和异构资源映射统一到一个产品对象中。`resource_model` 不落库，不作为第二事实来源；后端从节点、指标、加速器、队列和预留数据实时聚合后返回。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 算力池 ID |
| name | TEXT | NOT NULL | 算力池名称 |
| description | TEXT | NULL | 描述 |
| pool_type | TEXT | NOT NULL | `cpu/gpu/npu/mixed/general` |
| status | TEXT | NOT NULL | `active/disabled/maintenance` |
| max_active_tasks | INTEGER | NULL | 最大并发任务数，NULL 表示不限制 |
| labels_json | TEXT | NOT NULL DEFAULT '{}' | 池标签 |
| schedulable | INTEGER | NOT NULL DEFAULT 1 | 是否允许调度，`0/1` |
| maintenance_enabled | INTEGER | NOT NULL DEFAULT 0 | 是否启用维护窗口，`0/1` |
| maintenance_starts_at | TEXT | NULL | 维护开始时间，RFC3339 文本 |
| maintenance_ends_at | TEXT | NULL | 维护结束时间，RFC3339 文本 |
| allowed_task_types_json | TEXT | NOT NULL DEFAULT '[]' | 允许的任务/服务类型数组；空数组表示不限制 |
| default_queue_id | TEXT | NULL | 默认队列 ID，用于任务提交自动关联队列 |
| admission_rules_json | TEXT | NOT NULL DEFAULT '{}' | 预留扩展规则，MVP 不做复杂表达式 |
| resource_mapping_json | TEXT | NOT NULL DEFAULT '{}' | 异构资源映射，如 `gpu_runtime_resource_name=nvidia.com/gpu` |
| created_by | TEXT | NULL | 创建人 |
| created_at | INTEGER | NOT NULL | 创建时间，Unix 毫秒 |
| updated_at | INTEGER | NOT NULL | 更新时间，Unix 毫秒 |

建议索引：

- `idx_compute_pools_admission(status, schedulable, maintenance_enabled)`
- `idx_compute_pools_default_queue(default_queue_id)`

### 5.20 audit_events

操作审计事件表。该表只记录平台管理操作，不记录 Agent 心跳、资源指标、硬件拓扑上报、健康轮询和后台同步事件。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 审计事件 ID |
| event_time | INTEGER | NOT NULL | 事件发生时间，Unix 毫秒 |
| request_id | TEXT | NULL | 请求链路 ID |
| actor_user_id | TEXT | NULL | 操作人用户 ID |
| actor_username | TEXT | NULL | 操作人账号 |
| actor_display_name | TEXT | NULL | 操作人展示名 |
| actor_role_code | TEXT | NULL | 操作人角色编码快照 |
| client_type | TEXT | NOT NULL | 访问客户端类型，如 `web_console/api_client/install_wizard/system_setup/unknown` |
| client_name | TEXT | NOT NULL | 访问客户端展示名 |
| user_agent | TEXT | NULL | User-Agent，最长保留 512 字符 |
| ip_address | TEXT | NULL | 客户端 IP |
| module | TEXT | NOT NULL | 业务模块，如 `auth/users/roles/nodes/services/compute_tasks` |
| action | TEXT | NOT NULL | 操作动作，如 `create/update/delete/login/export` |
| object_type | TEXT | NOT NULL | 操作对象类型 |
| object_id | TEXT | NULL | 操作对象 ID |
| object_name | TEXT | NULL | 操作对象名称快照 |
| result | TEXT | NOT NULL | `success/failure/denied` |
| failure_reason | TEXT | NULL | 失败或拒绝原因 |
| change_summary_json | TEXT | NOT NULL DEFAULT '{}' | 变更摘要 JSON，写入前必须脱敏 |
| metadata_json | TEXT | NOT NULL DEFAULT '{}' | 低风险上下文 JSON，写入前必须脱敏 |
| created_at | INTEGER | NOT NULL | 入库时间，Unix 毫秒 |

建议索引：

- `idx_audit_events_time(event_time DESC)`
- `idx_audit_events_actor_time(actor_user_id, event_time DESC)`
- `idx_audit_events_module_action_time(module, action, event_time DESC)`
- `idx_audit_events_object_time(object_type, object_id, event_time DESC)`
- `idx_audit_events_result_time(result, event_time DESC)`
- `idx_audit_events_client_time(client_type, event_time DESC)`

敏感字段不得进入 `change_summary_json`、`metadata_json` 或 CSV，包括 `password`、`token`、`refresh_token`、`join_token`、`k3s_token`、`secret`、`api_key`、`private_key`、`registry_password`、`authorization`、`cookie`。

## 6. API 通用约定

### 6.1 Base Path

前端控制台 API：

```text
/api/v1
```

Agent API：

```text
/api/agent/v1
```

SSE：

```text
/api/v1/events/stream
```

### 6.2 响应格式

成功：

```json
{
  "data": {},
  "request_id": "req_01"
}
```

失败：

```json
{
  "error": {
    "code": "NODE_OFFLINE",
    "message": "目标节点已离线，无法部署服务",
    "details": {}
  },
  "request_id": "req_01"
}
```

分页：

```json
{
  "data": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 100
  },
  "request_id": "req_01"
}
```

### 6.3 鉴权

控制台 API 使用管理员 session/JWT。

```http
Authorization: Bearer <token>
```

Agent API 使用节点注册后获得的 Agent token。

```http
Authorization: Bearer <agent_token>
```

控制台请求应带访问客户端标识，审计模块用它识别来源：

```http
X-Workstation-Client: web_console
```

## 7. Auth API

### 7.1 查询初始化状态

```http
GET /api/v1/auth/bootstrap
```

响应：

```json
{
  "data": {
    "initialized": false
  }
}
```

### 7.2 初始化管理员

```http
POST /api/v1/auth/bootstrap
```

请求：

```json
{
  "username": "admin",
  "password": "ChangeMe123!"
}
```

响应：

```json
{
  "data": {
    "user": {
      "id": "usr_01",
      "username": "admin",
      "role": "admin"
    },
    "token": "..."
  }
}
```

### 7.3 登录

```http
POST /api/v1/auth/login
```

请求：

```json
{
  "username": "admin",
  "password": "ChangeMe123!"
}
```

### 7.4 退出登录

```http
POST /api/v1/auth/logout
```

### 7.5 当前用户

```http
GET /api/v1/auth/me
```

## 8. 首页总览 API

### 8.1 获取首页总览

```http
GET /api/v1/dashboard/overview
```

响应：

```json
{
  "data": {
    "control_plane": {
      "status": "healthy",
      "k3s_status": "healthy",
      "last_refreshed_at": "2026-05-22T10:00:00+08:00"
    },
    "node_health": {
      "total": 9,
      "online": 8,
      "offline": 1,
      "abnormal": 2,
      "high_load": 1
    },
    "service_health": {
      "total": 14,
      "running": 12,
      "abnormal": 2,
      "stopped": 0,
      "deploying": 0
    },
    "accelerator_summary": {
      "gpu_total": 8,
      "gpu_available": 6,
      "avg_gpu_utilization": 62.5,
      "avg_gpu_memory_utilization": 54.2,
      "max_temperature_celsius": 78
    },
    "resource_summary": {
      "avg_cpu_usage": 45.2,
      "avg_memory_usage": 61.8,
      "avg_disk_usage": 48.5
    },
    "incidents": [],
    "node_summaries": [],
    "service_summaries": [],
    "recent_tasks": []
  }
}
```

## 9. Node API

### 9.1 获取节点列表

```http
GET /api/v1/nodes?status=online&type=gpu&accelerator=nvidia&label=llm&q=gpu&page=1&page_size=20
```

响应字段：

```json
{
  "data": [
    {
      "id": "node_01",
      "name": "gpu-node-01",
      "hostname": "gpu-node-01",
      "ip": "10.0.1.21",
      "os": "Ubuntu",
      "os_version": "22.04",
      "node_type": "gpu",
      "status": "online",
      "labels": {
        "role": "llm"
      },
      "accelerator_summary": {
        "type": "nvidia_gpu",
        "count": 2,
        "models": ["RTX 4090"]
      },
      "resource_summary": {
        "cpu_usage_percent": 38,
        "memory_usage_percent": 61,
        "disk_usage_percent": 44,
        "accelerator_usage_percent": 62
      },
      "service_count": 4,
      "last_heartbeat_at": "2026-05-22T10:00:00+08:00"
    }
  ]
}
```

### 9.2 获取节点详情

```http
GET /api/v1/nodes/{node_id}
```

响应包含：

- 基础信息。
- 当前资源。
- 当前资源中的 `network_rx_bytes`、`network_tx_bytes`。
- 加速器列表，包含 `pci_bus_id`、`numa_node`、`fan_speed_percent`、`power_limit_watts` 等 Phase 2 字段。
- `hardware_topology_summary`、`network_interfaces`、`device_links`，用于展示硬件拓扑（hardware topology）采集状态、网卡画像和 GPU/NIC/NUMA 关系。
- 诊断结果。
- 承载服务摘要。
- 最近事件。

### 9.3 更新节点标签

```http
PATCH /api/v1/nodes/{node_id}/labels
```

请求：

```json
{
  "labels": {
    "role": "llm",
    "location": "rack-a"
  }
}
```

### 9.4 生成节点接入令牌

```http
POST /api/v1/nodes/join-token
```

请求：

```json
{
  "name": "default-join-token",
  "expires_in_minutes": 1440,
  "max_uses": null
}
```

响应：

```json
{
  "data": {
    "token": "plain_token_only_returned_once",
    "expires_at": "2026-05-23T10:00:00+08:00",
    "join_command": "curl -fsSL http://<control-plane>/install-agent.sh | sudo bash -s -- --token ..."
  }
}
```

### 9.5 获取最近接入记录

```http
GET /api/v1/nodes/join-records
```

## 10. Service Template API

P0 不提供独立模板管理页面，但部署向导需要读取内置模板。

### 10.0 P0 内置模板默认模型

| 模板 | 默认模型 | 默认镜像 | 默认健康检查 | 默认接口 |
|---|---|---|---|---|
| Ollama | 用户选择/拉取 | `ollama/ollama:latest` | `GET /api/tags` | Ollama API |
| OpenWebUI | 连接平台内 Ollama 或外部模型服务 | `ghcr.io/open-webui/open-webui:main` | `GET /health` | Web UI |
| Embedding | `BAAI/bge-m3` | `workstation/bge-embedding:latest` | `GET /health` | `POST /v1/embeddings` |
| Rerank | `BAAI/bge-reranker-v2-m3` | `workstation/bge-rerank:latest` | `GET /health` | `POST /v1/rerank` |

说明：

- `workstation/bge-embedding:latest` 和 `workstation/bge-rerank:latest` 是平台自维护服务镜像占位名，最终仓库名由工程实现阶段确定。
- Embedding/Rerank 服务镜像负责封装模型加载、推理 API 和健康检查，用户只需要填写模型、端口、目录和设备类型。
- MVP 默认使用 latest 主线模型；后续生产交付建议支持模型 revision/commit pin。

### 10.1 获取模板列表

```http
GET /api/v1/service-templates
```

响应：

```json
{
  "data": [
    {
      "id": "tpl_ollama",
      "name": "Ollama",
      "type": "ollama",
      "version": "1.0.0",
      "description": "LLM 推理服务",
      "default_image": "ollama/ollama:latest",
      "recommended_device": "gpu",
      "enabled": true
    }
  ]
}
```

### 10.2 获取模板详情

```http
GET /api/v1/service-templates/{template_id}
```

响应包含：

- 参数 schema。
- 默认值。
- 设备要求。
- 健康检查定义。

## 11. Service API

### 11.1 获取服务列表

```http
GET /api/v1/services?status=running&type=ollama&node_id=node_01&page=1&page_size=20
```

响应字段：

```json
{
  "data": [
    {
      "id": "svc_01",
      "name": "ollama-01",
      "template_type": "ollama",
      "status": "running",
      "health_status": "passing",
      "node": {
        "id": "node_01",
        "name": "gpu-node-01",
        "status": "online"
      },
      "access_url": "http://10.0.1.21:11434",
      "image": "ollama/ollama:latest",
      "resource_summary": {
        "cpu_usage_percent": 12,
        "memory_used_bytes": 2147483648,
        "accelerator_usage_percent": 38
      },
      "updated_at": "2026-05-22T10:00:00+08:00"
    }
  ]
}
```

### 11.2 获取服务详情

```http
GET /api/v1/services/{service_id}
```

响应包含：

- 基础信息。
- 访问入口。
- 健康检查。
- 资源占用。
- 部署配置。
- 最近事件。

### 11.3 部署前检查

```http
POST /api/v1/services/deploy/validate
```

请求：

```json
{
  "template_id": "tpl_openwebui",
  "node_id": "node_01",
  "parameters": {
    "name": "openwebui-01",
    "image": "ghcr.io/open-webui/open-webui:main",
    "web_port": 3000,
    "model_service_source": "internal_ollama",
    "ollama_service_id": "svc_ollama_01",
    "data_dir": "/data/openwebui"
  }
}
```

响应：

```json
{
  "data": {
    "valid": true,
    "checks": [
      {
        "key": "node.online",
        "status": "passing",
        "message": "目标节点在线"
      }
    ],
    "warnings": [],
    "blocking_errors": []
  }
}
```

OpenWebUI 使用外部模型服务地址时，部署前检查必须尝试连通该地址。连通失败默认作为阻断错误，用户需要修改地址后再部署。

### 11.4 创建部署任务

```http
POST /api/v1/services
```

请求：

```json
{
  "template_id": "tpl_ollama",
  "node_id": "node_01",
  "parameters": {
    "name": "ollama-01",
    "image": "ollama/ollama:latest",
    "api_port": 11434,
    "model_name": "llama3.1:8b",
    "model_data_dir": "/data/ollama",
    "device_type": "gpu",
    "gpu_count": 1
  }
}
```

响应：

```json
{
  "data": {
    "task_id": "task_01",
    "service_id": "svc_01",
    "status": "deploying"
  }
}
```

### 11.5 服务操作

启动：

```http
POST /api/v1/services/{service_id}/start
```

停止：

```http
POST /api/v1/services/{service_id}/stop
```

重启：

```http
POST /api/v1/services/{service_id}/restart
```

删除：

```http
DELETE /api/v1/services/{service_id}
```

响应：

```json
{
  "data": {
    "task_id": "task_02"
  }
}
```

### 11.6 获取服务日志

```http
GET /api/v1/services/{service_id}/logs?tail=200
```

响应：

```json
{
  "data": {
    "lines": [
      {
        "timestamp": "2026-05-22T10:00:00+08:00",
        "source": "instance-1",
        "message": "server started"
      }
    ]
  }
}
```

### 11.7 获取服务事件

```http
GET /api/v1/services/{service_id}/events
```

## 12. Task API

### 12.1 获取任务详情

```http
GET /api/v1/tasks/{task_id}
```

### 12.2 获取最近任务

```http
GET /api/v1/tasks?target_type=service&status=failed&page=1&page_size=20
```

## 13. Agent API

### 13.1 Agent 注册

```http
POST /api/agent/v1/register
```

请求：

```json
{
  "registration_token": "...",
  "hostname": "gpu-node-01",
  "ip": "10.0.1.21",
  "os": "Ubuntu",
  "os_version": "22.04",
  "arch": "amd64",
  "k8s_node_name": "gpu-node-01",
  "agent_version": "0.1.0"
}
```

响应：

```json
{
  "data": {
    "node_id": "node_01",
    "agent_token": "...",
    "heartbeat_interval_seconds": 15,
    "metrics_interval_seconds": 10
  }
}
```

### 13.2 心跳

```http
POST /api/agent/v1/heartbeat
```

请求：

```json
{
  "node_id": "node_01",
  "agent_version": "0.1.0",
  "status": "ok",
  "k8s_node_name": "gpu-node-01",
  "reported_at": "2026-05-22T10:00:00+08:00"
}
```

### 13.3 上报节点指标

```http
POST /api/agent/v1/metrics
```

请求：

```json
{
  "node_id": "node_01",
  "collected_at": "2026-05-22T10:00:00+08:00",
  "cpu": {
    "usage_percent": 38
  },
  "memory": {
    "total_bytes": 68719476736,
    "used_bytes": 41918857216
  },
  "disk": {
    "total_bytes": 1099511627776,
    "used_bytes": 483785116221
  },
  "network": {
    "rx_bytes": 123456789,
    "tx_bytes": 234567890,
    "primary_interface": "ens3"
  }
}
```

### 13.4 上报加速器信息和指标

```http
POST /api/agent/v1/accelerators
```

请求：

```json
{
  "node_id": "node_01",
  "collected_at": "2026-05-22T10:00:00+08:00",
  "accelerators": [
    {
      "type": "nvidia_gpu",
      "vendor": "NVIDIA",
      "model": "RTX 4090",
      "device_index": 0,
      "uuid": "GPU-...",
      "memory_total_bytes": 25757220864,
      "memory_used_bytes": 12884901888,
      "utilization_percent": 62,
      "temperature_celsius": 72,
      "power_watts": 310,
      "power_limit_watts": 450,
      "fan_speed_percent": 42,
      "energy_joules": 12345,
      "pci_bus_id": "00000000:65:00.0",
      "numa_node": 0,
      "vbios_version": "95.02",
      "compute_mode": "Default",
      "driver_version": "550.54",
      "runtime_version": "12.4"
    }
  ]
}
```

### 13.5 上报硬件拓扑

```http
POST /api/agent/v1/hardware-topology
```

请求：

```json
{
  "node_id": "node_01",
  "status": "partial",
  "collector_version": "0.1.0",
  "summary": {
    "numa_node_count": 2,
    "pcie_device_count": 12,
    "network_interface_count": 4,
    "high_speed_nic_count": 1,
    "rdma_capable": true,
    "warnings": ["lspci 部分字段不可用"]
  },
  "network_interfaces": [
    {
      "name": "ens3",
      "mac_address": "00:11:22:33:44:55",
      "ips": ["10.105.0.21"],
      "status": "up",
      "speed_mbps": 25000,
      "driver": "mlx5_core",
      "pci_bus_id": "00000000:66:00.0",
      "numa_node": 0,
      "rx_bytes": 123456789,
      "tx_bytes": 234567890,
      "rdma_capable": true
    }
  ],
  "device_links": [
    {
      "source_type": "gpu",
      "source_id": "00000000:65:00.0",
      "target_type": "nic",
      "target_id": "00000000:66:00.0",
      "relation_type": "same_numa",
      "distance_score": 10,
      "status": "ok"
    }
  ],
  "raw": {}
}
```

说明：

- `node_hardware_topology_snapshots` 保存每次快照和采集状态。
- `node_network_interfaces` 保存最新网卡画像。
- `node_device_links` 保存 GPU/NIC/NUMA 等设备关系。
- Windows 第一版只承诺基础资源、网卡基础画像和可用的 NVIDIA 指标；Linux worker 才是完整硬件拓扑采集主路径。
- 本阶段只做展示、告警信号和调度预留，不启用基于 hardware topology 的硬调度。

### 13.6 上报诊断结果

```http
POST /api/agent/v1/diagnostics
```

请求：

```json
{
  "node_id": "node_01",
  "checked_at": "2026-05-22T10:00:00+08:00",
  "checks": [
    {
      "key": "nvidia.runtime",
      "status": "passing",
      "severity": "info",
      "message": "NVIDIA runtime 可用",
      "raw": {}
    }
  ]
}
```

## 14. SSE 事件流

### 14.1 订阅事件

```http
GET /api/v1/events/stream
```

事件类型：

| 事件 | 说明 |
|---|---|
| `node.updated` | 节点状态或指标更新 |
| `node.offline` | 节点离线 |
| `service.updated` | 服务状态更新 |
| `service.abnormal` | 服务异常 |
| `task.updated` | 任务进度更新 |
| `system.incident` | 系统异常 |

示例：

```text
event: service.updated
data: {"service_id":"svc_01","status":"running","health_status":"passing"}
```

前端使用方式：

- 首页订阅全部摘要事件。
- 节点详情订阅对应节点事件。
- 服务详情订阅对应服务事件和任务事件。

## 15. 错误码草案

| 错误码 | 说明 |
|---|---|
| `UNAUTHORIZED` | 未登录或 token 无效 |
| `FORBIDDEN` | 无权限 |
| `VALIDATION_FAILED` | 参数校验失败 |
| `NOT_FOUND` | 资源不存在 |
| `NODE_OFFLINE` | 节点离线 |
| `NODE_NOT_READY` | k3s 节点不可调度 |
| `AGENT_OFFLINE` | Agent 离线 |
| `RUNTIME_UNAVAILABLE` | runtime 不可用 |
| `ACCELERATOR_UNAVAILABLE` | GPU/NPU 不可用 |
| `DEVICE_PLUGIN_NOT_READY` | device plugin 未就绪 |
| `PORT_CONFLICT` | 端口冲突 |
| `IMAGE_PULL_FAILED` | 镜像拉取失败 |
| `SERVICE_HEALTHCHECK_FAILED` | 服务健康检查失败 |
| `KUBE_API_UNAVAILABLE` | Kubernetes API 不可用 |
| `TASK_FAILED` | 异步任务失败 |
| `POOL_NOT_FOUND` | 指定算力池不存在 |
| `POOL_DISABLED` | 算力池已禁用或状态不可用 |
| `POOL_NOT_SCHEDULABLE` | 算力池已关闭调度 |
| `POOL_IN_MAINTENANCE` | 当前处于算力池维护窗口 |
| `TASK_TYPE_NOT_ALLOWED` | 任务或服务类型不在算力池允许范围内 |
| `DEFAULT_QUEUE_UNAVAILABLE` | 算力池默认队列不可用 |
| `INSUFFICIENT_RESOURCE` | 算力池资源不足 |

## 16. MVP 查询与 sqlc 文件建议

建议 SQL 文件按领域拆分：

```text
internal/db/queries/auth.sql
internal/db/queries/nodes.sql
internal/db/queries/node_metrics.sql
internal/db/queries/accelerators.sql
internal/db/queries/diagnostics.sql
internal/db/queries/templates.sql
internal/db/queries/services.sql
internal/db/queries/tasks.sql
internal/db/queries/events.sql
```

建议 migration 起步：

```text
0001_init_auth.sql
0002_init_nodes.sql
0003_init_services.sql
0004_init_tasks_events.sql
0005_seed_service_templates.sql
```

## 17. 已确认的实现约束

### 17.1 时间字段

- 数据库内部时间字段统一使用 Unix 毫秒 `INTEGER`。
- API 对外返回 RFC3339 字符串。
- 后端统一按 UTC 存储和转换。

### 17.2 Agent token 轮换

- P0 暂不做 Agent token 自动轮换。
- Agent 注册后获得 token，用于后续心跳、指标和诊断上报。
- 后续版本再支持 token 轮换、吊销和重新下发。

### 17.3 指标保留周期

- `node_metrics`、`accelerator_metrics`、`node_heartbeats`、`service_runtime_status` MVP 默认保留最近 24 小时。
- 后端定时清理过期指标，避免 SQLite 文件持续膨胀。
- 长期历史趋势、Prometheus 接入和自定义保留周期后置。

### 17.4 OpenWebUI 外部模型服务连通性

- OpenWebUI 支持两种模型服务来源：平台内 Ollama、外部模型服务地址。
- 默认选择平台内已部署且健康的 Ollama，使 OpenWebUI 部署完成后可以直接使用。
- 用户选择外部模型服务地址时，部署前检查需要尝试连通。
- 连通性检查失败时默认作为阻断错误。

### 17.5 Kubernetes 原始事件存储

- MVP 不长期完整保存 Kubernetes 原始事件。
- 后端保存产品化翻译后的事件摘要。
- 必要时在 `raw_json` 中保存少量原始上下文，便于排障。

## 18. Docker 首次安装与平台服务状态 API

本节接口支撑 Docker 容器化交付的首次安装向导，以及初始化后的“平台管理 / 服务状态配置”页面。安装接口不需要登录；平台状态接口需要登录并受权限控制。

### 18.1 查询安装状态

```http
GET /api/v1/install/state
```

响应：

```json
{
  "data": {
    "initialized": false,
    "status": "uninitialized",
    "recommended_step": "preflight"
  }
}
```

### 18.2 执行安装预检

```http
GET /api/v1/install/preflight
```

响应中的 `status` 为 `passed/warning/blocked`。当存在 `blocked` 检查项时，前端必须禁止完成安装。

### 18.3 校验安装配置

```http
POST /api/v1/install/validate-config
```

请求：

```json
{
  "config": {
    "public_base_url": "http://10.105.0.36:63382",
    "data_dir": "/data",
    "logs_dir": "/data/logs",
    "preflight_report_dir": "/data/install-evidence",
    "kubeconfig_path": "/data/k3s-kubeconfig.yaml",
    "image_registry": "swr.cn-east-3.myhuaweicloud.com/cfn-ws",
    "model_source": "modelscope"
  }
}
```

响应返回校验后的 `ServerConfigItem[]`。

### 18.4 完成安装

```http
POST /api/v1/install/complete
```

请求：

```json
{
  "config": {
    "public_base_url": "http://10.105.0.36:63382"
  },
  "admin": {
    "username": "admin",
    "password": "ChangeMe123!",
    "display_name": "admin"
  }
}
```

完成后安装状态变为 `initialized`，前端清理旧 token 并跳转登录页，管理员使用刚设置的 admin 密码登录。

### 18.5 查询服务状态

```http
GET /api/v1/platform/server-status
```

权限：`platform.server.view`。

响应包含控制台健康状态、版本、启动时间、运行时长、监听地址、公开访问地址、数据库路径、k3s 状态和 `has_pending_restart`。

### 18.6 查询/修改服务配置

```http
GET /api/v1/platform/server-config
PATCH /api/v1/platform/server-config
```

查看权限：`platform.server.view`。修改权限：`platform.server.manage`。

PATCH 请求：

```json
{
  "values": {
    "public_base_url": "http://10.105.0.36:63382",
    "image_registry": "swr.cn-east-3.myhuaweicloud.com/cfn-ws",
    "model_source": "modelscope"
  }
}
```

只允许提交 `editable = true` 的配置；只读配置返回 `VALIDATION_FAILED`。需要重启的配置保存到 `pending_value`。

### 18.7 手动服务预检与报告

```http
POST /api/v1/platform/server-preflight
GET /api/v1/platform/server-preflight/reports
```

`POST` 权限：`platform.server.manage`。`GET` 权限：`platform.server.view`。

手动预检会持久化到 `platform_preflight_reports`，报告列表按 `created_at DESC` 返回。

### 18.8 查询服务组件状态

```http
GET /api/v1/platform/server-components
```

权限：`platform.server.view`。

响应包含前端静态资源、Linux/Windows Agent 二进制、k3s、kubectl、数据库迁移、内置服务模板和任务模板状态。

### 18.9 新增权限码

| 权限码 | 说明 |
|---|---|
| `platform.server.view` | 查看服务状态、配置、组件和预检报告 |
| `platform.server.manage` | 修改可编辑配置，触发手动预检 |

## 19. Compute Pool API

本节接口支撑“算力池化”页面、任务创建和服务部署向导。所有任务/服务提交前必须调用同一套算力池准入判断，不能只在前端禁用选项。

### 19.1 查询算力池列表

```http
GET /api/v1/compute-pools
```

响应中的每个算力池包含基础字段、准入结果和统一资源模型：

```json
{
  "data": [
    {
      "id": "cpool_gpu",
      "name": "GPU Pool",
      "pool_type": "gpu",
      "status": "active",
      "schedulable": true,
      "maintenance_enabled": false,
      "maintenance_starts_at": null,
      "maintenance_ends_at": null,
      "allowed_task_types": ["llm_batch", "embedding_batch"],
      "default_queue_id": "cqueue_default",
      "admission_rules": {},
      "resource_mapping": {
        "gpu_runtime_resource_name": "nvidia.com/gpu"
      },
      "admission_status": {
        "allowed": true,
        "message": "算力池可调度",
        "default_queue_id": "cqueue_default",
        "allowed_task_types": ["llm_batch", "embedding_batch"]
      },
      "resource_model": {
        "cpu_milli": 32000,
        "cpu_milli_known": true,
        "memory_bytes": 137438953472,
        "disk_bytes": 1099511627776,
        "gpu_count": 2,
        "gpu_memory_bytes": 51539607552,
        "npu_count": 0,
        "accelerators": [
          {
            "type": "gpu",
            "vendor": "nvidia",
            "model": "RTX 4090",
            "count": 2,
            "memory_bytes": 51539607552,
            "runtime_resource_name": "nvidia.com/gpu",
            "source": "agent"
          }
        ],
        "runtime_resources": {
          "nvidia.com/gpu": 2
        }
      }
    }
  ]
}
```

### 19.2 创建或更新算力池

```http
POST /api/v1/compute-pools
PATCH /api/v1/compute-pools/{pool_id}
```

请求字段：

| 字段 | 必填 | 说明 |
|---|---|---|
| name | 是 | 算力池名称 |
| description | 否 | 描述 |
| pool_type | 是 | `cpu/gpu/npu/mixed/general` |
| status | 是 | `active/disabled/maintenance` |
| max_active_tasks | 否 | 最大并发任务数 |
| labels | 否 | 标签对象 |
| schedulable | 否 | 是否允许调度，默认 true |
| maintenance_enabled | 否 | 是否启用维护窗口 |
| maintenance_starts_at | 否 | 维护开始时间，RFC3339 |
| maintenance_ends_at | 否 | 维护结束时间，RFC3339 |
| allowed_task_types | 否 | 允许任务类型数组，空数组表示不限制 |
| default_queue_id | 否 | 默认队列 ID |
| admission_rules | 否 | 扩展规则对象，MVP 只保存不解释复杂表达式 |
| resource_mapping | 否 | 异构资源映射对象 |

### 19.3 算力池准入响应

`admission_status` 是后端派生字段，不由前端提交。维护窗口、禁用状态、不可调度状态、任务类型限制和默认队列可用性都会进入同一个结果：

```json
{
  "allowed": false,
  "reason_code": "POOL_IN_MAINTENANCE",
  "message": "算力池处于维护窗口",
  "maintenance_ends_at": "2026-06-08T22:00:00+08:00",
  "default_queue_id": "cqueue_default",
  "allowed_task_types": ["llm_batch"]
}
```

### 19.4 任务与服务提交的准入约束

- `POST /api/v1/compute-tasks/validate`、`POST /api/v1/compute-tasks`、`POST /api/v1/services/deploy/validate`、`POST /api/v1/services` 必须复用算力池准入判断。
- 被阻断时返回 `409 Conflict` 或校验响应中的 `valid=false`，错误码使用 `PoolAdmissionReason`。
- 服务部署前检查需要把准入失败写入 `pool_admission`，前端展示禁用原因，不允许用户误选。
- 任务提交时若算力池设置了可用默认队列，应自动关联 `default_queue_id`；默认队列不可用时返回 `DEFAULT_QUEUE_UNAVAILABLE`。

## 20. Operation Audit API

本节接口支撑“运维管理 > 操作审计”页面，用于按操作人、客户端、模块、动作、对象和结果检索平台管理操作。

### 20.1 查询审计事件列表

```http
GET /api/v1/audit-events?page=1&page_size=20&module=nodes&result=success
```

权限：`audit:view`。

查询参数：

| 参数 | 说明 |
|---|---|
| page | 页码，默认 1 |
| page_size | 每页数量，默认 20 |
| start_time | 开始时间，RFC3339 |
| end_time | 结束时间，RFC3339 |
| actor_user_id | 操作人用户 ID |
| client_type | 客户端类型 |
| module | 模块 |
| action | 动作 |
| object_type | 对象类型 |
| result | `success/failure/denied` |
| q | 关键词，匹配操作人、对象、请求 ID |

响应：

```json
{
  "data": [
    {
      "id": "audit_01",
      "event_time": "2026-06-09T10:20:30+08:00",
      "actor_username": "admin",
      "client_type": "web_console",
      "client_name": "Web 控制台",
      "ip_address": "10.0.0.8",
      "module": "nodes",
      "action": "delete",
      "object_type": "node",
      "object_id": "node_01",
      "object_name": "gpu-worker-01",
      "result": "success",
      "request_id": "req_01"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 1
  }
}
```

### 20.2 查询审计事件详情

```http
GET /api/v1/audit-events/{audit_event_id}
```

权限：`audit:view`。

详情响应在列表字段基础上增加 `actor_role_code`、`user_agent`、`change_summary`、`metadata` 和 `created_at`。

### 20.3 导出审计 CSV

```http
GET /api/v1/audit-events/export.csv?module=services&result=failure
```

权限：`audit:export`。

导出规则：

- 使用当前筛选条件。
- 最大导出 10,000 行。
- CSV 使用 UTF-8 BOM，便于 Windows Excel 打开。
- 导出本身记录一条 `audit/export/success` 或 `audit/export/failure` 事件。
- CSV 中同样不得出现密码、token、私钥等敏感值。

### 20.4 审计范围

第一版记录平台管理操作：登录/退出、用户管理、角色权限、平台初始化与运行配置、节点接入令牌、节点标签/隔离/恢复/删除、服务部署与启停删、算力任务、算力池、队列、额度和调度策略。

第一版不记录：Agent 心跳、指标上报、加速器上报、硬件拓扑上报、诊断批量上报、健康轮询和后台同步。

## 21. 待确认问题

1. Embedding/Rerank 自维护服务镜像的最终仓库名。

