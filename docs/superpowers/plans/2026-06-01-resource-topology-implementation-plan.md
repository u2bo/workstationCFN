# Resource Topology Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the P0+P1 resource topology feature so users can view compute pools, queues, nodes, services, tasks, reservations, quotas, and alerts in one relationship-oriented page.

**Architecture:** Add one backend aggregation endpoint, `GET /api/v1/resource-topology`, that reuses existing tables as the only source of truth. Add a React topology page that renders a deterministic grouped-card topology by compute pool, with queue/quota context, filters, an abnormal-only mode, and a details drawer linking to existing detail pages.

**Tech Stack:** Go control plane, SQLite/sqlc-backed schema with existing raw SQL patterns, React + TypeScript + Vite + Ant Design, existing RBAC permissions, existing static Node tests and Go tests.

---

## Scope

Implement the approved spec at:

`docs/superpowers/specs/2026-06-01-resource-topology-design.md`

This plan intentionally avoids building a physical network topology, drag-and-drop canvas, full Kubernetes object graph, or a separate CMDB. The feature must reuse existing state from nodes, compute pools, queues, quotas, service instances, compute tasks, reservations, and alerts.

## File Structure

Create:

- `cmd/workstation-server/resource_topology.go`
  - Owns topology response structs and the `handleResourceTopology` handler.
  - Aggregates data from existing tables and emits topology edges.
- `cmd/workstation-server/resource_topology_test.go`
  - Owns backend API tests for permissions, summary, objects, and edges.
- `frontend/src/pages/ResourceTopologyPage.tsx`
  - Owns the resource topology page, filters, grouped topology rendering, and details drawer.
- `frontend/src/pages/resource-topology-page.test.cjs`
  - Static frontend architecture tests for the new page.

Modify:

- `cmd/workstation-server/permissions.go`
  - Add `topology:view` and include it in built-in roles.
- `cmd/workstation-server/server.go`
  - Register `GET /api/v1/resource-topology`.
- `cmd/workstation-server/users_roles_test.go`
  - Assert permission catalog and built-in roles include topology permission.
- `frontend/src/types.ts`
  - Add `ResourceTopology*` response interfaces.
- `frontend/src/api/client.ts`
  - Add `apiClient.resourceTopology`.
- `frontend/src/app-shell-config.ts`
  - Add topology permission, selected menu key, first allowed route, and menu item.
- `frontend/src/app-shell-config.test.mjs`
  - Assert menu order includes `资源拓扑` after `总览`.
- `frontend/src/App.tsx`
  - Add icon, import page, and route guard.
- `frontend/src/utils/permissions.ts`
  - Add topology permission label/group for role editor.
- `frontend/src/pages/roles-page.test.cjs`
  - Assert permission grouping includes topology.
- `frontend/src/styles/theme.css`
  - Add square-card topology styles.
- `frontend/frontend-architecture.test.cjs`
  - Include page wiring expectation if needed.
- `package.json`
  - Add `frontend/src/pages/resource-topology-page.test.cjs` to `npm test`.

No database migration is required for P0+P1 because the feature aggregates existing tables only.

---

### Task 1: Add RBAC Permission, Menu, and Empty Route

**Files:**

- Modify: `cmd/workstation-server/permissions.go`
- Modify: `cmd/workstation-server/users_roles_test.go`
- Modify: `frontend/src/app-shell-config.ts`
- Modify: `frontend/src/app-shell-config.test.mjs`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/utils/permissions.ts`
- Modify: `frontend/src/pages/roles-page.test.cjs`
- Create: `frontend/src/pages/ResourceTopologyPage.tsx`
- Create: `frontend/src/pages/resource-topology-page.test.cjs`
- Modify: `package.json`

- [ ] **Step 1: Write failing backend permission test**

Add assertions in `cmd/workstation-server/users_roles_test.go` near `TestPermissionCatalogAndBuiltinRolesVisible`:

```go
if !contains(mustJSON(permissions), "topology:view") {
	t.Fatalf("expected topology:view in permission catalog, got %+v", permissions)
}
for _, role := range roles {
	if role.Code == "admin" || role.Code == "operator" || role.Code == "viewer" {
		if !contains(mustJSON(role.Permissions), "topology:view") {
			t.Fatalf("expected builtin role %s to include topology:view, got %+v", role.Code, role.Permissions)
		}
	}
}
```

- [ ] **Step 2: Write failing frontend menu tests**

In `frontend/src/app-shell-config.test.mjs`, add:

```js
topologyView: "topology:view",
```

Then update the full-access permission list and expected order:

```js
permissionCodes.dashboardView,
permissionCodes.topologyView,
permissionCodes.computePoolsView,
```

Expected keys:

```js
[
  "dashboard",
  "topology",
  "compute-pools",
  "compute-queues",
  "nodes",
  "platform",
  "tasks-scheduler-policy",
  "compute-quotas",
  "services",
  "tasks",
  "ops-management",
  "system-management"
]
```

Expected labels:

```js
["总览", "资源拓扑", "算力池化", "队列管理", "节点管理", "平台管理", "调度策略", "额度管理", "服务管理", "任务管理", "运维管理", "系统管理"]
```

- [ ] **Step 3: Write failing role grouping test**

In `frontend/src/pages/roles-page.test.cjs`, update the order regex to include `"topology"` after `"dashboard"`, and assert:

```js
assert.match(permissions, /topology:\s*"资源拓扑"/);
assert.match(permissions, /\[permissionCodes\.topologyView\]:\s*"查看资源拓扑"/);
```

- [ ] **Step 4: Write failing page wiring test**

Create `frontend/src/pages/resource-topology-page.test.cjs`:

```js
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("resource topology page is wired into navigation route permissions and api", () => {
  const app = read("src/App.tsx");
  const config = read("src/app-shell-config.ts");
  const client = read("src/api/client.ts");
  const page = read("src/pages/ResourceTopologyPage.tsx");

  assert.match(config, /topologyView:\s*"topology:view"/);
  assert.match(config, /key:\s*"topology"[\s\S]*label:\s*"资源拓扑"[\s\S]*route:\s*"#\/topology"/);
  assert.match(app, /ResourceTopologyPage/);
  assert.match(app, /hash === "#\/topology"/);
  assert.match(client, /resourceTopology:\s*\(\)\s*=>\s*request<ResourceTopologyResponse>\("\/api\/v1\/resource-topology"\)/);
  assert.match(page, /资源拓扑/);
});
```

Add this file to the `npm test` script in `package.json`.

- [ ] **Step 5: Run tests and verify they fail**

Run:

```powershell
npm test
```

Expected: FAIL on missing `topology:view`, missing `ResourceTopologyPage`, missing menu entry, and missing API client method.

- [ ] **Step 6: Add backend permission**

In `cmd/workstation-server/permissions.go`, add:

```go
permTopologyView = "topology:view"
```

Place it after `permDashboardView`.

Add `permTopologyView` to:

- `permissionCatalog()`
- `role_admin` through `permissionCatalog()`
- `role_operator`
- `role_viewer`

- [ ] **Step 7: Add frontend permission and menu**

In `frontend/src/app-shell-config.ts`:

```ts
topologyView: "topology:view",
```

Add to `selectedMenuKey`:

```ts
if (hash.startsWith("#/topology")) return "topology";
```

Add to `firstAllowedRoute` immediately after dashboard:

```ts
if (hasPermission(user, permissionCodes.topologyView)) return "#/topology";
```

Add to `buildNavItems` immediately after dashboard:

```ts
if (hasPermission(user, permissionCodes.topologyView)) {
  items.push({ key: "topology", icon: "topology", label: "资源拓扑", route: "#/topology" });
}
```

- [ ] **Step 8: Add frontend role permission metadata**

In `frontend/src/utils/permissions.ts`, add:

```ts
topologyView: "topology:view",
```

Add label:

```ts
[permissionCodes.topologyView]: "查看资源拓扑",
```

Add group label:

```ts
topology: "资源拓扑",
```

Add group order after dashboard:

```ts
"dashboard",
"topology",
"compute-pools",
```

- [ ] **Step 9: Add placeholder page and route**

Create `frontend/src/pages/ResourceTopologyPage.tsx`:

```tsx
import { Card, Empty } from "antd";
import { PageHeader } from "../components/PageHeader";

export function ResourceTopologyPage() {
  return (
    <>
      <PageHeader title="资源拓扑" subtitle="按算力池、节点、服务、任务和队列查看资源关系。" />
      <Card className="surface-card">
        <Empty description="资源拓扑正在加载。" />
      </Card>
    </>
  );
}
```

In `frontend/src/App.tsx`, import the page and an icon such as `ClusterOutlined` from `@ant-design/icons`.

Add icon:

```tsx
topology: <ClusterOutlined />,
```

Add route near the dashboard/default cases:

```tsx
if (hash === "#/topology") {
  return hasPermission(user, permissionCodes.topologyView) ? <ResourceTopologyPage /> : <AccessDenied navigate={navigate} user={user} />;
}
```

- [ ] **Step 10: Run tests and verify they pass**

Run:

```powershell
npm test
```

Expected: PASS.

- [ ] **Step 11: Commit**

If running in a Git workspace:

```powershell
git add cmd/workstation-server/permissions.go cmd/workstation-server/users_roles_test.go frontend/src/app-shell-config.ts frontend/src/app-shell-config.test.mjs frontend/src/App.tsx frontend/src/utils/permissions.ts frontend/src/pages/roles-page.test.cjs frontend/src/pages/ResourceTopologyPage.tsx frontend/src/pages/resource-topology-page.test.cjs package.json
git commit -m "feat: add resource topology shell"
```

If this workspace is not a Git repository, record the changed files in the implementation notes.

---

### Task 2: Add Resource Topology Backend API

**Files:**

- Create: `cmd/workstation-server/resource_topology.go`
- Create: `cmd/workstation-server/resource_topology_test.go`
- Modify: `cmd/workstation-server/server.go`

- [ ] **Step 1: Write failing API permission test**

Create `cmd/workstation-server/resource_topology_test.go` with a first test:

```go
package main

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestResourceTopologyRequiresTopologyPermission(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := app.routes()

	adminToken := bootstrapAdmin(t, handler)
	createManagedUserForTest(t, app, "topology-no-access", "Viewer123!", "viewer")
	if _, err := app.sqlDB.Exec(`UPDATE roles SET permissions_json = '["dashboard:view"]' WHERE code = 'viewer'`); err != nil {
		t.Fatalf("strip viewer topology permission: %v", err)
	}
	viewerToken := loginAccessToken(t, handler, "topology-no-access", "Viewer123!")

	res := request(t, handler, "/api/v1/resource-topology", http.MethodGet, viewerToken, nil)
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected forbidden without topology permission, got %d body=%s", res.Code, res.Body.String())
	}

	res = request(t, handler, "/api/v1/resource-topology", http.MethodGet, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected admin topology access, got %d body=%s", res.Code, res.Body.String())
	}
}
```

If the roles table uses a different column name for permissions, inspect `migrations/0002_auth_rbac_jwt_refresh.sql` and adjust the update accordingly before running.

- [ ] **Step 2: Write failing aggregation test**

Add `TestResourceTopologyAggregatesPoolsNodesServicesTasksQueuesQuotasAndAlerts`.

Seed data using `app.sqlDB.Exec`:

- `nodes`: one worker node with `status='online'`, `node_type='gpu'`, `node_role='worker'`, `k8s_ready=1`, `agent_online=1`.
- `node_metrics`: latest CPU/memory/disk metrics for that node.
- `accelerators`: one NVIDIA GPU.
- `accelerator_metrics`: GPU utilization and memory usage.
- `compute_pools`: one pool.
- `compute_pool_nodes`: bind node to pool.
- `service_instances`: one running service on the node and pool.
- `compute_queues`: one queue bound to the pool.
- `compute_tasks`: one running task bound to queue, pool, and node.
- `compute_task_reservations`: one active reservation for the task.
- `compute_quota_policies`: one active quota for admin user and pool.
- `alerts`: one active alert with `source_type='service'` and `source_id` matching the service.

Assert response contains:

```go
var topology map[string]any
getJSON(t, handler, "/api/v1/resource-topology", adminToken, &topology)
assertJSONContains(t, topology, "summary")
assertJSONContains(t, topology, "pools")
assertJSONContains(t, topology, "nodes")
assertJSONContains(t, topology, "services")
assertJSONContains(t, topology, "tasks")
assertJSONContains(t, topology, "queues")
assertJSONContains(t, topology, "quota_policies")
assertJSONContains(t, topology, "reservations")
assertJSONContains(t, topology, "alerts")
assertJSONContains(t, topology, "edges")
```

Use existing helper patterns from `main_test.go`, `compute_pools_test.go`, and `compute_queues_test.go`.

- [ ] **Step 3: Run API tests and verify they fail**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestResourceTopology" -count=1
```

Expected: FAIL because the route and handler do not exist.

- [ ] **Step 4: Register backend route**

In `cmd/workstation-server/server.go`, add near dashboard and other read APIs:

```go
mux.HandleFunc("/api/v1/resource-topology", a.withPermission(permTopologyView, a.handleResourceTopology))
```

- [ ] **Step 5: Create topology response structs**

Create `cmd/workstation-server/resource_topology.go`:

```go
package main

import "net/http"

type resourceTopologyResponse struct {
	Summary       resourceTopologySummary       `json:"summary"`
	Pools         []resourceTopologyPool        `json:"pools"`
	Queues        []resourceTopologyQueue       `json:"queues"`
	QuotaPolicies []resourceTopologyQuotaPolicy `json:"quota_policies"`
	Nodes         []resourceTopologyNode        `json:"nodes"`
	Services      []resourceTopologyService     `json:"services"`
	Tasks         []resourceTopologyTask        `json:"tasks"`
	Reservations  []resourceTopologyReservation `json:"reservations"`
	Alerts        []resourceTopologyAlert       `json:"alerts"`
	Edges         []resourceTopologyEdge        `json:"edges"`
}

type resourceTopologySummary struct {
	PoolCount            int64 `json:"pool_count"`
	NodeCount            int64 `json:"node_count"`
	OnlineNodeCount      int64 `json:"online_node_count"`
	SchedulableNodeCount int64 `json:"schedulable_node_count"`
	ServiceCount         int64 `json:"service_count"`
	AbnormalServiceCount int64 `json:"abnormal_service_count"`
	RunningTaskCount     int64 `json:"running_task_count"`
	QueuedTaskCount      int64 `json:"queued_task_count"`
	BlockedTaskCount     int64 `json:"blocked_task_count"`
	FailedTaskCount      int64 `json:"failed_task_count"`
	AlertCount           int64 `json:"alert_count"`
	TotalGPUCount        int64 `json:"total_gpu_count"`
	ReservedGPUCount     int64 `json:"reserved_gpu_count"`
	ReservedNPUCount     int64 `json:"reserved_npu_count"`
}
```

Add focused structs for pools, queues, quota policies, nodes, services, tasks, reservations, alerts, and edges. Keep fields small and UI-oriented.

- [ ] **Step 6: Implement handler with method guard**

Add:

```go
func (a *app) handleResourceTopology(w http.ResponseWriter, r *http.Request, user apiUser) {
	if r.Method != http.MethodGet {
		writeError(w, httpError{status: http.StatusMethodNotAllowed, code: "METHOD_NOT_ALLOWED", message: "method not allowed"})
		return
	}
	topology, err := a.loadResourceTopology(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, topology)
}
```

- [ ] **Step 7: Implement aggregation queries**

Use raw SQL inside `resource_topology.go` to avoid expanding sqlc for a read-only composite view.

Required loaders:

```go
func (a *app) loadResourceTopology(ctx context.Context) (resourceTopologyResponse, error)
func (a *app) loadTopologyPools(ctx context.Context) ([]resourceTopologyPool, error)
func (a *app) loadTopologyQueues(ctx context.Context) ([]resourceTopologyQueue, error)
func (a *app) loadTopologyQuotaPolicies(ctx context.Context) ([]resourceTopologyQuotaPolicy, error)
func (a *app) loadTopologyNodes(ctx context.Context) ([]resourceTopologyNode, error)
func (a *app) loadTopologyServices(ctx context.Context) ([]resourceTopologyService, error)
func (a *app) loadTopologyTasks(ctx context.Context) ([]resourceTopologyTask, error)
func (a *app) loadTopologyReservations(ctx context.Context) ([]resourceTopologyReservation, error)
func (a *app) loadTopologyAlerts(ctx context.Context) ([]resourceTopologyAlert, error)
```

Query constraints:

- Exclude soft-deleted services: `service_instances.deleted_at IS NULL`.
- Exclude soft-deleted tasks: `compute_tasks.deleted_at IS NULL`.
- Exclude soft-deleted quota policies: `compute_quota_policies.deleted_at IS NULL`.
- Active alerts are `alerts.status != 'resolved'`.
- Latest metrics use `ORDER BY collected_at DESC LIMIT 1` per node or a grouped subquery.

- [ ] **Step 8: Build edges**

Add a deterministic edge builder:

```go
func buildResourceTopologyEdges(t resourceTopologyResponse) []resourceTopologyEdge
```

Emit IDs like:

```text
queue:<queue_id> -> pool:<pool_id>
quota:<quota_id> -> pool:<pool_id>
quota:<quota_id> -> queue:<queue_id>
pool:<pool_id> -> node:<node_id>
node:<node_id> -> service:<service_id>
node:<node_id> -> task:<task_id>
queue:<queue_id> -> task:<task_id>
task:<task_id> -> reservation:<reservation_id>
service:<service_id> -> alert:<alert_id>
task:<task_id> -> alert:<alert_id>
node:<node_id> -> alert:<alert_id>
```

Keep edge types explicit:

```go
type resourceTopologyEdge struct {
	ID     string `json:"id"`
	From   string `json:"from"`
	To     string `json:"to"`
	Type   string `json:"type"`
	Status string `json:"status,omitempty"`
}
```

- [ ] **Step 9: Calculate summary**

Compute summary from loaded arrays rather than running a separate large summary query. This avoids a second fact source.

Rules:

- Schedulable node means online-ish status, not isolated, k8s ready, and scheduler status not unavailable when available.
- Abnormal service means `status`, `health_status`, or `last_error` indicates non-running/non-healthy.
- GPU total comes from loaded node accelerator summaries.
- Reserved GPU/NPU comes from active reservations only.

- [ ] **Step 10: Run targeted backend tests**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestResourceTopology" -count=1
```

Expected: PASS.

- [ ] **Step 11: Run all Go tests**

Run:

```powershell
npm run go:test
```

Expected: PASS.

- [ ] **Step 12: Commit**

If running in a Git workspace:

```powershell
git add cmd/workstation-server/resource_topology.go cmd/workstation-server/resource_topology_test.go cmd/workstation-server/server.go
git commit -m "feat: add resource topology api"
```

---

### Task 3: Add Frontend Types and API Client

**Files:**

- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/pages/resource-topology-page.test.cjs`

- [ ] **Step 1: Write failing static type/API assertions**

Extend `frontend/src/pages/resource-topology-page.test.cjs`:

```js
const types = read("src/types.ts");
assert.match(types, /export interface ResourceTopologyResponse/);
assert.match(types, /export interface ResourceTopologyEdge/);
assert.match(types, /export interface ResourceTopologyNode/);
assert.match(types, /export interface ResourceTopologyTask/);
```

Run:

```powershell
npm test
```

Expected: FAIL because types/client are missing.

- [ ] **Step 2: Add topology interfaces**

In `frontend/src/types.ts`, add interfaces:

```ts
export interface ResourceTopologySummary {
  pool_count?: number;
  node_count?: number;
  online_node_count?: number;
  schedulable_node_count?: number;
  service_count?: number;
  abnormal_service_count?: number;
  running_task_count?: number;
  queued_task_count?: number;
  blocked_task_count?: number;
  failed_task_count?: number;
  alert_count?: number;
  total_gpu_count?: number;
  reserved_gpu_count?: number;
  reserved_npu_count?: number;
}

export interface ResourceTopologyEdge {
  id: string;
  from: string;
  to: string;
  type: string;
  status?: string;
}

export interface ResourceTopologyResponse {
  summary: ResourceTopologySummary;
  pools: ComputePool[];
  queues: ComputeQueue[];
  quota_policies: ComputeQuotaPolicy[];
  nodes: WorkstationNode[];
  services: ServiceInstance[];
  tasks: ComputeTask[];
  reservations: ComputeTaskReservation[];
  alerts: PlatformAlert[];
  edges: ResourceTopologyEdge[];
}
```

If backend uses specialized topology shapes, mirror those names instead of reusing existing domain interfaces. Prefer reuse when fields match to reduce duplicate frontend concepts.

- [ ] **Step 3: Add API client method**

In `frontend/src/api/client.ts`, import `ResourceTopologyResponse` and add:

```ts
resourceTopology: () => request<ResourceTopologyResponse>("/api/v1/resource-topology"),
```

- [ ] **Step 4: Run frontend tests and typecheck**

Run:

```powershell
npm test
npm run frontend:typecheck
```

Expected: PASS.

- [ ] **Step 5: Commit**

If running in a Git workspace:

```powershell
git add frontend/src/types.ts frontend/src/api/client.ts frontend/src/pages/resource-topology-page.test.cjs
git commit -m "feat: add resource topology frontend api contract"
```

---

### Task 4: Build the Topology Page Layout

**Files:**

- Modify: `frontend/src/pages/ResourceTopologyPage.tsx`
- Modify: `frontend/src/styles/theme.css`
- Modify: `frontend/src/pages/resource-topology-page.test.cjs`

- [ ] **Step 1: Write failing page structure assertions**

Extend `frontend/src/pages/resource-topology-page.test.cjs`:

```js
assert.match(page, /useQuery\(\{ queryKey:\s*\["resource-topology"\]/);
assert.match(page, /apiClient\.resourceTopology/);
assert.match(page, /topology-summary-grid/);
assert.match(page, /topology-canvas/);
assert.match(page, /topology-pool-section/);
assert.match(page, /Drawer/);
assert.match(page, /只看异常/);
assert.match(page, /算力池/);
assert.match(page, /节点/);
assert.match(page, /服务/);
assert.match(page, /任务/);
```

Run:

```powershell
npm test
```

Expected: FAIL because the page is still placeholder.

- [ ] **Step 2: Implement data loading and local state**

In `ResourceTopologyPage.tsx`, import:

```tsx
import { Alert, Button, Card, Col, Drawer, Empty, Row, Select, Space, Switch, Tag, Tooltip, Typography } from "antd";
import { ReloadOutlined } from "@ant-design/icons";
import { useMemo, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../api/client";
import { PageHeader } from "../components/PageHeader";
import { StatusTag } from "../components/StatusTag";
import { formatBytes, formatComputeReservationSummary, valueOrDash } from "../utils/format";
import type { ResourceTopologyResponse } from "../types";
```

State:

```tsx
const [selectedKind, setSelectedKind] = useState<string>("");
const [selectedId, setSelectedId] = useState<string>("");
const [poolFilter, setPoolFilter] = useState<string>("all");
const [statusFilter, setStatusFilter] = useState<string>("all");
const [abnormalOnly, setAbnormalOnly] = useState(false);
```

Query:

```tsx
const topologyQuery = useQuery({ queryKey: ["resource-topology"], queryFn: apiClient.resourceTopology });
```

- [ ] **Step 3: Render summary strip**

Add summary cards for:

- 算力池
- 在线节点 / 可调度节点
- GPU 预留
- 运行服务 / 异常服务
- 运行任务
- 排队/阻塞
- 告警

Use square cards and compact text:

```tsx
<div className="topology-summary-grid">
  {summaryItems.map((item) => (
    <Card key={item.label} className="topology-summary-card">
      <Typography.Text type="secondary">{item.label}</Typography.Text>
      <Typography.Title level={4}>{item.value}</Typography.Title>
    </Card>
  ))}
</div>
```

- [ ] **Step 4: Render filters**

Add:

- Pool select.
- Status select.
- Abnormal-only switch.
- Refresh button.

Use existing straight-edged style; do not introduce rounded decorative cards.

- [ ] **Step 5: Render queue and quota context layer**

Render a compact row above pool sections:

```text
队列：默认队列 -> 默认算力池
额度：用户/池/队列规则数量
```

Queues should show:

- StatusTag.
- priority.
- max_active_tasks.
- queued/running counts if present.
- bound pool name.

Quota policies should show:

- scope type.
- subject/user.
- status.
- pool or queue name.

- [ ] **Step 6: Render pool sections**

Group nodes by pool ID. For each pool:

- Header: pool name, pool type, status, node count, schedulable count, active tasks, reserved GPU/NPU.
- Body: node cards.

For nodes without pool, place them under `未分配节点`.

- [ ] **Step 7: Render node cards**

Each node card displays:

- Name and IP.
- StatusTag.
- node_role.
- node_type.
- scheduling_state.
- k8s_ready.
- CPU/memory summary.
- GPU/NPU count and reserved values.
- Child chips for services.
- Child chips for running tasks.
- Alert badge if any alert links to node/service/task under it.

Use click handlers:

```tsx
onClick={() => selectObject("node", node.id)}
```

- [ ] **Step 8: Render empty and error states**

If API fails:

```tsx
<Alert type="error" message="资源拓扑加载失败" description={topologyQuery.error?.message} action={<Button onClick={refresh}>重试</Button>} />
```

If no pools/nodes:

```tsx
<Empty description="暂无资源拓扑数据。请先接入节点或创建算力池。" />
```

- [ ] **Step 9: Add styles**

In `frontend/src/styles/theme.css`, add selectors:

```css
.topology-summary-grid { ... }
.topology-summary-card { border-radius:0; }
.topology-toolbar { ... }
.topology-canvas { ... }
.topology-context-row { ... }
.topology-pool-section { border-radius:0; }
.topology-pool-header { ... }
.topology-node-grid { ... }
.topology-node-card { border-radius:0; }
.topology-node-workloads { ... }
.topology-chip { ... }
.topology-chip-alert { ... }
.topology-detail-list { ... }
```

Respect existing no-rounded visual rule. Use `border-radius:0;`.

- [ ] **Step 10: Run frontend tests**

Run:

```powershell
npm test
npm run frontend:typecheck
```

Expected: PASS.

- [ ] **Step 11: Commit**

If running in a Git workspace:

```powershell
git add frontend/src/pages/ResourceTopologyPage.tsx frontend/src/styles/theme.css frontend/src/pages/resource-topology-page.test.cjs
git commit -m "feat: render resource topology page"
```

---

### Task 5: Add Filtering, Abnormal Mode, and Detail Drawer

**Files:**

- Modify: `frontend/src/pages/ResourceTopologyPage.tsx`
- Modify: `frontend/src/pages/resource-topology-page.test.cjs`

- [ ] **Step 1: Write failing interaction structure assertions**

Add static assertions:

```js
assert.match(page, /filteredPools/);
assert.match(page, /abnormalOnly/);
assert.match(page, /selectedObject/);
assert.match(page, /navigate\(`?#\/nodes\/\$\{/);
assert.match(page, /navigate\(`?#\/services\/\$\{/);
assert.match(page, /navigate\(`?#\/tasks\/\$\{/);
assert.match(page, /navigate\(`?#\/compute-pools\/\$\{/);
assert.match(page, /navigate\(`?#\/compute-queues\/\$\{/);
assert.match(page, /navigate\(`?#\/compute-quotas\/\$\{/);
assert.match(page, /navigate\(`?#\/alerts/);
```

Adjust regex syntax if escaping differs.

- [ ] **Step 2: Pass navigate prop**

Change page signature:

```tsx
export function ResourceTopologyPage({ navigate }: { navigate: (next: string) => void }) {
```

Update route in `App.tsx`:

```tsx
<ResourceTopologyPage navigate={navigate} />
```

- [ ] **Step 3: Implement object maps**

Use `useMemo` to create maps:

```tsx
const poolById = new Map(topology.pools.map((pool) => [pool.id, pool]));
const nodeById = new Map(topology.nodes.map((node) => [node.id, node]));
const serviceById = new Map(topology.services.map((service) => [service.id, service]));
const taskById = new Map(topology.tasks.map((task) => [task.id, task]));
const queueById = new Map(topology.queues.map((queue) => [queue.id, queue]));
const quotaById = new Map(topology.quota_policies.map((quota) => [quota.id, quota]));
const alertById = new Map(topology.alerts.map((alert) => [alert.id, alert]));
```

- [ ] **Step 4: Implement abnormal detection**

Add helpers in the page:

```tsx
function isNodeAbnormal(node) { ... }
function isServiceAbnormal(service) { ... }
function isTaskAbnormal(task) { ... }
function isAlertActive(alert) { return String(alert.status) !== "resolved"; }
```

Rules:

- Node abnormal: offline, isolated, k8s not ready when worker, scheduler unavailable, runtime error.
- Service abnormal: `status` not running/pulling/deploying or `health_status` unhealthy/abnormal.
- Task abnormal: blocked, failed, canceled, or error_code present.
- Queue abnormal: paused or blocked task count greater than zero.

- [ ] **Step 5: Implement filters**

Filtering rules:

- Pool filter narrows pool sections.
- Status filter applies to node/service/task cards.
- Abnormal-only keeps abnormal objects plus their parent queue/pool/node containers.
- Filtering must not hide a pool that contains a visible abnormal child.

- [ ] **Step 6: Implement details drawer**

Create:

```tsx
const selectedObject = useMemo(() => resolveSelectedObject(...), [...]);
```

Drawer title includes kind and name.

Drawer body uses existing typography and small description lists:

- StatusTag.
- Key resource fields.
- Related objects.
- Error/waiting reason.
- Primary link button.

Jump targets:

```tsx
pool -> #/compute-pools/:id
node -> #/nodes/:id
service -> #/services/:id
task -> #/tasks/:id
queue -> #/compute-queues/:id
quota -> #/compute-quotas/:id
alert -> #/alerts
```

- [ ] **Step 7: Run frontend tests and build**

Run:

```powershell
npm test
npm run frontend:build
```

Expected: PASS.

- [ ] **Step 8: Commit**

If running in a Git workspace:

```powershell
git add frontend/src/pages/ResourceTopologyPage.tsx frontend/src/pages/resource-topology-page.test.cjs frontend/src/App.tsx
git commit -m "feat: add topology filters and detail drawer"
```

---

### Task 6: End-to-End Local Verification

**Files:**

- No required source changes unless verification exposes a bug.

- [ ] **Step 1: Run full backend tests**

Run:

```powershell
npm run go:test
```

Expected: PASS.

- [ ] **Step 2: Run frontend static tests**

Run:

```powershell
npm test
```

Expected: PASS, including `resource-topology-page.test.cjs`.

- [ ] **Step 3: Run production frontend build**

Run:

```powershell
npm run frontend:build
```

Expected: PASS. Vite chunk-size warnings are acceptable if the build exits 0.

- [ ] **Step 4: Restart local service**

Run:

```powershell
npm run dev:background
```

Expected: service starts at `http://localhost:63382/`.

- [ ] **Step 5: Verify backend API over HTTP**

Login or use an existing token, then request:

```powershell
$token = "<current access token>"
Invoke-WebRequest -UseBasicParsing -Uri 'http://localhost:63382/api/v1/resource-topology' -Headers @{ Authorization = "Bearer $token" } -TimeoutSec 10
```

Expected:

- HTTP 200.
- JSON envelope contains `summary`, `pools`, `nodes`, `services`, `tasks`, `queues`, `quota_policies`, `reservations`, `alerts`, `edges`.

- [ ] **Step 6: Verify served bundle contains new UI**

Run:

```powershell
$index = (Invoke-WebRequest -UseBasicParsing -Uri 'http://localhost:63382/' -TimeoutSec 10).Content
$asset = ([regex]::Match($index, 'src="(/assets/[^"]+\.js)"')).Groups[1].Value
$js = (Invoke-WebRequest -UseBasicParsing -Uri "http://localhost:63382$asset" -TimeoutSec 20).Content
$js.Contains('资源拓扑')
$js.Contains('/api/v1/resource-topology')
```

Expected:

```text
True
True
```

- [ ] **Step 7: Manual browser smoke**

Open:

```text
http://localhost:63382/?v=topology-20260601#/topology
```

Check:

- Left menu contains `资源拓扑`.
- Top summary cards render.
- Pool sections render.
- Clicking a node opens details drawer.
- `只看异常` does not blank the page unless there are no abnormal objects.
- Detail buttons navigate to existing pages.

- [ ] **Step 8: Commit final verification fixes**

If verification required fixes and this is a Git workspace:

```powershell
git add <fixed files>
git commit -m "fix: polish resource topology verification issues"
```

---

## Implementation Notes

- Do not add a topology-specific database table in P0+P1.
- Do not make the frontend synthesize facts from many endpoints; keep `GET /api/v1/resource-topology` as the page data source.
- Keep topology rendering deterministic and compact. Use grouped cards, not a free-layout graph.
- Use object IDs with typed prefixes in edges: `pool:`, `node:`, `service:`, `task:`, `queue:`, `quota:`, `alert:`, `reservation:`.
- Preserve current square enterprise UI style. Avoid rounded decorative cards.
- If a node/service/task has missing related data, show `-` or a clear missing-state label; do not silently invent values.
- Because this local workspace may not be a Git repository, commit steps are conditional. When Git is unavailable, record changed files and verification output in the final implementation summary.

## Review Status

Plan self-check:

- Covers backend API, RBAC, frontend API/types, navigation, page rendering, filters, drawer, and verification.
- Keeps existing domain objects as facts of record.
- Avoids physical network topology and CMDB scope creep.
- Provides TDD-style failing tests before implementation in each slice.

Subagent plan review was not dispatched from this session because the current available subagent tool explicitly requires user authorization for delegation. If the user chooses subagent-driven execution, dispatch a fresh review/implementation agent per the execution option below.

## Execution Options

Plan complete and saved to `docs/superpowers/plans/2026-06-01-resource-topology-implementation-plan.md`.

1. **Subagent-Driven (recommended)** - dispatch a fresh subagent per task, review between tasks, faster iteration.
2. **Inline Execution** - execute tasks in this session using `superpowers:executing-plans`, with checkpoints after each slice.

Ask the user which execution approach they want before writing implementation code.
