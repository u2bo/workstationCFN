# Node Onboarding Field Acceptance Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a field-verifiable node onboarding flow from discovery to install report, Agent online, k3s Ready, and schedulable status.

**Architecture:** Keep the existing Go control plane, Go Agent, SQLite/sqlc-style query patterns, and React/Ant Design UI. Add one install report persistence layer, one onboarding-stage derivation helper, and asynchronous discovery job progress without turning discovery into a full CMDB.

**Tech Stack:** Go, SQLite, Goose migrations, sqlc/manual SQL, React, TypeScript, Ant Design, node:test static frontend tests.

---

## File Structure

**Backend**

- Modify `migrations/0001_init_schema.sql`
  Add install report table and discovery progress fields for fresh databases.
- Add migration `migrations/0002_node_onboarding_reports.sql`
  Add the same schema changes for existing databases.
- Modify `cmd/workstation-server/node_discovery.go`
  Add async scan job progress, scan-job detail/cancel APIs, candidate filtering by scan job, and onboarding stage fields.
- Modify `cmd/workstation-server/full.go`
  Add install report upload/list APIs and node detail enrichment.
- Modify `cmd/workstation-server/server.go`
  Wire routes.
- Modify `cmd/workstation-server/main_test.go` or add `cmd/workstation-server/node_onboarding_test.go`
  Cover report upload, onboarding stage, scan progress, and candidate filtering.

**Agent/scripts**

- Modify `scripts/install-agent.sh`
  Upload install report at start, success, and failure.
- Modify `scripts/install-agent.ps1`
  Upload install report at start, success, and failure.
- Modify `scripts/preflight-agent.sh` and `scripts/preflight-agent.ps1` only if report fields need normalized check names.

**Frontend**

- Modify `frontend/src/types.ts`
  Add `AgentInstallReport`, scan job progress fields, and candidate onboarding fields.
- Modify `frontend/src/api/client.ts`
  Add install report and scan job APIs.
- Modify `frontend/src/pages/NodeDiscoveryPage.tsx`
  Show scan progress, current job filter, onboarding stage, next action, and report summary.
- Modify `frontend/src/pages/NodeDetailPage.tsx`
  Show install reports and Linux/Windows onboarding status.
- Add `frontend/src/pages/node-onboarding-field-acceptance.test.cjs`
  Static tests for UI wiring.

---

## Task 1: Backend Schema for Install Reports and Scan Progress

**Files:**
- Modify: `migrations/0001_init_schema.sql`
- Create: `migrations/0002_node_onboarding_reports.sql`
- Test: `cmd/workstation-server/node_onboarding_test.go`

- [ ] **Step 1: Write failing backend test for report persistence**

Create `cmd/workstation-server/node_onboarding_test.go`:

```go
package main

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestAgentInstallReportUploadAndList(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := app.routes()
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	postJSON(t, handler, "/api/agent/v1/install-reports", registered.AgentToken, map[string]any{
		"node_id": registered.NodeID,
		"phase": "install",
		"status": "failed",
		"summary": "k3s agent failed to start",
		"checks": []map[string]any{{"key": "k3s_agent", "status": "failed", "message": "service inactive"}},
		"remediation": "check journalctl -u k3s-agent.service",
	}, http.StatusOK, nil)

	var reports map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID+"/install-reports", adminToken, &reports)
	items := reports["items"].([]any)
	if len(items) != 1 || !contains(mustJSON(items), "k3s agent failed to start") {
		t.Fatalf("expected install report to be listed, got %+v", reports)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server -run TestAgentInstallReportUploadAndList -count=1 -timeout=60s
```

Expected: FAIL because `/api/agent/v1/install-reports` is not routed or table does not exist.

- [ ] **Step 3: Add schema**

Add table:

```sql
CREATE TABLE IF NOT EXISTS agent_install_reports (
  id TEXT PRIMARY KEY,
  node_id TEXT,
  candidate_id TEXT,
  join_token_id TEXT,
  hostname TEXT,
  ip TEXT,
  os_type TEXT,
  node_type TEXT,
  phase TEXT NOT NULL,
  status TEXT NOT NULL,
  summary TEXT,
  checks_json TEXT NOT NULL DEFAULT '[]',
  logs_excerpt TEXT,
  remediation TEXT,
  started_at INTEGER,
  finished_at INTEGER,
  created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_agent_install_reports_node ON agent_install_reports(node_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_agent_install_reports_candidate ON agent_install_reports(candidate_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_agent_install_reports_token ON agent_install_reports(join_token_id, created_at DESC);
```

Add scan job fields:

```sql
ALTER TABLE discovery_scan_jobs ADD COLUMN scanned_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE discovery_scan_jobs ADD COLUMN failed_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE discovery_scan_jobs ADD COLUMN progress_percent REAL NOT NULL DEFAULT 0;
ALTER TABLE discovery_scan_jobs ADD COLUMN cancel_requested_at INTEGER;
```

- [ ] **Step 4: Implement report upload/list routes**

Add API behavior:

- `POST /api/agent/v1/install-reports`
- `GET /api/v1/nodes/{id}/install-reports`
- `GET /api/v1/nodes/discovery/candidates/{id}/install-reports`

Use agent token for node-bound reports. For pre-registration reports, allow `registration_token` and resolve it to `join_token_id`.

- [ ] **Step 5: Run backend tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server -run TestAgentInstallReportUploadAndList -count=1 -timeout=60s
```

Expected: PASS.

---

## Task 2: Onboarding Stage Derivation

**Files:**
- Modify: `cmd/workstation-server/node_discovery.go`
- Modify: `cmd/workstation-server/full.go`
- Test: `cmd/workstation-server/node_onboarding_test.go`

- [ ] **Step 1: Write failing tests for stage calculation**

Add tests:

```go
func TestDiscoveryCandidateExposesOnboardingStage(t *testing.T) {
	// Create candidate, invite it, upload install report, register node,
	// then assert stage transitions discovered -> invited -> installing -> registered.
}

func TestNodeDetailExposesSchedulableOnboardingStage(t *testing.T) {
	// Register Linux node, heartbeat it, provide ok k3s checker,
	// then assert node detail onboarding.stage is schedulable.
}
```

Expected fields:

```json
{
  "onboarding": {
    "stage": "schedulable",
    "next_action": "node is ready for service deployment",
    "last_report_id": "..."
  }
}
```

- [ ] **Step 2: Run tests to verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server -run 'TestDiscoveryCandidateExposesOnboardingStage|TestNodeDetailExposesSchedulableOnboardingStage' -count=1 -timeout=60s
```

Expected: FAIL because `onboarding` is not returned.

- [ ] **Step 3: Implement helper**

Create helper in backend:

```go
func onboardingStageForCandidate(candidate discoveryCandidate, report *agentInstallReport) map[string]any
func onboardingStageForNode(node apiNode, reports []agentInstallReport) map[string]any
```

Do not duplicate scheduling checks. Reuse existing fields:

- `node.Status`
- `node.AgentOnline`
- `node.SchedulerStatus`
- `node.SchedulingState`
- `node.NodeRole`

- [ ] **Step 4: Enrich candidate and node responses**

Add:

- `candidate.onboarding`
- `node.onboarding`

- [ ] **Step 5: Run tests**

Run same test command. Expected: PASS.

---

## Task 3: Async Discovery Job Progress

**Files:**
- Modify: `cmd/workstation-server/node_discovery.go`
- Modify: `cmd/workstation-server/server.go`
- Test: `cmd/workstation-server/node_discovery_test.go`

- [ ] **Step 1: Write failing test for scan-job progress**

Add test:

```go
func TestDiscoveryScanJobProgressAndFiltering(t *testing.T) {
	// Use injected scanner with 2 candidates.
	// POST scan.
	// GET jobs and assert scanned_count/progress_percent exist.
	// GET candidates?scan_job_id=... and assert only this job's candidates return.
}
```

- [ ] **Step 2: Run test to verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server -run TestDiscoveryScanJobProgressAndFiltering -count=1 -timeout=60s
```

Expected: FAIL because filter/progress fields are incomplete.

- [ ] **Step 3: Implement progress fields**

Keep the existing scanner mostly intact. Update progress before/after scan for now:

- `scanned_count = host count attempted`
- `candidate_count = discovered count`
- `progress_percent = 100` on completed

If a future task needs live progress, split scanner into per-host callback. Do not overbuild in this task.

- [ ] **Step 4: Add candidate filter**

Support:

```text
GET /api/v1/nodes/discovery/candidates?scan_job_id=<id>&page=1&page_size=10
```

- [ ] **Step 5: Run tests**

Expected: PASS.

---

## Task 4: Install Script Report Upload

**Files:**
- Modify: `scripts/install-agent.sh`
- Modify: `scripts/install-agent.ps1`
- Test: `scripts/production-offline-package.test.cjs` or new `scripts/agent-install-report-script.test.cjs`

- [ ] **Step 1: Write failing static tests**

Create test asserting both scripts call `/api/agent/v1/install-reports` and include:

- phase
- status
- summary
- checks
- remediation

- [ ] **Step 2: Run test to verify failure**

Run:

```powershell
node --test scripts/agent-install-report-script.test.cjs
```

Expected: FAIL.

- [ ] **Step 3: Add report upload function to Linux script**

Add a function like:

```bash
upload_install_report() {
  local phase="$1"
  local status="$2"
  local summary="$3"
  curl -fsSL -X POST "$SERVER/api/agent/v1/install-reports" \
    -H "Content-Type: application/json" \
    -d "{\"registration_token\":\"$TOKEN\",\"phase\":\"$phase\",\"status\":\"$status\",\"summary\":\"$summary\"}" || true
}
```

Do not fail installation only because report upload failed.

- [ ] **Step 4: Add report upload function to Windows script**

Add PowerShell equivalent using `Invoke-RestMethod`. Avoid logging tokens.

- [ ] **Step 5: Run script syntax checks**

Run:

```powershell
bash -n scripts/install-agent.sh
powershell -NoProfile -Command "$null = [System.Management.Automation.Language.Parser]::ParseFile('scripts/install-agent.ps1',[ref]$null,[ref]$errors); if($errors.Count){$errors; exit 1}"
node --test scripts/agent-install-report-script.test.cjs
```

Expected: PASS.

---

## Task 5: Frontend Discovery and Node Detail UI

**Files:**
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/pages/NodeDiscoveryPage.tsx`
- Modify: `frontend/src/pages/NodeDetailPage.tsx`
- Test: `frontend/src/pages/node-onboarding-field-acceptance.test.cjs`

- [ ] **Step 1: Write failing frontend static test**

Assert UI consumes:

- `onboarding.stage`
- `onboarding.next_action`
- `installReports`
- `scan_job_id`
- `progress_percent`
- `scanned_count`
- `cancelDiscoveryScan`

- [ ] **Step 2: Run test to verify failure**

Run:

```powershell
node --test frontend/src/pages/node-onboarding-field-acceptance.test.cjs
```

Expected: FAIL.

- [ ] **Step 3: Add types and API client methods**

Types:

```ts
export interface AgentInstallReport { ... }
export interface NodeOnboardingState { stage?: string; next_action?: string; last_report_id?: string; }
```

Client:

- `nodeInstallReports(id)`
- `discoveryCandidateInstallReports(id)`
- `cancelDiscoveryScan(id)`

- [ ] **Step 4: Update NodeDiscoveryPage**

Add:

- scan progress display
- scan job filter
- onboarding stage column
- next action column
- report summary in drawer

- [ ] **Step 5: Update NodeDetailPage**

Add:

- onboarding stage card
- recent install reports table
- Linux worker readiness section
- Windows basic-node explanation when `os` contains windows

- [ ] **Step 6: Run frontend tests and build**

Run:

```powershell
node --test frontend/src/pages/*.test.cjs frontend/frontend-architecture.test.cjs
npm run build --prefix frontend
```

Expected: PASS.

---

## Task 6: End-to-End Acceptance Evidence

**Files:**
- Modify: `docs/product/mvp-acceptance-checklist-and-gap-plan.md`
- Modify: `docs/operations/agent-runtime-operations.md`
- Create: `docs/operations/node-onboarding-field-acceptance.md`
- Test: existing static docs tests if applicable

- [ ] **Step 1: Write documentation checklist**

Create a field run checklist:

- generate Linux GPU token
- run Linux install
- verify install report
- verify Agent online
- verify k3s Ready
- verify schedulable
- generate Windows CPU token
- run Windows install
- verify Windows Service
- verify Windows node marked basic collection node

- [ ] **Step 2: Update MVP acceptance checklist**

Mark new node onboarding evidence requirements.

- [ ] **Step 3: Run final verification**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server -count=1 -timeout=60s
node --test frontend/src/pages/*.test.cjs frontend/frontend-architecture.test.cjs
npm run build --prefix frontend
```

Expected: all pass.

---

## Recommended Execution Order

1. Task 1: install report persistence.
2. Task 2: onboarding stage derivation.
3. Task 3: scan progress and filtering.
4. Task 4: script report upload.
5. Task 5: frontend display.
6. Task 6: field acceptance documentation.

This order keeps each task useful on its own and avoids UI work before the API contract is stable.

