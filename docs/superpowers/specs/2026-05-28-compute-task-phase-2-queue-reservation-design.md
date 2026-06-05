# 算力任务 Phase 2：轻量队列与资源预留设计

日期：2026-05-28

## 1. 背景

当前算力任务 Phase 1 已完成真实 k3s Job Runner 闭环：任务创建后通过调度预检，随后立即提交 k3s Job，并由健康循环刷新 `scheduling` / `pulling` / `running` / `succeeded` / `failed` 状态。

Phase 1 的问题是：平台还没有真正的队列语义和资源占用视图。多个任务提交到同一个节点时，平台只能依赖 k3s 侧执行结果，无法在控制台解释“为什么这个任务还没启动”“当前资源被谁占用”“资源释放后下一个任务为什么启动”。这也是联想算力调度需求中“任务队列、资源预留、调度可解释性”的第一层缺口。

Phase 2 目标是在不引入 Kueue / Volcano 的前提下，补齐 MVP 可演示的轻量调度能力。

## 2. 目标

本阶段交付以下能力：

1. 任务创建后默认进入 `queued`，由后台调度循环决定何时启动。
2. 调度循环按 `priority DESC, queued_at ASC` 获取待调度任务。
3. 启动任务前创建资源预留，预留成为平台侧资源占用的唯一事实来源。
4. 任务结束、失败、取消、删除时释放资源预留。
5. 资源不足时任务保持排队，并在调度结果中记录原因。
6. 任务详情和列表可看到排队、调度、预留和等待原因。
7. 本机 k3s 环境可验证两个任务竞争同一节点资源的闭环。

## 3. 非目标

本阶段明确不做：

1. 不做跨节点复杂 DAG / workflow。
2. 不做抢占式调度。
3. 不做公平队列、多租户配额、项目级 quota。
4. 不引入 Kueue、Volcano、Argo Workflows。
5. 不做训练任务语义。
6. 不做真实 GPU/NPU 厂商级切分或 MIG 管理。

这些能力后续可以进入 Phase 3 或企业版调度能力。

## 4. 核心设计

### 4.1 状态模型

沿用当前任务状态，并强化含义：

| 状态 | 含义 |
|---|---|
| `queued` | 已进入平台队列，尚未拿到资源预留或尚未提交 Job |
| `scheduling` | 已拿到资源预留，正在提交或等待 k3s Job 调度 |
| `pulling` | k3s Pod 正在拉取镜像 |
| `running` | k3s Pod 已运行 |
| `succeeded` | 任务成功完成 |
| `failed` | 任务失败 |
| `blocked` | 参数、节点或环境问题导致当前无法调度，需要人工处理 |
| `canceled` | 用户取消 |

资源不足不是 `failed`。资源不足时任务保持 `queued`，`current_step` 记录 `waiting for resources`，`schedule_result_json` 记录阻塞原因和当前资源快照。

### 4.2 数据模型

新增表 `compute_task_reservations`：

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | TEXT | 主键 |
| `task_id` | TEXT | 任务 ID |
| `run_id` | TEXT nullable | run 创建后绑定 |
| `node_id` | TEXT | 预留节点 |
| `status` | TEXT | `active` / `released` |
| `cpu_milli` | INTEGER | CPU 预留，毫核 |
| `memory_bytes` | INTEGER | 内存预留 |
| `gpu_count` | INTEGER | GPU 数量 |
| `npu_count` | INTEGER | NPU 数量 |
| `reason` | TEXT nullable | 释放或异常原因 |
| `reserved_at` | INTEGER | 预留时间 |
| `released_at` | INTEGER nullable | 释放时间 |
| `created_at` | INTEGER | 创建时间 |
| `updated_at` | INTEGER | 更新时间 |

约束：

- 每个任务同一时间最多一个 `active` reservation。
- active reservation 是平台计算资源占用的唯一事实来源。
- run 状态不是资源占用事实来源，避免多个事实源。
- 创建 reservation、创建 run、更新任务状态必须在同一个数据库事务中完成。
- SQLite 使用 partial unique index 保护同一任务最多一个 active reservation。

### 4.3 调度循环

后台健康循环增加队列调度步骤：

1. 刷新运行中任务状态。
2. 释放已终态任务的 active reservation。
3. 扫描 `queued` 任务。
4. 按 `priority DESC, queued_at ASC` 排序。
5. 对每个任务重新执行调度预检。
6. 如果节点、k3s、参数、加速器类型不满足，进入 `blocked`。
7. 如果只是资源不足，保持 `queued` 并写入等待原因。
8. 如果资源满足，创建 active reservation。
9. 创建 run，提交 k3s Job。
10. 更新任务为 `scheduling` 或 runner 返回的初始状态。

调度循环需要限制单轮启动数量，默认每轮最多启动 10 个任务，避免健康循环一次性提交过多 Job。

调度事务边界：

1. 重新读取任务，确认仍为 `queued`。
2. 重新计算节点 active reservation。
3. 判断资源是否仍然满足。
4. 插入 active reservation。
5. 插入 run。
6. 更新任务为 `scheduling`。
7. 事务提交后再调用 runner submit。

如果 runner submit 失败，必须释放 reservation 并把任务置为 `failed`。这样可以避免长时间持有数据库事务，也避免同一任务被多轮调度重复启动。

### 4.4 资源容量口径

资源请求解析：

- `cpu` / `cpu_cores` / `cpu_core` 转为 `cpu_milli`。
- `memory_bytes` 优先，其次 `memory_gb` 转 bytes。
- `gpu_count` 转整数。
- `npu_count` 转整数。
- `device_type=gpu` 且没有显式 `gpu_count` 时，默认请求 1 张 GPU。
- `device_type=npu` 且没有显式 `npu_count` 时，默认请求 1 张 NPU。

节点容量来源：

- CPU / 内存：优先使用最近一次 `node_metrics` 的 total 字段。没有 total 时，CPU/内存只做请求解析和展示，不阻塞启动。
- GPU / NPU：使用 `accelerators` 表中对应节点的设备数量。

可用资源计算：

```text
available = node_capacity - sum(active reservations on node)
```

节点没有容量数据时的策略：

- CPU / 内存容量未知：不因为未知而阻塞，但在 `schedule_result_json` 标记 `capacity_unknown=true`。
- GPU / NPU 数量未知或不足：阻塞，因为加速器是离散硬件资源。

### 4.5 节点选择

支持两种模式：

1. 手动选节点：只评估用户指定节点。
2. 未选节点：从候选 worker 节点中自动选择第一个满足资源的节点。

候选节点必须满足：

- `node_role=worker`
- `status=online`
- `scheduling_state=active`
- k3s node ready
- 满足设备类型要求
- 没有 active reservation 超出容量

control-plane 默认不承载算力任务。

### 4.6 取消与释放

取消规则：

- `queued` 任务：直接变 `canceled`，不调用 k3s。
- `scheduling` / `pulling` / `running` 任务：调用 runner cancel 删除外部 Job。
- 任何取消路径都释放 active reservation。

终态释放：

- `succeeded` / `failed` / `canceled` 都必须释放 active reservation。
- 释放操作应幂等，多次调用不重复释放。

### 4.7 API 与前端展示

任务对象新增字段：

- `queue_position`
- `queue_wait_seconds`
- `reservation`
- `reservation_summary`

任务总览新增：

- `queued`
- `scheduling`
- `running`
- `reserved_cpu_milli`
- `reserved_memory_bytes`
- `reserved_gpu_count`
- `reserved_npu_count`

任务列表展示：

- 状态
- 队列位置
- 等待原因
- 预留资源摘要

任务详情展示：

- 调度结果
- 资源预留记录
- 最近一次等待原因
- k3s job/pod 信息

### 4.8 错误处理

错误分类：

- `NO_FEASIBLE_NODE`：没有满足基础调度条件的节点，进入 `blocked`。
- `INSUFFICIENT_RESOURCES`：资源不足，保持 `queued`。
- `RESERVATION_CONFLICT`：并发预留冲突，保持 `queued`，下一轮重试。
- `RUNNER_SUBMIT_FAILED`：预留后提交 Job 失败，释放预留并进入 `failed`。

不得吞掉 runner 和数据库错误。调度循环可记录错误事件，但不应制造假成功状态。

## 5. 实现影响范围

后端：

- `migrations/*`
- `internal/db/queries/compute_tasks.sql`
- `internal/db/compute_tasks.sql.go`
- `cmd/workstation-server/compute_scheduler.go`
- `cmd/workstation-server/compute_worker.go`
- `cmd/workstation-server/compute_tasks.go`
- `cmd/workstation-server/compute_tasks_test.go`
- `cmd/workstation-server/full.go`

前端：

- `frontend/src/types.ts`
- `frontend/src/pages/TasksPage.tsx`
- `frontend/src/pages/TasksOverviewPage.tsx`
- `frontend/src/pages/TaskDetailPage.tsx`
- `frontend/src/pages/tasks-page.test.cjs`

文档：

- `docs/product/compute-task-management-implementation-status.md`
- `docs/product/lenovo-gap-checklist-v1.md`

## 6. 验收标准

自动化验收：

1. 创建任务后初始状态是 `queued` 或调度循环启动后的 `scheduling/running`，HTTP 创建请求不能等待 Job 完成。
2. 两个任务请求同一节点同一 GPU 时，第一个拿到 active reservation，第二个保持 `queued`。
3. 第一个任务完成后释放 reservation，第二个任务下一轮调度启动。
4. 取消 `queued` 任务不调用 runner。
5. 取消 `running` 任务调用 runner cancel 并释放 reservation。
6. runner 提交失败时释放 reservation，任务进入 `failed`。
7. 前端列表和详情能展示队列位置、等待原因和预留资源。

命令验收：

```powershell
npm run go:fmt
npm run go:test
npm test
npm run frontend:typecheck
```

本机真实闭环验收：

1. 使用 Docker Desktop 内 k3s control-plane。
2. 注册本机 smoke worker 映射到 `workstation-k3s-control`，该 smoke 节点在平台侧为 `worker` 角色，仅用于本机闭环验证。
3. 提交两个 busybox 算力任务，设置同一离散资源请求。
4. 验证平台出现排队、预留、释放、后续任务启动的完整日志。

## 7. 后续扩展

Phase 3 可考虑：

- Kueue / Volcano 适配层。
- 队列分组和租户配额。
- 公平调度。
- 抢占和优先级回收。
- GPU MIG / NPU 卡级拓扑。
- ETA 估算和历史耗时统计。
