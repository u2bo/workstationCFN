# Go cmd Adapter Consolidation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Consolidate `cmd/workstation-server` from function-level adapter fragmentation back into module-level entry, routing, and wiring files while keeping business logic in `internal/server/*`.

**Architecture:** Keep `cmd/workstation-server` as the composition layer only: process entry, app assembly, route binding, permission wrapping, and thin delegation. Consolidate tiny adapters by service module (`compute`, `services`, `nodes`, `topology/platform/observability`, `permissions`) and update architecture tests to protect responsibility boundaries rather than requiring many tiny files.

**Tech Stack:** Go 1.25, `net/http`, SQLite/sqlc/goose, existing `internal/server/*` packages, `go test`, architecture guard tests.

---

## Current Baseline

This plan starts after the first correction slice:

- `cmd/workstation-server` file count: `168`
- `cmd/workstation-server/*adapter*.go` count: `120`
- Pure `package main` adapter shells removed.
- `routes_compute_*` merged into `routes_compute_adapter.go`.
- `routes_nodes_*` merged into `routes_nodes_adapter.go`.
- Latest full verification passed with `go test ./... -count=1 -timeout=60s`.

Do not reintroduce function-level adapter files.

## Progress Notes

### 2026-06-05 Compute Consolidation

- Task 1 responsibility guards are in place: adapter count guard, empty adapter guard, and command-layer direct SQL guard.
- Task 2 compute adapter consolidation is complete for queue, pool, quota, task, worker, and scheduler slices.
- Remaining compute adapter files are now module-level:
  - `compute_adapter.go`
  - `compute_pool_adapter.go`
  - `compute_queue_adapter.go`
  - `compute_quota_adapter.go`
  - `compute_scheduler_adapter.go`
  - `compute_task_adapter.go`
  - `compute_worker_adapter.go`
- Removed the scheduler/preview/reservation fragments:
  - `compute_reservation_adapter.go`
  - `compute_schedule_preview_adapter.go`
  - `compute_schedule_preview_bridge_adapter.go`
  - `compute_scheduler_governance_adapter.go`
  - `compute_scheduler_policy_adapter.go`
  - `compute_scheduler_resources_adapter.go`
  - `compute_scheduler.go`
- Current `cmd/workstation-server` counts after this slice:
  - total files: `126`
  - adapter files: `79`
- Verified after the scheduler slice:
  - `go test ./internal/architecture -run 'TestComputeScheduler|TestComputeSchedule|TestComputeReservation|TestCmdWorkstationServer|TestCmdPackagesStayThin' -count=1 -timeout=60s`
  - `go test ./cmd/workstation-server -run 'TestComputeTask|TestComputeQueue|TestComputePool|TestComputeQuota|TestSchedulerPolicy|TestRoutes' -count=1 -timeout=60s`
  - `go test ./internal/server/compute -count=1 -timeout=60s`
- Follow-up completed in final cleanup: legacy non-adapter empty `package main` shells were removed, together with architecture tests that previously forced those placeholder files to exist.

### 2026-06-05 Services Consolidation

- Task 3 services adapter consolidation is complete for deploy, runtime, and service read/action/template slices.
- Remaining services adapter files are module-level:
  - `services_adapter.go`
  - `services_creator_adapter.go`
  - `services_deploy_adapter.go`
  - `services_runtime_adapter.go`
- Removed deploy/runtime/read fragments such as:
  - `services_deploy_request_adapter.go`
  - `services_deploy_validation_adapter.go`
  - `services_deploy_dependency_probe_adapter.go`
  - `services_dependency_probe_bridge_adapter.go`
  - `services_deploy_pool_selection_adapter.go`
  - `services_deploy_execution_adapter.go`
  - `services_pool_planner_adapter.go`
  - `services_validator_adapter.go`
  - `services_port_adapter.go`
  - `services_health_loop_adapter.go`
  - `services_runtime_refresh_adapter.go`
  - `services_action_adapter.go`
  - `services_create_adapter.go`
  - `services_detail_adapter.go`
  - `services_read_adapter.go`
  - `services_summary_adapter.go`
  - `services_template_adapter.go`
- Verified:
  - `go test ./internal/architecture -run 'TestServices|TestCmdWorkstationServer|TestCmdPackagesStayThin' -count=1 -timeout=60s`
  - `go test ./cmd/workstation-server -run 'TestService|TestP0Service|TestGoControlPlaneAuthTemplatesAndEmptyState|TestRoutes' -count=1 -timeout=60s`
  - `go test ./internal/server/services -count=1 -timeout=60s`

### 2026-06-05 Nodes Consolidation

- Task 4 nodes adapter consolidation is complete for agent, discovery, and detail slices.
- Remaining nodes adapter files are module-level:
  - `nodes_agent_adapter.go`
  - `nodes_detail_adapter.go`
  - `nodes_discovery_adapter.go`
  - `nodes_error_adapter.go`
  - `nodes_handlers_adapter.go`
- Removed agent/detail/discovery fragments such as:
  - `nodes_adapter.go`
  - `nodes_agent_auth_adapter.go`
  - `nodes_agent_heartbeat_adapter.go`
  - `nodes_agent_metrics_adapter.go`
  - `nodes_agent_accelerators_adapter.go`
  - `nodes_agent_diagnostics_adapter.go`
  - `nodes_agent_runtime_bridge_adapter.go`
  - `nodes_detail_metrics_adapter.go`
  - `nodes_detail_read_adapter.go`
  - `nodes_detail_runtime_adapter.go`
  - `nodes_discovery_candidate_invite_adapter.go`
  - `nodes_discovery_candidate_records_adapter.go`
  - `nodes_discovery_jobs_adapter.go`
  - `nodes_join_token_adapter.go`
- Current `cmd/workstation-server` counts after compute/services/nodes:
  - total files: `98`
  - adapter files: `51`
- Verified:
  - `go test ./internal/architecture -run 'TestNodes|TestNode|TestCmdWorkstationServer|TestCmdPackagesStayThin' -count=1 -timeout=60s`
  - `go test ./cmd/workstation-server -run 'TestNode|TestNodeDiscovery|TestJoinToken|TestControlPlaneNodeCannotBeDeleted|TestRoutes' -count=1 -timeout=60s`
  - `go test ./internal/server/nodes -count=1 -timeout=60s`

### 2026-06-05 Topology, Platform, and Permissions Consolidation

- Task 5 consolidation is complete for topology, platform/k3s, and permissions.
- Topology is consolidated into `resource_topology_adapter.go`.
- Platform/k3s status, checker, and join helpers are consolidated into `platform_adapter.go`; `k3s_runtime_collector_adapter.go` remains separate as a cohesive runtime collection bridge.
- Permission runtime/access wrappers are consolidated into `permissions.go`; dashboard/topology/ops constants are consolidated into `permissions_ops_access_adapter.go`.
- Verified:
  - `go test ./internal/architecture -run 'TestResourceTopology|TestK3s|TestPermissions|TestCmdWorkstationServer|TestCmdPackagesStayThin' -count=1 -timeout=60s`
  - `go test ./cmd/workstation-server -run 'TestResourceTopology|TestSchedulerStatusUsesLiveK3sNodeSnapshot|TestRole|TestUser|TestRoutes' -count=1 -timeout=60s`
  - `go test ./internal/server/topology ./internal/server/platform ./internal/server/observability ./internal/server/iam -count=1 -timeout=60s`

### 2026-06-05 Final Verification

- Final `cmd/workstation-server` counts:
  - total files: `82`
  - non-test adapter files: `40`
  - test files: `20`
  - other files: `22`
  - empty `package main` shells: `0`
- Direct command-layer query scan:
  - no `QueryContext(`, `ExecContext(`, `.DB.Query`, or `.DB.Exec` matches in non-test `cmd/workstation-server/*.go`
  - remaining `database/sql` imports are for command-layer wiring or `sql.ErrNoRows` mapping, not direct persistence logic
- Full verification:
  - `go test ./... -count=1 -timeout=60s`

## File Structure Direction

`cmd/workstation-server` should converge toward module-level files:

- `compute_adapter.go`, `compute_pool_adapter.go`, `compute_queue_adapter.go`, `compute_quota_adapter.go`, `compute_task_adapter.go`, `compute_worker_adapter.go`
- `services_adapter.go`, `services_deploy_adapter.go`, `services_runtime_adapter.go`
- `nodes_adapter.go`, `nodes_agent_adapter.go`, `nodes_discovery_adapter.go`, `nodes_detail_adapter.go`
- `resource_topology_adapter.go` or `topology_adapter.go`, `platform_adapter.go`, `observability_adapter.go`
- `permissions.go`, `permissions_compute_adapter.go`, `permissions_nodes_services_adapter.go`, `permissions_ops_access_adapter.go`
- route files stay module-level: `routes_compute_adapter.go`, `routes_nodes_adapter.go`, `routes_services_adapter.go`, `routes_observability_adapter.go`, `routes_access_adapter.go`

Business logic stays in:

- `internal/server/compute`
- `internal/server/services`
- `internal/server/nodes`
- `internal/server/topology`
- `internal/server/platform`
- `internal/server/observability`
- `internal/server/iam`

## Task 1: Add Count and Responsibility Guards

**Files:**
- Modify: `internal/architecture/architecture_test.go`
- Modify: `internal/architecture/source_helpers_test.go`
- Test: `internal/architecture/architecture_test.go`

- [ ] **Step 1: Add adapter count guard**

Add a test that counts non-test `cmd/workstation-server/*adapter*.go` files and fails if the count grows above the current baseline.

Target shape:

```go
func TestCmdWorkstationServerAdapterCountDoesNotRegress(t *testing.T) {
	files := cmdServerFilesMatching(t, "*adapter*.go")
	const maxAdapters = 120
	if len(files) > maxAdapters {
		t.Fatalf("cmd/workstation-server has %d adapter files, exceeds consolidation baseline %d", len(files), maxAdapters)
	}
}
```

- [ ] **Step 2: Add empty shell guard**

Add a test that fails if any `*adapter*.go` file contains only `package main`.

Target shape:

```go
func TestCmdWorkstationServerHasNoEmptyAdapterShells(t *testing.T) {
	for _, path := range cmdServerFilesMatching(t, "*adapter*.go") {
		source, ok := optionalSource(t, path)
		if !ok {
			continue
		}
		if strings.TrimSpace(source) == "package main" {
			t.Fatalf("%s is an empty adapter shell; delete it instead", path)
		}
	}
}
```

- [ ] **Step 3: Add command-layer responsibility guard**

Add or extend tests to block direct SQL and business-heavy code in `cmd/workstation-server`.

Forbidden patterns:

```go
[]string{
    "database/sql",
    ".DB.Query",
    ".DB.Exec",
    "QueryContext(",
    "ExecContext(",
}
```

Do not apply this blindly to tests or generated files. Scope it to non-test `.go` files in `cmd/workstation-server`.

- [ ] **Step 4: Run architecture tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/architecture -run 'TestCmdWorkstationServerAdapterCountDoesNotRegress|TestCmdWorkstationServerHasNoEmptyAdapterShells|TestCmdPackagesStayThin' -count=1 -timeout=60s
```

Expected: PASS.

## Task 2: Consolidate Compute Adapter Files

**Files:**
- Modify: `cmd/workstation-server/compute_adapter.go`
- Modify: `cmd/workstation-server/compute_pool_adapter.go`
- Modify: `cmd/workstation-server/compute_queue_adapter.go`
- Modify: `cmd/workstation-server/compute_quota_adapter.go`
- Create or modify: `cmd/workstation-server/compute_task_adapter.go`
- Modify: `cmd/workstation-server/compute_worker_lifecycle_adapter.go` or create `cmd/workstation-server/compute_worker_adapter.go`
- Delete after merge: one-function or tiny compute adapter files below 500 bytes when their content is moved
- Modify tests under `internal/architecture/compute_*_adapter_test.go` as needed so deleted files are treated as completed consolidation

- [ ] **Step 1: Inventory compute adapter functions**

Run:

```powershell
Get-ChildItem cmd\workstation-server -File -Filter 'compute*adapter.go' |
  Sort-Object Name |
  Select-Object Name,Length
```

Classify each file into:

- pool
- queue
- quota
- task
- scheduler
- worker
- shared compute wiring

- [ ] **Step 2: Move queue read/management bridge functions into `compute_queue_adapter.go`**

Merge these tiny or related files where present:

- `compute_queue_detail_adapter.go`
- `compute_queue_read_model_adapter.go`
- `compute_queue_management_adapter.go`

Keep `compute_queue_adapter.go` as a module-level bridge for queue handlers and queue management delegation.

- [ ] **Step 3: Move pool bridge functions into `compute_pool_adapter.go`**

Merge related pool bridge files where present:

- `compute_pool_management_adapter.go`
- `compute_pool_membership_adapter.go`
- `compute_pool_model_adapter.go`
- `compute_pool_read_bridge_adapter.go`
- `compute_pool_resource_summary_adapter.go`
- `compute_pool_resource_summary_bridge_adapter.go`
- `compute_pools_list_adapter.go`
- `compute_pools_read_adapter.go`

If the merged file becomes too long or mixes unrelated concerns, keep two module-level files:

- `compute_pool_adapter.go`
- `compute_pool_read_adapter.go`

Do not split by single helper.

- [ ] **Step 4: Move quota bridge functions into `compute_quota_adapter.go`**

Merge related quota bridge files where present:

- `compute_quota_availability_adapter.go`
- `compute_quota_error_adapter.go`
- `compute_quota_policy_check_adapter.go`
- `compute_quota_reader_bridge_adapter.go`
- `compute_quota_reader_entry_adapter.go`
- `compute_quota_request_model_adapter.go`
- `compute_quota_request_validation_adapter.go`
- `compute_quotas_management_adapter.go`

Keep domain validation and quota policy logic in `internal/server/compute`; `cmd` should delegate only.

- [ ] **Step 5: Move task bridge functions into `compute_task_adapter.go`**

Create `cmd/workstation-server/compute_task_adapter.go` if it does not exist, and merge related files:

- `compute_task_bridge_adapter.go`
- `compute_task_detail_adapter.go`
- `compute_task_list_adapter.go`
- `compute_task_overview_adapter.go`
- `compute_task_queue_reservation_adapter.go`
- `compute_task_read_adapter.go`
- `compute_task_read_model_adapter.go`
- `compute_task_request_adapter.go`
- `compute_task_store_model_adapter.go`
- `compute_task_submission_adapter.go`
- `compute_task_validation_adapter.go`
- `compute_tasks_model_adapter.go`

Keep this as a bridge to `internal/server/compute` task services. If it grows too large, split into:

- `compute_task_adapter.go`
- `compute_task_read_adapter.go`

Do not create per-function files.

- [ ] **Step 6: Move worker bridge files into a module-level worker adapter**

Merge related worker bridge files:

- `compute_worker_lifecycle_adapter.go`
- `compute_worker_mutations_adapter.go`
- `compute_worker_persistence_adapter.go`
- `compute_worker_processor_adapter.go`
- `compute_worker_processor_bridge_adapter.go`
- `compute_worker_read_adapter.go`

Prefer `compute_worker_adapter.go` as the final name if no conflict remains.

- [ ] **Step 7: Update architecture tests**

For tests that read deleted files, change them to use:

```go
source, ok := optionalSource(t, path)
if !ok {
    return
}
```

For module-level files, update tests to forbid SQL/business logic rather than forbid route or bridge delegation.

- [ ] **Step 8: Verify compute consolidation**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/architecture -run 'TestCompute|TestCmdWorkstationServer|TestCmdPackagesStayThin' -count=1 -timeout=60s
go test ./cmd/workstation-server -run 'TestComputeTask|TestComputeQueue|TestComputeQuota|TestComputePool|TestSchedulerPolicy|TestRoutes' -count=1 -timeout=60s
go test ./internal/server/compute -count=1 -timeout=60s
```

Expected: PASS.

## Task 3: Consolidate Services Adapter Files

**Files:**
- Modify: `cmd/workstation-server/services_adapter.go`
- Create or modify: `cmd/workstation-server/services_deploy_adapter.go`
- Modify: `cmd/workstation-server/services_runtime_adapter.go`
- Delete after merge: tiny `services_*_adapter.go` files whose content is moved
- Modify: `internal/architecture/services_*_adapter_test.go`

- [ ] **Step 1: Inventory service adapter files**

Run:

```powershell
Get-ChildItem cmd\workstation-server -File -Filter 'services*adapter.go' |
  Sort-Object Name |
  Select-Object Name,Length
```

Group files into:

- service read/action/create
- deploy request/validation/execution/pool selection
- runtime/health loop/refresh
- template/catalog/planner

- [ ] **Step 2: Merge deploy-related adapters**

Move these related files into `services_deploy_adapter.go`:

- `services_deploy_request_adapter.go`
- `services_deploy_dependency_probe_adapter.go`
- `services_deploy_execution_adapter.go`
- `services_deploy_pool_selection_adapter.go`
- `services_deploy_validation_adapter.go`
- `services_pool_planner_adapter.go`
- `services_validator_adapter.go`

Keep deployment validation and planning logic in `internal/server/services`; `cmd` should only adapt app dependencies.

- [ ] **Step 3: Merge runtime-related adapters**

Move these related files into `services_runtime_adapter.go`:

- `services_health_loop_adapter.go`
- `services_runtime_refresh_adapter.go`
- `services_runtime_adapter.go`

Keep runtime state transitions in `internal/server/services`.

- [ ] **Step 4: Merge service CRUD/read thin adapters**

Move small read/action/create wrappers into `services_adapter.go`:

- `services_action_adapter.go`
- `services_create_adapter.go`
- `services_detail_adapter.go`
- `services_read_adapter.go`
- `services_summary_adapter.go`
- `services_template_adapter.go`

Keep `services_creator_adapter.go` separate only if it remains large and cohesive.

- [ ] **Step 5: Update services architecture tests**

Deleted file tests should use `optionalSource`. Existing tests should guard that deploy/runtime logic does not move back into `cmd`.

- [ ] **Step 6: Verify services consolidation**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/architecture -run 'TestServices|TestCmdWorkstationServer|TestCmdPackagesStayThin' -count=1 -timeout=60s
go test ./cmd/workstation-server -run 'TestService|TestP0Service|TestGoControlPlaneAuthTemplatesAndEmptyState|TestRoutes' -count=1 -timeout=60s
go test ./internal/server/services -count=1 -timeout=60s
```

Expected: PASS.

## Task 4: Consolidate Nodes Adapter Files

**Files:**
- Modify: `cmd/workstation-server/nodes_adapter.go`
- Create or modify: `cmd/workstation-server/nodes_agent_adapter.go`
- Create or modify: `cmd/workstation-server/nodes_discovery_adapter.go`
- Modify: `cmd/workstation-server/nodes_detail_adapter.go`
- Delete after merge: tiny node adapter files whose content is moved
- Modify: `internal/architecture/nodes_*_adapter_test.go`

- [ ] **Step 1: Inventory node adapter files**

Run:

```powershell
Get-ChildItem cmd\workstation-server -File -Filter 'nodes*adapter.go' |
  Sort-Object Name |
  Select-Object Name,Length
```

Group files into:

- base node handlers/errors
- agent runtime/reporting
- discovery jobs/candidates/join token
- node detail/metrics/runtime

- [ ] **Step 2: Merge agent-related adapters**

Move these related files into `nodes_agent_adapter.go`:

- `nodes_agent_auth_adapter.go`
- `nodes_agent_heartbeat_adapter.go`
- `nodes_agent_metrics_adapter.go`
- `nodes_agent_accelerators_adapter.go`
- `nodes_agent_diagnostics_adapter.go`
- `nodes_agent_runtime_bridge_adapter.go`

Keep registration, token validation, install reports, metrics persistence, and diagnostics logic in `internal/server/nodes`.

- [ ] **Step 3: Merge discovery-related adapters**

Move these related files into `nodes_discovery_adapter.go`:

- `nodes_discovery_candidate_invite_adapter.go`
- `nodes_discovery_candidate_records_adapter.go`
- `nodes_discovery_jobs_adapter.go`
- `nodes_join_token_adapter.go`

Keep discovery scanning and join-token issuance logic in `internal/server/nodes`.

- [ ] **Step 4: Merge detail/read adapters**

Move these related files into `nodes_detail_adapter.go`:

- `nodes_detail_metrics_adapter.go`
- `nodes_detail_read_adapter.go`
- `nodes_detail_runtime_adapter.go`

Keep response enrichment and scheduler/onboarding state logic in `internal/server/nodes`.

- [ ] **Step 5: Update node architecture tests**

Change deleted-file tests to `optionalSource`, and keep tests that prevent node persistence/business logic from returning to `cmd`.

- [ ] **Step 6: Verify nodes consolidation**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/architecture -run 'TestNodes|TestCmdWorkstationServer|TestCmdPackagesStayThin' -count=1 -timeout=60s
go test ./cmd/workstation-server -run 'TestNode|TestNodeDiscovery|TestJoinToken|TestControlPlaneNodeCannotBeDeleted|TestRoutes' -count=1 -timeout=60s
go test ./internal/server/nodes -count=1 -timeout=60s
```

Expected: PASS.

## Task 5: Consolidate Topology, Platform, Observability, and Permission Adapters

**Files:**
- Modify or create: `cmd/workstation-server/topology_adapter.go`
- Modify: `cmd/workstation-server/platform_adapter.go`
- Modify: `cmd/workstation-server/observability_adapter.go`
- Modify: `cmd/workstation-server/permissions.go`
- Modify: `cmd/workstation-server/permissions_compute_adapter.go`
- Modify: `cmd/workstation-server/permissions_nodes_services_adapter.go`
- Modify: `cmd/workstation-server/permissions_ops_access_adapter.go`
- Delete after merge: tiny adapters in these modules
- Modify related architecture tests

- [ ] **Step 1: Consolidate resource topology adapters**

Merge these related files:

- `resource_topology_compute_adapter.go`
- `resource_topology_factory_adapter.go`
- `resource_topology_read_bridge_adapter.go`
- `resource_topology_runtime_adapter.go`
- `resource_topology_workloads_adapter.go`

Prefer final file name `resource_topology_adapter.go` or `topology_adapter.go`; choose the name that creates the least churn.

- [ ] **Step 2: Consolidate platform and k3s adapter wiring**

Review and merge small platform/k3s files where cohesive:

- `platform_adapter.go`
- `k3s_status_adapter.go`
- `k3s_checker_adapter.go`
- `k3s_runtime_collector_adapter.go`
- `k3s_join_platform_adapter.go`
- `kubectl_deployer_adapter.go`

Do not merge `kubectl_deployer_adapter.go` if it remains large and cohesive.

- [ ] **Step 3: Consolidate observability adapter wiring**

Keep `observability_adapter.go` as the module-level app bridge. If more observability bridge files appear, merge them here unless the file begins to carry real business logic.

- [ ] **Step 4: Consolidate permission alias files**

Keep permission files grouped by product/menu domain, not by tiny constant buckets:

- `permissions.go`
- `permissions_compute_adapter.go`
- `permissions_nodes_services_adapter.go`
- `permissions_ops_access_adapter.go`

Merge `permissions_dashboard_adapter.go` into the most appropriate existing permission file.

- [ ] **Step 5: Verify topology/platform/permissions consolidation**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/architecture -run 'TestResourceTopology|TestK3s|TestPermissions|TestCmdWorkstationServer|TestCmdPackagesStayThin' -count=1 -timeout=60s
go test ./cmd/workstation-server -run 'TestResourceTopology|TestSchedulerStatusUsesLiveK3sNodeSnapshot|TestRole|TestUser|TestRoutes' -count=1 -timeout=60s
go test ./internal/server/topology ./internal/server/platform ./internal/server/observability ./internal/server/iam -count=1 -timeout=60s
```

Expected: PASS.

## Task 6: Final Verification and Documentation Update

**Files:**
- Modify: `docs/superpowers/specs/2026-06-05-go-cmd-adapter-consolidation-design.md`
- Modify or create: a short progress note in `docs/superpowers/plans/2026-06-05-go-cmd-adapter-consolidation.md`

- [ ] **Step 1: Re-count files**

Run:

```powershell
(Get-ChildItem 'D:\opc\WorkstationCFN\cmd\workstation-server' -File).Count
(Get-ChildItem 'D:\opc\WorkstationCFN\cmd\workstation-server' -File -Filter '*adapter*.go').Count
Get-ChildItem 'D:\opc\WorkstationCFN\cmd\workstation-server' -File |
  Group-Object { if ($_.Name -like '*adapter*.go') { 'adapter' } elseif ($_.Name -like '*test.go') { 'test' } else { 'other' } } |
  Select-Object Name,Count
```

Expected:

- Total file count lower than `168`.
- Adapter count lower than `120`.
- No empty adapter shells.

- [ ] **Step 2: Run full Go verification**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./... -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 3: Check command layer for forbidden responsibilities**

Run:

```powershell
Select-String -Path 'cmd\workstation-server\*.go' -Pattern 'database/sql|QueryContext\\(|ExecContext\\(|\\.DB\\.Query|\\.DB\\.Exec' |
  Where-Object { $_.Path -notlike '*_test.go' }
```

Expected: no non-test matches, except explicitly justified false positives in architecture tests outside `cmd`.

- [ ] **Step 4: Update progress notes**

Update this plan with final counts and completed phases. If the architecture design needs correction based on implementation, update the spec too.

- [ ] **Step 5: Final diff review**

Run:

```powershell
git diff --stat
git diff -- cmd/workstation-server internal/architecture docs/superpowers
```

Review for:

- accidental business logic movement into `cmd`
- duplicate helper implementations
- empty files
- outdated architecture tests that still require old adapter shells
- unrelated changes
