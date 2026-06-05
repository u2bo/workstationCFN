# Compute Task Management Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. If dispatching subagents, follow `AGENTS.md`: explicitly set `model: gpt-5.4` or newer and `reasoning_effort: high` for normal implementation, `xhigh` for cross-module debugging or architecture changes.

**Goal:** Build the P1 compute task management module: task templates, task submit/list/detail/cancel/retry/delete, lightweight scheduling preview, k3s Job execution abstraction, and task management UI.

**Architecture:** Keep `deploy_tasks` for platform operations and add `compute_tasks` for AI compute jobs. The platform owns task state, queueing, permission checks, scheduling decisions, and UI; k3s remains the execution substrate through a small `ComputeJobRunner` interface so MVP can ship with a deterministic fake runner and later plug into real k3s Job creation.

**Tech Stack:** Go 1.25, sqlc, goose-style SQL migrations, SQLite, React 19, Ant Design 5, TanStack Query, Vite, Node test runner.

---

## Source Specs

- `docs/product/compute-task-management-prd.md`
- `docs/product/compute-task-page-definition.md`
- `docs/api/mvp-data-model-and-api-spec.md`
- `docs/product/lenovo-requirement-gap-and-delivery-plan.md`

## File Structure

Create:

- `migrations/0007_compute_tasks.sql`: compute task schema, indexes, and seed templates/queue.
- `internal/db/queries/compute_tasks.sql`: sqlc queries for task templates, tasks, runs, events, reservations, and queue summary.
- `cmd/workstation-server/compute_tasks.go`: handlers, request validation, response mapping, and task actions.
- `cmd/workstation-server/compute_scheduler.go`: lightweight scheduling preview and node filtering.
- `cmd/workstation-server/compute_runner.go`: `ComputeJobRunner` interface plus MVP fake runner.
- `cmd/workstation-server/compute_worker.go`: queue worker skeleton and state transitions.
- `cmd/workstation-server/compute_tasks_test.go`: backend API, permissions, scheduling, and state transition tests.
- `frontend/src/pages/TasksOverviewPage.tsx`: task overview page.
- `frontend/src/pages/TasksPage.tsx`: task list page.
- `frontend/src/pages/TaskDetailPage.tsx`: task detail page.
- `frontend/src/pages/TaskCreatePage.tsx`: create task wizard.
- `frontend/src/pages/tasks-page.test.cjs`: frontend static architecture tests for routes/nav/actions.

Modify:

- `sqlc.yaml`: include migration `0007_compute_tasks.sql`.
- `cmd/workstation-server/server.go`: register compute task routes.
- `cmd/workstation-server/permissions.go`: add task permissions beyond `tasks:view`.
- `cmd/workstation-server/observability.go`: include failed/blocked compute tasks in ops workbench later in Task 7.
- `frontend/src/types.ts`: add compute task types.
- `frontend/src/api/client.ts`: add compute task API methods.
- `frontend/src/app-shell-config.ts`: add task menu route and selection.
- `frontend/src/App.tsx`: route task pages.
- `frontend/src/utils/permissions.ts`: add task permission labels.
- `scripts/acceptance.static.test.cjs` or `frontend/frontend-architecture.test.cjs`: include task page coverage.

Do not modify generated `internal/db/*.go` manually. Regenerate with `npm run sqlc:generate`.

---

## Task 1: Database Schema and sqlc Queries

**Files:**

- Create: `migrations/0007_compute_tasks.sql`
- Create: `internal/db/queries/compute_tasks.sql`
- Modify: `sqlc.yaml`
- Generated: `internal/db/*.go`

- [ ] **Step 1: Write schema expectations test**

Add a backend test in `cmd/workstation-server/compute_tasks_test.go`:

```go
func TestComputeTaskSchemaSeedsDefaultTemplates(t *testing.T) {
	app := newTestApp(t)
	rows, err := app.sqlDB.Query(`SELECT id, type, enabled FROM compute_task_templates ORDER BY id`)
	if err != nil {
		t.Fatalf("query templates: %v", err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id, typ string
		var enabled int
		if err := rows.Scan(&id, &typ, &enabled); err != nil {
			t.Fatalf("scan template: %v", err)
		}
		ids = append(ids, id+":"+typ)
		if enabled != 1 {
			t.Fatalf("template %s disabled", id)
		}
	}
	want := []string{"tpl_batch_inference:batch_inference", "tpl_embedding_bge_m3:embedding", "tpl_rerank_bge_m3:rerank"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("templates mismatch: got %v want %v", ids, want)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `npm run go:test`

Expected: FAIL because `compute_task_templates` does not exist.

- [ ] **Step 3: Create migration**

Create `migrations/0007_compute_tasks.sql` with:

- `compute_task_templates`
- `compute_queues`
- `compute_tasks`
- `compute_task_runs`
- `compute_task_events`
- `compute_resource_reservations`
- `compute_task_artifacts`
- indexes for status, queue, node, creator, created time
- seed queue `default`
- seed templates `tpl_batch_inference`, `tpl_embedding_bge_m3`, `tpl_rerank_bge_m3`

Use Unix milliseconds `INTEGER` for time fields to match existing DB practice.

- [ ] **Step 4: Add sqlc queries**

Create `internal/db/queries/compute_tasks.sql` with queries:

```sql
-- name: ListComputeTaskTemplates :many
SELECT * FROM compute_task_templates WHERE enabled = 1 ORDER BY id;

-- name: GetComputeTaskTemplate :one
SELECT * FROM compute_task_templates WHERE id = ?;

-- name: ListComputeTasks :many
SELECT * FROM compute_tasks
WHERE (? = '' OR status = ?)
  AND (? = '' OR type = ?)
  AND (? = '' OR priority = ?)
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: GetComputeTask :one
SELECT * FROM compute_tasks WHERE id = ?;

-- name: InsertComputeTask :exec
INSERT INTO compute_tasks (
  id, name, template_id, type, status, priority, queue_id, scheduling_mode,
  requested_node_id, assigned_node_id, requested_device_type,
  requested_accelerator_count, requested_cpu_milli, requested_memory_mb,
  requested_labels_json, image, command_json, params_json, input_uri, output_uri,
  progress_percent, current_step, estimated_wait_seconds,
  error_code, error_message, created_by, created_at, queued_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateComputeTaskStatus :exec
UPDATE compute_tasks
SET status = ?, progress_percent = ?, current_step = ?, error_code = ?, error_message = ?, updated_at = ?
WHERE id = ?;

-- name: AssignComputeTaskNode :exec
UPDATE compute_tasks
SET assigned_node_id = ?, status = ?, scheduled_at = ?, updated_at = ?
WHERE id = ?;

-- name: InsertComputeTaskRun :exec
INSERT INTO compute_task_runs (
  id, task_id, attempt, status, node_id, k8s_namespace, k8s_job_name, k8s_pod_name,
  image, started_at, finished_at, exit_code, error_code, error_message, result_json,
  created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListComputeTaskEvents :many
SELECT * FROM compute_task_events WHERE task_id = ? ORDER BY occurred_at DESC LIMIT ?;

-- name: InsertComputeTaskEvent :exec
INSERT INTO compute_task_events (id, task_id, run_id, severity, stage, reason, message, raw_json, occurred_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListComputeQueues :many
SELECT * FROM compute_queues WHERE enabled = 1 ORDER BY id;
```

- [ ] **Step 5: Update `sqlc.yaml`**

Add `migrations/0007_compute_tasks.sql` to the schema list.

- [ ] **Step 6: Generate sqlc code**

Run: `npm run sqlc:generate`

Expected: generated `internal/db/compute_tasks.sql.go`, updated `internal/db/models.go`, and updated `internal/db/querier.go`.

- [ ] **Step 7: Run backend tests**

Run: `npm run go:test`

Expected: schema seed test passes.

---

## Task 2: Backend Compute Task API and Permissions

**Files:**

- Create/Modify: `cmd/workstation-server/compute_tasks.go`
- Modify: `cmd/workstation-server/permissions.go`
- Modify: `cmd/workstation-server/server.go`
- Test: `cmd/workstation-server/compute_tasks_test.go`

- [ ] **Step 1: Write failing permission tests**

Add tests:

- viewer with `tasks:view` can list and view tasks.
- user without `tasks:create` cannot create tasks.
- operator with `tasks:create` can create a queued task.
- user without `tasks:cancel` cannot cancel.

Run: `npm run go:test`

Expected: FAIL because routes and permissions do not exist.

- [ ] **Step 2: Add permission constants**

In `cmd/workstation-server/permissions.go`, add:

```go
permTasksCreate   = "tasks:create"
permTasksCancel   = "tasks:cancel"
permTasksRetry    = "tasks:retry"
permTasksDelete   = "tasks:delete"
permTasksLogsView = "tasks:logs:view"
```

Add them to `permissionCatalog()`.

Role defaults:

- admin: all task permissions.
- operator: view/create/cancel/retry/logs.
- viewer: view/logs only.

- [ ] **Step 3: Add route access helper**

Add `withComputeTasksAccess` that maps:

- `GET /api/v1/compute-tasks*` -> `tasks:view`
- `POST /api/v1/compute-tasks` -> `tasks:create`
- `POST /api/v1/compute-tasks/{id}/cancel` -> `tasks:cancel`
- `POST /api/v1/compute-tasks/{id}/retry` -> `tasks:retry`
- `DELETE /api/v1/compute-tasks/{id}` -> `tasks:delete`
- `GET /api/v1/compute-tasks/{id}/logs` -> `tasks:logs:view`

- [ ] **Step 4: Register routes**

In `cmd/workstation-server/server.go`:

```go
mux.HandleFunc("/api/v1/compute-task-templates", a.withPermission(permTasksView, a.handleComputeTaskTemplates))
mux.HandleFunc("/api/v1/compute-tasks/schedule-preview", a.withPermission(permTasksCreate, a.handleComputeTaskSchedulePreview))
mux.HandleFunc("/api/v1/compute-tasks", a.withComputeTasksAccess(a.handleComputeTasks))
mux.HandleFunc("/api/v1/compute-tasks/", a.withComputeTasksAccess(a.handleComputeTaskRoute))
mux.HandleFunc("/api/v1/compute-queues/summary", a.withPermission(permTasksView, a.handleComputeQueueSummary))
```

- [ ] **Step 5: Implement request/response types**

In `compute_tasks.go`, define:

- `computeTaskCreateRequest`
- `computeTaskSchedulePreviewRequest`
- `computeTaskResponse`
- `computeTaskDetailResponse`
- `computeTaskEventResponse`
- `computeQueueSummaryResponse`

Keep JSON names identical to `docs/product/compute-task-management-prd.md`.

- [ ] **Step 6: Implement template/list/detail/create handlers**

Minimal first implementation:

- templates return seeded templates.
- list returns paginated tasks.
- detail returns task plus events.
- create validates template, required fields, CPU/memory positive, priority valid, scheduling mode valid, then inserts `queued` task.

For IDs use existing project ID style if present; otherwise use `uuid.NewString()` with `ctask_` prefix.

- [ ] **Step 7: Run tests**

Run: `npm run go:test`

Expected: permission and create/list/detail tests pass.

---

## Task 3: Lightweight Scheduling Preview

**Files:**

- Create/Modify: `cmd/workstation-server/compute_scheduler.go`
- Modify: `cmd/workstation-server/compute_tasks.go`
- Test: `cmd/workstation-server/compute_tasks_test.go`

- [ ] **Step 1: Write failing scheduling tests**

Cover:

- offline node is filtered with `NODE_OFFLINE`.
- isolated node is filtered with `NODE_ISOLATED`.
- CPU-only node is filtered for GPU request with `ACCELERATOR_UNAVAILABLE`.
- healthy GPU node is recommended.
- no candidate returns `schedulable: false` with filtered reasons.

- [ ] **Step 2: Implement scheduler input model**

Define:

```go
type computeScheduleRequest struct {
	TemplateID                 string
	SchedulingMode             string
	RequestedNodeID            string
	RequestedDeviceType        string
	RequestedAcceleratorCount  int64
	RequestedCPUMilli          int64
	RequestedMemoryMB          int64
	RequestedLabels            map[string]string
}
```

- [ ] **Step 3: Implement node filtering**

Use existing node rows from sqlc:

- `status != online` -> `NODE_OFFLINE`
- `agent_online != 1` -> `AGENT_OFFLINE`
- `scheduling_state == isolated` -> `NODE_ISOLATED`
- `k8s_ready != 1` -> `NODE_NOT_READY`
- GPU request with `node_type != gpu` and no accelerator summary -> `ACCELERATOR_UNAVAILABLE`
- labels mismatch -> `NODE_LABEL_MISMATCH`

For MVP resource checks, use best available node summary. If detailed allocatable capacity is not stored yet, make GPU/NPU type and node health checks blocking, and return CPU/memory as warnings rather than pretending exact scheduling.

- [ ] **Step 4: Implement schedule-preview API**

Return:

```json
{
  "schedulable": true,
  "recommended_node_id": "node_gpu_01",
  "candidate_count": 2,
  "filtered": [{"node_id":"node_cpu_01","reason":"ACCELERATOR_UNAVAILABLE"}],
  "estimated_wait_seconds": 0
}
```

- [ ] **Step 5: Run backend tests**

Run: `npm run go:test`

Expected: scheduling tests pass.

---

## Task 4: Runner and Queue Worker Skeleton

**Files:**

- Create: `cmd/workstation-server/compute_runner.go`
- Create: `cmd/workstation-server/compute_worker.go`
- Modify: `cmd/workstation-server/compute_tasks.go`
- Test: `cmd/workstation-server/compute_tasks_test.go`

- [ ] **Step 1: Write state transition tests**

Cover:

- created task starts as `queued`.
- processing a schedulable task assigns node and moves to `running`.
- fake runner success moves task to `succeeded`.
- fake runner failure moves task to `failed` and records event.
- cancel queued task moves to `canceled`.
- retry failed task creates a new run and moves back to `queued`.

- [ ] **Step 2: Add runner interface**

```go
type ComputeJobRunner interface {
	CreateJob(ctx context.Context, task computeTaskRuntimeSpec) (computeJobRef, error)
	DeleteJob(ctx context.Context, ref computeJobRef) error
	Logs(ctx context.Context, ref computeJobRef, tail int) ([]string, error)
}
```

MVP fake runner:

- creates deterministic namespace/job/pod names.
- can be configured in tests to succeed or fail.
- does not call k3s yet.

- [ ] **Step 3: Add queue worker function**

Implement a synchronous function first:

```go
func (a *app) processNextComputeTask(ctx context.Context) error
```

It should:

1. Find oldest queued task by priority.
2. Run scheduling.
3. If no node, mark `blocked`.
4. Assign node.
5. Insert run.
6. Call runner.
7. Mark `running`, then fake complete for MVP tests.

Do not start a background goroutine until API behavior is stable.

- [ ] **Step 4: Implement cancel/retry/delete/log handlers**

Rules:

- `queued` / `blocked`: cancel directly.
- `running`: call runner delete then mark `canceled`.
- failed/canceled: retry creates new run attempt or resets task to queued.
- running cannot delete.
- logs use runner or stored events.

- [ ] **Step 5: Run backend tests**

Run: `npm run go:test`

Expected: all compute task state transition tests pass.

---

## Task 5: Frontend Types, API Client, Navigation, and Permissions

**Files:**

- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/app-shell-config.ts`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/utils/permissions.ts`
- Modify/Test: `frontend/src/app-shell-config.test.mjs`

- [ ] **Step 1: Write failing nav test**

In `frontend/src/app-shell-config.test.mjs`, assert:

- user with `tasks:view` sees `任务管理`.
- task routes select menu key `tasks`.
- `firstAllowedRoute` can route to `#/tasks` after services if dashboard/nodes/platform/services unavailable.

- [ ] **Step 2: Add frontend permission constants**

Add:

- `tasksCreate`
- `tasksCancel`
- `tasksRetry`
- `tasksDelete`
- `tasksLogsView`

Add labels in `frontend/src/utils/permissions.ts`.

- [ ] **Step 3: Add nav item**

In `frontend/src/app-shell-config.ts`:

- add `tasksView`
- selected key for `#/tasks`
- item `{ key: "tasks", icon: "tasks", label: "任务管理", route: "#/tasks" }`
- place between services and ops.

- [ ] **Step 4: Add icon mapping and routes**

In `frontend/src/App.tsx`:

- map `tasks` to `ScheduleOutlined` or `ProfileOutlined`.
- route `#/tasks` to `TasksPage`.
- route `#/tasks/overview` to `TasksOverviewPage`.
- route `#/tasks/create` to `TaskCreatePage`.
- route `#/tasks/:id` to `TaskDetailPage`.

- [ ] **Step 5: Add types and client methods**

In `frontend/src/types.ts`, add:

- `ComputeTaskTemplate`
- `ComputeTask`
- `ComputeTaskEvent`
- `ComputeTaskDetail`
- `ComputeTaskSchedulePreview`
- `ComputeQueueSummary`

In `frontend/src/api/client.ts`, add methods:

- `computeTaskTemplates()`
- `computeTasks(params)`
- `computeTask(id)`
- `createComputeTask(payload)`
- `previewComputeTaskSchedule(payload)`
- `cancelComputeTask(id)`
- `retryComputeTask(id)`
- `deleteComputeTask(id)`
- `computeTaskEvents(id)`
- `computeTaskLogs(id, tail)`
- `computeQueueSummary()`

- [ ] **Step 6: Run frontend architecture tests**

Run: `npm test`

Expected: updated nav tests pass.

---

## Task 6: Task Management Pages

**Files:**

- Create: `frontend/src/pages/TasksOverviewPage.tsx`
- Create: `frontend/src/pages/TasksPage.tsx`
- Create: `frontend/src/pages/TaskDetailPage.tsx`
- Create: `frontend/src/pages/TaskCreatePage.tsx`
- Test: `frontend/src/pages/tasks-page.test.cjs`

- [ ] **Step 1: Write static page tests**

Create `frontend/src/pages/tasks-page.test.cjs` to check:

- pages import `ConsoleTable`.
- task list imports `OperationLinks`.
- create page uses Ant Design `Steps` or equivalent 4-step flow.
- pages call expected API client methods.
- list page includes fixed operation labels: `详情`, `取消`, `重试`, `删除`.

- [ ] **Step 2: Implement `TasksOverviewPage`**

Use:

- `PageHeader`
- `MetricCard`
- `ConsoleTable`
- `apiClient.computeQueueSummary`
- `apiClient.computeTasks`

Keep copy aligned to page definition:

- 排队中
- 运行中
- 今日完成
- 失败任务
- 队列状态
- 最近失败任务

- [ ] **Step 3: Implement `TasksPage`**

Use:

- filters with Ant Design `Input`, `Select`, `Space`
- `ConsoleTable`
- `StatusTag`
- `OperationLinks`
- `operationColumnWidth`

Actions:

- detail navigates to `#/tasks/{id}`
- cancel calls API then invalidates query
- retry calls API then invalidates query
- delete uses confirmation

- [ ] **Step 4: Implement `TaskDetailPage`**

Use:

- `Descriptions`
- `ConsoleTable` for events
- `service-params-box` style for parameter JSON
- `log-box` style for logs

Actions:

- back to list
- cancel
- retry
- delete
- refresh

- [ ] **Step 5: Implement `TaskCreatePage`**

Four steps:

1. template selection
2. parameters form
3. resource/scheduling form
4. preview and submit

Use `apiClient.previewComputeTaskSchedule` before final submit.

Submit success navigates to `#/tasks/{id}`.

- [ ] **Step 6: Run frontend verification**

Run:

- `npm test`
- `npm run frontend:typecheck`
- `npm run frontend:build`

Expected: all pass.

---

## Task 7: Observability and Ops Integration

**Files:**

- Modify: `cmd/workstation-server/observability.go`
- Modify: `frontend/src/pages/OpsWorkbenchPage.tsx`
- Modify: `frontend/src/types.ts`
- Test: `cmd/workstation-server/p1_observability_test.go`

- [ ] **Step 1: Write failing ops test**

Add test that a failed compute task appears in ops workbench `recent_failed_tasks` or a new `recent_failed_compute_tasks` field.

- [ ] **Step 2: Extend ops response**

Recommended: add `recent_failed_compute_tasks` rather than overloading existing `DeployTask[]`.

- [ ] **Step 3: Add alerts/log records for task failure**

When compute task enters `failed`, insert:

- alert with source type `compute_task`
- platform log with source type `compute_task`

- [ ] **Step 4: Update frontend ops page**

Show failed compute tasks in the existing failed task area, with route to `#/tasks/{id}`.

- [ ] **Step 5: Run tests**

Run:

- `npm run go:test`
- `npm test`

Expected: observability tests and static frontend tests pass.

---

## Task 8: Acceptance, Docs, and Packaging

**Files:**

- Modify: `docs/product/mvp-acceptance-checklist-and-gap-plan.md`
- Modify: `docs/product/lenovo-requirement-gap-and-delivery-plan.md`
- Modify: `docs/product/lenovo-gap-checklist-v1.md`
- Modify: `docs/api/mvp-data-model-and-api-spec.md`
- Modify: `scripts/acceptance.static.test.cjs`

- [ ] **Step 1: Update API spec**

Append compute task model/API details from `docs/product/compute-task-management-prd.md` into `docs/api/mvp-data-model-and-api-spec.md`.

- [ ] **Step 2: Update Lenovo gap docs**

Change “智能调度 / 队列 未做” to “P1 轻量算力任务管理已规划/实现中” only after implementation passes.

Do not claim complete intelligent scheduling, training scheduling,抢占, quota, or cross-cluster scheduling.

- [ ] **Step 3: Add acceptance checks**

Update `scripts/acceptance.static.test.cjs` to assert:

- compute task docs exist.
- migration 0007 exists.
- compute task routes exist.
- task pages exist.
- nav includes task management.

- [ ] **Step 4: Run full verification**

Run:

- `npm run sqlc:generate`
- `npm run go:fmt`
- `npm run go:test`
- `npm test`
- `npm run frontend:typecheck`
- `npm run frontend:build`
- `npm run release:package`

Expected:

- Go tests pass.
- Node tests pass.
- TypeScript passes.
- Vite build passes.
- release package includes updated docs and frontend.

- [ ] **Step 5: Manual smoke test**

Start platform:

`npm run dev:background`

Open app and verify:

- `#/tasks` loads.
- task menu is visible for admin.
- create task wizard can preview schedule.
- create task returns queued task.
- task detail opens.
- cancel/retry/delete actions work according to state.

---

## Implementation Notes

- Keep the first implementation deterministic. Do not add a real background queue goroutine until synchronous processing and state transitions are tested.
- Keep k3s execution behind `ComputeJobRunner`. For the first cut, a fake runner is acceptable so UI/API can be validated without a live cluster. A real k3s runner can be added behind the same interface.
- Do not reuse `deploy_tasks` for compute jobs. It is intentionally a separate concept.
- Do not expose arbitrary YAML in the UI.
- Do not claim training task support.
- If a file such as `cmd/workstation-server/full.go` becomes too large during implementation, prefer adding focused files instead of expanding it further.

## Final Verification Checklist

- [ ] `npm run sqlc:generate` completes.
- [ ] `npm run go:fmt` completes.
- [ ] `npm run go:test` passes.
- [ ] `npm test` passes.
- [ ] `npm run frontend:typecheck` passes.
- [ ] `npm run frontend:build` passes.
- [ ] task menu appears between service management and ops management.
- [ ] `#/tasks`, `#/tasks/overview`, `#/tasks/create`, and `#/tasks/:id` route correctly.
- [ ] admin has all task permissions.
- [ ] operator can create/cancel/retry tasks.
- [ ] viewer can view tasks/logs only.
- [ ] failed compute tasks are visible in task list and ops workbench.
