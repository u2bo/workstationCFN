# Docker-First Install Wizard Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Docker-first first-run installation wizard and an authenticated Server status/configuration page for WorkstationCFN.

**Architecture:** Keep `cmd/workstation-server` as route binding and thin adapter only. Put install state, preflight, component checks, server config, and server status in `internal/server/platform`; keep admin creation, password hashing, roles, and sessions in `internal/server/iam`. Frontend adds `InstallWizardPage` for uninitialized systems and a protected platform Server status page after login.

**Tech Stack:** Go `net/http`, SQLite, sqlc + goose migrations, React + TypeScript + Vite + Ant Design, existing node-based frontend static tests.

---

## Reference Documents

- Spec: `docs/superpowers/specs/2026-06-05-docker-first-install-wizard-design.md`
- Architecture guidelines: `docs/architecture/project-architecture-guidelines.md`
- Existing platform module: `internal/server/platform`
- Existing auth/bootstrap module: `internal/server/iam`
- Existing route builder: `internal/server/app/route_builder.go`

## Scope Check

This plan covers one cohesive feature with two user-visible surfaces:

1. First-run install wizard for uninitialized Docker deployments.
2. Authenticated Server status/configuration page after initialization.

It does not implement host-level installation, Docker Compose mutation, DB directory migration, or browser-triggered k3s installation.

## File Structure

Create:

- `migrations/0017_platform_installation_config_preflight.sql`
- `internal/db/queries/platform_install.sql`
- `internal/server/platform/install_models.go`
- `internal/server/platform/install_store.go`
- `internal/server/platform/install_store_test.go`
- `internal/server/platform/install_config.go`
- `internal/server/platform/install_config_test.go`
- `internal/server/platform/preflight.go`
- `internal/server/platform/preflight_test.go`
- `internal/server/platform/components.go`
- `internal/server/platform/components_test.go`
- `internal/server/platform/install_handlers.go`
- `internal/server/platform/install_handlers_test.go`
- `internal/server/platform/server_status.go`
- `internal/server/platform/server_status_test.go`
- `frontend/src/pages/InstallWizardPage.tsx`
- `frontend/src/pages/install-wizard-page.test.cjs`
- `frontend/src/pages/PlatformServerStatusPage.tsx`
- `frontend/src/pages/platform-server-status-page.test.cjs`

Modify:

- `internal/server/app/route_builder.go`
- `internal/server/iam/handlers.go`
- `internal/server/iam/handlers_test.go`
- `internal/server/iam/codes.go`
- `internal/server/iam/route_permissions.go`
- `cmd/workstation-server/platform_adapter.go`
- `cmd/workstation-server/routes_adapter.go` or route binding file that constructs `ControlPlanePlatformRoutes`
- `frontend/src/App.tsx`
- `frontend/src/api/client.ts`
- `frontend/src/types.ts`
- `frontend/src/app-shell-config.ts`
- `frontend/src/utils/permissions.ts`
- `package.json`
- `docs/api/mvp-data-model-and-api-spec.md`

Generated:

- `internal/db/*.sql.go` from `sqlc generate`

## Task 1: Database Schema and sqlc Queries

**Files:**
- Create: `migrations/0017_platform_installation_config_preflight.sql`
- Create: `internal/db/queries/platform_install.sql`
- Generated after sqlc: `internal/db/*.sql.go`

- [ ] **Step 1: Write migration for installation/config/preflight tables**

Create `migrations/0017_platform_installation_config_preflight.sql`:

```sql
-- +goose Up
-- +goose NO TRANSACTION

CREATE TABLE IF NOT EXISTS platform_installation (
  id TEXT PRIMARY KEY,
  status TEXT NOT NULL,
  initialized_at INTEGER,
  initialized_by TEXT,
  install_mode TEXT NOT NULL,
  admin_user_id TEXT,
  last_preflight_status TEXT,
  last_preflight_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  CHECK (status IN ('uninitialized', 'initialized')),
  CHECK (install_mode IN ('docker'))
);

CREATE TABLE IF NOT EXISTS platform_server_config (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL,
  pending_value TEXT,
  value_type TEXT NOT NULL,
  scope TEXT NOT NULL,
  editable INTEGER NOT NULL,
  requires_restart INTEGER NOT NULL,
  description TEXT NOT NULL,
  updated_at INTEGER NOT NULL,
  updated_by TEXT,
  CHECK (value_type IN ('string', 'number', 'boolean', 'json')),
  CHECK (scope IN ('runtime', 'storage', 'source', 'logging', 'security'))
);

CREATE TABLE IF NOT EXISTS platform_preflight_reports (
  id TEXT PRIMARY KEY,
  trigger TEXT NOT NULL,
  status TEXT NOT NULL,
  summary TEXT NOT NULL,
  checks_json TEXT NOT NULL,
  config_snapshot_json TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  created_by TEXT,
  CHECK (trigger IN ('install_wizard', 'manual', 'startup')),
  CHECK (status IN ('passed', 'warning', 'blocked'))
);

-- +goose Down
DROP TABLE IF EXISTS platform_preflight_reports;
DROP TABLE IF EXISTS platform_server_config;
DROP TABLE IF EXISTS platform_installation;
```

- [ ] **Step 2: Add sqlc queries**

Create `internal/db/queries/platform_install.sql`:

```sql
-- name: GetPlatformInstallation :one
SELECT id, status, initialized_at, initialized_by, install_mode, admin_user_id,
       last_preflight_status, last_preflight_at, created_at, updated_at
FROM platform_installation
WHERE id = ?;

-- name: UpsertPlatformInstallation :exec
INSERT INTO platform_installation (
  id, status, initialized_at, initialized_by, install_mode, admin_user_id,
  last_preflight_status, last_preflight_at, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  status = excluded.status,
  initialized_at = excluded.initialized_at,
  initialized_by = excluded.initialized_by,
  install_mode = excluded.install_mode,
  admin_user_id = excluded.admin_user_id,
  last_preflight_status = excluded.last_preflight_status,
  last_preflight_at = excluded.last_preflight_at,
  updated_at = excluded.updated_at;

-- name: ListPlatformServerConfig :many
SELECT key, value, pending_value, value_type, scope, editable, requires_restart,
       description, updated_at, updated_by
FROM platform_server_config
ORDER BY scope, key;

-- name: GetPlatformServerConfig :one
SELECT key, value, pending_value, value_type, scope, editable, requires_restart,
       description, updated_at, updated_by
FROM platform_server_config
WHERE key = ?;

-- name: UpsertPlatformServerConfig :exec
INSERT INTO platform_server_config (
  key, value, pending_value, value_type, scope, editable, requires_restart,
  description, updated_at, updated_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(key) DO UPDATE SET
  value = excluded.value,
  pending_value = excluded.pending_value,
  value_type = excluded.value_type,
  scope = excluded.scope,
  editable = excluded.editable,
  requires_restart = excluded.requires_restart,
  description = excluded.description,
  updated_at = excluded.updated_at,
  updated_by = excluded.updated_by;

-- name: InsertPlatformPreflightReport :exec
INSERT INTO platform_preflight_reports (
  id, trigger, status, summary, checks_json, config_snapshot_json, created_at, created_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListPlatformPreflightReports :many
SELECT id, trigger, status, summary, checks_json, config_snapshot_json, created_at, created_by
FROM platform_preflight_reports
ORDER BY created_at DESC
LIMIT ? OFFSET ?;
```

- [ ] **Step 3: Generate sqlc code**

Run:

```powershell
npm run sqlc:generate
```

Expected: command exits `0` and updates generated files under `internal/db`.

- [ ] **Step 4: Run migration/sqlc focused verification**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/db -count=1 -timeout=60s
```

Expected: package passes or reports no test files without compile errors.

- [ ] **Step 5: Commit**

```powershell
git add migrations/0017_platform_installation_config_preflight.sql internal/db/queries/platform_install.sql internal/db
git commit -m "feat: add platform install persistence"
```

## Task 2: Platform Install Store and Default Config

**Files:**
- Create: `internal/server/platform/install_models.go`
- Create: `internal/server/platform/install_store.go`
- Create: `internal/server/platform/install_store_test.go`
- Create: `internal/server/platform/install_config.go`
- Create: `internal/server/platform/install_config_test.go`

- [ ] **Step 1: Write store tests**

In `install_store_test.go`, cover:

```go
func TestEnsureInstallationCreatesUninitializedRecord(t *testing.T)
func TestCompleteInstallationPersistsInitializedState(t *testing.T)
func TestSaveServerConfigStoresPendingRestartValues(t *testing.T)
func TestReadServerConfigReturnsDefaultSeededKeys(t *testing.T)
```

Use the same in-memory SQLite helpers used by existing platform/iam tests. If no shared helper exists in `internal/server/platform`, add a local helper in the test file only.

- [ ] **Step 2: Run tests and verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/platform -run 'TestEnsureInstallation|TestCompleteInstallation|TestSaveServerConfig|TestReadServerConfig' -count=1 -timeout=60s
```

Expected: FAIL because store functions do not exist.

- [ ] **Step 3: Add models**

In `install_models.go`, define:

```go
type InstallationStatus string

const (
	InstallationUninitialized InstallationStatus = "uninitialized"
	InstallationInitialized   InstallationStatus = "initialized"
)

type PlatformInstallation struct {
	ID                  string
	Status              InstallationStatus
	InitializedAtMillis *int64
	InitializedBy       string
	InstallMode         string
	AdminUserID         string
	LastPreflightStatus string
	LastPreflightAt     *int64
	CreatedAtMillis     int64
	UpdatedAtMillis     int64
}

type ServerConfigItem struct {
	Key             string `json:"key"`
	Value           string `json:"value"`
	PendingValue    string `json:"pending_value,omitempty"`
	ValueType       string `json:"value_type"`
	Scope           string `json:"scope"`
	Editable        bool   `json:"editable"`
	RequiresRestart bool   `json:"requires_restart"`
	Description     string `json:"description"`
	UpdatedAtMillis int64  `json:"updated_at"`
	UpdatedBy       string `json:"updated_by,omitempty"`
}
```

- [ ] **Step 4: Add default config definitions**

In `install_config.go`, define default keys:

```go
func DefaultServerConfig(env RuntimeEnvironment) []ServerConfigItem
func ValidateServerConfigPatch(existing []ServerConfigItem, patch map[string]string) ([]ServerConfigItem, []FieldError)
func HasPendingRestart(items []ServerConfigItem) bool
```

`RuntimeEnvironment` should include public URL, data dir, database path, logs dir, report dir, kubeconfig path, listen addr, public dir, agent dir, image registry, model source.

- [ ] **Step 5: Implement store functions**

In `install_store.go`, implement:

```go
func EnsureInstallation(ctx context.Context, sqlDB *sql.DB, nowMillis int64) (PlatformInstallation, error)
func CompleteInstallation(ctx context.Context, sqlDB *sql.DB, req CompleteInstallationStoreRequest) error
func SeedDefaultServerConfig(ctx context.Context, sqlDB *sql.DB, items []ServerConfigItem, actor string, nowMillis int64) error
func ListServerConfig(ctx context.Context, sqlDB *sql.DB) ([]ServerConfigItem, error)
func PatchServerConfig(ctx context.Context, sqlDB *sql.DB, patch map[string]string, actor string, nowMillis int64) ([]ServerConfigItem, error)
```

- [ ] **Step 6: Run focused tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/platform -run 'TestEnsureInstallation|TestCompleteInstallation|TestSaveServerConfig|TestReadServerConfig' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 7: Commit**

```powershell
git add internal/server/platform/install_models.go internal/server/platform/install_store.go internal/server/platform/install_store_test.go internal/server/platform/install_config.go internal/server/platform/install_config_test.go
git commit -m "feat: add platform install config store"
```

## Task 3: Docker Preflight and Component Checks

**Files:**
- Create: `internal/server/platform/preflight.go`
- Create: `internal/server/platform/preflight_test.go`
- Create: `internal/server/platform/components.go`
- Create: `internal/server/platform/components_test.go`

- [ ] **Step 1: Write preflight tests**

In `preflight_test.go`, cover:

```go
func TestDockerPreflightBlocksWhenDataDirNotWritable(t *testing.T)
func TestDockerPreflightWarnsWhenPublicURLUnreachable(t *testing.T)
func TestDockerPreflightBlocksWhenK3sRequiredAndUnavailable(t *testing.T)
func TestDockerPreflightPassesWithRequiredAssets(t *testing.T)
```

Use injected filesystem and command checker interfaces so tests do not depend on the real machine.

- [ ] **Step 2: Write component tests**

In `components_test.go`, cover:

```go
func TestComponentStatusReportsMissingAgentBinary(t *testing.T)
func TestComponentStatusReportsMigrationStatus(t *testing.T)
func TestComponentStatusMarksRequiredAndOptionalComponents(t *testing.T)
```

- [ ] **Step 3: Run tests and verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/platform -run 'TestDockerPreflight|TestComponentStatus' -count=1 -timeout=60s
```

Expected: FAIL because preflight/component implementations do not exist.

- [ ] **Step 4: Implement preflight models and checker**

In `preflight.go`, define:

```go
type CheckSeverity string
const (
	CheckPassed  CheckSeverity = "passed"
	CheckWarning CheckSeverity = "warning"
	CheckBlocked CheckSeverity = "blocked"
)

type PreflightCheck struct {
	Key         string        `json:"key"`
	Label       string        `json:"label"`
	Severity    CheckSeverity `json:"severity"`
	Message     string        `json:"message"`
	Details     map[string]any `json:"details,omitempty"`
}

type PreflightReport struct {
	Status          CheckSeverity    `json:"status"`
	Summary         string           `json:"summary"`
	Checks          []PreflightCheck `json:"checks"`
	CreatedAtMillis int64           `json:"created_at"`
}

func RunDockerPreflight(ctx context.Context, env RuntimeEnvironment, deps PreflightDeps) PreflightReport
```

Checks must include data dir writable, database openable, required directories, required assets, k3s status, disk space where available, and public URL reachability as warning.

- [ ] **Step 5: Implement component status**

In `components.go`, define:

```go
type ComponentStatus struct {
	Key             string `json:"key"`
	Name            string `json:"name"`
	Type            string `json:"type"`
	Status          string `json:"status"`
	Required        bool   `json:"required"`
	VersionOrPath    string `json:"version_or_path"`
	Message         string `json:"message,omitempty"`
	CheckedAtMillis int64  `json:"checked_at"`
}

func CollectServerComponents(ctx context.Context, env RuntimeEnvironment, deps ComponentDeps) []ComponentStatus
```

- [ ] **Step 6: Run focused tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/platform -run 'TestDockerPreflight|TestComponentStatus' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 7: Commit**

```powershell
git add internal/server/platform/preflight.go internal/server/platform/preflight_test.go internal/server/platform/components.go internal/server/platform/components_test.go
git commit -m "feat: add docker preflight checks"
```

## Task 4: Install APIs and Bootstrap Compatibility

**Files:**
- Create: `internal/server/platform/install_handlers.go`
- Create: `internal/server/platform/install_handlers_test.go`
- Modify: `internal/server/iam/handlers.go`
- Modify: `internal/server/iam/handlers_test.go`

- [ ] **Step 1: Write install handler tests**

In `install_handlers_test.go`, cover:

```go
func TestInstallStateReturnsUninitialized(t *testing.T)
func TestInstallValidateConfigRejectsReadonlyPatch(t *testing.T)
func TestInstallCompleteRejectsBlockedPreflight(t *testing.T)
func TestInstallCompleteRejectsAlreadyInitialized(t *testing.T)
func TestInstallCompleteCreatesAdminThroughCallback(t *testing.T)
```

Use a callback interface for admin creation:

```go
type AdminBootstrapper interface {
	CreateInitialAdmin(ctx context.Context, req InitialAdminRequest) (InitialAdminResult, error)
}
```

- [ ] **Step 2: Run tests and verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/platform -run 'TestInstall' -count=1 -timeout=60s
```

Expected: FAIL because handlers do not exist.

- [ ] **Step 3: Implement install handlers**

In `install_handlers.go`, add:

```go
type InstallHandlers struct {
	SQLDB       *sql.DB
	Env         RuntimeEnvironment
	Preflight   func(context.Context, RuntimeEnvironment) PreflightReport
	Admin       AdminBootstrapper
	NowMillis   func(context.Context) int64
	NewID        func(prefix string) (string, error)
}

func (h InstallHandlers) HandleState(w http.ResponseWriter, r *http.Request)
func (h InstallHandlers) HandlePreflight(w http.ResponseWriter, r *http.Request)
func (h InstallHandlers) HandleValidateConfig(w http.ResponseWriter, r *http.Request)
func (h InstallHandlers) HandleComplete(w http.ResponseWriter, r *http.Request)
```

All install endpoints must reject mutation after initialization. Read-only install state may return initialized status so the frontend can redirect.

- [ ] **Step 4: Extract IAM admin creation**

In `internal/server/iam/handlers.go`, extract current bootstrap admin creation into an exported service-level method that install handlers can call without duplicating password logic:

```go
func (h Handlers) CreateInitialAdmin(ctx context.Context, r *http.Request, req InitialAdminRequest) (SessionBundle, error)
```

Or add the method to `AuthService` if that fits existing patterns better. Do not move password hashing into platform.

- [ ] **Step 5: Keep `/api/v1/auth/bootstrap` compatible**

Modify existing bootstrap POST to call the same admin creation path. Do not remove the endpoint in this task.

- [ ] **Step 6: Run IAM and platform tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/iam ./internal/server/platform -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 7: Commit**

```powershell
git add internal/server/platform/install_handlers.go internal/server/platform/install_handlers_test.go internal/server/iam/handlers.go internal/server/iam/handlers_test.go
git commit -m "feat: add install bootstrap APIs"
```

## Task 5: Authenticated Server Status and Config APIs

**Files:**
- Create: `internal/server/platform/server_status.go`
- Create: `internal/server/platform/server_status_test.go`
- Modify: `internal/server/platform/handlers.go`
- Modify: `internal/server/iam/codes.go`
- Modify: `internal/server/iam/route_permissions.go`

- [ ] **Step 1: Write server status tests**

In `server_status_test.go`, cover:

```go
func TestServerStatusIncludesRuntimeAndK3s(t *testing.T)
func TestServerConfigPatchStoresPendingRestart(t *testing.T)
func TestServerConfigPatchRejectsReadonlyKey(t *testing.T)
func TestPreflightReportIsPersistedForManualTrigger(t *testing.T)
func TestListPreflightReportsReturnsNewestFirst(t *testing.T)
```

- [ ] **Step 2: Run tests and verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/platform -run 'TestServerStatus|TestServerConfig|TestPreflightReport' -count=1 -timeout=60s
```

Expected: FAIL because APIs/service helpers do not exist.

- [ ] **Step 3: Implement server status service**

In `server_status.go`, add:

```go
type ServerStatusResponse struct {
	Status          string              `json:"status"`
	Version         string              `json:"version"`
	StartedAtMillis int64              `json:"started_at"`
	UptimeSeconds   int64              `json:"uptime_seconds"`
	ListenAddr      string             `json:"listen_addr"`
	PublicBaseURL   string             `json:"public_base_url"`
	RuntimeMode     string             `json:"runtime_mode"`
	Database        map[string]any     `json:"database"`
	K3s             map[string]any     `json:"k3s"`
	HasPendingRestart bool             `json:"has_pending_restart"`
}
```

Expose handler methods for status, config GET/PATCH, manual preflight, reports, and components.

- [ ] **Step 4: Add permission code**

In `internal/server/iam/codes.go`, add a platform/server config permission such as:

```go
PermissionPlatformServerView   = "platform.server.view"
PermissionPlatformServerManage = "platform.server.manage"
```

Add these to built-in admin permissions and route permission mapping in `route_permissions.go`.

- [ ] **Step 5: Run focused tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/platform ./internal/server/iam -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 6: Commit**

```powershell
git add internal/server/platform/server_status.go internal/server/platform/server_status_test.go internal/server/platform/handlers.go internal/server/iam/codes.go internal/server/iam/route_permissions.go
git commit -m "feat: add platform server status APIs"
```

## Task 6: Route Binding and cmd Adapter Wiring

**Files:**
- Modify: `internal/server/app/route_builder.go`
- Modify: `cmd/workstation-server/platform_adapter.go`
- Modify: `cmd/workstation-server/routes_adapter.go` or current route-construction file
- Test: `internal/server/app/route_builder_test.go`
- Test: `cmd/workstation-server/main_test.go` or a smaller route adapter test

- [ ] **Step 1: Write route registration tests**

Add tests that assert these routes are registered:

```text
/api/v1/install/state
/api/v1/install/preflight
/api/v1/install/validate-config
/api/v1/install/complete
/api/v1/platform/server-status
/api/v1/platform/server-config
/api/v1/platform/server-preflight
/api/v1/platform/server-preflight/reports
/api/v1/platform/server-components
```

- [ ] **Step 2: Run tests and verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/app ./cmd/workstation-server -run 'Test.*Route|Test.*Install|Test.*Platform' -count=1 -timeout=60s
```

Expected: FAIL because routes are not registered.

- [ ] **Step 3: Extend route structs**

In `internal/server/app/route_builder.go`, extend `ControlPlanePlatformRoutes`:

```go
InstallState          http.Handler
InstallPreflight      http.Handler
InstallValidateConfig http.Handler
InstallComplete       http.Handler
ServerStatus          http.Handler
ServerConfig          http.Handler
ServerPreflight       http.Handler
ServerPreflightReports http.Handler
ServerComponents      http.Handler
```

Register them in `BuildControlPlaneMux`.

- [ ] **Step 4: Wire platform handlers in cmd**

In `cmd/workstation-server/platform_adapter.go`, create platform install/status handlers with dependencies from `app`: SQL DB, k3s checker, runtime paths, current time, ID generator, IAM admin bootstrapper.

Keep the adapter thin: no SQL queries, no preflight business logic, no response assembly.

- [ ] **Step 5: Run route tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/app ./cmd/workstation-server -run 'Test.*Route|Test.*Install|Test.*Platform' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 6: Run architecture gate**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/architecture -count=1 -timeout=60s
```

Expected: PASS; no SQL or business logic returns to `cmd/workstation-server`.

- [ ] **Step 7: Commit**

```powershell
git add internal/server/app/route_builder.go internal/server/app/route_builder_test.go cmd/workstation-server/platform_adapter.go cmd/workstation-server/routes_adapter.go cmd/workstation-server/*test.go
git commit -m "feat: wire install platform routes"
```

## Task 7: Frontend Types, API Client, and Install Wizard

**Files:**
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/App.tsx`
- Create: `frontend/src/pages/InstallWizardPage.tsx`
- Create: `frontend/src/pages/install-wizard-page.test.cjs`
- Modify: `package.json`

- [ ] **Step 1: Write frontend static tests for route behavior**

In `install-wizard-page.test.cjs`, assert:

- `App.tsx` routes `initialized=false` to `#/install`.
- `InstallWizardPage.tsx` calls `apiClient.installState`, `apiClient.installPreflight`, `apiClient.installValidateConfig`, and `apiClient.installComplete`.
- Blocking preflight disables completion.
- Password confirmation error text is present.

- [ ] **Step 2: Run tests and verify they fail**

Run:

```powershell
node --test frontend/src/pages/install-wizard-page.test.cjs
```

Expected: FAIL because files/API methods are missing.

- [ ] **Step 3: Add frontend types**

In `frontend/src/types.ts`, add:

```ts
export interface InstallStateResponse { initialized: boolean; status: string; recommended_step: string; }
export interface PreflightCheck { key: string; label: string; severity: "passed" | "warning" | "blocked"; message: string; details?: Record<string, unknown>; }
export interface PreflightReport { status: "passed" | "warning" | "blocked"; summary: string; checks: PreflightCheck[]; created_at: number; }
export interface ServerConfigItem { key: string; value: string; pending_value?: string; value_type: string; scope: string; editable: boolean; requires_restart: boolean; description: string; updated_at: number; updated_by?: string; }
export interface InstallCompletePayload { config: Record<string, string>; admin: { password: string; display_name?: string; note?: string }; }
```

- [ ] **Step 4: Add API client methods**

In `frontend/src/api/client.ts`, add:

```ts
installState: () => request<InstallStateResponse>("/api/v1/install/state", { auth: false }),
installPreflight: () => request<PreflightReport>("/api/v1/install/preflight", { auth: false }),
installValidateConfig: (payload: { config: Record<string, string> }) =>
  request<{ ok: boolean; items: ServerConfigItem[] }>("/api/v1/install/validate-config", { method: "POST", auth: false, body: JSON.stringify(payload) }),
installComplete: (payload: InstallCompletePayload) =>
  request<{ ok: boolean }>("/api/v1/install/complete", { method: "POST", auth: false, body: JSON.stringify(payload) }),
```

- [ ] **Step 5: Implement `InstallWizardPage`**

Use Ant Design `Steps`, `Form`, `Alert`, `Table`, `Card`, and `Button`.

Required behavior:

- Auto-load state and preflight.
- Five steps: preflight, config, components, admin, confirm.
- Block final submit if any preflight check has `severity === "blocked"`.
- Validate admin password and confirmation.
- On completion: clear token, invalidate bootstrap query, navigate `#/login`.

- [ ] **Step 6: Update App routing**

In `frontend/src/App.tsx`, replace uninitialized routing target from `#/setup` to `#/install` and render `InstallWizardPage` when `bootstrapQuery.data?.initialized === false`.

Keep `AuthPage mode="setup"` only as short-term fallback if needed by tests.

- [ ] **Step 7: Add test command to package.json**

Add `frontend/src/pages/install-wizard-page.test.cjs` to the existing `npm test` list.

- [ ] **Step 8: Run frontend tests**

Run:

```powershell
node --test frontend/src/pages/install-wizard-page.test.cjs
npm test
```

Expected: PASS.

- [ ] **Step 9: Commit**

```powershell
git add frontend/src/types.ts frontend/src/api/client.ts frontend/src/App.tsx frontend/src/pages/InstallWizardPage.tsx frontend/src/pages/install-wizard-page.test.cjs package.json
git commit -m "feat: add first-run install wizard UI"
```

## Task 8: Frontend Server Status Page and Menu Integration

**Files:**
- Create: `frontend/src/pages/PlatformServerStatusPage.tsx`
- Create: `frontend/src/pages/platform-server-status-page.test.cjs`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/app-shell-config.ts`
- Modify: `frontend/src/utils/permissions.ts`
- Modify: `package.json`

- [ ] **Step 1: Write static tests**

In `platform-server-status-page.test.cjs`, assert:

- Menu contains `Server 状态配置` under platform management.
- Page calls `apiClient.platformServerStatus`, `platformServerConfig`, `platformServerComponents`, and `platformPreflightReports`.
- Read-only fields are rendered disabled.
- Pending restart text is present.
- Save action calls `platformUpdateServerConfig`.

- [ ] **Step 2: Run tests and verify they fail**

Run:

```powershell
node --test frontend/src/pages/platform-server-status-page.test.cjs
```

Expected: FAIL because page/API/menu are missing.

- [ ] **Step 3: Add API methods**

In `frontend/src/api/client.ts`, add authenticated methods:

```ts
platformServerStatus: () => request<PlatformServerStatus>("/api/v1/platform/server-status"),
platformServerConfig: () => request<ServerConfigItem[]>("/api/v1/platform/server-config"),
platformUpdateServerConfig: (payload: { values: Record<string, string> }) =>
  request<ServerConfigItem[]>("/api/v1/platform/server-config", { method: "PATCH", body: JSON.stringify(payload) }),
platformServerPreflight: () => request<PreflightReport>("/api/v1/platform/server-preflight", { method: "POST", body: "{}" }),
platformPreflightReports: () => request<PreflightReportListResponse>("/api/v1/platform/server-preflight/reports"),
platformServerComponents: () => request<ComponentStatus[]>("/api/v1/platform/server-components"),
```

- [ ] **Step 4: Implement Server status page**

Use existing page style:

- `PageHeader`
- top status cards
- config table/form with current and pending values
- component status table
- preflight reports table
- alert for pending restart

Do not implement admin password change here.

- [ ] **Step 5: Add menu and route**

Add route `#/platform/server` or `#/platform/server-status`. Use one consistent route in `App.tsx` and `app-shell-config.ts`.

Add permission checks using new permission code from backend.

- [ ] **Step 6: Add test command to package.json**

Add `frontend/src/pages/platform-server-status-page.test.cjs` to `npm test`.

- [ ] **Step 7: Run frontend tests**

Run:

```powershell
node --test frontend/src/pages/platform-server-status-page.test.cjs
npm test
```

Expected: PASS.

- [ ] **Step 8: Commit**

```powershell
git add frontend/src/pages/PlatformServerStatusPage.tsx frontend/src/pages/platform-server-status-page.test.cjs frontend/src/api/client.ts frontend/src/types.ts frontend/src/App.tsx frontend/src/app-shell-config.ts frontend/src/utils/permissions.ts package.json
git commit -m "feat: add platform server status page"
```

## Task 9: API Docs and Acceptance Evidence

**Files:**
- Modify: `docs/api/mvp-data-model-and-api-spec.md`
- Modify: `docs/product/mvp-acceptance-checklist-and-gap-plan.md`
- Optional modify: `README.md`

- [ ] **Step 1: Update API/data model docs**

Document:

- `platform_installation`
- `platform_server_config`
- `platform_preflight_reports`
- install APIs
- platform server status APIs
- new permission codes

- [ ] **Step 2: Update MVP acceptance checklist**

Add acceptance items:

- First Docker visit shows install wizard.
- Blocked preflight prevents completion.
- Admin password is set during install.
- Admin can log in after install.
- Server status page shows runtime/config/components/reports.
- Pending restart config is clearly indicated.

- [ ] **Step 3: Run docs/static tests**

Run:

```powershell
npm test
```

Expected: PASS.

- [ ] **Step 4: Commit**

```powershell
git add docs/api/mvp-data-model-and-api-spec.md docs/product/mvp-acceptance-checklist-and-gap-plan.md README.md
git commit -m "docs: document install wizard APIs"
```

## Task 10: Final Verification

**Files:** no new files expected.

- [ ] **Step 1: Run backend focused tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./internal/server/platform ./internal/server/iam ./internal/server/app ./cmd/workstation-server ./internal/architecture -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 2: Run full Go tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go test ./... -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 3: Run frontend/static tests**

Run:

```powershell
npm test
npm run frontend:build
```

Expected: PASS.

- [ ] **Step 4: Smoke test with local server**

Start:

```powershell
npm run dev:background
```

Smoke requests:

```powershell
Invoke-WebRequest -UseBasicParsing http://localhost:63382/api/v1/auth/bootstrap
Invoke-WebRequest -UseBasicParsing http://localhost:63382/api/v1/install/state
```

Expected:

- Bootstrap returns `initialized=false` on a clean DB.
- Browser route shows `#/install`.
- After completing install, bootstrap returns `initialized=true`.
- Login with `admin` succeeds.

- [ ] **Step 5: Production build path check**

Run at least Go build commands used by Dockerfile:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'
go build -o .tmp/verify-build/workstation-server.exe ./cmd/workstation-server
go build -o .tmp/verify-build/workstation-agent.exe ./cmd/workstation-agent
```

Expected: both commands exit `0`.

- [ ] **Step 6: Commit final fixes if any**

```powershell
git status --short
git add <only files changed for this feature>
git commit -m "test: verify install wizard flow"
```

Skip this commit if there are no changes after verification.
