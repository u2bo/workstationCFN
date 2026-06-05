# Compute Pool And Queue Delete Actions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make compute pool and queue deletion visible and understandable in list/detail pages while preserving default-resource and in-use protections.

**Architecture:** Reuse existing DELETE APIs and RBAC permissions. Frontend always shows delete in the operation surface when the user has delete permission, but disables protected rows with a tooltip reason. Backend adds explicit compute-pool in-use validation before deletion so users get domain errors instead of raw database constraint failures.

**Tech Stack:** Go server, SQLite/sqlc-style store helpers, React + Ant Design, Node static tests, Go tests.

---

### Task 1: Lock The Expected UI Behavior

**Files:**
- Modify: `frontend/src/pages/compute-pools-page.test.cjs`
- Modify: `frontend/src/pages/compute-queues-page.test.cjs`

- [ ] Add assertions that list pages include delete actions and protected delete reason text.
- [ ] Run `npm test -- frontend/src/pages/compute-pools-page.test.cjs frontend/src/pages/compute-queues-page.test.cjs` and verify the new assertions fail before implementation.

### Task 2: Expose Protected Delete Actions In Frontend

**Files:**
- Modify: `frontend/src/components/OperationLinks.tsx`
- Modify: `frontend/src/pages/ComputePoolsPage.tsx`
- Modify: `frontend/src/pages/ComputeQueuesPage.tsx`
- Modify: `frontend/src/pages/ComputePoolDetailPage.tsx`
- Modify: `frontend/src/pages/ComputeQueueDetailPage.tsx`

- [ ] Add optional tooltip support to operation links.
- [ ] Show disabled delete for default compute pool and default queue with clear reasons.
- [ ] Add delete actions to pool and queue detail headers, then navigate back after success.

### Task 3: Strengthen Backend Delete Validation

**Files:**
- Modify: `cmd/workstation-server/compute_pools.go`
- Modify: `cmd/workstation-server/compute_pools_test.go`

- [ ] Add explicit checks that block deleting a compute pool bound by queues, services, or task history.
- [ ] Return conflict errors with stable codes instead of relying on SQLite foreign key failures.

### Task 4: Verify

**Commands:**
- `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestComputePool|TestComputeQueue" -count=1 -timeout=60s`
- `npm test -- frontend/src/pages/compute-pools-page.test.cjs frontend/src/pages/compute-queues-page.test.cjs`
- `npm run go:test`
- `npm run frontend:typecheck`
- `npm run frontend:build`

- [ ] Restart local background service with `npm run dev:background`.
- [ ] Confirm `http://localhost:63382/healthz` returns 200.
