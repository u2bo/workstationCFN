# Compute Task ETA Estimation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add explainable waiting-time ETA estimates for queued, scheduling, and blocked compute tasks.

**Architecture:** Keep ETA as a read-side enhancement inside `internal/server/compute`. A focused estimator computes a structured `eta` object from the task record, queue state, queue position, historical successful task durations, and blocking hints; task list/detail/queue responses attach that object without creating a second scheduler.

**Tech Stack:** Go server, SQLite/sqlc-adjacent read helpers, React + TypeScript + Ant Design, node test assertions.

---

## File Map

- Create: `internal/server/compute/eta.go`
  - ETA result model, estimator, duration percentile helpers, blocking reason extraction.
- Create: `internal/server/compute/eta_test.go`
  - Unit tests for estimated, blocked, insufficient data, not applicable, and queue concurrency behavior.
- Modify: `internal/server/compute/task_read.go`
  - Attach `eta` to task list/detail responses by calling the estimator.
- Modify: `internal/server/compute/task_read_test.go`
  - Assert `eta` is present for queued tasks and absent or `not_applicable` for completed/running tasks.
- Modify: `frontend/src/types.ts`
  - Add `ComputeTaskEta` and `ComputeTask.eta`.
- Modify: `frontend/src/utils/format.ts`
  - Add ETA duration range formatting helpers.
- Create: `frontend/src/utils/eta.ts`
  - UI label helpers for ETA status, confidence, and tooltip text.
- Create: `frontend/src/utils/eta.test.cjs`
  - Static/source-level tests for ETA helper coverage.
- Modify: `frontend/src/pages/TasksPage.tsx`
  - Add `预计等待` column.
- Modify: `frontend/src/pages/TaskDetailPage.tsx`
  - Add ETA card.
- Modify: `frontend/src/pages/ComputeQueueDetailPage.tsx`
  - Add ETA column to queued/active task tables.
- Modify: `frontend/src/pages/tasks-page.test.cjs`
  - Assert task pages expose ETA fields and helpers.

## Task 1: Backend ETA Model And Unit Tests

**Files:**
- Create: `internal/server/compute/eta.go`
- Create: `internal/server/compute/eta_test.go`

- [ ] **Step 1: Write failing tests for ETA status behavior**

Add table-driven tests:

```go
func TestETAEstimatorReturnsNotApplicableForTerminalTasks(t *testing.T)
func TestETAEstimatorReturnsBlockedWhenScheduleResultHasBlockingReason(t *testing.T)
func TestETAEstimatorReturnsInsufficientDataWithoutHistory(t *testing.T)
func TestETAEstimatorEstimatesRangeFromHistoricalDurations(t *testing.T)
```

Expected assertions:

- `running/succeeded/failed/canceled` -> `status=not_applicable`
- blocked task with `schedule_result_json` governance/quota/resources blocker -> `status=blocked`
- queued task without usable history -> `status=insufficient_data`
- queued task with successful same-template history -> `status=estimated`, min/max seconds, confidence, basis

- [ ] **Step 2: Run backend ETA tests and verify they fail**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/compute -run "TestETA" -timeout=60s
```

Expected: FAIL because `ETAEstimator` does not exist.

- [ ] **Step 3: Implement ETA model and estimator**

Create these focused types in `eta.go`:

```go
type ETAStatus string

const (
    ETAStatusEstimated        ETAStatus = "estimated"
    ETAStatusInsufficientData ETAStatus = "insufficient_data"
    ETAStatusBlocked          ETAStatus = "blocked"
    ETAStatusNotApplicable    ETAStatus = "not_applicable"
    ETAStatusUnknown          ETAStatus = "unknown"
)

type ETAResult struct {
    Status                  ETAStatus `json:"status"`
    QueuePosition           *int64    `json:"queue_position,omitempty"`
    EstimatedWaitSecondsMin *int64    `json:"estimated_wait_seconds_min,omitempty"`
    EstimatedWaitSecondsMax *int64    `json:"estimated_wait_seconds_max,omitempty"`
    EstimatedStartAtMin     *string   `json:"estimated_start_at_min,omitempty"`
    EstimatedStartAtMax     *string   `json:"estimated_start_at_max,omitempty"`
    Confidence              string    `json:"confidence,omitempty"`
    Basis                   []string  `json:"basis,omitempty"`
    BlockingReason          string    `json:"blocking_reason,omitempty"`
}
```

Implement `ETAEstimator.Estimate(task ComputeTaskRecord) map[string]any` or equivalent, following the design:

- only estimate `queued`, `scheduling`, `blocked`
- blocked reasons win
- same-template history first
- same-task-type history fallback
- queue history fallback
- no history -> `insufficient_data`
- queue max active <= 0 -> protect with concurrency 1 and low confidence

- [ ] **Step 4: Run backend ETA tests and verify they pass**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/compute -run "TestETA" -timeout=60s
```

Expected: PASS.

## Task 2: Attach ETA To Task Read Responses

**Files:**
- Modify: `internal/server/compute/task_read.go`
- Modify: `internal/server/compute/task_read_test.go`

- [ ] **Step 1: Write failing task read test assertions**

In `TestTaskReadFromRecordBuildsTaskSummaryAndDetail`, seed at least one successful historical task with same template and assert:

```go
eta := item["eta"].(map[string]any)
if eta["status"] != string(ETAStatusEstimated) {
    t.Fatalf("unexpected eta: %+v", eta)
}
```

Add a list/detail assertion for terminal tasks:

```go
if eta["status"] != string(ETAStatusNotApplicable) {
    t.Fatalf("terminal task eta=%+v", eta)
}
```

- [ ] **Step 2: Run task read tests and verify they fail**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/compute -run "TestTaskRead" -timeout=60s
```

Expected: FAIL because `eta` is not attached.

- [ ] **Step 3: Wire ETA estimator into `TaskRead.FromRecord`**

Add a small helper on `TaskRead`:

```go
func (r TaskRead) eta(row ComputeTaskRecord) map[string]any {
    estimator := ETAEstimator{DB: r.DB, NowMillis: r.nowMillis}
    return estimator.Estimate(row).Map()
}
```

Attach:

```go
item["eta"] = r.eta(row)
```

Do not alter existing `queue_position` and `queue_wait_seconds`; ETA is additive.

- [ ] **Step 4: Run task read tests and verify they pass**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/compute -run "TestTaskRead|TestETA" -timeout=60s
```

Expected: PASS.

## Task 3: Frontend Types And ETA Formatting

**Files:**
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/utils/format.ts`
- Create: `frontend/src/utils/eta.ts`
- Create: `frontend/src/utils/eta.test.cjs`

- [ ] **Step 1: Write failing frontend helper test**

Create `frontend/src/utils/eta.test.cjs` with source checks for:

- `formatEtaWaitRange`
- `etaStatusLabel`
- `etaConfidenceLabel`
- `etaTooltipText`
- `estimated_wait_seconds_min`
- `estimated_wait_seconds_max`

Run:

```powershell
node --test frontend/src/utils/eta.test.cjs
```

Expected: FAIL because helpers do not exist.

- [ ] **Step 2: Add TypeScript types**

Add `ComputeTaskEta` to `frontend/src/types.ts` and add `eta?: ComputeTaskEta` to `ComputeTask`.

- [ ] **Step 3: Add formatting helpers**

In `frontend/src/utils/format.ts`, add:

```ts
export function formatDurationRangeSeconds(min?: number | null, max?: number | null) {
  if (min === undefined || min === null || max === undefined || max === null) return "-";
  if (min === max) return formatDurationSeconds(min);
  return `${formatDurationSeconds(min)} - ${formatDurationSeconds(max)}`;
}
```

In `frontend/src/utils/eta.ts`, add label and tooltip helpers that keep UI strings in one place.

- [ ] **Step 4: Run helper test**

Run:

```powershell
node --test frontend/src/utils/eta.test.cjs
```

Expected: PASS.

## Task 4: Frontend Page Integration

**Files:**
- Modify: `frontend/src/pages/TasksPage.tsx`
- Modify: `frontend/src/pages/TaskDetailPage.tsx`
- Modify: `frontend/src/pages/ComputeQueueDetailPage.tsx`
- Modify: `frontend/src/pages/tasks-page.test.cjs`

- [ ] **Step 1: Extend source-level page tests**

Add assertions:

```js
assert.match(list, /eta/);
assert.match(list, /formatEtaWaitRange/);
assert.match(detail, /ETA|预计等待|eta/);
assert.match(detail, /etaTooltipText/);
```

Expected initial result: FAIL.

- [ ] **Step 2: Add ETA table column to `TasksPage.tsx`**

Add a fixed-width column near existing queue wait:

```tsx
{
  title: "预计等待",
  key: "eta",
  width: 150,
  render: (_, row) => renderEtaSummary(row.eta)
}
```

Use Tooltip for blocked reason/basis.

- [ ] **Step 3: Add ETA card to `TaskDetailPage.tsx`**

Add a `Card` between the base task summary and scheduling/reservation card:

- ETA status
- wait range
- estimated start range
- queue position
- confidence
- basis
- blocking reason

- [ ] **Step 4: Add ETA column to `ComputeQueueDetailPage.tsx`**

Add the same summary renderer to queue task tables.

- [ ] **Step 5: Run frontend source tests**

Run:

```powershell
node --test frontend/src/pages/tasks-page.test.cjs frontend/src/utils/eta.test.cjs
```

Expected: PASS.

## Task 5: Verification And Commit

**Files:**
- All changed files above.

- [ ] **Step 1: Run focused backend tests**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/compute -run "TestETA|TestTaskRead" -timeout=60s
```

Expected: PASS.

- [ ] **Step 2: Run frontend static tests**

Run:

```powershell
node --test frontend/src/pages/tasks-page.test.cjs frontend/src/utils/eta.test.cjs
```

Expected: PASS.

- [ ] **Step 3: Run frontend typecheck**

Run:

```powershell
npm run frontend:typecheck
```

Expected: PASS.

- [ ] **Step 4: Run bounded package tests if time allows**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/compute -timeout=60s
npm test
```

Expected: PASS.

- [ ] **Step 5: Review diff**

Check:

- ETA does not become a second scheduler.
- Missing data does not become fake estimates.
- Existing queue fields remain unchanged.
- UI table widths remain fixed.

- [ ] **Step 6: Commit**

Run:

```powershell
git add internal/server/compute/eta.go internal/server/compute/eta_test.go internal/server/compute/task_read.go internal/server/compute/task_read_test.go frontend/src/types.ts frontend/src/utils/format.ts frontend/src/utils/eta.ts frontend/src/utils/eta.test.cjs frontend/src/pages/TasksPage.tsx frontend/src/pages/TaskDetailPage.tsx frontend/src/pages/ComputeQueueDetailPage.tsx frontend/src/pages/tasks-page.test.cjs docs/superpowers/plans/2026-06-11-compute-task-eta-estimation.md
git commit -m "feat: add compute task eta estimation"
```

