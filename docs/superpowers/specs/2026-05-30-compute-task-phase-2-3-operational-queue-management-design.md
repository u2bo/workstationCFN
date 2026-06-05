# 算力任务 Phase 2.3：运维队列管理设计

日期：2026-05-30

## 1. 背景

当前平台已经完成算力任务的基础调度闭环：

- 任务创建后进入 `queued`；
- 后台调度循环根据优先级、入队时间、节点状态、资源预留和并发策略决定是否启动；
- `compute_task_reservations.status='active'` 是平台侧资源占用的唯一事实来源；
- 调度策略页已经具备全局并发、单节点并发、超时回收和孤儿预留清理等轻量治理能力；
- 算力池管理用于表达资源分组，节点管理用于表达设备与调度器状态，任务管理用于表达单个任务生命周期。

下一阶段不应引入 Kueue、Volcano 或复杂批处理平台，而应围绕 Workstation 现场交付和售后运维的真实问题补齐“队列可见、可控、可解释”的能力。

## 2. 产品定位

本阶段采用 **运维队列** 定位。

队列管理不是部门/租户队列，也不是硬件资源队列。第一版面向现场交付、售后和平台管理员，帮助他们回答：

1. 当前哪些任务正在排队？
2. 为什么任务还没有启动？
3. 哪个队列被暂停、被并发限制或被资源不足阻塞？
4. 能否临时暂停新任务启动？
5. 能否提高某个排队任务优先级？
6. 能否取消明显不需要继续等待的排队任务？
7. 当前队列占用了哪些节点和资源？

因此本阶段核心价值是 **可见、可控、可解释**，而不是复杂公平调度或多租户资源治理。

## 3. 目标

1. 新增队列管理页面，集中展示队列状态、排队情况、运行情况和等待原因。
2. 新增默认队列，所有未指定队列的任务归入默认队列。
3. 支持队列暂停和恢复。暂停后不再启动新任务，已运行任务不受影响。
4. 支持队列级最大 active 任务数，作为全局/节点并发策略之外的运维阀门。
5. 支持队列详情查看排队任务、运行任务、失败任务和资源预留汇总。
6. 支持在任务创建时选择队列；未选择时使用默认队列。
7. 支持运维人员调整排队任务优先级。
8. 支持运维人员取消排队任务。
9. 调度结果中记录队列相关阻塞原因，让任务详情和队列详情可解释。
10. 自动化测试覆盖队列暂停、队列并发、默认队列、优先级调整和取消排队任务。

## 4. 非目标

本阶段明确不做：

1. 多租户、部门、项目空间和组织隔离。
2. 用户级、项目级或队列级配额计费。
3. 抢占式调度。
4. 公平队列、加权轮询和复杂 SLA。
5. DAG、workflow 或批量任务编排。
6. GPU 显存切片、MIG 和 NPU 拓扑级队列。
7. 将算力池和队列合并成同一个概念。
8. 引入 Kueue、Volcano、Argo Workflows 等外部调度系统。

## 5. 信息架构

新增一级菜单：

```text
队列管理
```

推荐最终菜单顺序：

```text
总览
算力池管理
队列管理
节点管理
调度策略
服务管理
任务管理
运维管理
系统管理
```

队列管理包含两个主要页面：

```text
队列列表
队列详情
```

任务创建页增加队列选择字段。任务详情页展示所属队列与队列调度原因。

## 6. 核心概念

### 6.1 队列

队列是运维管理任务启动节奏的单元。

第一版队列具备：

- 名称；
- 描述；
- 状态：`active` / `paused`；
- 队列优先级；
- 队列最大 active 任务数；
- 可选绑定算力池；
- 排队、运行、失败、完成等统计；
- 资源预留汇总。

### 6.2 默认队列

系统必须内置默认队列：

```text
default / 默认队列
```

规则：

- 迁移或启动时确保默认队列存在；
- 旧任务没有 `queue_id` 时展示为默认队列；
- 新任务未选择队列时写入默认队列；
- 默认队列不允许删除；
- 默认队列允许编辑描述、最大并发和状态，但不建议允许改名。

### 6.3 Active 任务

队列级 active 任务沿用当前平台定义：

```text
scheduling
pulling
running
```

只有 active 任务占用队列并发槽位。`queued` 不占用 active 槽位，终态任务不占用 active 槽位。

### 6.4 队列暂停

队列暂停的含义：

- 不再从该队列启动新的 `queued` 任务；
- 已处于 `scheduling` / `pulling` / `running` 的任务继续执行；
- 暂停不是取消，也不释放正在运行任务的资源预留；
- 队列内任务保持 `queued`，调度结果记录 `QUEUE_PAUSED`。

## 7. 数据模型

### 7.1 新增表：compute_queues

```sql
CREATE TABLE compute_queues (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  priority INTEGER NOT NULL DEFAULT 50,
  max_active_tasks INTEGER NOT NULL DEFAULT 0,
  compute_pool_id TEXT,
  is_default INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
```

字段说明：

| 字段 | 说明 |
|---|---|
| `id` | 队列 ID |
| `name` | 队列名称 |
| `description` | 队列说明 |
| `status` | `active` / `paused` |
| `priority` | 队列优先级，数值越大越先被扫描 |
| `max_active_tasks` | 队列 active 上限，0 表示不单独限制 |
| `compute_pool_id` | 可选绑定算力池 |
| `is_default` | 是否默认队列 |
| `created_at` | Unix 毫秒 |
| `updated_at` | Unix 毫秒 |

约束：

- `status` 只能是 `active` 或 `paused`；
- `priority` 建议范围为 1-100；
- `max_active_tasks >= 0`；
- 同一时间只能有一个 `is_default=1` 的队列；
- 默认队列必须存在。

### 7.2 扩展表：compute_tasks

新增字段：

```sql
queue_id TEXT
```

规则：

- 新任务必须写入 `queue_id`；
- 旧数据迁移时回填默认队列；
- 删除非默认队列前必须处理队列内非终态任务；
- 队列删除第一版建议只允许删除空队列，避免任务历史丢失归属。

## 8. 调度规则

调度循环在现有规则前增加队列维度：

1. 读取 `active` 队列；
2. 按 `queue.priority DESC, queue.updated_at ASC` 扫描队列；
3. 队列内按 `task.priority DESC, task.queued_at ASC` 获取 `queued` 任务；
4. 若队列状态为 `paused`，任务保持 `queued`，记录 `QUEUE_PAUSED`；
5. 若队列 active 数达到 `max_active_tasks`，任务保持 `queued`，记录 `QUEUE_CONCURRENCY_LIMIT`；
6. 继续执行现有全局 active、单节点 active、节点状态、k3s 状态和资源预留检查；
7. 满足条件后创建 active reservation、创建 run 并提交 runner。

调度条件顺序：

```text
队列状态
队列并发
全局并发
节点并发
节点可调度状态
k3s Ready
算力池约束
设备类型
资源预留
runner submit
```

资源不足仍保持 `queued`，不得标记为失败。

### 8.1 绑定算力池

队列可以选择绑定算力池。

规则：

- 队列未绑定算力池时，沿用任务自身选择的算力池或全局候选节点；
- 队列绑定算力池时，任务只能在该算力池内调度；
- 如果任务显式选择了不同算力池，创建或预检时应返回校验错误，避免两个事实来源冲突；
- 如果队列绑定算力池不可用，任务保持 `queued` 或进入 `blocked` 取决于具体原因：
  - 算力池存在但资源不足：`queued`；
  - 算力池不存在、被删除或无任何可用节点：`blocked`。

## 9. API 设计

新增接口：

```text
GET    /api/v1/compute-queues
POST   /api/v1/compute-queues
GET    /api/v1/compute-queues/{id}
PUT    /api/v1/compute-queues/{id}
DELETE /api/v1/compute-queues/{id}
POST   /api/v1/compute-queues/{id}/pause
POST   /api/v1/compute-queues/{id}/resume
GET    /api/v1/compute-queues/{id}/tasks
GET    /api/v1/compute-queues/{id}/reservations
POST   /api/v1/compute-tasks/{id}/priority
POST   /api/v1/compute-tasks/{id}/cancel
```

说明：

- `GET /compute-queues` 返回队列列表、统计和资源摘要；
- `GET /compute-queues/{id}` 返回队列详情、等待原因统计和调度摘要；
- `GET /compute-queues/{id}/tasks` 支持按状态分页查询；
- `GET /compute-queues/{id}/reservations` 返回 active reservation 汇总和占用任务；
- `POST /compute-tasks/{id}/priority` 只允许调整非终态任务，第一版重点支持 `queued`；
- `POST /compute-tasks/{id}/cancel` 复用现有任务取消语义。

任务创建接口扩展：

```json
{
  "queue_id": "queue_default"
}
```

未传 `queue_id` 时使用默认队列。

## 10. 权限设计

新增权限：

| 权限 | 说明 |
|---|---|
| `queues:view` | 查看队列列表和详情 |
| `queues:create` | 创建队列 |
| `queues:update` | 编辑队列 |
| `queues:delete` | 删除队列 |
| `queues:pause` | 暂停和恢复队列 |
| `queues:operate_tasks` | 在队列视图中调整任务优先级、取消排队任务 |

内置角色建议：

| 角色 | 队列权限 |
|---|---|
| 管理员 | 全部 |
| 运维 | 查看、编辑、暂停/恢复、操作任务 |
| 只读 | 查看 |

## 11. 页面设计

### 11.1 队列列表

展示字段：

- 队列名称；
- 状态；
- 优先级；
- 最大 active 数；
- 排队任务数；
- active 任务数；
- 失败任务数；
- 绑定算力池；
- 已预留 CPU / 内存 / GPU / NPU；
- 最近调度时间；
- 操作：查看、编辑、暂停、恢复、删除。

交互规则：

- 默认队列不显示删除；
- 暂停状态显示恢复；
- active 状态显示暂停；
- 删除前校验队列是否为空；
- 列多时沿用当前平台表格规范：横向滚动、操作列固定、文本溢出省略并提供 tooltip。

### 11.2 队列详情

详情顶部：

- 队列名称；
- 状态；
- 优先级；
- 最大 active 数；
- 绑定算力池；
- 最近调度时间。

统计卡片：

- 排队任务数；
- active 任务数；
- 成功任务数；
- 失败任务数；
- 当前资源预留汇总；
- 等待原因 Top N。

任务区：

- 排队任务；
- active 任务；
- 最近失败任务；
- 最近完成任务。

排队任务操作：

- 调整优先级；
- 取消任务；
- 查看详情。

active 任务操作：

- 查看详情；
- 取消任务。

### 11.3 创建任务

在基础信息或参数步骤增加：

```text
所属队列
```

规则：

- 默认选择默认队列；
- 下拉中展示队列名称、状态、active 数、最大 active 数、绑定算力池；
- 暂停队列可以选择，但需要提示“该队列已暂停，任务会进入排队等待”；
- 如果队列绑定算力池，后续节点/算力池选择应与队列约束一致。

### 11.4 任务详情

展示：

- 所属队列；
- 队列状态；
- 队列并发占用；
- 队列阻塞原因；
- 最近一次队列调度决策。

`schedule_result_json` 增加：

```json
{
  "queue": {
    "queue_id": "queue_default",
    "queue_name": "默认队列",
    "status": "active",
    "active_count": 1,
    "active_limit": 3,
    "blocked_by": ""
  }
}
```

## 12. 错误码

新增错误码：

| 错误码 | 状态 | 说明 |
|---|---|---|
| `QUEUE_PAUSED` | `queued` | 队列已暂停，不启动新任务 |
| `QUEUE_CONCURRENCY_LIMIT` | `queued` | 队列 active 数达到上限 |
| `QUEUE_NOT_FOUND` | `blocked` 或创建失败 | 队列不存在 |
| `QUEUE_POOL_CONFLICT` | 创建失败 | 任务选择的算力池与队列绑定算力池冲突 |
| `QUEUE_EMPTY_REQUIRED` | 删除失败 | 删除队列前需要清空任务 |

## 13. 边界与异常处理

1. 队列暂停不影响已运行任务。
2. 队列恢复后，下一轮调度循环自动继续扫描。
3. 队列并发不足不是失败，任务保持 `queued`。
4. 调整优先级只影响后续调度顺序，不中断已运行任务。
5. 取消排队任务不调用 runner。
6. 取消 active 任务沿用现有 runner cancel 和 reservation release 逻辑。
7. 删除队列不删除历史任务。第一版只允许删除空队列。
8. 默认队列不可删除。
9. 数据库错误和 runner 错误必须暴露到日志和 API，不做静默兜底。

## 14. 验收标准

### 后端验收

1. 系统初始化后默认队列存在。
2. 创建任务未传 `queue_id` 时自动归入默认队列。
3. 创建任务传入有效 `queue_id` 时归入指定队列。
4. 暂停队列后，该队列新任务保持 `queued`，调度结果包含 `QUEUE_PAUSED`。
5. 恢复队列后，下一轮调度可以启动符合条件的任务。
6. 队列 `max_active_tasks=1` 时，同队列第二个任务保持 `queued`，原因是 `QUEUE_CONCURRENCY_LIMIT`。
7. 调整排队任务优先级后，队列内排序变化符合 `priority DESC, queued_at ASC`。
8. 取消排队任务后状态为 `canceled`，且不调用 runner。
9. 删除默认队列失败。
10. 删除非空队列失败。
11. 队列绑定算力池后，任务调度候选节点限制在该算力池内。

### 前端验收

1. 菜单出现“队列管理”。
2. 队列列表展示状态、优先级、并发、任务统计、算力池和资源预留摘要。
3. 队列详情展示排队任务、active 任务、失败任务、资源占用和等待原因。
4. 队列列表支持暂停、恢复、编辑和删除。
5. 默认队列不允许删除。
6. 创建任务可以选择所属队列，默认选中默认队列。
7. 队列详情可调整排队任务优先级。
8. 队列详情可取消排队任务。
9. 任务详情展示所属队列和队列调度原因。
10. 表格样式符合当前平台最终风格：直角、固定操作列、横向滚动、文本超长省略。

### 验证命令

```powershell
npm run go:fmt
npm run go:test
npm test
npm run frontend:typecheck
npm run frontend:build
```

## 15. 实施顺序建议

1. 新增 `compute_queues` 迁移，回填默认队列和 `compute_tasks.queue_id`。
2. 新增 sqlc 查询：队列 CRUD、队列统计、队列任务、队列预留。
3. 后端启动时确保默认队列存在。
4. 扩展任务创建 API，支持 `queue_id`。
5. 调度循环接入队列状态和队列并发限制。
6. 新增队列 API 和权限。
7. 前端新增队列管理页面。
8. 创建任务页增加队列选择。
9. 任务详情增加队列调度信息。
10. 补充后端和前端测试。
11. 执行 L1 本机模拟验收；真实 Linux worker 可用后再执行 L2 闭环验收。

## 16. 后续扩展

Phase 3 可以考虑：

- 业务队列和部门/项目维度；
- 队列配额；
- 队列权重轮询；
- 公平调度；
- 抢占；
- 队列 SLA 和等待时间预测；
- 与 Kueue / Volcano 的可选适配。
