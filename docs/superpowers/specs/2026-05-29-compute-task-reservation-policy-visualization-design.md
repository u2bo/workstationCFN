# 算力任务 Phase 2.2：资源预留与调度策略可视化设计

日期：2026-05-29

## 1. 背景

Phase 2 已完成轻量队列与资源预留内核：任务创建后进入 `queued`，调度循环在启动任务前创建 `compute_task_reservations`，并在任务成功、失败、取消、超时或孤儿预留回收时释放资源。Phase 2.1 已补充全局并发、单节点并发、超时治理和孤儿预留回收。

当前缺口不是调度内核完全缺失，而是产品层表达不足：

1. 用户不知道“资源预留”在哪里设置，因为创建任务页只暴露了资源请求字段，没有明确说明这是调度预留依据。
2. 用户不能在页面上调整调度策略，只能看到任务总览里的部分配置摘要。
3. 节点详情没有展示当前被哪些任务占用资源，售后或交付人员难以判断节点为什么不能继续跑任务。
4. 任务详情虽然已有预留记录，但调度决策、阻塞原因和释放原因还不够集中、可解释。

本阶段目标是把已有调度内核产品化，做成一个“轻量策略中心 + 可解释预留视图”，而不是引入复杂调度系统。

## 2. 目标

本阶段交付以下能力：

1. 创建任务时明确展示“资源申请/预留设置”，让用户知道 CPU、内存、GPU、NPU 请求会影响调度和预留。
2. 增加“调度策略”设置能力，支持在控制台调整轻量调度参数。
3. 在任务详情中集中展示调度决策、资源预留、等待原因和释放原因。
4. 在节点详情中展示当前资源预留占用和占用该节点的任务列表。
5. 在任务总览中展示策略生效状态、全局 active 任务、资源预留汇总和等待原因统计。
6. 所有状态均来自已有调度事实源：`compute_tasks`、`compute_task_runs`、`compute_task_reservations`、`schedule_result_json`，避免新增第二套状态来源。

## 3. 非目标

本阶段明确不做：

1. 不做抢占式调度。
2. 不做动态迁移。
3. 不做多租户资源池和项目级 quota。
4. 不做复杂公平队列。
5. 不做 DAG / workflow 编排。
6. 不引入 Kueue、Volcano、Argo Workflows。
7. 不做 GPU MIG、显存切片或 NPU 卡级拓扑管理。

## 4. 产品信息架构

新增页面：

- `任务管理 / 调度策略`

增强页面：

- `任务管理 / 创建任务`
- `任务管理 / 任务总览`
- `任务管理 / 任务详情`
- `节点管理 / 节点详情`

建议导航结构：

```text
任务管理
  - 任务总览
  - 任务列表
  - 创建任务
  - 调度策略
```

## 5. 页面设计

### 5.1 创建任务：资源申请/预留设置

把当前“参数资源”步骤改名为“参数与资源申请”。

字段保留并明确含义：

| 字段 | 说明 |
|---|---|
| 目标节点 | 可选。不选时由调度器自动选择 worker 节点 |
| 优先级 | 1-100，数值越高越先调度 |
| 设备类型 | CPU / GPU / NPU |
| CPU 核数 | 转换为 `cpu_milli` 存储和调度 |
| 内存 GB | 转换为 `memory_bytes` 存储和调度 |
| GPU 数量 | 离散资源，影响 GPU 预留 |
| NPU 数量 | 离散资源，影响 NPU 预留 |

页面需要增加说明性弱提示：

```text
资源申请会在任务启动前转为资源预留。资源不足时任务保持排队，不会直接失败。
```

预检结果升级为“候选节点调度解释表”，列包含：

- 节点名称
- IP
- 节点状态
- 调度状态
- k3s 状态
- 总资源
- 已预留
- 本次申请
- 预估剩余
- 可调度
- 原因

### 5.2 任务详情：调度与预留

任务详情顶部增加“调度与预留”信息块：

| 字段 | 说明 |
|---|---|
| 当前状态 | `queued` / `scheduling` / `pulling` / `running` / terminal |
| 当前节点 | 任务选中的节点 |
| 调度原因 | 最近一次调度结果或等待原因 |
| 并发限制 | 全局 active / 上限，节点 active / 上限 |
| 资源申请 | CPU / 内存 / GPU / NPU |
| 当前预留 | active reservation 摘要 |
| 预留时间 | active 或历史 reservation 的 `reserved_at` |
| 释放时间 | released reservation 的 `released_at` |
| 释放原因 | succeeded / failed / canceled / timeout / orphan released |

原有 `资源预留` tab 保留，改为历史明细表，展示每次预留记录。

调度检查明细从 `schedule_result_json` 中解析展示：

- `schedule`：候选节点选择结果
- `resources`：资源容量、已预留、本次申请、是否容量未知
- `governance`：并发上限、当前 active 数、阻塞原因

### 5.3 节点详情：资源预留视图

节点详情新增“资源预留”卡片，展示该节点当前 active reservation 汇总：

- 当前运行/调度中任务数
- 预留 CPU
- 预留内存
- 预留 GPU
- 预留 NPU
- 预估剩余内存
- 预估剩余 GPU / NPU

新增“占用任务”表：

- 任务名称
- 任务状态
- 优先级
- 预留资源
- 预留时间
- 当前步骤
- 操作：查看任务

该表只展示 active reservation 对应任务。历史释放记录仍在任务详情看。

### 5.4 任务总览：策略与等待原因

任务总览保留当前统计，并补充 3 个区域：

1. 策略摘要：
   - 全局最大 active 任务数
   - 单节点最大 active 任务数
   - 调度超时
   - 运行超时
   - 孤儿预留清理时间

2. 队列等待原因：
   - 资源不足
   - 全局并发限制
   - 节点并发限制
   - 无可用节点
   - k3s 未就绪

3. 资源预留汇总：
   - 已预留 CPU / 内存 / GPU / NPU
   - active reservation 数
   - 最近释放 reservation 数

### 5.5 调度策略设置页

页面分为四组。

#### 并发策略

| 字段 | 默认值 | 说明 |
|---|---:|---|
| 全局最大运行任务数 | 3 | 限制全平台 active 任务数 |
| 单节点最大运行任务数 | 1 | 限制单节点 active 任务数 |

#### 队列策略

| 字段 | 默认值 | 说明 |
|---|---|---|
| 排序方式 | priority DESC, queued_at ASC | 只读，MVP 固定 |
| 允许手动指定节点 | true | MVP 默认开启 |
| 指定节点不可用时 | 保持排队/阻塞 | 不自动改派，避免用户误解 |

#### 资源预留策略

| 字段 | 默认值 | 说明 |
|---|---:|---|
| 预留时机 | 启动前 | 只读，任务进入 `scheduling` 前创建 active reservation |
| 资源不足处理 | 保持排队 | 只读，资源不足不是失败 |
| 孤儿预留清理时间 | 300 秒 | active reservation 异常残留后的清理宽限 |

#### 超时策略

| 字段 | 默认值 | 说明 |
|---|---:|---|
| 排队超时 | 0 秒 | 0 表示关闭，只记录长期排队状态 |
| 调度超时 | 900 秒 | `scheduling` 超时后失败并释放预留 |
| 运行超时 | 0 秒 | 0 表示关闭 |

保存策略后立即影响后续调度循环，不回溯修改历史任务。

## 6. 数据模型与 API

### 6.1 调度策略持久化

新增通用设置表，作为后续系统设置的统一事实源：

```sql
CREATE TABLE platform_settings (
  key TEXT PRIMARY KEY,
  value_json TEXT NOT NULL,
  updated_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
```

第一条设置：

```text
key = compute_scheduler_policy
```

`value_json`：

```json
{
  "max_active_tasks": 3,
  "max_active_tasks_per_node": 1,
  "queued_timeout_seconds": 0,
  "scheduling_timeout_seconds": 900,
  "running_timeout_seconds": 0,
  "orphan_reservation_grace_seconds": 300,
  "manual_node_selection_enabled": true,
  "manual_node_unavailable_policy": "keep_waiting"
}
```

后端 `computeSchedulerConfig()` 的读取顺序：

1. 测试或启动注入的 `app.computeScheduler`，用于测试覆盖；
2. `platform_settings.compute_scheduler_policy`；
3. `defaultComputeSchedulerConfig()`。

这样不会破坏现有测试注入能力，也不会形成多个事实源。

### 6.2 API

新增：

```text
GET  /api/v1/compute-scheduler/policy
PUT  /api/v1/compute-scheduler/policy
GET  /api/v1/compute-scheduler/reservations
GET  /api/v1/nodes/{id}/compute-reservations
```

`GET /api/v1/compute-scheduler/policy` 返回：

```json
{
  "policy": {},
  "defaults": {},
  "effective_policy": {},
  "updated_at": "RFC3339"
}
```

`PUT /api/v1/compute-scheduler/policy` 只允许管理员或具备调度策略管理权限的用户调用。

`GET /api/v1/compute-scheduler/reservations` 用于全局 active reservation 列表和总览汇总。

`GET /api/v1/nodes/{id}/compute-reservations` 用于节点详情资源预留视图。

### 6.3 权限

新增权限：

- `tasks:scheduler:view`
- `tasks:scheduler:update`
- `tasks:reservations:view`

内置角色建议：

- 管理员：全部拥有
- 运维：可查看、可更新策略
- 只读：仅可查看策略和预留

## 7. 调度规则

MVP 调度顺序保持简单：

1. 排除 control-plane。
2. 排除离线节点。
3. 排除被隔离或禁用调度的节点。
4. 排除 k3s 未 Ready 节点。
5. 匹配设备类型。
6. 检查全局并发限制。
7. 检查单节点并发限制。
8. 检查 active reservation 后的资源余量。
9. 按优先级和提交时间启动任务。

资源不足时任务保持 `queued`，写入 `error_code=INSUFFICIENT_RESOURCES` 和可解释调度结果。没有可行节点时才进入 `blocked`。

## 8. 错误处理

| 场景 | 行为 |
|---|---|
| 策略参数非法 | PUT 返回 400，不保存 |
| 策略不存在 | 使用默认策略并在 GET 中返回 defaults |
| 资源不足 | 任务保持 `queued` |
| 并发限制 | 任务保持 `queued` |
| 调度超时 | 任务进入 `failed` 并释放 reservation |
| 运行超时 | 任务进入 `failed` 并释放 reservation |
| 孤儿预留 | 后台巡检释放，reason 为 `ORPHAN_RESERVATION_RELEASED` |

不得吞掉数据库错误或 runner 错误。页面应展示真实错误原因，而不是静默显示“暂无数据”。

## 9. 验收标准

### 后端验收

1. 可以通过 API 读取默认调度策略。
2. 管理员可以更新策略，更新后后续调度循环使用新策略。
3. 非授权用户不能更新策略。
4. 全局并发上限改为 1 后，第二个 active 候选任务继续排队并显示 `CONCURRENCY_LIMIT`。
5. 单节点并发上限改为 1 后，同节点第二个任务继续排队并显示 `NODE_CONCURRENCY_LIMIT`。
6. 节点预留接口返回 active reservation 汇总和任务列表。
7. 全局预留接口返回 active reservation 列表和汇总。

### 前端验收

1. 创建任务页明确展示“资源申请/预留设置”。
2. 预检候选节点表能展示总资源、已预留、本次申请、预估剩余和不可调度原因。
3. 任务详情展示调度与预留信息块。
4. 节点详情展示资源预留卡片和占用任务表。
5. 调度策略页能读取、编辑、保存策略。
6. 任务总览能展示策略摘要和等待原因统计。

### 验证命令

```powershell
npm run go:fmt
npm run go:test
npm test
npm run frontend:typecheck
npm run frontend:build
```

## 10. 实施顺序建议

1. 后端新增 `platform_settings` 迁移和 sqlc 查询。
2. 后端新增调度策略读取、校验、保存 API。
3. 将 `computeSchedulerConfig()` 接入持久化策略。
4. 后端新增全局和节点维度 reservation 查询 API。
5. 前端新增调度策略页面和 API client。
6. 前端增强创建任务预检表。
7. 前端增强任务详情和节点详情预留视图。
8. 前端增强任务总览等待原因统计。

## 11. 后续扩展

Phase 3 可考虑：

- 多队列和队列权重；
- 用户/项目 quota；
- Kueue / Volcano 适配；
- GPU 显存预留；
- NPU 拓扑和厂商级资源名；
- 任务 ETA 和历史耗时统计。
