# Service Deployment State Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Keep recoverable K3s deployment states such as image pulling and container creation visible as deploying/checking instead of abnormal/failing.

**Architecture:** Extend the existing runtime snapshot path to capture Kubernetes waiting reason/message. Reuse the service health loop to keep deploying services in checking state until pods are ready, and only mark abnormal for terminal runtime failures.

**Tech Stack:** Go control plane, SQLite-backed service state, existing React/Ant Design status tags.

---

### Task 1: Add Regression Tests

**Files:**
- Modify: `cmd/workstation-server/main_test.go`

- [ ] Add a test for parsing `state.waiting.reason/message` from `kubectl get pods -o json`.
- [ ] Add a test proving rollout timeout plus `ContainerCreating` keeps service status `deploying` and health `checking`.
- [ ] Run `npm run go:test` and confirm the new tests fail before implementation.

### Task 2: Runtime State Classification

**Files:**
- Modify: `cmd/workstation-server/full.go`

- [ ] Add reason/message fields to `runtimeSnapshot`.
- [ ] Parse waiting reason/message and PodScheduled condition data.
- [ ] Add helpers for recoverable deployment progress versus terminal deployment failure.
- [ ] Store runtime reason/message in the existing runtime summary JSON without changing schema.

### Task 3: Service State Synchronization

**Files:**
- Modify: `cmd/workstation-server/full.go`

- [ ] When rollout times out but runtime is recoverable, keep service `deploying/checking`, clear `last_error`, and keep the deploy task running with a useful current step.
- [ ] Skip HTTP health probe while the service is still in recoverable deployment progress.
- [ ] Mark running deploy tasks succeeded once health passes, or failed if runtime becomes terminal.

### Task 4: UI Status Label

**Files:**
- Modify: `frontend/src/components/StatusTag.tsx`

- [ ] Add `checking` as a first-class processing status label.
- [ ] Run frontend typecheck/build.

### Task 5: Verification

- [ ] Run `npm run go:fmt`.
- [ ] Run `npm run go:test`.
- [ ] Run `npm run frontend:typecheck`.
- [ ] Run `npm run frontend:build`.
- [ ] Run `npm test`.
- [ ] Restart with `npm run dev:background`.
