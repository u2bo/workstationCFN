# 算力任务 Phase 2 轻量队列与资源预留 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 把算力任务从“创建即提交”升级为“进入轻量队列，由调度循环基于资源预留启动任务”。

**Architecture:** 新增 `compute_task_reservations` 作为资源占用唯一事实来源。任务创建只落库为 `queued`，后台健康循环先刷新运行中任务，再释放终态预留，最后按优先级和排队时间启动满足资源的任务。

**Tech Stack:** Go backend, SQLite migrations, sqlc queries, k3s Job Runner, React + Ant Design frontend, Node test runner.

---

## File Structure

- Modify `migrations/0008_compute_task_reservations.sql`: 新增资源预留表、索引和唯一约束。
- Modify `internal/db/queries/compute_tasks.sql`: 新增预留、队列、释放、统计查询。
- Regenerate `internal/db/compute_tasks.sql.go`: 由 sqlc 生成。
- Modify `cmd/workstation-server/compute_tasks.go`: 创建任务只入队；返回队列与预留字段。
- Modify `cmd/workstation-server/compute_scheduler.go`: 增加资源请求解析、容量计算、资源可用性判断。
- Modify `cmd/workstation-server/compute_worker.go`: 增加队列调度循环、事务预留、释放逻辑、取消逻辑调整。
- Modify `cmd/workstation-server/full.go`: 健康循环调用队列调度。
- Modify `cmd/workstation-server/compute_tasks_test.go`: 增加队列和资源预留单元测试。
- Modify `frontend/src/types.ts`: 增加任务队列和预留字段类型。
- Modify `frontend/src/pages/TasksPage.tsx`: 展示队列位置、等待原因、预留摘要。
- Modify `frontend/src/pages/TasksOverviewPage.tsx`: 展示资源预留总览。
- Modify `frontend/src/pages/TaskDetailPage.tsx`: 展示资源预留详情。
- Modify `frontend/src/pages/tasks-page.test.cjs`: 增加前端静态契约测试。
- Modify `docs/product/compute-task-management-implementation-status.md`: 更新 Phase 2 状态。

---

### Task 1: Database Migration And sqlc Queries

**Files:**
- Create: `migrations/0008_compute_task_reservations.sql`
- Modify: `internal/db/queries/compute_tasks.sql`
- Generate: `internal/db/compute_tasks.sql.go`

- [ ] **Step 1: Write migration**

Create `compute_task_reservations` with fields from the design:

```sql
CREATE TABLE IF NOT EXISTS compute_task_reservations (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  run_id TEXT,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL,
  cpu_milli INTEGER NOT NULL DEFAULT 0,
  memory_bytes INTEGER NOT NULL DEFAULT 0,
  gpu_count INTEGER NOT NULL DEFAULT 0,
  npu_count INTEGER NOT NULL DEFAULT 0,
  reason TEXT,
  reserved_at INTEGER NOT NULL,
  released_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
```

Add indexes:

```sql
CREATE INDEX IF NOT EXISTS idx_compute_task_reservations_node_status
ON compute_task_reservations(node_id, status);

CREATE INDEX IF NOT EXISTS idx_compute_task_reservations_task_status
ON compute_task_reservations(task_id, status);

CREATE UNIQUE INDEX IF NOT EXISTS idx_compute_task_reservations_one_active_task
ON compute_task_reservations(task_id)
WHERE status = 'active';
```

- [ ] **Step 2: Add sqlc queries**

Add queries:

- `ListQueuedComputeTasks`
- `GetActiveComputeTaskReservation`
- `ListComputeTaskReservations`
- `CreateComputeTaskReservation`
- `BindComputeTaskReservationRun`
- `ReleaseComputeTaskReservationsForTask`
- `ReleaseTerminalComputeTaskReservations`
- `SumActiveComputeReservationsByNode`
- `ListActiveComputeReservations`

- [ ] **Step 3: Generate sqlc**

Run:

```powershell
npm run sqlc:generate
```

Expected: `internal/db/compute_tasks.sql.go` updates without generation errors.

- [ ] **Step 4: Verify migration compiles**

Run:

```powershell
npm run go:test
```

Expected: tests may fail on behavior before implementation, but migration and generated code compile.

---

### Task 2: Resource Request And Capacity Model

**Files:**
- Modify: `cmd/workstation-server/compute_scheduler.go`
- Test: `cmd/workstation-server/compute_tasks_test.go`

- [ ] **Step 1: Write failing tests for resource parsing**

Add tests for:

- `cpu_cores: 2` -> `cpu_milli=2000`
- `cpu: "500m"` -> `cpu_milli=500`
- `memory_gb: 4` -> `memory_bytes=4294967296`
- `device_type=gpu` without `gpu_count` -> `gpu_count=1`
- `device_type=npu` without `npu_count` -> `npu_count=1`

- [ ] **Step 2: Implement resource parser**

Add a small struct:

```go
type computeResourceRequest struct {
    CPUMilli    int64
    MemoryBytes int64
    GPUCount    int64
    NPUCount    int64
    DeviceType  string
}
```

Implement `parseComputeResourceRequest(resource map[string]any) computeResourceRequest`.

- [ ] **Step 3: Implement capacity snapshot**

Add:

```go
type computeNodeCapacity struct {
    CPUMilliKnown bool
    CPUMilli      int64
    MemoryKnown   bool
    MemoryBytes   int64
    GPUCount      int64
    NPUCount      int64
}
```

Use latest `node_metrics` for memory total. Use `accelerators` rows for GPU/NPU count.

- [ ] **Step 4: Run targeted test**

Run:

```powershell
npm run go:test -- ./cmd/workstation-server -run TestComputeResource
```

Expected: new resource parser/capacity tests pass.

---

### Task 3: Queue Scheduling And Reservation Lifecycle

**Files:**
- Modify: `cmd/workstation-server/compute_tasks.go`
- Modify: `cmd/workstation-server/compute_worker.go`
- Modify: `cmd/workstation-server/full.go`
- Test: `cmd/workstation-server/compute_tasks_test.go`

- [ ] **Step 1: Write failing test for create-only-queues**

Update/create test expecting:

- `POST /api/v1/compute-tasks` returns quickly.
- Created task status is `queued`.
- Runner submit is not called during HTTP create.

- [ ] **Step 2: Change create path**

In `createComputeTask`, keep preflight for structural errors, insert task as `queued`, emit event, return detail. Remove direct `processComputeTaskNow` call from create.

- [ ] **Step 3: Write failing test for resource contention**

Create two tasks on same node with `gpu_count=1` and one accelerator:

- First scheduler tick starts task and creates active reservation.
- Second scheduler tick leaves second task `queued` with `INSUFFICIENT_RESOURCES`.

- [ ] **Step 4: Implement scheduler tick**

Add `scheduleQueuedComputeTasksOnce(ctx, limit int)`:

1. list queued tasks;
2. refresh scheduling preview;
3. block invalid node/environment;
4. keep resource-insufficient tasks queued;
5. reserve resources in transaction;
6. submit runner after transaction;
7. update status and events.

- [ ] **Step 5: Wire health loop**

In `runHealthChecksOnce`:

1. refresh services;
2. refresh running compute tasks;
3. release terminal reservations;
4. schedule queued compute tasks.

- [ ] **Step 6: Write failing test for release starts next task**

Simulate first task terminal success, run health check, verify:

- first reservation released;
- second task starts;
- second reservation active.

- [ ] **Step 7: Adjust cancel behavior**

Cases:

- queued: no runner cancel, release any active reservation defensively;
- active: runner cancel, release reservation.

- [ ] **Step 8: Run targeted tests**

Run:

```powershell
npm run go:test -- ./cmd/workstation-server -run TestComputeTask
```

Expected: compute task tests pass.

---

### Task 4: API Shape And Frontend Display

**Files:**
- Modify: `cmd/workstation-server/compute_tasks.go`
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/pages/TasksPage.tsx`
- Modify: `frontend/src/pages/TasksOverviewPage.tsx`
- Modify: `frontend/src/pages/TaskDetailPage.tsx`
- Test: `frontend/src/pages/tasks-page.test.cjs`

- [ ] **Step 1: Add API fields**

Task detail/list should include:

- `queue_position`
- `queue_wait_seconds`
- `reservation`
- `reservation_summary`

Overview should include reservation totals:

- `reserved_cpu_milli`
- `reserved_memory_bytes`
- `reserved_gpu_count`
- `reserved_npu_count`

- [ ] **Step 2: Add frontend types**

Update `ComputeTask`, `ComputeTaskOverview`, and add `ComputeTaskReservation`.

- [ ] **Step 3: Update task list**

Add columns:

- queue position
- current step / waiting reason
- reservation summary

- [ ] **Step 4: Update task overview**

Add compact resource reservation cards or metrics in existing square console style.

- [ ] **Step 5: Update task detail**

Add a section showing active/latest reservation and scheduling result. Keep fixed-width label/value behavior.

- [ ] **Step 6: Add frontend static tests**

Ensure task pages mention:

- `queue_position`
- `reservation_summary`
- `reserved_gpu_count`
- `queue_wait_seconds`

- [ ] **Step 7: Run frontend checks**

Run:

```powershell
npm test
npm run frontend:typecheck
```

Expected: frontend tests and typecheck pass.

---

### Task 5: Documentation And Real Smoke Validation

**Files:**
- Modify: `docs/product/compute-task-management-implementation-status.md`
- Modify: `docs/product/lenovo-gap-checklist-v1.md`

- [ ] **Step 1: Update docs**

Record:

- Phase 2 queue/reservation implemented.
- Real Linux worker validation remains pending.
- Local k3s smoke validates control-plane mapped smoke worker only.

- [ ] **Step 2: Run formatting and tests**

Run:

```powershell
npm run go:fmt
npm run go:test
npm test
npm run frontend:typecheck
```

Expected: all pass.

- [ ] **Step 3: Run local k3s smoke**

Use existing Docker Desktop k3s environment:

```powershell
kubectl --kubeconfig .cache\k3s-kubeconfig.yaml get nodes -o wide
Invoke-WebRequest -UseBasicParsing http://localhost:63382/healthz | Select-Object -ExpandProperty Content
```

Then submit two busybox compute tasks competing for the same discrete resource and verify:

- first starts;
- second waits;
- first completes;
- second starts after reservation release.

- [ ] **Step 4: Diff review**

Review changed files for:

- duplicate resource facts;
- hidden fallback;
- unreleased reservations;
- broad swallowed errors;
- frontend text/layout regressions.

---
