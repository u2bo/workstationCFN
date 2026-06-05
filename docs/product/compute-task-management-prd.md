---
artifact: product-requirements
title: 算力任务管理 PRD
version: "0.1"
created: 2026-05-26
status: draft
source:
  - docs/product/lenovo-requirement-gap-and-delivery-plan.md
  - docs/product/lenovo-gap-checklist-v1.md
  - docs/api/mvp-data-model-and-api-spec.md
---

# 算力任务管理 PRD

## 1. 背景

当前 WorkstationCFN 已经具备多设备纳管、节点接入、服务模板部署、告警、日志和运维工作台等能力。联想需求对标文档中仍明确保留一个关键差距：

> 平台尚未实现真正的任务调度、排队、优先级、资源预留、ETA 估算。

现有 `deploy_tasks` 是平台异步操作任务，用于部署、启动、停止、重启、删除、节点接入等动作。它解决的是“平台操作有没有执行完”，不是“AI 算力任务如何提交、排队、占用资源、运行和回收”。

因此本 PRD 定义一个新的产品模块：**算力任务管理**。

一句话定义：

> 面向工作站、一体机和边缘盒子的轻量算力任务提交、排队、资源校验、调度执行和结果追踪能力。

## 2. 目标

### 2.1 产品目标

1. 让用户可以通过 Web 控制台提交一次性或批处理 AI 任务。
2. 让平台根据节点状态、资源需求、GPU/NPU 能力和标签选择可运行节点。
3. 让任务具备排队、运行、成功、失败、取消、重试等完整生命周期。
4. 让售后和交付人员可以定位任务为什么没有运行、为什么失败、占用了哪台设备。
5. 对外形成“轻量算力调度平台”的可信产品口径。

### 2.2 对标联想需求

| 联想关注点 | 本方案对应能力 |
|---|---|
| 任务调度 | 基于节点可用性、资源需求、设备类型和标签的轻量调度 |
| 排队 | 内置任务队列，支持按优先级和提交时间消费 |
| 优先级 | 支持普通、高、紧急三档优先级 |
| 资源预留 | 任务进入调度后进行资源占用登记，避免平台侧重复分配 |
| ETA 估算 | 第一版只做粗略等待估算，不承诺精准预测 |
| 失败任务集中查看 | 任务列表、任务详情、运维工作台展示失败任务 |
| 日志和问题定位 | 任务事件、Pod 事件、容器日志、调度失败原因可见 |

## 3. 核心边界

### 3.1 概念拆分

| 概念 | 说明 | 是否已有 |
|---|---|---|
| 平台异步任务 | 节点接入、部署服务、启停删、升级等平台操作 | 已有 `deploy_tasks` |
| 服务实例 | 长期运行的 Ollama、OpenWebUI、Embedding、Rerank 等服务 | 已有 |
| 算力任务 | 一次性或批处理 AI 作业，例如批量推理、批量向量化、OCR/ASR 批处理、评测 | 新增 |

### 3.2 第一版只做什么

第一版做 **推理类和批处理类算力任务**，不做训练平台。

包含：

- 批量推理任务。
- 批量 Embedding 任务。
- 批量 Rerank 任务。
- 可选 OCR / ASR 批处理任务。
- 自定义容器任务的受控版本。

### 3.3 第一版不做什么

- 不做训练任务。
- 不做抢占式调度。
- 不做多租户配额。
- 不做 GPU 分时复用。
- 不做自动弹性扩缩容。
- 不做跨集群任务调度。
- 不做 Volcano / Kueue / Slurm 深度集成。
- 不做精准 ETA 预测。
- 不开放任意 Kubernetes YAML。

## 4. 用户与场景

### 4.1 目标用户

| 用户 | 主要诉求 |
|---|---|
| 交付工程师 | 能快速演示任务提交、排队、运行和失败定位 |
| 售后工程师 | 能看懂任务为什么失败、占用了哪台节点、日志在哪里 |
| 内部 AI 项目团队 | 能把批处理推理任务交给平台执行，而不是手写脚本登录节点 |
| 硬件厂商演示人员 | 能展示多节点算力池不是只有监控，还能承载任务 |

### 4.2 关键场景

#### 场景 A：批量 Embedding

用户选择 BGE-M3 Embedding 任务模板，填写输入目录、输出目录、模型、目标设备类型和 GPU 数量。平台将任务排队，调度到合适 GPU 节点，运行 Kubernetes Job，任务结束后展示成功状态、耗时和日志。

#### 场景 B：批量推理

用户选择批量推理模板，填写输入 JSONL、模型服务地址或模型镜像、输出目录。平台校验目标节点资源，执行任务并展示失败样本摘要。

#### 场景 C：节点资源不足

用户提交一个需要 2 张 GPU 的任务，但当前没有满足条件的节点。平台不直接失败，而是进入 `queued` 或 `blocked` 状态，并展示阻塞原因：没有可用节点、GPU 不足、节点被隔离或 runtime 不可用。

#### 场景 D：任务失败定位

任务启动后镜像拉取失败。任务详情显示调度节点、Pod 状态、Kubernetes 事件、错误码、容器日志和建议动作。

## 5. 成功标准

| 编号 | 指标 | 验收口径 |
|---|---|---|
| S1 | 任务提交效率 | 用户 3 分钟内完成一个任务提交，不需要写命令 |
| S2 | 调度可解释 | 调度失败时能展示明确原因，不是只显示 failed |
| S3 | 资源约束生效 | GPU/NPU/CPU/内存要求不满足时不会错误下发任务 |
| S4 | 状态可追踪 | 任务从排队到运行到结束的状态变化可见 |
| S5 | 日志可定位 | 失败任务能看到事件、日志和错误码 |
| S6 | 演示闭环 | 能在 1 主 + 3 子环境中提交、运行、取消、重试至少一个任务 |

## 6. 总体方案

### 6.1 推荐架构

采用 **平台自管轻量队列 + k3s Job 执行底座**。

平台负责：

- 任务模板。
- 任务提交。
- 队列和优先级。
- 节点过滤与调度决策。
- 资源预留。
- 状态机。
- 事件、日志和结果展示。

k3s 负责：

- 真实运行 Kubernetes Job。
- 拉取镜像。
- 启动 Pod。
- 资源 requests / limits。
- GPU/NPU 设备插件资源分配。
- Pod 生命周期。

这样做的好处：

- 复用当前 B 方案里的 k3s 基础。
- 不把复杂调度器引入第一版。
- 用户心智仍是“任务”，不是 Kubernetes。
- 后续可以平滑升级到 Kueue / Volcano。

### 6.2 模块关系

```mermaid
flowchart LR
  User["用户"] --> UI["任务管理页面"]
  UI --> API["Compute Task API"]
  API --> DB["SQLite/PostgreSQL"]
  API --> Scheduler["轻量调度器"]
  Scheduler --> NodeState["节点状态/资源快照"]
  Scheduler --> Reservation["资源预留"]
  Scheduler --> Runner["K3s Job Runner"]
  Runner --> K3s["k3s API"]
  K3s --> Pod["Job/Pod"]
  Watcher["Task Watcher"] --> K3s
  Watcher --> DB
  Agent["Agent 指标"] --> NodeState
```

## 7. 功能范围

### 7.1 P1 必做

| 功能 | 说明 |
|---|---|
| 任务模板 | 内置批量推理、Embedding、Rerank 三类模板 |
| 创建任务 | 用户选择模板并填写参数 |
| 手动指定节点 | 用户可选择具体节点 |
| 自动选择节点 | 平台基于资源规则选择节点 |
| 资源需求 | CPU、内存、GPU/NPU 数量、设备类型 |
| 优先级 | 普通、高、紧急 |
| 队列 | 任务可排队，按优先级和提交时间消费 |
| 状态机 | queued / scheduling / running / succeeded / failed / canceled |
| 取消任务 | queued 和 running 任务都可取消 |
| 重试任务 | failed / canceled 任务可基于原参数重试 |
| 删除任务 | 删除任务记录，默认不删除产物 |
| 任务日志 | 查看容器日志和任务事件 |
| 任务详情 | 展示调度、资源、运行、产物、错误 |
| 权限 | 新增任务查看、创建、取消、重试、删除权限 |

### 7.2 P1 可选

| 功能 | 说明 |
|---|---|
| 任务结果产物 | 展示输出路径、文件数量、摘要 |
| 队列并发数 | 控制全局或按队列并发运行任务数 |
| 队列等待估算 | 基于前方任务数量和历史平均耗时估算 |
| 节点亲和 | 标签匹配，例如 `gpu=a6000`、`role=batch` |
| 运维工作台接入 | 失败任务进入运维工作台 |

### 7.3 P2 延后

| 功能 | 说明 |
|---|---|
| 队列管理页面 | 新建队列、暂停队列、设置权重 |
| 多租户配额 | 按项目、用户、部门限制资源 |
| 抢占式调度 | 高优先级任务抢占低优先级任务 |
| 任务依赖 DAG | 多任务串并联编排 |
| 周期任务 | 定时任务和周期批处理 |
| Kueue / Volcano | 接入 Kubernetes 原生批调度系统 |

## 8. 页面定义

### 8.1 菜单

新增一级菜单：

- 任务管理

建议放在“服务管理”和“运维管理”之间。

### 8.2 任务总览

路径：

```text
#/tasks/overview
```

目标：

- 让用户 10 秒内知道当前算力任务健康状态。
- 看清排队、运行、失败、完成任务数量。
- 看清 GPU/NPU 资源被任务占用的情况。

核心区块：

| 区块 | 内容 |
|---|---|
| 摘要卡片 | 排队中、运行中、失败、今日完成 |
| 资源占用 | GPU/NPU 使用、任务占用、服务占用 |
| 最近失败 | 最近失败任务和错误原因 |
| 队列状态 | 默认队列运行数、等待数、阻塞数 |
| 最近任务 | 最近 10 条任务状态变化 |

操作：

- 创建任务。
- 查看全部任务。
- 只看失败任务。
- 进入任务详情。

### 8.3 任务列表

路径：

```text
#/tasks
```

目标：

- 所有算力任务的主入口。
- 支持运维和交付快速筛选问题任务。

筛选条件：

- 任务状态。
- 任务类型。
- 优先级。
- 提交人。
- 目标节点。
- 队列。
- 时间范围。
- 只看失败。
- 只看阻塞。

表格字段：

| 列 | 说明 |
|---|---|
| 任务名称 | 名称、模板类型、任务 ID |
| 状态 | queued / scheduling / running / succeeded / failed / canceled / blocked |
| 优先级 | normal / high / urgent |
| 队列 | default / batch / gpu 等 |
| 资源需求 | CPU、内存、GPU/NPU |
| 调度节点 | 自动或手动选择的节点 |
| 进度 | 百分比或阶段 |
| 提交人 | 用户 |
| 创建时间 | RFC3339 展示 |
| 耗时 | 运行耗时或等待耗时 |
| 操作 | 详情 / 取消 / 重试 / 删除 |

### 8.4 任务详情

路径：

```text
#/tasks/:id
```

目标：

- 回答任务“为什么排队、为什么运行、为什么失败、产物在哪里”。

信息结构：

| 区块 | 内容 |
|---|---|
| 顶部状态 | 任务名、状态、优先级、当前阶段、操作 |
| 基本信息 | 模板、提交人、队列、创建时间、开始时间、完成时间 |
| 调度信息 | 调度模式、候选节点、选中节点、过滤原因、评分 |
| 资源需求 | CPU、内存、GPU/NPU、设备类型、标签 |
| 运行信息 | Kubernetes Job、Pod、Namespace、镜像 |
| 参数 | 输入路径、输出路径、模型、环境变量摘要 |
| 事件 | 任务事件、调度事件、Pod 事件 |
| 日志 | 容器日志，支持刷新、下载、复制 |
| 结果 | 输出路径、产物摘要、失败样本摘要 |

操作：

- 取消。
- 重试。
- 删除。
- 查看节点。
- 查看日志。
- 复制任务参数。

### 8.5 创建任务向导

路径：

```text
#/tasks/create
```

采用 4 步：

1. 选择任务模板。
2. 填写任务参数。
3. 配置资源与调度。
4. 确认并提交。

#### 第 1 步：选择任务模板

模板：

| 模板 | 说明 |
|---|---|
| 批量推理 | 对输入文件进行批量文本生成或请求外部模型服务 |
| 批量 Embedding | 使用 BGE-M3 生成向量 |
| 批量 Rerank | 使用 BGE Reranker v2 M3 执行批量排序 |
| OCR 批处理 | 可选，后续根据试点需要启用 |
| 自定义容器任务 | 受控开放，第一版可隐藏 |

#### 第 2 步：填写任务参数

通用字段：

| 字段 | 必填 | 说明 |
|---|---|---|
| 任务名称 | 是 | 用户可读名称 |
| 输入路径 | 是 | 节点可访问路径或挂载路径 |
| 输出路径 | 是 | 任务结果输出路径 |
| 镜像 | 是 | 默认来自模板，可高级修改 |
| 模型 | 视模板 | BGE-M3、Reranker、LLM 模型等 |
| 参数 JSON | 否 | 高级参数，受 schema 校验 |
| 环境变量 | 否 | 仅允许白名单变量 |

#### 第 3 步：配置资源与调度

字段：

| 字段 | 必填 | 默认值 |
|---|---|---|
| 调度方式 | 是 | 自动选择节点 |
| 目标节点 | 手动模式必填 | 无 |
| 队列 | 是 | default |
| 优先级 | 是 | normal |
| CPU | 是 | 2 core |
| 内存 | 是 | 4 GiB |
| 设备类型 | 是 | CPU / NVIDIA GPU / NPU |
| GPU/NPU 数量 | 否 | 0 |
| 节点标签 | 否 | 无 |
| 超时时间 | 否 | 24h |

#### 第 4 步：确认并提交

展示：

- 模板。
- 参数摘要。
- 资源需求。
- 调度方式。
- 部署前检查结果。
- 可能阻塞原因。

提交前检查：

- 节点存在。
- 节点在线。
- Agent 在线。
- 节点未隔离。
- k3s Node Ready。
- runtime 可用。
- GPU/NPU 设备可用。
- 输入路径可访问。
- 输出路径可写。
- 镜像字段合法。
- 参数 schema 校验通过。

## 9. 状态模型

### 9.1 ComputeTaskStatus

| 状态 | 说明 | 是否终态 |
|---|---|---|
| draft | 草稿，未提交 | 否 |
| queued | 已入队，等待调度 | 否 |
| blocked | 暂时无法调度，等待资源或人工处理 | 否 |
| scheduling | 正在调度和创建 Job | 否 |
| pulling | 正在拉取镜像 | 否 |
| running | 正在运行 | 否 |
| succeeded | 成功完成 | 是 |
| failed | 失败 | 是 |
| canceling | 正在取消 | 否 |
| canceled | 已取消 | 是 |

### 9.2 状态流转

```mermaid
stateDiagram-v2
  [*] --> draft
  draft --> queued
  queued --> scheduling
  queued --> blocked
  blocked --> queued
  scheduling --> pulling
  scheduling --> failed
  pulling --> running
  pulling --> failed
  running --> succeeded
  running --> failed
  queued --> canceling
  blocked --> canceling
  scheduling --> canceling
  pulling --> canceling
  running --> canceling
  canceling --> canceled
```

### 9.3 TaskPriority

| 值 | 展示 | 排序权重 |
|---|---|---|
| urgent | 紧急 | 100 |
| high | 高 | 50 |
| normal | 普通 | 10 |

第一版不支持抢占。优先级只影响排队顺序。

## 10. 调度策略

### 10.1 调度输入

调度器读取：

- `compute_tasks` 中的 queued / blocked 任务。
- 节点在线状态。
- 节点隔离状态。
- Agent 心跳状态。
- k3s Node Ready 状态。
- 节点 CPU / 内存 / GPU / NPU 快照。
- 已运行服务和已运行任务占用。
- 未释放的资源预留。
- 任务资源需求和标签约束。

### 10.2 调度流程

1. 按优先级和创建时间取队列任务。
2. 找出候选节点。
3. 过滤不可用节点。
4. 过滤资源不足节点。
5. 过滤设备类型不匹配节点。
6. 过滤标签不匹配节点。
7. 对剩余节点打分。
8. 写入资源预留。
9. 创建 Kubernetes Job。
10. 任务进入 running 或 pulling。
11. Watcher 监听 Job / Pod 状态并回写。

### 10.3 节点过滤规则

| 规则 | 阻断原因 |
|---|---|
| 节点离线 | `NODE_OFFLINE` |
| Agent 离线 | `AGENT_OFFLINE` |
| 节点被隔离 | `NODE_ISOLATED` |
| k3s NotReady | `NODE_NOT_READY` |
| runtime 不可用 | `RUNTIME_UNAVAILABLE` |
| GPU/NPU 不足 | `ACCELERATOR_UNAVAILABLE` |
| CPU/内存不足 | `RESOURCE_INSUFFICIENT` |
| 标签不匹配 | `NODE_LABEL_MISMATCH` |

### 10.4 节点评分规则

第一版建议简单可解释：

```text
score =
  available_gpu_score * 40
  + memory_available_score * 20
  + cpu_available_score * 15
  + low_running_task_score * 15
  + node_health_score * 10
```

展示给用户时不显示复杂公式，只展示：

- 资源满足。
- 负载较低。
- 设备匹配。
- 节点健康。

### 10.5 资源预留

资源预留解决平台侧重复下发问题。

规则：

- 任务进入 `scheduling` 后写入预留。
- 创建 Job 失败时释放预留。
- 任务进入终态后释放预留。
- Watcher 发现 Pod 已运行但 DB 无预留时补偿记录。
- 平台重启后通过 k3s Job/Pod 状态重建运行中任务占用。

第一版资源预留不等于强资源隔离，真正资源隔离仍依赖 Kubernetes requests / limits 和设备插件。

## 11. 数据模型草案

时间字段沿用当前工程实践，建议使用 Unix 毫秒 `INTEGER`，展示层转 RFC3339。

### 11.1 compute_task_templates

任务模板表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 模板 ID |
| name | TEXT | NOT NULL | 模板名称 |
| type | TEXT | NOT NULL | `batch_inference/embedding/rerank/ocr/asr/custom` |
| description | TEXT | NULL | 描述 |
| default_image | TEXT | NOT NULL | 默认镜像 |
| default_command_json | TEXT | NULL | 默认命令 |
| parameter_schema_json | TEXT | NOT NULL | 参数 schema |
| resource_schema_json | TEXT | NOT NULL | 资源 schema |
| recommended_device | TEXT | NOT NULL | `cpu/gpu/npu` |
| enabled | INTEGER | NOT NULL | 是否启用 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |

### 11.2 compute_queues

队列表。第一版可以内置 `default`，页面暂不开放编辑。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 队列 ID |
| name | TEXT | NOT NULL | 队列名称 |
| description | TEXT | NULL | 描述 |
| max_concurrent_tasks | INTEGER | NOT NULL | 最大并发任务数 |
| enabled | INTEGER | NOT NULL | 是否启用 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |

### 11.3 compute_tasks

算力任务主表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 任务 ID |
| name | TEXT | NOT NULL | 任务名称 |
| template_id | TEXT | NOT NULL | 模板 ID |
| type | TEXT | NOT NULL | 任务类型 |
| status | TEXT | NOT NULL | ComputeTaskStatus |
| priority | TEXT | NOT NULL | TaskPriority |
| queue_id | TEXT | NOT NULL | 队列 ID |
| scheduling_mode | TEXT | NOT NULL | `auto/manual` |
| requested_node_id | TEXT | NULL | 手动指定节点 |
| assigned_node_id | TEXT | NULL | 实际调度节点 |
| requested_device_type | TEXT | NOT NULL | `cpu/gpu/npu` |
| requested_accelerator_count | INTEGER | NOT NULL | GPU/NPU 数量 |
| requested_cpu_milli | INTEGER | NOT NULL | CPU 毫核 |
| requested_memory_mb | INTEGER | NOT NULL | 内存 MB |
| requested_labels_json | TEXT | NULL | 节点标签约束 |
| image | TEXT | NOT NULL | 镜像 |
| command_json | TEXT | NULL | 命令 |
| params_json | TEXT | NOT NULL | 任务参数 |
| input_uri | TEXT | NULL | 输入路径 |
| output_uri | TEXT | NULL | 输出路径 |
| progress_percent | INTEGER | NOT NULL DEFAULT 0 | 进度 |
| current_step | TEXT | NULL | 当前步骤 |
| estimated_wait_seconds | INTEGER | NULL | 粗略等待估算 |
| error_code | TEXT | NULL | 错误码 |
| error_message | TEXT | NULL | 错误说明 |
| created_by | TEXT | NOT NULL | 创建人 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| queued_at | INTEGER | NULL | 入队时间 |
| scheduled_at | INTEGER | NULL | 调度时间 |
| started_at | INTEGER | NULL | 开始时间 |
| finished_at | INTEGER | NULL | 完成时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |

### 11.4 compute_task_runs

任务运行记录。一次重试产生一条新的 run。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 运行 ID |
| task_id | TEXT | NOT NULL | 任务 ID |
| attempt | INTEGER | NOT NULL | 第几次运行 |
| status | TEXT | NOT NULL | 运行状态 |
| node_id | TEXT | NULL | 运行节点 |
| k8s_namespace | TEXT | NULL | namespace |
| k8s_job_name | TEXT | NULL | Job 名称 |
| k8s_pod_name | TEXT | NULL | Pod 名称 |
| image | TEXT | NOT NULL | 镜像 |
| started_at | INTEGER | NULL | 开始时间 |
| finished_at | INTEGER | NULL | 完成时间 |
| exit_code | INTEGER | NULL | 容器退出码 |
| error_code | TEXT | NULL | 错误码 |
| error_message | TEXT | NULL | 错误说明 |
| result_json | TEXT | NULL | 结果摘要 |
| created_at | INTEGER | NOT NULL | 创建时间 |
| updated_at | INTEGER | NOT NULL | 更新时间 |

### 11.5 compute_task_events

任务事件表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 事件 ID |
| task_id | TEXT | NOT NULL | 任务 ID |
| run_id | TEXT | NULL | 运行 ID |
| severity | TEXT | NOT NULL | `info/warning/error` |
| stage | TEXT | NOT NULL | `queue/schedule/pull/run/finish/cancel` |
| reason | TEXT | NULL | 事件原因 |
| message | TEXT | NOT NULL | 事件说明 |
| raw_json | TEXT | NULL | 原始事件 |
| occurred_at | INTEGER | NOT NULL | 发生时间 |

### 11.6 compute_resource_reservations

资源预留表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 预留 ID |
| task_id | TEXT | NOT NULL | 任务 ID |
| run_id | TEXT | NULL | 运行 ID |
| node_id | TEXT | NOT NULL | 节点 ID |
| cpu_milli | INTEGER | NOT NULL | CPU 预留 |
| memory_mb | INTEGER | NOT NULL | 内存预留 |
| accelerator_type | TEXT | NULL | GPU/NPU 类型 |
| accelerator_count | INTEGER | NOT NULL | GPU/NPU 数量 |
| status | TEXT | NOT NULL | `reserved/released` |
| reserved_at | INTEGER | NOT NULL | 预留时间 |
| released_at | INTEGER | NULL | 释放时间 |

### 11.7 compute_task_artifacts

任务产物表。第一版可选。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | TEXT | PK | 产物 ID |
| task_id | TEXT | NOT NULL | 任务 ID |
| run_id | TEXT | NULL | 运行 ID |
| type | TEXT | NOT NULL | `output/log/report/error_sample` |
| uri | TEXT | NOT NULL | 路径 |
| size_bytes | INTEGER | NULL | 大小 |
| metadata_json | TEXT | NULL | 元数据 |
| created_at | INTEGER | NOT NULL | 创建时间 |

## 12. API 草案

### 12.1 获取任务模板

```http
GET /api/v1/compute-task-templates
```

响应：

```json
{
  "data": [
    {
      "id": "tpl_embedding_bge_m3",
      "name": "BGE-M3 批量 Embedding",
      "type": "embedding",
      "default_image": "workstation/bge-embedding:latest",
      "recommended_device": "gpu",
      "enabled": true
    }
  ]
}
```

### 12.2 任务调度预检

```http
POST /api/v1/compute-tasks/schedule-preview
```

请求：

```json
{
  "template_id": "tpl_embedding_bge_m3",
  "scheduling_mode": "auto",
  "requested_device_type": "gpu",
  "requested_accelerator_count": 1,
  "requested_cpu_milli": 2000,
  "requested_memory_mb": 4096,
  "requested_labels": {
    "role": "batch"
  }
}
```

响应：

```json
{
  "data": {
    "schedulable": true,
    "recommended_node_id": "node_gpu_01",
    "candidate_count": 2,
    "filtered": [
      {
        "node_id": "node_cpu_01",
        "reason": "ACCELERATOR_UNAVAILABLE"
      }
    ],
    "estimated_wait_seconds": 0
  }
}
```

### 12.3 创建算力任务

```http
POST /api/v1/compute-tasks
```

请求：

```json
{
  "name": "docs-embedding-20260526",
  "template_id": "tpl_embedding_bge_m3",
  "priority": "normal",
  "queue_id": "default",
  "scheduling_mode": "auto",
  "requested_device_type": "gpu",
  "requested_accelerator_count": 1,
  "requested_cpu_milli": 2000,
  "requested_memory_mb": 4096,
  "input_uri": "/data/input/docs.jsonl",
  "output_uri": "/data/output/docs-embeddings.jsonl",
  "params": {
    "model": "BAAI/bge-m3",
    "batch_size": 32
  }
}
```

响应：

```json
{
  "data": {
    "id": "ctask_01",
    "status": "queued",
    "queue_id": "default"
  }
}
```

### 12.4 获取任务列表

```http
GET /api/v1/compute-tasks?status=running&type=embedding&page=1&page_size=20
```

支持查询参数：

| 参数 | 说明 |
|---|---|
| status | 任务状态 |
| type | 任务类型 |
| priority | 优先级 |
| queue_id | 队列 |
| node_id | 调度节点 |
| created_by | 提交人 |
| only_failed | 只看失败 |
| only_blocked | 只看阻塞 |
| page | 页码 |
| page_size | 每页数量 |

### 12.5 获取任务详情

```http
GET /api/v1/compute-tasks/{task_id}
```

响应包含：

- 任务主信息。
- 当前 run。
- 调度信息。
- 资源需求。
- 事件摘要。
- 产物摘要。

### 12.6 取消任务

```http
POST /api/v1/compute-tasks/{task_id}/cancel
```

规则：

- queued / blocked：直接取消。
- scheduling / pulling / running：删除对应 k3s Job，进入 canceling，再进入 canceled。
- succeeded / failed / canceled：不可取消。

### 12.7 重试任务

```http
POST /api/v1/compute-tasks/{task_id}/retry
```

规则：

- 仅 failed / canceled 可重试。
- 基于原参数创建新的 run。
- 保留原任务 ID，attempt 加 1。
- 可选允许用户重试时修改优先级和目标节点。

### 12.8 删除任务

```http
DELETE /api/v1/compute-tasks/{task_id}
```

规则：

- running 状态默认不允许删除，需先取消。
- 删除任务记录不默认删除输出产物。
- 后续可增加 `delete_artifacts=true`。

### 12.9 获取任务事件

```http
GET /api/v1/compute-tasks/{task_id}/events
```

### 12.10 获取任务日志

```http
GET /api/v1/compute-tasks/{task_id}/logs?tail=500
```

说明：

- running 任务从 k3s Pod logs 读取。
- completed / failed 任务优先读已缓存日志，缓存缺失时尝试读取 k3s 日志。

### 12.11 获取队列摘要

```http
GET /api/v1/compute-queues/summary
```

响应：

```json
{
  "data": [
    {
      "queue_id": "default",
      "queued": 4,
      "running": 2,
      "blocked": 1,
      "max_concurrent_tasks": 3
    }
  ]
}
```

## 13. 权限设计

新增权限：

| 权限 | 说明 |
|---|---|
| `tasks:view` | 查看算力任务 |
| `tasks:create` | 创建算力任务 |
| `tasks:cancel` | 取消算力任务 |
| `tasks:retry` | 重试算力任务 |
| `tasks:delete` | 删除算力任务 |
| `tasks:logs:view` | 查看任务日志 |
| `tasks:queues:view` | 查看队列 |
| `tasks:queues:manage` | 管理队列，P2 |

预置角色建议：

| 角色 | 权限 |
|---|---|
| super_admin | 全部 |
| admin | 全部任务权限，队列管理可选 |
| operator | 查看、创建、取消、重试、日志 |
| viewer | 查看任务和日志，不允许操作 |

## 14. 与现有模块关系

### 14.1 与节点管理

任务调度必须读取：

- 节点状态。
- 节点角色。
- 节点类型。
- 调度状态 active / isolated。
- Agent 心跳。
- 资源指标。
- GPU/NPU runtime 诊断。

节点详情增加：

- 当前运行任务。
- 最近失败任务。
- 任务占用资源。

### 14.2 与服务管理

服务管理负责长期运行服务，任务管理负责一次性 Job。

关系：

- 批量推理任务可以调用已部署模型服务。
- OpenWebUI、Ollama 等仍是服务实例，不是算力任务。
- 任务详情可以关联“调用的服务实例”。

### 14.3 与告警中心

新增告警来源：

- 任务失败。
- 任务长时间 blocked。
- 任务长时间 running 超时。
- 任务连续重试失败。

### 14.4 与日志中心

日志中心新增来源：

- `compute_task`
- `compute_task_run`
- `k8s_job`
- `k8s_pod`

### 14.5 与运维工作台

运维工作台新增：

- 失败任务。
- 阻塞任务。
- 长时间运行任务。
- 高资源占用任务。

## 15. Kubernetes 映射

### 15.1 Job 命名

```text
wscfn-task-{short_task_id}-{attempt}
```

### 15.2 Namespace

第一版使用固定 namespace：

```text
workstation-tasks
```

### 15.3 Label

Kubernetes Job / Pod 需要写入：

```yaml
app.kubernetes.io/managed-by: workstation-cfn
workstation.cfn/task-id: ctask_01
workstation.cfn/run-id: ctrun_01
workstation.cfn/template-id: tpl_embedding_bge_m3
workstation.cfn/queue-id: default
```

### 15.4 Resource

CPU/内存：

```yaml
resources:
  requests:
    cpu: "2"
    memory: "4Gi"
  limits:
    cpu: "2"
    memory: "4Gi"
```

NVIDIA GPU：

```yaml
resources:
  limits:
    nvidia.com/gpu: 1
```

NPU 资源名第一版按适配设备配置，不在产品层写死。

## 16. 错误码

| 错误码 | 说明 |
|---|---|
| `TASK_TEMPLATE_NOT_FOUND` | 任务模板不存在 |
| `TASK_TEMPLATE_DISABLED` | 任务模板已停用 |
| `TASK_PARAM_INVALID` | 任务参数非法 |
| `TASK_QUEUE_DISABLED` | 队列已停用 |
| `TASK_NOT_CANCELABLE` | 当前状态不可取消 |
| `TASK_NOT_RETRYABLE` | 当前状态不可重试 |
| `NODE_OFFLINE` | 节点离线 |
| `AGENT_OFFLINE` | Agent 离线 |
| `NODE_ISOLATED` | 节点已隔离 |
| `NODE_NOT_READY` | k3s 节点不可调度 |
| `RESOURCE_INSUFFICIENT` | CPU/内存不足 |
| `ACCELERATOR_UNAVAILABLE` | GPU/NPU 不可用 |
| `NODE_LABEL_MISMATCH` | 节点标签不匹配 |
| `KUBE_API_UNAVAILABLE` | k3s API 不可用 |
| `KUBE_JOB_CREATE_FAILED` | Job 创建失败 |
| `IMAGE_PULL_FAILED` | 镜像拉取失败 |
| `TASK_TIMEOUT` | 任务超时 |
| `TASK_FAILED` | 任务失败 |

## 17. 实施拆分

### 17.1 Phase 1：可演示任务闭环

目标：

- 一个任务模板能创建、排队、运行、成功、失败、取消、重试。

范围：

- 数据表。
- 基础 API。
- 任务列表。
- 任务详情。
- 创建任务向导。
- k3s Job Runner。
- 简单 Queue Worker。
- Watcher 状态回写。

建议模板：

- BGE-M3 批量 Embedding。

### 17.2 Phase 2：多模板和运维闭环

目标：

- 形成联想可演示的算力任务管理能力。

范围：

- 批量推理。
- BGE Rerank。
- 任务总览。
- 调度预检。
- 失败任务进入告警和运维工作台。
- 日志中心接入。
- 节点详情展示运行任务。

### 17.3 Phase 3：队列增强

目标：

- 从轻量任务管理走向更完整平台化能力。

范围：

- 队列并发控制。
- 队列暂停/恢复。
- 简单等待估算。
- 任务产物摘要。
- 队列管理页面。
- Kueue / Volcano 可行性评估。

## 18. 验收清单

### 18.1 功能验收

- 用户可以进入任务管理页面。
- 用户可以创建 BGE-M3 批量 Embedding 任务。
- 用户可以选择自动调度或手动指定节点。
- 资源不足时任务不会被错误提交到节点。
- 节点隔离时任务不会被调度到该节点。
- queued 任务可以取消。
- running 任务可以取消并删除对应 k3s Job。
- failed 任务可以重试。
- 任务详情可以看到调度节点、Job、Pod、事件和日志。
- 任务失败能显示错误码和可读错误信息。

### 18.2 联想演示验收

1. 准备 1 主 + 3 子节点环境。
2. 至少 1 台 GPU Linux 节点 Ready。
3. 提交一个 BGE-M3 批量 Embedding 任务。
4. 任务进入 queued。
5. 平台自动选择 GPU 节点。
6. k3s Job 创建成功。
7. Pod 运行完成。
8. 任务状态变为 succeeded。
9. 任务详情可看到日志和输出路径。
10. 模拟镜像错误，任务变为 failed。
11. 失败任务进入任务列表和运维工作台。
12. 重试任务成功。

## 19. 风险与取舍

| 风险 | 说明 | 缓解 |
|---|---|---|
| 资源预留与真实 Kubernetes 调度不一致 | 平台认为可调度，k3s 实际调度失败 | 以 k3s 最终状态为准，失败事件回写 |
| Windows 承载能力不足 | Windows 当前主要做基础采集，不是完整 worker | 第一版算力任务只声明 Linux worker 优先 |
| NPU 资源名差异 | 不同 NPU 的 device plugin 资源名不同 | NPU 通过设备适配配置，不写死 |
| 任务模板过少 | 只有一个模板演示价值有限 | Phase 2 补批量推理和 Rerank |
| 用户误以为支持训练 | 名称叫算力任务容易被扩大理解 | 文档和 UI 明确第一版只做推理/批处理 |
| ETA 不准确 | 小规模环境数据不足 | 第一版标注为粗略估算或暂不展示 |

## 20. 建议对外口径

当前阶段建议说：

> WorkstationCFN 计划在现有多设备纳管和服务部署基础上，增加轻量算力任务管理能力，支持批处理推理任务的提交、排队、资源校验、节点选择、k3s Job 执行、状态追踪和失败定位。

不建议说：

- 已完成完整智能调度平台。
- 已支持训练任务调度。
- 已支持抢占和多租户配额。
- 已支持跨集群任务编排。

## 21. 结论

算力任务管理应该作为联想对标的下一阶段核心模块，但第一版必须收窄：

- 不做训练。
- 不做复杂调度器。
- 不做多租户配额。
- 先做推理/批处理任务。
- 平台自管任务队列和状态机。
- k3s 负责真实 Job 执行。

这样能把 WorkstationCFN 从“多设备纳管 + 推理服务部署控制台”推进为“轻量算力任务管理平台”，同时保持工程复杂度可控。
