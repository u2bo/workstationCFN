# Compute Pool Management Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build lightweight compute pool management with a new `算力池管理` menu, pool CRUD, pool-node membership, pool-aware task scheduling, pool-aware service deployment, and UI visibility across nodes, tasks, and services.

**Architecture:** Add compute pools as a logical grouping layer on top of existing nodes, k3s readiness, task queue, and `compute_task_reservations`. Keep active reservations as the only resource occupancy fact source; pools only filter candidates, aggregate resources, and apply optional pool-level concurrency. Preserve existing node and service facts by storing the final selected `node_id` even when a pool is selected.

**Tech Stack:** Go HTTP handlers, SQLite, sqlc, goose migrations, React, TypeScript, Ant Design, TanStack Query, Node test runner.

---

## Context Notes

- Spec: `docs/superpowers/specs/2026-05-30-compute-pool-management-design.md`
- Current workspace is not a git repository. Replace commit steps with verification checkpoints and changed-file summaries.
- Existing scheduler and reservation sources:
  - `cmd/workstation-server/compute_scheduler.go`
  - `cmd/workstation-server/compute_worker.go`
  - `cmd/workstation-server/compute_reservations.go`
  - `cmd/workstation-server/compute_tasks.go`
  - `internal/db/queries/compute_tasks.sql`
- Existing service deployment sources:
  - `cmd/workstation-server/full.go`
  - `internal/db/queries/services.sql`
  - `frontend/src/pages/DeployPage.tsx`
  - `frontend/src/pages/ServiceDetailPage.tsx`
- Existing frontend shell:
  - `frontend/src/app-shell-config.ts`
  - `frontend/src/App.tsx`
  - `frontend/src/types.ts`
  - `frontend/src/api/client.ts`
  - `frontend/src/utils/permissions.ts`

## File Structure

### Backend

- Create `migrations/0012_compute_pools.sql`
  - Owns compute pool tables, default pool seed, task/service pool columns, and indexes.
- Create `internal/db/queries/compute_pools.sql`
  - Owns sqlc CRUD and membership queries for pools.
- Modify generated files after `npm run sqlc:generate`:
  - `internal/db/compute_pools.sql.go`
  - `internal/db/models.go`
  - `internal/db/querier.go`
- Create `cmd/workstation-server/compute_pools.go`
  - Owns pool validation, resource aggregation, CRUD handlers, membership handlers, and pool response shaping.
- Modify `cmd/workstation-server/permissions.go`
  - Add compute pool permissions and built-in role grants.
- Modify `cmd/workstation-server/server.go`
  - Wire `/api/v1/compute-pools` routes.
- Modify `cmd/workstation-server/compute_scheduler.go`
  - Add pool candidate filtering, pool concurrency checks, and pool schedule explanation.
- Modify `cmd/workstation-server/compute_worker.go`
  - Persist `pool_id` and `scheduling_mode`, include pool governance in scheduling decisions.
- Modify `cmd/workstation-server/compute_tasks.go`
  - Accept and return `pool_id`, `pool`, and `scheduling_mode`.
- Modify `cmd/workstation-server/full.go`
  - Add service deploy pool validation and pool-based node selection.
- Modify `internal/db/queries/services.sql`
  - Select new `pool_id` and `scheduling_mode` columns.
- Tests:
  - Create `cmd/workstation-server/compute_pools_test.go`
  - Extend `cmd/workstation-server/compute_tasks_test.go`
  - Extend deployment tests in `cmd/workstation-server/main_test.go` or create `cmd/workstation-server/service_pool_deploy_test.go`

### Frontend

- Modify `frontend/src/types.ts`
  - Add compute pool, pool summary, pool tasks, and scheduling mode types.
- Modify `frontend/src/api/client.ts`
  - Add compute pool API client methods.
- Modify `frontend/src/utils/permissions.ts`
  - Add compute pool permission constants and labels.
- Modify `frontend/src/app-shell-config.ts`
  - Add top-level `算力池管理` menu entry.
- Modify `frontend/src/App.tsx`
  - Add pool routes.
- Create `frontend/src/pages/ComputePoolsPage.tsx`
  - Pool overview, create/edit/delete, status actions.
- Create `frontend/src/pages/ComputePoolDetailPage.tsx`
  - Pool detail, nodes, reservations, recent tasks.
- Modify `frontend/src/pages/NodesPage.tsx`
  - Add `所属算力池` column.
- Modify `frontend/src/pages/NodeDetailPage.tsx`
  - Add pool field and membership actions.
- Modify `frontend/src/pages/TaskCreatePage.tsx`
  - Add scheduling mode, target pool, and node requirement rules.
- Modify `frontend/src/pages/TaskDetailPage.tsx`
  - Show scheduling mode and pool decision.
- Modify `frontend/src/pages/DeployPage.tsx`
  - Add deploy mode and target pool selection.
- Modify `frontend/src/pages/ServiceDetailPage.tsx`
  - Show pool used at deployment time.
- Tests:
  - Create `frontend/src/pages/compute-pools-page.test.cjs`
  - Extend `frontend/frontend-architecture.test.cjs`
  - Extend `frontend/src/pages/tasks-page.test.cjs`
  - Extend `frontend/src/pages/services-runtime-display.test.cjs`

---

### Task 1: Add Compute Pool Schema and sqlc Queries

**Files:**
- Create: `migrations/0012_compute_pools.sql`
- Create: `internal/db/queries/compute_pools.sql`
- Generate: `internal/db/compute_pools.sql.go`
- Modify generated: `internal/db/models.go`, `internal/db/querier.go`
- Test: `cmd/workstation-server/compute_pools_test.go`

- [ ] **Step 1: Write failing migration/default-pool test**

Create `cmd/workstation-server/compute_pools_test.go`:

```go
package main

import (
	"path/filepath"
	"testing"
)

func TestComputePoolsDefaultPoolExists(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	pool, err := app.queries.GetComputePool(contextBackground(), "cpool_default")
	if err != nil {
		t.Fatalf("expected default pool: %v", err)
	}
	if pool.Name != "默认算力池" || pool.PoolType != "mixed" || pool.Status != "active" {
		t.Fatalf("unexpected default pool: %+v", pool)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run TestComputePoolsDefaultPoolExists -count=1 -timeout=60s
```

Expected: FAIL because `GetComputePool` and tables do not exist.

- [ ] **Step 3: Add migration**

Create `migrations/0012_compute_pools.sql`:

```sql
-- +goose Up
-- +goose NO TRANSACTION

CREATE TABLE IF NOT EXISTS compute_pools (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  description TEXT NOT NULL DEFAULT '',
  pool_type TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'active',
  max_active_tasks INTEGER,
  labels_json TEXT NOT NULL DEFAULT '{}',
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS compute_pool_nodes (
  pool_id TEXT NOT NULL,
  node_id TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (pool_id, node_id),
  FOREIGN KEY (pool_id) REFERENCES compute_pools(id) ON DELETE CASCADE,
  FOREIGN KEY (node_id) REFERENCES nodes(id) ON DELETE CASCADE
);

ALTER TABLE compute_tasks ADD COLUMN pool_id TEXT;
ALTER TABLE compute_tasks ADD COLUMN scheduling_mode TEXT NOT NULL DEFAULT 'auto';
ALTER TABLE service_instances ADD COLUMN pool_id TEXT;
ALTER TABLE service_instances ADD COLUMN scheduling_mode TEXT NOT NULL DEFAULT 'node';

CREATE INDEX IF NOT EXISTS idx_compute_pool_nodes_pool ON compute_pool_nodes(pool_id);
CREATE INDEX IF NOT EXISTS idx_compute_tasks_pool_status ON compute_tasks(pool_id, status);
CREATE INDEX IF NOT EXISTS idx_service_instances_pool_status ON service_instances(pool_id, status);

INSERT OR IGNORE INTO compute_pools (
  id, name, description, pool_type, status, labels_json, created_at, updated_at
) VALUES (
  'cpool_default', '默认算力池', '系统默认算力池，接收未指定业务池的 worker 节点。', 'mixed', 'active', '{}',
  1700000000000, 1700000000000
);

INSERT OR IGNORE INTO compute_pool_nodes (pool_id, node_id, created_at)
SELECT 'cpool_default', id, 1700000000000
FROM nodes
WHERE node_role = 'worker';

-- +goose Down
DROP INDEX IF EXISTS idx_service_instances_pool_status;
DROP INDEX IF EXISTS idx_compute_tasks_pool_status;
DROP INDEX IF EXISTS idx_compute_pool_nodes_pool;
DROP TABLE IF EXISTS compute_pool_nodes;
DROP TABLE IF EXISTS compute_pools;
```

Do not try to drop added SQLite columns in Down; existing migrations in this project tolerate forward-only column adds.

- [ ] **Step 4: Add sqlc queries**

Create `internal/db/queries/compute_pools.sql`:

```sql
-- name: GetComputePool :one
SELECT id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at
FROM compute_pools
WHERE id = ?;

-- name: ListComputePools :many
SELECT id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at
FROM compute_pools
ORDER BY created_at ASC, name ASC;

-- name: CreateComputePool :exec
INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateComputePool :exec
UPDATE compute_pools
SET name = ?, description = ?, pool_type = ?, status = ?, max_active_tasks = ?, labels_json = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteComputePool :exec
DELETE FROM compute_pools
WHERE id = ?;

-- name: ListComputePoolNodes :many
SELECT n.*
FROM compute_pool_nodes cpn
JOIN nodes n ON n.id = cpn.node_id
WHERE cpn.pool_id = ?
ORDER BY n.name ASC;

-- name: GetComputePoolForNode :one
SELECT cp.*
FROM compute_pool_nodes cpn
JOIN compute_pools cp ON cp.id = cpn.pool_id
WHERE cpn.node_id = ?;

-- name: CountComputePoolNodes :one
SELECT COUNT(*) FROM compute_pool_nodes WHERE pool_id = ?;

-- name: UpsertComputePoolNode :exec
INSERT INTO compute_pool_nodes (pool_id, node_id, created_at)
VALUES (?, ?, ?)
ON CONFLICT(node_id) DO UPDATE SET pool_id = excluded.pool_id, created_at = excluded.created_at;

-- name: RemoveComputePoolNode :exec
DELETE FROM compute_pool_nodes
WHERE pool_id = ? AND node_id = ?;

-- name: RemoveAllComputePoolNodes :exec
DELETE FROM compute_pool_nodes
WHERE pool_id = ?;
```

- [ ] **Step 5: Generate sqlc**

Run:

```powershell
npm run sqlc:generate
```

Expected: generated Go files compile.

- [ ] **Step 6: Run target test**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run TestComputePoolsDefaultPoolExists -count=1 -timeout=60s
```

Expected: PASS.

---

### Task 2: Add Backend Pool Domain Helpers and Summary Aggregation

**Files:**
- Create: `cmd/workstation-server/compute_pools.go`
- Test: `cmd/workstation-server/compute_pools_test.go`

- [ ] **Step 1: Write failing summary test**

Add:

```go
func TestComputePoolSummaryAggregatesWorkerNodes(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := app.routes()
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)

	item, err := app.computePoolDetail(contextBackground(), "cpool_default")
	if err != nil {
		t.Fatalf("pool detail: %v", err)
	}
	if intValue(item["node_count"]) < 1 || intValue(item["online_node_count"]) < 1 || intValue(item["total_gpu_count"]) < 1 {
		t.Fatalf("expected pool node and GPU summary, got %+v", item)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run TestComputePoolSummaryAggregatesWorkerNodes -count=1 -timeout=60s
```

Expected: FAIL because `computePoolDetail` is undefined.

- [ ] **Step 3: Implement pool validation constants**

In `cmd/workstation-server/compute_pools.go`, add:

```go
const defaultComputePoolID = "cpool_default"

var allowedComputePoolTypes = map[string]bool{"cpu": true, "gpu": true, "npu": true, "mixed": true}
var allowedComputePoolStatuses = map[string]bool{"active": true, "disabled": true, "maintenance": true}
```

- [ ] **Step 4: Implement response helpers**

Add functions:

```go
func computePoolFromRow(row dbq.ComputePool) map[string]any
func (a *app) computePoolDetail(ctx context.Context, poolID string) (map[string]any, error)
func (a *app) computePoolResourceSummary(ctx context.Context, poolID string) (map[string]any, error)
func computePoolHealth(pool map[string]any) string
```

The summary must derive:

- `node_count`
- `online_node_count`
- `schedulable_node_count`
- `total_gpu_count`
- `total_npu_count`
- `reserved_cpu_milli`
- `reserved_memory_bytes`
- `reserved_gpu_count`
- `reserved_npu_count`
- `active_task_count`
- `health`

Use existing `nodeSchedulerReadyForWorkloads`, `computeReservationCollection`, `activeComputeReservationUsage`, `accelerators`, and `compute_task_reservations` tables. Do not add a second reservation table.

- [ ] **Step 5: Run target test**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run TestComputePoolSummaryAggregatesWorkerNodes -count=1 -timeout=60s
```

Expected: PASS.

---

### Task 3: Add Compute Pool CRUD API and Permissions

**Files:**
- Modify: `cmd/workstation-server/compute_pools.go`
- Modify: `cmd/workstation-server/permissions.go`
- Modify: `cmd/workstation-server/server.go`
- Test: `cmd/workstation-server/compute_pools_test.go`

- [ ] **Step 1: Write failing API and permissions tests**

Add:

```go
func TestComputePoolCRUDProtectsDefaultPool(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := app.routes()
	adminToken := bootstrapAdmin(t, handler)

	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name": "GPU 推理池", "pool_type": "gpu", "status": "active", "description": "test",
	}, http.StatusCreated, &created)
	if created["id"] == "" {
		t.Fatalf("expected created pool id, got %+v", created)
	}

	res := request(t, handler, "/api/v1/compute-pools/cpool_default", http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected default pool delete rejected, got %d body=%s", res.Code, res.Body.String())
	}
}
```

Add a read-only user test if helper exists in `users_roles_test.go`:

```go
func TestComputePoolUpdateRequiresPermission(t *testing.T) { /* viewer can GET but cannot POST/PATCH/DELETE */ }
```

- [ ] **Step 2: Run tests to verify they fail**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run "TestComputePoolCRUDProtectsDefaultPool|TestComputePoolUpdateRequiresPermission" -count=1 -timeout=60s
```

Expected: FAIL because routes/permissions are missing.

- [ ] **Step 3: Add permission codes**

In `cmd/workstation-server/permissions.go`, add:

```go
permissionComputePoolsView        = "compute-pools:view"
permissionComputePoolsCreate      = "compute-pools:create"
permissionComputePoolsUpdate      = "compute-pools:update"
permissionComputePoolsDelete      = "compute-pools:delete"
permissionComputePoolsNodesUpdate = "compute-pools:nodes:update"
```

Grant:

- admin: all
- operator: view/create/update/nodes:update
- viewer: view

- [ ] **Step 4: Wire routes**

In `cmd/workstation-server/server.go`, add:

```go
mux.HandleFunc("/api/v1/compute-pools", a.withAuth(a.handleComputePools))
mux.HandleFunc("/api/v1/compute-pools/", a.withAuth(a.handleComputePoolDetail))
```

Handlers enforce method-specific permissions internally.

- [ ] **Step 5: Implement handlers**

In `compute_pools.go`, implement:

```go
func (a *app) handleComputePools(w http.ResponseWriter, r *http.Request, user apiUser)
func (a *app) handleComputePoolDetail(w http.ResponseWriter, r *http.Request, user apiUser)
func (a *app) createComputePool(ctx context.Context, req computePoolRequest, user apiUser) (map[string]any, error)
func (a *app) updateComputePool(ctx context.Context, id string, req computePoolRequest) (map[string]any, error)
func (a *app) deleteComputePool(ctx context.Context, id string) error
```

Validation:

- name required, 2 to 64 chars
- `pool_type` in allowed map
- `status` in allowed map
- default pool cannot be deleted
- default pool cannot be disabled
- non-empty pool cannot be deleted

- [ ] **Step 6: Run target tests**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run "TestComputePoolCRUDProtectsDefaultPool|TestComputePoolUpdateRequiresPermission" -count=1 -timeout=60s
```

Expected: PASS.

---

### Task 4: Add Pool Node Membership API and Default Assignment

**Files:**
- Modify: `cmd/workstation-server/compute_pools.go`
- Modify: `cmd/workstation-server/full.go`
- Test: `cmd/workstation-server/compute_pools_test.go`
- Test: `cmd/workstation-server/main_test.go`

- [ ] **Step 1: Write failing membership test**

Add:

```go
func TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := app.routes()
	adminToken := bootstrapAdmin(t, handler)

	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name": "CPU 池", "pool_type": "cpu", "status": "active",
	}, http.StatusCreated, &pool)

	res := request(t, handler, "/api/v1/compute-pools/"+pool["id"].(string)+"/nodes/node_control_plane", http.MethodPost, adminToken, nil)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected control-plane rejected, got %d body=%s", res.Code, res.Body.String())
	}
}
```

Add a second test after active reservation helper exists:

```go
func TestComputePoolMoveRejectsNodeWithActiveReservation(t *testing.T) { /* create running task then POST node into different pool, expect 409 */ }
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run "TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode|TestComputePoolMoveRejectsNodeWithActiveReservation" -count=1 -timeout=60s
```

Expected: FAIL because membership routes are missing.

- [ ] **Step 3: Implement membership routes**

In `handleComputePoolDetail`, route suffixes:

```text
/api/v1/compute-pools/{id}/nodes
/api/v1/compute-pools/{id}/nodes/{node_id}
```

Implement:

```go
func (a *app) handleComputePoolNodes(w http.ResponseWriter, r *http.Request, user apiUser, poolID string)
func (a *app) addNodeToComputePool(ctx context.Context, poolID, nodeID string) error
func (a *app) removeNodeFromComputePool(ctx context.Context, poolID, nodeID string) error
func (a *app) nodeHasActiveComputeReservation(ctx context.Context, nodeID string) (bool, error)
```

- [ ] **Step 4: Add default assignment on node registration**

In `cmd/workstation-server/full.go`, find node registration/heartbeat path that creates a new `nodes` row. After a worker node is created, call:

```go
_ = a.ensureNodeInDefaultComputePool(ctx, nodeID)
```

The helper should no-op for control-plane and return errors only when called from explicit membership operations. For registration, log or event on failure but do not block node registration unless DB consistency is broken.

- [ ] **Step 5: Run membership tests**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run "TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode|TestComputePoolMoveRejectsNodeWithActiveReservation|TestComputePoolsDefaultPoolExists" -count=1 -timeout=60s
```

Expected: PASS.

---

### Task 5: Make Compute Task Validation and Scheduling Pool-Aware

**Files:**
- Modify: `cmd/workstation-server/compute_tasks.go`
- Modify: `cmd/workstation-server/compute_scheduler.go`
- Modify: `cmd/workstation-server/compute_worker.go`
- Modify: `internal/db/queries/compute_tasks.sql`
- Generate: `internal/db/compute_tasks.sql.go`
- Test: `cmd/workstation-server/compute_tasks_test.go`

- [ ] **Step 1: Write failing validation test**

Add:

```go
func TestComputeTaskValidationFiltersCandidatesByPool(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := app.routes()
	adminToken := bootstrapAdmin(t, handler)
	gpuNode := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, gpuNode)

	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name": "GPU 池", "pool_type": "gpu", "status": "active",
	}, http.StatusCreated, &pool)
	postJSON(t, handler, "/api/v1/compute-pools/"+pool["id"].(string)+"/nodes/"+gpuNode.NodeID, adminToken, map[string]any{}, http.StatusOK, nil)

	var preview map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks/validate", adminToken, map[string]any{
		"template_id": "ctpl_embedding_batch",
		"scheduling_mode": "pool",
		"pool_id": pool["id"],
		"parameters": map[string]any{"model_name": "BAAI/bge-m3", "input_source": "/data/input/docs.jsonl", "output_dir": "/data/output"},
		"resource_request": map[string]any{"device_type": "gpu", "gpu_count": 1},
	}, http.StatusOK, &preview)
	candidates := preview["candidates"].([]any)
	for _, raw := range candidates {
		candidate := raw.(map[string]any)
		if candidate["pool_id"] != pool["id"] {
			t.Fatalf("expected only target pool candidates, got %+v", candidate)
		}
	}
}
```

- [ ] **Step 2: Write failing pool concurrency test**

Add:

```go
func TestPoolConcurrencyLimitKeepsSecondTaskQueued(t *testing.T) {
	// Create a pool with max_active_tasks=1, put one worker in it, submit two CPU tasks with scheduling_mode=pool.
	// After scheduling once, expect first running and second queued with error_code POOL_CONCURRENCY_LIMIT.
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run "TestComputeTaskValidationFiltersCandidatesByPool|TestPoolConcurrencyLimitKeepsSecondTaskQueued" -count=1 -timeout=60s
```

Expected: FAIL because task payload and scheduler ignore pools.

- [ ] **Step 4: Extend DB queries and models**

In `internal/db/queries/compute_tasks.sql`, include `pool_id` and `scheduling_mode` in:

- insert task query
- list task query
- get task query
- update scheduling/result queries if needed

Run:

```powershell
npm run sqlc:generate
```

- [ ] **Step 5: Extend task request/response**

In `compute_tasks.go`, add fields to request struct:

```go
SchedulingMode string `json:"scheduling_mode"`
PoolID         string `json:"pool_id"`
```

Normalize mode:

```go
func normalizeSchedulingMode(mode, nodeID, poolID string) string {
	if mode == "" {
		if nodeID != "" { return "node" }
		if poolID != "" { return "pool" }
		return "auto"
	}
	return mode
}
```

Validation:

- auto: `node_id` and `pool_id` optional but should be empty in normalized payload
- pool: `pool_id` required, `node_id` empty
- node: `node_id` required

Reject nonexistent or non-active pool on create and validate.

- [ ] **Step 6: Modify scheduler preview**

In `previewComputeSchedule`, before static checks:

- load target pool when mode is pool
- annotate candidates with `pool_id`, `pool_name`, `in_target_pool`
- skip candidates outside target pool
- include pool block in preview result

Do not mark resource shortage as no feasible node. Keep current `INSUFFICIENT_RESOURCES` queued behavior.

- [ ] **Step 7: Add pool concurrency governance**

Add:

```go
func (a *app) countActiveComputeTasksByPool(ctx context.Context, poolID string) (int64, error)
func (a *app) computePoolGovernanceAvailability(ctx context.Context, poolID string) (bool, map[string]any, error)
```

When pool has `max_active_tasks` and current active count reaches it:

- task stays `queued`
- `error_code=POOL_CONCURRENCY_LIMIT`
- schedule result includes pool governance details

- [ ] **Step 8: Run target tests**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run "TestComputeTaskValidationFiltersCandidatesByPool|TestPoolConcurrencyLimitKeepsSecondTaskQueued" -count=1 -timeout=60s
```

Expected: PASS.

---

### Task 6: Make Service Deployment Pool-Aware

**Files:**
- Modify: `cmd/workstation-server/full.go`
- Modify: `internal/db/queries/services.sql`
- Generate: `internal/db/services.sql.go`
- Test: `cmd/workstation-server/service_pool_deploy_test.go` or `cmd/workstation-server/main_test.go`

- [ ] **Step 1: Write failing service deployment pool test**

Create or extend a service deployment test:

```go
func TestServiceDeployCanSelectNodeFromComputePool(t *testing.T) {
	// Create pool, add deployable worker, call /api/v1/services/deploy/validate with scheduling_mode=pool.
	// Then deploy and assert service response has pool_id and selected node_id from that pool.
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run TestServiceDeployCanSelectNodeFromComputePool -count=1 -timeout=60s
```

Expected: FAIL because deploy request requires `node_id`.

- [ ] **Step 3: Extend service queries**

In `internal/db/queries/services.sql`, select `pool_id` and `scheduling_mode` for service instances.

Update service insert logic in `full.go` to write new columns.

Run:

```powershell
npm run sqlc:generate
```

- [ ] **Step 4: Extend deploy request validation**

In `full.go`, add request fields:

```go
SchedulingMode string `json:"scheduling_mode"`
PoolID         string `json:"pool_id"`
```

Rules:

- `scheduling_mode=node`: `node_id` required
- `scheduling_mode=pool`: `pool_id` required, `node_id` selected by backend
- default mode remains `node` for backward compatibility

- [ ] **Step 5: Implement pool node selector**

Add:

```go
func (a *app) selectServiceDeployNodeFromPool(ctx context.Context, poolID string, template serviceTemplateLike) (string, []map[string]any, error)
```

Selection:

1. pool exists and active
2. node is worker
3. node online
4. scheduling active
5. k3s ready
6. device type matches template requirement
7. sort by active service count and active reservation count

Return candidate explanations for validation UI.

- [ ] **Step 6: Run target test**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run TestServiceDeployCanSelectNodeFromComputePool -count=1 -timeout=60s
```

Expected: PASS.

---

### Task 7: Add Frontend Types, API Client, Permissions, Menu, and Routes

**Files:**
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/utils/permissions.ts`
- Modify: `frontend/src/app-shell-config.ts`
- Modify: `frontend/src/App.tsx`
- Create: `frontend/src/pages/compute-pools-page.test.cjs`

- [ ] **Step 1: Write failing static frontend test**

Create `frontend/src/pages/compute-pools-page.test.cjs`:

```js
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("compute pool management is wired into frontend shell API and permissions", () => {
  assert.match(read("src/types.ts"), /ComputePool/);
  assert.match(read("src/api/client.ts"), /computePools/);
  assert.match(read("src/api/client.ts"), /computePoolDetail/);
  assert.match(read("src/api/client.ts"), /updateComputePoolNodes/);
  assert.match(read("src/utils/permissions.ts"), /compute-pools:view/);
  assert.match(read("src/app-shell-config.ts"), /算力池管理|绠楀姏姹犵鐞?/);
  assert.match(read("src/App.tsx"), /ComputePoolsPage/);
  assert.match(read("src/App.tsx"), /ComputePoolDetailPage/);
  assert.equal(fs.existsSync(path.join(root, "src/pages/ComputePoolsPage.tsx")), true);
  assert.equal(fs.existsSync(path.join(root, "src/pages/ComputePoolDetailPage.tsx")), true);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```powershell
node --experimental-transform-types --test frontend/src/pages/compute-pools-page.test.cjs
```

Expected: FAIL because pool frontend wiring is missing.

- [ ] **Step 3: Add types**

In `frontend/src/types.ts`, add:

```ts
export type ComputePoolStatus = "active" | "disabled" | "maintenance";
export type ComputePoolType = "cpu" | "gpu" | "npu" | "mixed";
export type SchedulingMode = "auto" | "pool" | "node";

export interface ComputePool {
  id: string;
  name: string;
  description?: string;
  pool_type: ComputePoolType;
  status: ComputePoolStatus;
  max_active_tasks?: number | null;
  labels?: Record<string, unknown>;
  node_count?: number;
  online_node_count?: number;
  schedulable_node_count?: number;
  total_gpu_count?: number;
  total_npu_count?: number;
  reserved_cpu_milli?: number;
  reserved_memory_bytes?: number;
  reserved_gpu_count?: number;
  reserved_npu_count?: number;
  active_task_count?: number;
  health?: string;
}

export interface ComputePoolListResponse {
  items: ComputePool[];
  summary: Record<string, number>;
}

export interface ComputePoolDetailResponse extends ComputePool {
  nodes?: WorkstationNode[];
  reservations?: ComputeTaskReservation[];
  tasks?: ComputeTask[];
}
```

Also add `pool_id?: string`, `pool?: ComputePool`, and `scheduling_mode?: SchedulingMode` to relevant task/service payload and response interfaces.

- [ ] **Step 4: Add API client methods**

In `frontend/src/api/client.ts`, add:

```ts
computePools: () => request<ComputePoolListResponse>("/api/v1/compute-pools"),
computePoolDetail: (id: string) => request<ComputePoolDetailResponse>(`/api/v1/compute-pools/${id}`),
createComputePool: (payload: Partial<ComputePool>) =>
  request<ComputePool>(`/api/v1/compute-pools`, { method: "POST", body: JSON.stringify(payload) }),
updateComputePool: (id: string, payload: Partial<ComputePool>) =>
  request<ComputePool>(`/api/v1/compute-pools/${id}`, { method: "PATCH", body: JSON.stringify(payload) }),
deleteComputePool: (id: string) => request<{ ok: boolean }>(`/api/v1/compute-pools/${id}`, { method: "DELETE" }),
updateComputePoolNodes: (id: string, node_ids: string[]) =>
  request<ComputePoolDetailResponse>(`/api/v1/compute-pools/${id}/nodes`, { method: "PUT", body: JSON.stringify({ node_ids }) }),
```

- [ ] **Step 5: Add permission constants and labels**

In `frontend/src/utils/permissions.ts`, add:

```ts
computePoolsView: "compute-pools:view",
computePoolsCreate: "compute-pools:create",
computePoolsUpdate: "compute-pools:update",
computePoolsDelete: "compute-pools:delete",
computePoolsNodesUpdate: "compute-pools:nodes:update",
```

- [ ] **Step 6: Add menu and routes**

In `frontend/src/app-shell-config.ts`, add a top-level nav item:

```ts
{ key: "compute-pools", label: "算力池管理", path: "#/compute-pools", permission: permissionCodes.computePoolsView }
```

In `frontend/src/App.tsx`, route:

```tsx
if (route === "#/compute-pools") return <ComputePoolsPage navigate={setRoute} />;
if (route.startsWith("#/compute-pools/")) return <ComputePoolDetailPage id={route.split("/").pop() || ""} navigate={setRoute} />;
```

Follow current route dispatch style.

- [ ] **Step 7: Run static test**

Run:

```powershell
node --experimental-transform-types --test frontend/src/pages/compute-pools-page.test.cjs
```

Expected: PASS after placeholder pages exist.

---

### Task 8: Build Compute Pool Overview and Detail Pages

**Files:**
- Create/modify: `frontend/src/pages/ComputePoolsPage.tsx`
- Create/modify: `frontend/src/pages/ComputePoolDetailPage.tsx`
- Test: `frontend/src/pages/compute-pools-page.test.cjs`

- [ ] **Step 1: Extend failing static page test**

Add:

```js
test("compute pool pages expose overview detail membership and reservation state", () => {
  const list = read("src/pages/ComputePoolsPage.tsx");
  const detail = read("src/pages/ComputePoolDetailPage.tsx");
  assert.match(list, /ConsoleTable/);
  assert.match(list, /createComputePool/);
  assert.match(list, /deleteComputePool/);
  assert.match(list, /node_count/);
  assert.match(list, /schedulable_node_count/);
  assert.match(list, /reserved_gpu_count/);
  assert.match(detail, /updateComputePoolNodes/);
  assert.match(detail, /reservations/);
  assert.match(detail, /active_task_count/);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```powershell
node --experimental-transform-types --test frontend/src/pages/compute-pools-page.test.cjs
```

Expected: FAIL until pages are implemented.

- [ ] **Step 3: Implement overview page**

Use existing UI patterns:

- `PageHeader`
- `MetricCard`
- `ConsoleTable`
- `OperationLinks`
- Ant Design `Modal` + `Form` for create/edit

Columns:

- name
- pool_type
- status
- node_count
- online_node_count
- schedulable_node_count
- GPU/NPU capacity and reserved
- active_task_count
- health
- fixed right operations

Default pool delete action must be hidden or disabled.

- [ ] **Step 4: Implement detail page**

Detail page sections:

- basic descriptions
- resource summary metrics
- pool nodes table
- active reservations table
- recent tasks table

Pool node edit can be a modal with a multi-select of worker nodes. Keep node movement validation on backend; frontend only filters obvious control-plane nodes for better UX.

- [ ] **Step 5: Run page test**

Run:

```powershell
node --experimental-transform-types --test frontend/src/pages/compute-pools-page.test.cjs
```

Expected: PASS.

---

### Task 9: Add Node Management Pool Linkage

**Files:**
- Modify: `cmd/workstation-server/full.go`
- Modify: `frontend/src/pages/NodesPage.tsx`
- Modify: `frontend/src/pages/NodeDetailPage.tsx`
- Test: `cmd/workstation-server/main_test.go`
- Test: `frontend/frontend-architecture.test.cjs`

- [ ] **Step 1: Write failing backend node response test**

Extend an existing node list/detail test:

```go
func TestNodeResponsesIncludeComputePool(t *testing.T) {
	// Register a worker and assert GET /api/v1/nodes and /api/v1/nodes/{id}
	// include pool_id and pool_name for cpool_default.
}
```

- [ ] **Step 2: Run backend test to verify it fails**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run TestNodeResponsesIncludeComputePool -count=1 -timeout=60s
```

Expected: FAIL until node responses include pool info.

- [ ] **Step 3: Add pool info to node response**

In `full.go`, where `apiNode` or node map is built, add:

```go
PoolID   string `json:"pool_id,omitempty"`
PoolName string `json:"pool_name,omitempty"`
```

Use `GetComputePoolForNode` with `sql.ErrNoRows` tolerated as no pool.

- [ ] **Step 4: Extend frontend static test**

In `frontend/frontend-architecture.test.cjs`, add assertions:

```js
assert.match(read("src/pages/NodesPage.tsx"), /pool_name|pool_id/);
assert.match(read("src/pages/NodeDetailPage.tsx"), /所属算力池|pool_name|pool_id/);
```

- [ ] **Step 5: Update node pages**

In `NodesPage.tsx`, add `所属算力池` column.

In `NodeDetailPage.tsx`, add detail item and optional move-pool action if user has `compute-pools:nodes:update`.

- [ ] **Step 6: Run tests**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\go-env.ps1 test ./cmd/workstation-server -run TestNodeResponsesIncludeComputePool -count=1 -timeout=60s
node --experimental-transform-types --test frontend/frontend-architecture.test.cjs
```

Expected: PASS.

---

### Task 10: Add Pool Selection to Task Create and Task Detail

**Files:**
- Modify: `frontend/src/pages/TaskCreatePage.tsx`
- Modify: `frontend/src/pages/TaskDetailPage.tsx`
- Modify: `frontend/src/types.ts`
- Test: `frontend/src/pages/tasks-page.test.cjs`

- [ ] **Step 1: Write failing static test**

Extend `frontend/src/pages/tasks-page.test.cjs`:

```js
test("compute task create and detail expose scheduling mode and compute pool", () => {
  const create = read("src/pages/TaskCreatePage.tsx");
  const detail = read("src/pages/TaskDetailPage.tsx");
  assert.match(create, /scheduling_mode/);
  assert.match(create, /pool_id/);
  assert.match(create, /computePools/);
  assert.match(create, /全局自动|指定算力池|指定节点/);
  assert.match(detail, /scheduling_mode/);
  assert.match(detail, /pool_name|pool_id/);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```powershell
node --experimental-transform-types --test frontend/src/pages/tasks-page.test.cjs
```

Expected: FAIL until task pages include pool fields.

- [ ] **Step 3: Update task create form**

Add a query:

```tsx
const poolsQuery = useQuery({ queryKey: ["compute-pools"], queryFn: apiClient.computePools });
```

Add initial value:

```tsx
scheduling_mode: "auto"
```

Add form items:

- `scheduling_mode` Radio.Group
- `pool_id` Select when `scheduling_mode === "pool"`
- `node_id` Select when `scheduling_mode === "node"`

Validation:

- `pool_id` required only for pool mode
- `node_id` required only for node mode
- existing first-step `goNext` must validate scheduling fields too if they are on first step

Normalize payload:

```ts
scheduling_mode: values.scheduling_mode || "auto",
pool_id: values.scheduling_mode === "pool" ? values.pool_id : undefined,
node_id: values.scheduling_mode === "node" ? values.node_id : undefined,
```

- [ ] **Step 4: Update preview table**

Add columns:

- 所属算力池
- 是否目标池
- 池状态

- [ ] **Step 5: Update task detail**

Show:

- 调度方式
- 算力池
- 池级并发状态 from `schedule_result.pool`

- [ ] **Step 6: Run frontend task test**

Run:

```powershell
node --experimental-transform-types --test frontend/src/pages/tasks-page.test.cjs
```

Expected: PASS.

---

### Task 11: Add Pool Selection to Service Deployment and Detail

**Files:**
- Modify: `frontend/src/pages/DeployPage.tsx`
- Modify: `frontend/src/pages/ServiceDetailPage.tsx`
- Modify: `frontend/src/types.ts`
- Test: `frontend/src/pages/services-runtime-display.test.cjs`

- [ ] **Step 1: Write failing static test**

Extend `frontend/src/pages/services-runtime-display.test.cjs` or create a new service deploy test:

```js
test("service deployment supports compute pool scheduling", () => {
  const deploy = read("src/pages/DeployPage.tsx");
  const detail = read("src/pages/ServiceDetailPage.tsx");
  assert.match(deploy, /scheduling_mode/);
  assert.match(deploy, /pool_id/);
  assert.match(deploy, /computePools/);
  assert.match(deploy, /指定算力池|指定节点/);
  assert.match(detail, /pool_name|pool_id|算力池/);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```powershell
node --experimental-transform-types --test frontend/src/pages/services-runtime-display.test.cjs
```

Expected: FAIL until service pages include pool scheduling.

- [ ] **Step 3: Update deploy form**

Add:

```tsx
const poolsQuery = useQuery({ queryKey: ["compute-pools"], queryFn: apiClient.computePools });
```

Add deployment mode:

- `scheduling_mode = "node"` default
- target pool select for pool mode
- target node select for node mode

Normalize payload:

```ts
scheduling_mode: values.scheduling_mode || "node",
pool_id: values.scheduling_mode === "pool" ? values.pool_id : undefined,
node_id: values.scheduling_mode === "node" ? values.node_id : undefined,
```

- [ ] **Step 4: Update validation/deploy result display**

If validation response includes candidate explanations, render pool candidate table or add pool messages into current deployment checks table.

- [ ] **Step 5: Update service detail**

Show:

- 调度方式
- 算力池
- 最终节点

- [ ] **Step 6: Run frontend service test**

Run:

```powershell
node --experimental-transform-types --test frontend/src/pages/services-runtime-display.test.cjs
```

Expected: PASS.

---

### Task 12: Full Verification and Local Smoke

**Files:**
- No planned source changes unless verification exposes defects.

- [ ] **Step 1: Format Go**

Run:

```powershell
npm run go:fmt
```

Expected: exit 0.

- [ ] **Step 2: Run Go tests**

Run:

```powershell
npm run go:test
```

Expected: exit 0.

- [ ] **Step 3: Run frontend static tests**

Run:

```powershell
npm test
```

Expected: all tests pass.

- [ ] **Step 4: Run frontend typecheck**

Run:

```powershell
npm run frontend:typecheck
```

Expected: exit 0.

- [ ] **Step 5: Run frontend build**

Run:

```powershell
npm run frontend:build
```

Expected: exit 0. Existing Vite large chunk warning is acceptable.

- [ ] **Step 6: Restart local server**

Run:

```powershell
npm run dev:background
```

Expected: server listens on `http://localhost:63382`.

- [ ] **Step 7: API smoke test**

Run:

```powershell
$body = @{ username = 'admin'; password = 'ChangeMe123!' } | ConvertTo-Json
$auth = Invoke-RestMethod -Method Post -Uri 'http://localhost:63382/api/v1/auth/login' -ContentType 'application/json' -Body $body
$token = $auth.data.access_token
Invoke-RestMethod -Method Get -Uri 'http://localhost:63382/api/v1/compute-pools' -Headers @{ Authorization = "Bearer $token" }
```

Expected: response contains `items` with `cpool_default`.

- [ ] **Step 8: UI smoke path**

Open:

```text
http://localhost:63382/#/compute-pools
```

Check:

- `算力池管理` menu is visible for admin.
- Default pool is listed.
- Pool detail opens.
- Node list shows pool column.
- Task create can switch between global, pool, and node scheduling.
- Service deploy can switch between node and pool deployment.

- [ ] **Step 9: Changed-file summary**

Because this workspace is not a git repository, manually list changed files in the final response using filesystem evidence rather than `git diff`.
