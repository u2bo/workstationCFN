# 算力任务 Phase 2.1：队列治理、并发配额与超时回收设计

日期：2026-05-28

## 1. 背景

Phase 2 已经把算力任务从“创建即提交”升级为“创建入队，由后台调度循环基于资源预留启动任务”。当前系统已经具备：

- `compute_tasks` 任务主表；
- `compute_task_runs` 运行记录；
- `compute_task_reservations` 资源预留表；
- `queued -> scheduling/pulling/running -> succeeded/failed/canceled` 状态流；
- 资源不足时保持 `queued`，错误码为 `INSUFFICIENT_RESOURCES`；
- `compute_task_reservations.status='active'` 作为资源占用的唯一事实来源。

Phase 2.1 的目标是在不引入 Kueue / Volcano 的前提下，补上试点版需要的轻量队列治理能力：全局并发槽位、单节点并发槽位、超时回收、孤儿资源预留回收，以及可解释的调度原因。

## 2. 目标

1. 增加全局 active 算力任务并发上限。
2. 增加单节点 active 算力任务并发上限。
3. 增加排队、调度、运行三个阶段的超时策略。
4. 增加孤儿 active reservation 回收，避免资源假占用。
5. 在任务详情中记录并展示调度治理结果，让用户知道任务为什么还在等。
6. 在任务总览中展示调度配置、active 任务数量和超时治理状态。
7. 通过自动化测试覆盖并发限制、超时回收、孤儿预留回收和资源不足边界。

## 3. 非目标

本阶段明确不做：

1. 抢占式调度。
2. 公平队列、用户级或项目级多租户配额。
3. DAG / workflow / 批量任务编排。
4. Kueue、Volcano、Argo Workflows 集成。
5. GPU MIG / NPU 卡级切分。
6. 真实 Linux worker 完整闭环验证。该项等现场 Linux worker 可用后执行。

## 4. 核心概念

### Active 任务

Active 任务定义为状态处于以下集合的任务：

- `scheduling`
- `pulling`
- `running`

Active 任务用于并发控制。终态任务和纯排队任务不占并发槽位。

### Active Reservation

`compute_task_reservations.status='active'` 仍然是资源占用的唯一事实来源。并发槽位只决定任务是否可以启动，不替代资源预留。

任务启动前必须同时满足：

1. 有可行节点；
2. 未超过全局 active 任务上限；
3. 未超过目标节点 active 任务上限；
4. 资源预留可用；
5. 未命中超时回收策略。

## 5. 默认调度配置

第一版先使用 Go 后端内置配置，后续再升级为系统设置或数据库持久化。

| 配置项 | 默认值 | 含义 |
|---|---:|---|
| `max_active_tasks` | 3 | 全局 active 任务上限 |
| `max_active_tasks_per_node` | 1 | 单节点 active 任务上限 |
| `queued_timeout_seconds` | 0 | 排队超时，0 表示不自动处理 |
| `scheduling_timeout_seconds` | 900 | 调度阶段超时，默认 15 分钟 |
| `running_timeout_seconds` | 0 | 运行超时，0 表示不自动取消 |
| `orphan_reservation_grace_seconds` | 300 | 孤儿预留宽限期，默认 5 分钟 |

## 6. 状态与错误码

| 错误码 | 状态 | 含义 |
|---|---|---|
| `CONCURRENCY_LIMIT` | `queued` | 全局 active 任务数量达到上限 |
| `NODE_CONCURRENCY_LIMIT` | `queued` | 目标节点 active 任务数量达到上限 |
| `QUEUED_TIMEOUT` | `queued` | 排队超过阈值，默认不启用 |
| `SCHEDULING_TIMEOUT` | `failed` | 已预留资源但调度阶段超时 |
| `RUNNING_TIMEOUT` | `failed` | 运行阶段超过阈值，被取消并释放资源 |
| `ORPHAN_RESERVATION_RELEASED` | reservation reason | active 预留被巡检识别为孤儿并释放 |

资源不足仍然保持 `queued`，错误码为 `INSUFFICIENT_RESOURCES`，不应被误判为失败。

## 7. 调度循环

健康巡检循环顺序调整为：

1. 刷新服务状态；
2. 刷新运行中算力任务；
3. 执行算力任务超时巡检；
4. 释放终态任务 active reservation；
5. 回收孤儿 active reservation；
6. 调度 queued 任务。

调度单个 queued 任务时：

1. 重新执行调度预检；
2. 无可行节点时进入 `blocked`，错误码 `NO_FEASIBLE_NODE`；
3. 全局 active 任务达到上限时保持 `queued`，错误码 `CONCURRENCY_LIMIT`；
4. 目标节点 active 任务达到上限时保持 `queued`，错误码 `NODE_CONCURRENCY_LIMIT`；
5. 资源不足时保持 `queued`，错误码 `INSUFFICIENT_RESOURCES`；
6. 条件满足时创建 active reservation 和 run，再提交 runner。

## 8. 超时回收策略

### 排队超时

`queued_timeout_seconds=0` 时不启用。启用后任务仍保持 `queued`，写入 `error_code=QUEUED_TIMEOUT` 和事件，供后续告警中心消费。

### 调度超时

适用于 `status='scheduling'` 且 `scheduled_at` / `started_at` / `updated_at` 超过阈值的任务。

处理方式：

1. 存在 `external_job_id` 时调用 runner cancel；
2. 释放 active reservation；
3. 将任务置为 `failed`；
4. 写入 `error_code=SCHEDULING_TIMEOUT`；
5. 记录事件和日志。

### 运行超时

适用于 `status IN ('pulling','running')` 且 `started_at` / `updated_at` 超过阈值的任务。默认关闭。

处理方式：

1. 调用 runner cancel；
2. 释放 active reservation；
3. 将任务置为 `failed`；
4. 写入 `error_code=RUNNING_TIMEOUT`；
5. 记录事件和日志。

## 9. 孤儿预留回收

孤儿 active reservation 定义：

1. reservation 状态为 `active`；
2. 对应任务不存在、已删除、已终态，或任务不再处于 `scheduling/pulling/running`；
3. reservation 已超过宽限期。

回收时仅将 reservation 更新为：

- `status='released'`
- `reason='ORPHAN_RESERVATION_RELEASED'`
- `released_at=now`

该逻辑必须幂等，不制造假成功，不改变非终态任务结果。

## 10. API 与前端展示

任务 `schedule_result` 增加 `governance`：

```json
{
  "schedule": {},
  "resources": {},
  "governance": {
    "global_active_count": 1,
    "global_active_limit": 3,
    "node_active_count": 1,
    "node_active_limit": 1,
    "blocked_by": "NODE_CONCURRENCY_LIMIT"
  }
}
```

`/api/v1/compute-tasks/overview` 增加：

- `scheduler_config`
- `active_task_summary`
- `timeout_summary`

任务总览展示 active 数量 / 上限、节点并发上限、调度超时、运行超时。任务详情展示全局并发、节点并发和最近调度限制原因。

## 11. 验收标准

1. 全局并发上限为 1 时，第二个 active 任务保持 `queued`，原因是 `CONCURRENCY_LIMIT`。
2. 单节点并发上限为 1 时，同节点第二个任务保持 `queued`，原因是 `NODE_CONCURRENCY_LIMIT`。
3. 模拟 `scheduling` 超时后，runner cancel 被调用，任务失败，reservation 释放。
4. 模拟 `running` 超时后，runner cancel 被调用，任务失败，reservation 释放。
5. 孤儿 active reservation 被健康巡检释放，reason 为 `ORPHAN_RESERVATION_RELEASED`。
6. 资源不足任务仍保持 `queued`，不会被并发治理逻辑误置为 `failed`。
7. 前端总览和详情可解释并发限制、超时和资源预留状态。
