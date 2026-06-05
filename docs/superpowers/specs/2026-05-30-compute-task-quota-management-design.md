# 算力任务 Phase 2.4：额度管理设计

日期：2026-05-30

## 1. 背景

当前平台已经具备算力任务的轻量调度底座：

- 算力任务创建后进入 `queued`，由后台调度循环决定何时启动；
- `compute_task_reservations.status='active'` 是平台侧资源占用的唯一事实来源；
- 调度策略已支持全局 active 上限、节点 active 上限、超时回收和孤儿预留清理；
- 队列管理已支持默认队列、队列暂停/恢复、队列 active 上限、队列优先级和队列绑定算力池；
- 算力池管理已支持 worker 节点分组，并被任务调度和队列约束使用。

联想算力调度诉求中，下一层关键能力是“用户/项目级配额、公平性和调度阻断原因”。在当前 MVP/P1 阶段，不应过早引入完整多租户、项目空间、计费或成熟批调度系统。额度管理第一版应直接接在现有轻量队列和资源预留模型上，先解决一个具体问题：

> 同一用户提交过多算力任务或占用过多 GPU/NPU/CPU/内存时，平台能阻止继续启动，并解释任务为什么还在等待。

## 2. 产品定位

本阶段采用 **算力任务额度管理** 定位。

额度管理第一版只限制算力任务，不限制长期运行的服务实例。它不是计费系统，也不是多租户隔离系统，而是调度治理能力的一部分。

它面向平台管理员和交付/运维人员，帮助他们回答：

1. 某个用户当前占用了多少算力任务资源；
2. 某个用户最多能同时运行几个任务；
3. 某个用户最多能同时占用多少 GPU、NPU、CPU 和内存；
4. 某个用户在某个队列或算力池内是否已达到额度；
5. 某个任务为什么因为额度原因没有启动；
6. 如何调整用户额度，让任务继续调度。

## 3. 目标

1. 新增额度管理能力，支持按用户配置实时并发额度。
2. 支持三种额度作用范围：全局、队列、算力池。
3. 支持限制 active 任务数、queued 任务数、GPU 数、NPU 数、CPU 毫核和内存字节。
4. 调度循环在启动任务前检查用户额度。
5. 额度不足但未来可能释放时，任务保持 `queued`。
6. 单个任务请求超过额度上限时，任务进入 `blocked`。
7. `schedule_result_json` 记录额度检查结果、当前用量、额度上限和阻塞原因。
8. 新增额度管理页面，展示额度规则、当前用量、剩余额度和被额度阻塞的任务。
9. 任务详情展示额度检查结果。
10. 自动化测试覆盖额度创建、编辑、删除、调度阻断、阻断原因和边界场景。

## 4. 非目标

本阶段明确不做：

1. 不做服务实例额度。Ollama、OpenWebUI、Embedding/Rerank 服务部署仍走现有服务管理逻辑。
2. 不做项目空间、组织、部门或多租户隔离。
3. 不做角色级额度。
4. 不做 GPU 小时、CPU 小时、月度额度、余额扣减或内部结算。
5. 不做成本报表。
6. 不做抢占式回收。已运行任务不会因为额度变化被强制停止。
7. 不做公平调度、加权轮询和 SLA。
8. 不做 Kueue、Volcano、Slurm 适配。
9. 不做 GPU MIG、显存切片或 NPU 拓扑级额度。

这些能力可以作为 P2/P3 方向，但不进入当前额度管理第一版。

## 5. 核心概念

### 5.1 额度主体

第一版只支持用户主体：

```text
subject_type = user
subject_id = users.id
```

额度按任务创建人计算，即 `compute_tasks.created_by`。如果历史任务没有 `created_by`，调度检查时按“未知用户”处理，不匹配用户额度规则。

### 5.2 额度作用范围

支持三种 scope：

| scope | 含义 |
|---|---|
| `global` | 用户在整个平台内的算力任务额度 |
| `queue` | 用户在指定队列内的算力任务额度 |
| `pool` | 用户在指定算力池内的算力任务额度 |

作用范围规则：

- `global` 规则不绑定队列和算力池；
- `queue` 规则必须绑定 `queue_id`；
- `pool` 规则必须绑定 `pool_id`；
- 同一用户、同一 scope、同一目标对象最多一条启用规则；
- 多条规则同时命中时必须全部满足，不做“取最大值”或“覆盖继承”。

### 5.3 实时额度

第一版额度是实时并发额度，不是消耗型额度。

实时额度基于当前 active reservation 和当前 queued 任务动态计算：

```text
active usage = sum(active compute_task_reservations joined with compute_tasks.created_by)
queued usage = count(compute_tasks where status='queued' and created_by=user)
```

额度释放规则：

- 任务进入 `succeeded`、`failed`、`canceled` 后，active reservation 释放，实时占用下降；
- 删除任务不改变历史事实，但终态任务不再占用实时额度；
- 暂停队列不释放用户额度；
- 修改额度不抢占已运行任务，只影响后续调度和新任务创建/排队。

## 6. 额度指标

第一版支持以下指标：

| 字段 | 类型 | 含义 |
|---|---|---|
| `max_active_tasks` | INTEGER nullable | 最大 active 任务数，空表示不限制 |
| `max_queued_tasks` | INTEGER nullable | 最大 queued 任务数，空表示不限制 |
| `max_gpu_count` | INTEGER nullable | 最大 active GPU 占用数，空表示不限制 |
| `max_npu_count` | INTEGER nullable | 最大 active NPU 占用数，空表示不限制 |
| `max_cpu_milli` | INTEGER nullable | 最大 active CPU 毫核占用，空表示不限制 |
| `max_memory_bytes` | INTEGER nullable | 最大 active 内存占用，空表示不限制 |

规则：

- null 表示不限制；
- 0 表示不允许占用该类资源；
- 所有数值必须大于等于 0；
- CPU 使用毫核，1 核 = 1000；
- 内存使用 bytes，前端以 GiB/MiB 输入和展示。

## 7. 数据模型

### 7.1 新增表：compute_quota_policies

```sql
CREATE TABLE compute_quota_policies (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  subject_type TEXT NOT NULL,
  subject_id TEXT NOT NULL,
  scope_type TEXT NOT NULL,
  queue_id TEXT,
  pool_id TEXT,
  max_active_tasks INTEGER,
  max_queued_tasks INTEGER,
  max_gpu_count INTEGER,
  max_npu_count INTEGER,
  max_cpu_milli INTEGER,
  max_memory_bytes INTEGER,
  status TEXT NOT NULL DEFAULT 'active',
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  deleted_at INTEGER
);
```

字段说明：

| 字段 | 说明 |
|---|---|
| `id` | 额度规则 ID |
| `name` | 规则名称 |
| `description` | 规则说明 |
| `subject_type` | 第一版固定为 `user` |
| `subject_id` | 用户 ID |
| `scope_type` | `global` / `queue` / `pool` |
| `queue_id` | scope 为 `queue` 时必填 |
| `pool_id` | scope 为 `pool` 时必填 |
| `status` | `active` / `disabled` |
| `deleted_at` | 软删除时间 |

建议约束：

```sql
CHECK (subject_type IN ('user'));
CHECK (scope_type IN ('global', 'queue', 'pool'));
CHECK (status IN ('active', 'disabled'));
CHECK (max_active_tasks IS NULL OR max_active_tasks >= 0);
CHECK (max_queued_tasks IS NULL OR max_queued_tasks >= 0);
CHECK (max_gpu_count IS NULL OR max_gpu_count >= 0);
CHECK (max_npu_count IS NULL OR max_npu_count >= 0);
CHECK (max_cpu_milli IS NULL OR max_cpu_milli >= 0);
CHECK (max_memory_bytes IS NULL OR max_memory_bytes >= 0);
```

建议索引：

```sql
CREATE INDEX idx_compute_quota_policies_subject_scope
ON compute_quota_policies(subject_type, subject_id, scope_type, status, deleted_at);

CREATE UNIQUE INDEX idx_compute_quota_policies_unique_active_global
ON compute_quota_policies(subject_type, subject_id, scope_type)
WHERE scope_type = 'global' AND status = 'active' AND deleted_at IS NULL;

CREATE UNIQUE INDEX idx_compute_quota_policies_unique_active_queue
ON compute_quota_policies(subject_type, subject_id, scope_type, queue_id)
WHERE scope_type = 'queue' AND status = 'active' AND deleted_at IS NULL;

CREATE UNIQUE INDEX idx_compute_quota_policies_unique_active_pool
ON compute_quota_policies(subject_type, subject_id, scope_type, pool_id)
WHERE scope_type = 'pool' AND status = 'active' AND deleted_at IS NULL;
```

### 7.2 不新增用量事实表

当前用量不单独落库为事实表。

理由：

- active 资源占用已有唯一事实来源：`compute_task_reservations.status='active'`；
- queued 数量可从 `compute_tasks.status='queued'` 查询；
- 额外维护 `quota_usage` 容易产生第二事实来源和回收不一致；
- 第一版规模是 1 主 + 3 到 10 子节点，实时聚合查询足够。

后续如果任务规模明显增加，可增加只读缓存或物化统计，但不能替代 reservation 事实来源。

## 8. API 设计

新增接口：

```http
GET    /api/v1/compute-quotas
POST   /api/v1/compute-quotas
GET    /api/v1/compute-quotas/{id}
PATCH  /api/v1/compute-quotas/{id}
DELETE /api/v1/compute-quotas/{id}
GET    /api/v1/compute-quotas/usage
GET    /api/v1/compute-quotas/blocked-tasks
```

### 8.1 查询额度规则

```http
GET /api/v1/compute-quotas?subject_id=&scope_type=&status=
```

返回：

```json
{
  "items": [
    {
      "id": "cquota_xxx",
      "name": "张三 GPU 额度",
      "subject_type": "user",
      "subject_id": "user_xxx",
      "subject_name": "zhangsan",
      "scope_type": "queue",
      "queue_id": "cqueue_default",
      "queue_name": "默认队列",
      "pool_id": "",
      "pool_name": "",
      "limits": {
        "max_active_tasks": 2,
        "max_queued_tasks": 10,
        "max_gpu_count": 1,
        "max_npu_count": null,
        "max_cpu_milli": 8000,
        "max_memory_bytes": 17179869184
      },
      "usage": {
        "active_tasks": 1,
        "queued_tasks": 3,
        "gpu_count": 1,
        "npu_count": 0,
        "cpu_milli": 4000,
        "memory_bytes": 8589934592
      },
      "remaining": {
        "active_tasks": 1,
        "queued_tasks": 7,
        "gpu_count": 0,
        "cpu_milli": 4000,
        "memory_bytes": 8589934592
      },
      "status": "active"
    }
  ]
}
```

### 8.2 创建/编辑额度规则

请求：

```json
{
  "name": "张三默认队列额度",
  "description": "试点用户默认队列并发限制",
  "subject_type": "user",
  "subject_id": "user_xxx",
  "scope_type": "queue",
  "queue_id": "cqueue_default",
  "pool_id": "",
  "max_active_tasks": 2,
  "max_queued_tasks": 10,
  "max_gpu_count": 1,
  "max_npu_count": 0,
  "max_cpu_milli": 8000,
  "max_memory_bytes": 17179869184,
  "status": "active"
}
```

校验规则：

- `name` 必填，2 到 64 个字符；
- `subject_type` 第一版只能是 `user`；
- `subject_id` 必须存在；
- `scope_type=global` 时 `queue_id` 和 `pool_id` 必须为空；
- `scope_type=queue` 时 `queue_id` 必填且队列存在；
- `scope_type=pool` 时 `pool_id` 必填且算力池存在；
- 至少配置一个额度指标；
- 同一用户同一 scope 下不能创建重复 active 规则；
- 禁止使用负数。

### 8.3 查询当前用量

```http
GET /api/v1/compute-quotas/usage?subject_id=&scope_type=&queue_id=&pool_id=
```

用途：

- 页面详情展示；
- 创建任务向导中做预检提示；
- 运维排障时解释为什么任务没有启动。

### 8.4 查询被额度阻塞的任务

```http
GET /api/v1/compute-quotas/blocked-tasks
```

返回最近因为额度阻塞的任务，包括：

- 任务 ID、名称、状态；
- 用户；
- 队列；
- 算力池；
- 阻塞原因；
- 请求资源；
- 当前用量；
- 额度上限；
- 最近调度时间。

## 9. 权限设计

新增权限：

| 权限 | 含义 |
|---|---|
| `compute_quotas:view` | 查看额度规则和用量 |
| `compute_quotas:create` | 创建额度规则 |
| `compute_quotas:update` | 编辑额度规则 |
| `compute_quotas:delete` | 删除额度规则 |

预置角色建议：

- 管理员：拥有全部额度权限；
- 运维人员：拥有查看、创建、编辑，不默认给删除；
- 只读角色：仅查看。

删除采用软删除。删除额度规则不影响已运行任务，只影响后续调度。

## 10. 调度规则

### 10.1 检查顺序

调度循环在启动任务前按以下顺序检查：

```text
任务基础状态
队列状态
队列 active 上限
用户 queued 额度
用户 active/resource 额度
全局 active 上限
节点 active 上限
节点可调度状态
k3s Ready
算力池约束
设备类型
资源预留
runner submit
```

说明：

- queued 额度用于限制用户排队任务堆积；
- active/resource 额度用于限制即将启动的任务是否能拿资源；
- 队列暂停和队列并发优先于用户额度，因为它们是更粗粒度的运维开关；
- 资源预留仍是最终资源占用事实来源。

### 10.2 命中规则

对一个任务，调度时需要检查以下额度规则：

1. 用户全局额度；
2. 用户在当前队列的额度；
3. 用户在当前算力池的额度。

如果任务没有指定算力池，但队列绑定了算力池，则使用队列绑定算力池做 pool scope 检查。

如果任务最终由自动调度选择节点，而节点所属算力池与任务/队列推导出的算力池不同，必须使用最终调度约束中的算力池进行额度检查，避免绕过 pool 额度。

### 10.3 queued 额度

任务创建时即可检查 `max_queued_tasks`。

建议行为：

- 如果用户 queued 额度已满，仍允许创建任务，但任务保持 `queued`，并写入等待原因；
- 如果需要更强治理，后续可以增加“创建时拒绝”开关，但第一版不做；
- queued 额度只统计 `status='queued'` 的任务，不统计 `blocked`、终态或 active 任务。

### 10.4 active/resource 额度

调度即将创建 reservation 前执行 active/resource 额度检查：

```text
projected_usage = current_usage + current_task_request
```

如果 projected usage 超出额度：

- 当前用量已满，但任务请求本身不超过单条额度：保持 `queued`；
- 任务请求本身超过额度上限：进入 `blocked`。

例子：

- 用户 GPU 额度为 1，当前已占用 1，当前任务请求 1：保持 `queued`，等待释放；
- 用户 GPU 额度为 1，当前任务请求 2：进入 `blocked`，因为单任务请求超过额度；
- 用户 CPU 额度为 4000m，当前任务请求 8000m：进入 `blocked`；
- 用户内存额度为 16GiB，当前已占 8GiB，当前任务请求 12GiB：保持 `queued`。

### 10.5 额度变更

额度变更不抢占已运行任务。

规则：

- 调低额度后，如果用户当前用量已经超过新额度，已有 active 任务继续运行；
- 新任务保持 `queued`，直到用量降到额度以下；
- 调高度额后，下一轮调度循环即可启动符合条件的任务；
- 禁用额度规则后，该规则不再参与调度。

## 11. schedule_result_json 结构

任务因为额度等待或阻塞时，`schedule_result_json` 增加 quota 字段：

```json
{
  "quota": {
    "subject_type": "user",
    "subject_id": "user_xxx",
    "subject_name": "zhangsan",
    "checks": [
      {
        "policy_id": "cquota_xxx",
        "policy_name": "张三默认队列额度",
        "scope_type": "queue",
        "queue_id": "cqueue_default",
        "result": "blocked",
        "blocked_by": "QUOTA_GPU_LIMIT",
        "reason": "user gpu quota reached",
        "limits": {
          "max_gpu_count": 1
        },
        "usage": {
          "gpu_count": 1
        },
        "request": {
          "gpu_count": 1
        },
        "projected": {
          "gpu_count": 2
        }
      }
    ]
  }
}
```

要求：

- 不得只写一句字符串，必须保留结构化 limits、usage、request、projected；
- 任务列表可以展示简化文案；
- 任务详情和日志中心应能看到完整结构化结果；
- 错误码必须稳定，便于前端展示和验收脚本断言。

## 12. 错误码与状态

| 错误码 | 任务状态 | 说明 |
|---|---|---|
| `QUOTA_ACTIVE_TASKS_LIMIT` | `queued` | 用户 active 任务数已达到额度 |
| `QUOTA_QUEUED_TASKS_LIMIT` | `queued` | 用户 queued 任务数已达到额度 |
| `QUOTA_GPU_LIMIT` | `queued` 或 `blocked` | GPU 额度不足或单任务请求超过上限 |
| `QUOTA_NPU_LIMIT` | `queued` 或 `blocked` | NPU 额度不足或单任务请求超过上限 |
| `QUOTA_CPU_LIMIT` | `queued` 或 `blocked` | CPU 额度不足或单任务请求超过上限 |
| `QUOTA_MEMORY_LIMIT` | `queued` 或 `blocked` | 内存额度不足或单任务请求超过上限 |
| `QUOTA_POLICY_NOT_FOUND` | API 404 | 额度规则不存在 |
| `QUOTA_POLICY_CONFLICT` | API 409 | 重复 active 额度规则 |
| `QUOTA_POLICY_INVALID_SCOPE` | API 400 | scope 与 queue/pool 参数不匹配 |
| `QUOTA_CHECK_ERROR` | `queued` | 调度循环检查额度时发生暂时性错误，等待下一轮重试 |

状态判断：

- 如果 `request > limit`，任务进入 `blocked`；
- 如果 `usage + request > limit` 且 `request <= limit`，任务保持 `queued`；
- 如果只是 queued 数超过上限，任务保持 `queued`；
- API 创建/编辑规则的参数错误返回 400；
- 重复 active 规则返回 409。

## 13. 页面设计

### 13.1 菜单位置

推荐放在一级菜单“调度策略”下：

```text
调度策略
  调度策略
  额度管理
```

如果当前菜单暂不支持二级拆分，也可以先作为一级菜单：

```text
额度管理
```

但从信息架构上，额度属于调度治理，不属于系统管理。

### 13.2 额度规则列表

展示字段：

- 规则名称；
- 用户；
- 作用范围；
- 队列 / 算力池；
- 状态；
- active 任务额度与当前占用；
- queued 任务额度与当前排队；
- GPU / NPU 额度与当前占用；
- CPU / 内存额度与当前占用；
- 最近更新；
- 操作：查看、编辑、启用/禁用、删除。

交互规则：

- 表格沿用当前平台最终风格：直角、横向滚动、固定操作列、超长省略 tooltip；
- 用量超过额度时使用异常色；
- 接近额度时使用警示色；
- 删除前二次确认；
- 被历史任务引用不阻止删除，因为规则采用软删除且历史用量从任务/预留计算。

### 13.3 新建/编辑额度规则

表单分组：

1. 基本信息
   - 规则名称；
   - 描述；
   - 状态。

2. 适用对象
   - 用户选择；
   - 作用范围：全局 / 队列 / 算力池；
   - 队列选择；
   - 算力池选择。

3. 额度限制
   - 最大 active 任务数；
   - 最大 queued 任务数；
   - 最大 GPU 数；
   - 最大 NPU 数；
   - 最大 CPU；
   - 最大内存。

4. 当前用量预览
   - 保存前展示该用户当前用量；
   - 如果新规则会导致用户当前已超额，提示“不影响已运行任务，但会阻止后续任务启动”。

### 13.4 额度详情

展示：

- 规则信息；
- 当前用量；
- 剩余额度；
- 最近被该规则阻塞的任务；
- 关联队列或算力池；
- 最近调度结果。

### 13.5 任务详情增强

任务详情增加“额度检查”区块：

- 是否命中额度规则；
- 命中的规则名称；
- 当前用量；
- 当前任务请求；
- 预计占用；
- 阻塞原因；
- 下一步建议。

示例文案：

```text
用户 GPU 额度已满：当前占用 1 / 上限 1。任务会保持排队，待现有任务释放 GPU 后自动继续调度。
```

```text
任务请求超过用户 GPU 额度：请求 2 / 上限 1。请降低任务资源请求或调整用户额度。
```

## 14. API 与前端权限联动

前端页面显示规则：

- 没有 `compute_quotas:view`：不显示额度管理菜单；
- 没有 `compute_quotas:create`：隐藏新建按钮；
- 没有 `compute_quotas:update`：隐藏编辑、启用、禁用；
- 没有 `compute_quotas:delete`：隐藏删除；
- 任务详情中，如果用户有任务查看权限但没有额度查看权限，可以展示简化阻塞文案，但不展示完整额度规则详情。

## 15. 边界与异常处理

1. 用户被禁用或删除后，历史额度规则保留但不再建议编辑；调度只按任务创建时的 `created_by` 匹配。
2. 任务没有 `created_by` 时不命中用户额度，`schedule_result_json` 标记 `quota_subject_missing=true`。
3. 队列被删除后，关联额度规则应禁止启用；列表中展示为“关联队列不存在”。
4. 算力池被删除后，关联额度规则应禁止启用；列表中展示为“关联算力池不存在”。
5. 额度规则禁用不删除历史记录。
6. 删除额度规则使用软删除。
7. 数据库错误不得被静默吞掉，必须返回 API 错误并写入平台日志。
8. 调度循环遇到额度查询错误时，不应启动任务；任务保持 `queued`，并记录 `QUOTA_CHECK_ERROR`，等待下一轮重试。

## 16. 实现影响范围

后端：

- `migrations/0014_compute_quota_policies.sql`
- `internal/db/queries/compute_quotas.sql`
- `cmd/workstation-server/compute_quotas.go`
- `cmd/workstation-server/compute_scheduler.go`
- `cmd/workstation-server/compute_worker.go`
- `cmd/workstation-server/compute_tasks.go`
- `cmd/workstation-server/compute_quotas_test.go`
- `cmd/workstation-server/compute_tasks_test.go`

前端：

- `frontend/src/types.ts`
- `frontend/src/api.ts`
- `frontend/src/app-shell-config.tsx`
- `frontend/src/pages/ComputeQuotasPage.tsx`
- `frontend/src/pages/ComputeQuotaDetailPage.tsx`
- `frontend/src/pages/TaskDetailPage.tsx`
- `frontend/src/pages/TasksPage.tsx`
- `frontend/src/pages/compute-quotas-page.test.cjs`
- `frontend/src/pages/tasks-page.test.cjs`

文档：

- `docs/product/lenovo-gap-checklist-v1.md`
- `docs/product/lenovo-requirements-technical-implementation-plan.md`
- `docs/product/compute-task-management-implementation-status.md`

## 17. 验收标准

### 17.1 后端验收

1. 管理员可以创建、编辑、禁用、删除用户额度规则。
2. 同一用户不能创建重复 active 的 global 额度规则。
3. 同一用户不能在同一队列创建重复 active 队列额度规则。
4. 同一用户不能在同一算力池创建重复 active 算力池额度规则。
5. 额度规则的 queue/pool scope 参数校验正确。
6. 用户 active 任务数达到额度时，新任务保持 `queued`，错误码为 `QUOTA_ACTIVE_TASKS_LIMIT`。
7. 用户 queued 任务数达到额度时，新任务保持 `queued`，错误码为 `QUOTA_QUEUED_TASKS_LIMIT`。
8. 用户 GPU/NPU/CPU/内存当前用量已满时，新任务保持 `queued`。
9. 单个任务请求超过用户 GPU/NPU/CPU/内存额度时，任务进入 `blocked`。
10. 调高度额后，下一轮调度可启动之前因额度等待的任务。
11. 调低额度后，已运行任务不被抢占。
12. 终态任务释放 reservation 后，用户实时用量下降。
13. `schedule_result_json` 包含结构化 quota 检查结果。

### 17.2 前端验收

1. 菜单出现“额度管理”。
2. 额度列表展示规则、用户、范围、额度、当前用量和剩余额度。
3. 新建/编辑额度规则有必填校验。
4. scope 切换时，只显示对应的队列或算力池选择。
5. 当前用量超过额度时有明显提示。
6. 任务详情展示额度阻塞原因。
7. 被额度阻塞的任务可以从额度详情进入任务详情。
8. 表格样式符合当前平台最终风格：直角、固定操作列、横向滚动、文本超长省略。

### 17.3 验证命令

```powershell
npm run go:fmt
npm run go:test
npm run frontend:typecheck
npm run frontend:build
npm test
```

### 17.4 本机闭环验收

1. 创建测试用户 A。
2. 为用户 A 创建全局 GPU 额度：`max_gpu_count=1`。
3. 使用用户 A 提交两个需要 1 GPU 的算力任务。
4. 验证第一个任务拿到 active reservation，第二个任务保持 `queued`。
5. 验证第二个任务等待原因包含 `QUOTA_GPU_LIMIT`。
6. 结束第一个任务后，验证第二个任务下一轮调度启动。
7. 将用户 A GPU 额度调为 0，提交 1 GPU 任务，验证任务进入 `blocked`。
8. 任务详情可看到额度检查详情。

## 18. 后续扩展

后续可以在本设计之上扩展：

- 项目空间和项目级额度；
- 角色级默认额度；
- 消耗型额度：GPU 小时、CPU 小时、任务次数；
- 用量报表和导出；
- ETA 粗略估算；
- 公平调度；
- 队列权重轮询；
- 抢占策略；
- Kueue / Volcano / Slurm 技术适配。

这些扩展不应改变第一版的核心不变量：active reservation 是资源占用唯一事实来源。
