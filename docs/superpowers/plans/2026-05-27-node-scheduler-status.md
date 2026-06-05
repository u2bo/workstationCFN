# Node Scheduler Status Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Show scheduler status in node management list and detail views by combining global K3s API health with per-node K3s Ready state.

**Architecture:** The Go API will add a `scheduler_status` object to node list/detail responses at the HTTP boundary. The React pages will render that object as "调度器状态" while preserving existing node scheduling controls.

**Tech Stack:** Go HTTP handlers, sqlc-backed SQLite models, React, Ant Design, static Node tests, Go tests.

---

### Task 1: API Scheduler Status

**Files:**
- Modify: `cmd/workstation-server/full.go`
- Modify: `cmd/workstation-server/server.go`
- Test: `cmd/workstation-server/main_test.go`

- [ ] Write a failing Go test that expects node list and detail responses to include `scheduler_status`.
- [ ] Run the focused Go test and verify it fails because `scheduler_status` is missing.
- [ ] Add the API field and helper that combines K3s checker status with node `k8s_ready`.
- [ ] Attach the field in node list, detail, label update, isolate, and restore responses.
- [ ] Run the focused Go test and verify it passes.

### Task 2: Frontend Scheduler Status Display

**Files:**
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/components/StatusTag.tsx`
- Modify: `frontend/src/pages/NodesPage.tsx`
- Modify: `frontend/src/pages/NodeDetailPage.tsx`
- Test: `frontend/frontend-architecture.test.cjs`

- [ ] Write a failing static frontend test that expects "调度器状态" in list and detail pages.
- [ ] Run the frontend static test and verify it fails.
- [ ] Add the typed scheduler status model and status labels.
- [ ] Render scheduler status in the node table and detail metadata grid.
- [ ] Run frontend static tests, typecheck, and build.
