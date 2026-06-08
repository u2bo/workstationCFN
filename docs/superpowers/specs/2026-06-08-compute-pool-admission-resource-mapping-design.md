# 算力池准入规则与异构资源映射设计

日期：2026-06-08
状态：已确认，待实施
适用范围：WorkstationCFN 算力池化、任务调度、服务部署、资源拓扑、节点资源归一化

## 1. 背景

当前平台已经具备算力池、队列、额度、任务预留、调度策略、服务部署和资源拓扑等基础能力。算力池目前主要承担“节点分组”和“任务/服务选择范围”的作用，但还缺少两类关键治理能力：

1. 池准入规则：管理员不能明确声明某个算力池是否可调度、何时维护、允许哪些任务类型、默认进入哪个队列。
2. 异构资源映射：节点 Agent、k3s runtime、GPU/NPU 插件上报的资源还没有归一到一个稳定的平台资源模型。

这会导致几个问题：

- 用户在创建任务或部署服务时容易误选不可用或维护中的池。
- 调度失败原因不够产品化，更多像底层状态错误。
- GPU/NPU/CPU 的展示、预留和调度校验存在多个事实来源。
- 后续对接联想 Workstation 算调需求时，缺少“池治理 + 资源模型”的中间层。

本设计将算力池从简单分组升级为可治理、可拦截、可解释的调度入口。

## 2. 目标

1. 支持管理员配置算力池准入规则：是否可调度、维护窗口、允许任务类型、默认队列。
2. 任务创建和服务部署在提交前执行硬拦截，不允许绕过不可用池。
3. 建立轻量统一资源模型，把 CPU/GPU/NPU 上报归一为平台调度字段。
4. 算力池列表、详情、任务创建、服务部署、资源拓扑展示一致的池状态和拦截原因。
5. 保持现有手动选节点、选池、队列、额度和资源预留能力兼容。

## 3. 非目标

第一版不做：

- 不做跨芯片性能等价换算，例如 A100 等价几张 4090。
- 不做基于 TFLOPS、TOPS、显存带宽的复杂评分。
- 不做自动资源动态迁移。
- 不做训练任务调度。
- 不做多租户级别的池隔离策略。
- 不替换 k3s 的真实资源调度，只在平台层做提交前准入和可解释校验。

## 4. 已确认方案

采用 **硬拦截准入 + 轻量统一资源模型**。

含义：

- 如果算力池不可调度、处于维护窗口、任务类型不允许、默认队列不可用，任务/服务提交直接失败。
- 后端返回结构化原因码，前端在下拉选择、校验结果和详情页展示原因。
- 资源模型先做类型、数量、显存、内存、CPU、runtime resource name 的归一，不做复杂权重评分。

## 5. 产品行为

### 5.1 算力池准入规则

算力池新增规则：

| 字段 | 说明 | 行为 |
|---|---|---|
| 是否可调度 | 管理员手动开关 | 关闭后禁止新任务和新服务选择该池 |
| 维护模式 | 是否启用维护窗口 | 启用后在维护窗口内禁止新提交 |
| 维护开始时间 | RFC3339 文本 | 用于判断当前是否处于维护中 |
| 维护结束时间 | RFC3339 文本 | 结束后自动恢复准入 |
| 允许任务类型 | 多选任务模板类型 | 不在范围内的任务直接拦截 |
| 默认队列 | 绑定一个队列 | 任务未指定队列时自动归入 |
| 拦截说明 | 系统生成 | 展示为什么不能选择该池 |

状态判断优先级：

1. 池不存在：`POOL_NOT_FOUND`
2. 池禁用：`POOL_DISABLED`
3. 池不可调度：`POOL_NOT_SCHEDULABLE`
4. 池处于维护窗口：`POOL_IN_MAINTENANCE`
5. 任务类型不允许：`TASK_TYPE_NOT_ALLOWED`
6. 默认队列不可用：`DEFAULT_QUEUE_UNAVAILABLE`
7. 资源不足：`INSUFFICIENT_RESOURCE`

### 5.2 硬拦截范围

任务管理：

- 创建任务选择算力池时，不可用池可展示但禁选。
- 如果用户通过 API 直接提交不可用池，后端返回 400 或 409。
- 未传 `queue_id` 且池配置了默认队列时，自动使用池默认队列。
- 如果池默认队列暂停或达到限制，返回明确原因。

服务管理：

- 部署服务选择算力池时执行同样的池准入校验。
- 服务部署不强制使用队列，但仍受池可调度、维护窗口和资源映射约束。
- 如果服务模板带推荐设备类型，需要结合池资源模型判断是否有候选节点。

节点管理：

- 节点加入池后，池详情中的资源模型随节点最新上报更新。
- 节点隔离、离线、k3s 未就绪时，不计入可调度资源。

资源拓扑：

- 算力池节点颜色按准入状态显示。
- 池到队列、池到节点、池到任务/服务的连线状态与准入状态一致。

## 6. 统一资源模型

### 6.1 标准资源对象

平台内部使用统一资源快照：

```json
{
  "cpu_milli": 16000,
  "memory_bytes": 68719476736,
  "disk_bytes": 1099511627776,
  "gpu_count": 1,
  "gpu_memory_bytes": 25769803776,
  "npu_count": 0,
  "accelerators": [
    {
      "type": "gpu",
      "vendor": "nvidia",
      "model": "RTX 4090",
      "count": 1,
      "memory_bytes": 25769803776,
      "runtime_resource_name": "nvidia.com/gpu",
      "source": "agent"
    }
  ],
  "runtime_resources": {
    "nvidia.com/gpu": 1,
    "cpu": "16",
    "memory": "64Gi"
  }
}
```

### 6.2 归一规则

CPU：

- Agent 上报 CPU 核数时，归一为 `cpu_milli = cores * 1000`。
- 如果只能拿到利用率，容量标记为 unknown，不参与严格 CPU 容量拦截。

内存：

- 使用物理内存总量归一到 `memory_bytes`。
- 使用率只用于展示和健康判断，不作为容量定义。

GPU：

- NVIDIA GPU 优先支持。
- `accelerators.type = gpu`
- `vendor = nvidia`
- `runtime_resource_name = nvidia.com/gpu`
- 显存汇总到 `gpu_memory_bytes`。

NPU：

- 第一版支持一种最容易接入的 NPU runtime。
- `accelerators.type = npu`
- runtime resource name 通过映射表配置，例如 `huawei.com/Ascend910`。
- 如果不能确定 runtime resource name，只展示资源，不参与严格 NPU 调度。

原始数据：

- 原始 Agent / runtime 上报保留在现有 diagnostics 或 raw metadata 中。
- 标准资源模型作为调度、展示和校验唯一入口。

## 7. 数据模型

### 7.1 compute_pools 扩展

新增字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `schedulable` | INTEGER | 1 可调度，0 不可调度 |
| `maintenance_enabled` | INTEGER | 是否启用维护窗口 |
| `maintenance_starts_at` | TEXT nullable | RFC3339 |
| `maintenance_ends_at` | TEXT nullable | RFC3339 |
| `allowed_task_types_json` | TEXT | JSON array，空数组表示不限制 |
| `default_queue_id` | TEXT nullable | 默认队列 |
| `admission_rules_json` | TEXT | 预留扩展规则 |
| `resource_mapping_json` | TEXT | 池级资源映射策略 |

约束：

- `default_queue_id` 外键指向 `compute_queues(id)`。
- 维护窗口必须开始时间早于结束时间。
- `allowed_task_types_json` 必须是 JSON array。
- 默认池不能删除，且默认保持 `schedulable = 1`，但允许维护窗口。

### 7.2 资源快照存储

第一版不新增独立物化表，优先从节点、加速器、最新指标、k3s runtime 汇总计算。

原因：

- 避免引入第二事实来源。
- 当前节点和加速器上报已经存在。
- 池资源摘要可在列表/详情查询时动态计算，必要时后续再缓存。

后续如果性能成为问题，再增加 `compute_pool_resource_snapshots` 物化表，按 Agent 上报周期或健康循环刷新。

## 8. API 设计

### 8.1 算力池列表/详情

`GET /api/v1/compute-pools`

响应每个池新增：

```json
{
  "schedulable": true,
  "maintenance_enabled": false,
  "maintenance_starts_at": null,
  "maintenance_ends_at": null,
  "allowed_task_types": ["llm_batch", "embedding_batch", "rerank_batch", "ocr_batch"],
  "default_queue_id": "cqueue_default",
  "default_queue_name": "默认队列",
  "admission_status": {
    "allowed": true,
    "reason_code": "",
    "message": "可调度"
  },
  "resource_model": {
    "cpu_milli": 16000,
    "memory_bytes": 68719476736,
    "gpu_count": 1,
    "gpu_memory_bytes": 25769803776,
    "npu_count": 0,
    "accelerators": []
  }
}
```

### 8.2 创建/更新算力池

`POST /api/v1/compute-pools`
`PUT /api/v1/compute-pools/{id}`

请求新增：

```json
{
  "name": "GPU 推理池",
  "pool_type": "gpu",
  "schedulable": true,
  "maintenance_enabled": false,
  "maintenance_starts_at": null,
  "maintenance_ends_at": null,
  "allowed_task_types": ["llm_batch", "embedding_batch"],
  "default_queue_id": "cqueue_default",
  "resource_mapping": {
    "gpu_runtime_resource_name": "nvidia.com/gpu",
    "npu_runtime_resource_name": ""
  }
}
```

### 8.3 任务/服务提交校验

任务：

- `POST /api/v1/compute-tasks/validate`
- `POST /api/v1/compute-tasks`

服务：

- `POST /api/v1/services/deploy/validate`
- `POST /api/v1/services`

校验结果新增：

```json
{
  "feasible": false,
  "reason": "POOL_IN_MAINTENANCE",
  "pool_admission": {
    "allowed": false,
    "reason_code": "POOL_IN_MAINTENANCE",
    "message": "算力池处于维护窗口，维护结束后可提交",
    "maintenance_ends_at": "2026-06-08T22:00:00+08:00"
  }
}
```

## 9. 后端设计

### 9.1 服务边界

新增或扩展 `internal/server/compute` 中的领域能力：

- `PoolAdmissionPolicy`
- `PoolAdmissionResult`
- `EvaluatePoolAdmission`
- `BuildPoolResourceModel`
- `ValidatePoolAdmissionForTask`
- `ValidatePoolAdmissionForService`

职责划分：

- HTTP handler 只负责解析请求和返回响应。
- compute service 负责准入规则、默认队列、资源模型、错误码。
- db/sqlc 只负责读写字段。
- k3s/runtime adapter 只负责提供原始 runtime 资源，不判断产品规则。

### 9.2 校验流程

任务提交：

```text
读取任务模板
  -> 解析 task_type/resource_request
  -> 解析 pool_id 或根据 node_id 反查池
  -> EvaluatePoolAdmission(pool, task_type, now)
  -> 未指定 queue_id 时使用 pool.default_queue_id
  -> 校验队列状态和活跃任务限制
  -> BuildPoolResourceModel(pool.nodes)
  -> 校验资源请求
  -> 创建任务和资源预留
```

服务部署：

```text
读取服务模板
  -> 解析 recommended_device/resource_request
  -> 解析 pool_id 或 node_id
  -> EvaluatePoolAdmission(pool, template_type, now)
  -> BuildPoolResourceModel(pool.nodes)
  -> 校验候选节点
  -> 创建服务部署任务
```

## 10. 前端设计

### 10.1 算力池化列表

新增列：

- 准入状态
- 默认队列
- 允许任务类型
- 维护窗口
- 资源映射状态

列表状态颜色：

- 绿色：可调度
- 黄色：维护中或存在 warning
- 红色：不可调度或禁用
- 灰色：资源未知

### 10.2 算力池详情

新增两个区域：

1. 准入规则
   - 是否可调度
   - 维护窗口
   - 允许任务类型
   - 默认队列
   - 当前拦截原因

2. 异构资源映射
   - 标准资源摘要
   - GPU/NPU 设备列表
   - runtime resource name
   - 原始上报摘要

### 10.3 创建/编辑算力池

表单改为分区：

- 基本信息
- 节点范围
- 准入规则
- 资源映射

交互：

- 允许任务类型默认为全部。
- 默认队列默认为系统默认队列。
- 维护窗口启用后才显示开始/结束时间。
- 时间使用本地时区展示，API 使用 RFC3339。

### 10.4 任务与服务选择池

下拉展示：

- 池名称
- 类型
- 在线/可调度节点数
- GPU/NPU 数量
- 准入状态
- 禁用原因

选中后仅显示名称和核心资源摘要，避免选中态过长。

## 11. 错误处理

后端统一错误码：

| 错误码 | HTTP | 说明 |
|---|---:|---|
| `POOL_NOT_FOUND` | 404 | 池不存在 |
| `POOL_DISABLED` | 409 | 池已禁用 |
| `POOL_NOT_SCHEDULABLE` | 409 | 池关闭调度 |
| `POOL_IN_MAINTENANCE` | 409 | 池处于维护窗口 |
| `TASK_TYPE_NOT_ALLOWED` | 409 | 任务类型不允许 |
| `DEFAULT_QUEUE_UNAVAILABLE` | 409 | 默认队列不可用 |
| `INVALID_MAINTENANCE_WINDOW` | 400 | 维护窗口配置非法 |
| `INVALID_RESOURCE_MAPPING` | 400 | 资源映射配置非法 |
| `INSUFFICIENT_RESOURCE` | 409 | 资源不足 |

原则：

- 不吞掉底层错误。
- 不把不可调度池静默过滤成“无候选节点”。
- 前端必须展示结构化原因，不只显示通用失败。

## 12. 兼容与迁移

迁移默认值：

- 现有所有算力池：`schedulable = 1`
- `maintenance_enabled = 0`
- `allowed_task_types_json = []`
- `default_queue_id = cqueue_default`
- `admission_rules_json = {}`
- `resource_mapping_json = {}`

兼容策略：

- 现有任务和服务不回溯拦截，只影响新建/新部署。
- 已运行任务不因池进入维护窗口自动停止。
- 已部署服务不因池不可调度自动删除或停止。
- 维护窗口只拦截新提交，后续可增加“维护期是否允许重启/扩容”的细分规则。

## 13. 测试与验收

后端测试：

- 创建/更新算力池时校验维护窗口。
- 不可调度池拦截任务创建。
- 维护窗口内拦截任务创建。
- 任务类型不允许时拦截。
- 未指定队列时使用池默认队列。
- 默认队列暂停时拦截。
- 资源模型能从 CPU/GPU/NPU 节点归一生成。
- API 直接绕过前端提交仍被后端拦截。

前端测试：

- 算力池列表展示准入状态、默认队列、允许任务类型。
- 算力池详情展示准入规则和资源映射。
- 创建/编辑表单支持维护窗口和任务类型选择。
- 任务创建池下拉禁用不可用池并展示原因。
- 服务部署池下拉禁用不可用池并展示原因。

烟测：

1. 创建一个 GPU 池，允许 `llm_batch`，默认队列为默认队列。
2. 提交 `llm_batch` 成功进入默认队列。
3. 提交 `ocr_batch` 被 `TASK_TYPE_NOT_ALLOWED` 拦截。
4. 打开维护窗口后，所有新任务被 `POOL_IN_MAINTENANCE` 拦截。
5. 关闭维护窗口后恢复提交。
6. 资源拓扑中池颜色随准入状态变化。

## 14. 实施拆分建议

阶段 1：数据模型与后端准入核心

- goose migration
- sqlc queries
- compute pool request/response 扩展
- `EvaluatePoolAdmission`
- 任务创建和服务部署校验接入

阶段 2：前端页面与选择器

- 算力池列表/详情/编辑表单
- 任务创建池选择器
- 服务部署池选择器
- 错误原因展示

阶段 3：资源模型与拓扑增强

- `BuildPoolResourceModel`
- 池资源摘要展示
- 拓扑颜色与边状态
- 资源模型测试

## 15. 风险与处理

| 风险 | 处理 |
|---|---|
| 池规则和队列规则重复 | 池只负责准入，队列负责排队和并发限制 |
| 资源模型成为第二事实来源 | 第一版动态汇总，不做物化表 |
| 维护窗口影响已运行任务 | 第一版只拦截新提交，不影响运行中任务 |
| NPU runtime 差异大 | 第一版仅归一已知 NPU，未知资源只展示不严格调度 |
| 前端下拉信息过多 | 下拉展示完整状态，选中态只显示名称和核心摘要 |

## 16. 待后续扩展

- 池级优先级。
- 池级维护策略细分：允许重启、允许删除、禁止新建。
- 芯片性能画像和资源评分。
- 按模型类型/镜像类型自动推荐池。
- 资源模型物化表和历史趋势。
- 多租户或项目级池访问权限。
