# L1 Docker Task Scheduling Acceptance Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a repeatable L1 local Docker/k3d acceptance runner for compute task scheduling, with clear evidence output and explicit boundaries versus real Linux/GPU/NPU site acceptance.

**Architecture:** Implement a Bash runner under `scripts/` that checks local dependencies, verifies the WorkstationCFN control plane, optionally checks k3d/kubectl state, exercises compute task APIs when a token is provided, and writes a report bundle. Keep it non-destructive by default and make dry-run safe for machines without Docker/k3d.

**Tech Stack:** Bash, curl, Docker CLI, k3d, kubectl, Node static tests, npm scripts, Markdown operations documentation.

---

### Task 1: Static Contract

**Files:**
- Modify: `scripts/acceptance.static.test.cjs`

- [x] Add a failing test that requires:
  - `scripts/l1-docker-task-scheduling-check.sh`
  - `npm run l1:task-scheduling`
  - `docs/operations/l1-docker-task-scheduling-acceptance.md`
  - dependency checks for `docker`, `k3d`, `kubectl`, `curl`
  - phases for dependency, control-plane health, k3d/kubectl, compute task API, queue/reservation, logs/events, and report output

- [x] Run `node --test scripts/acceptance.static.test.cjs` and confirm it fails because the script does not exist yet.

### Task 2: L1 Runner

**Files:**
- Create: `scripts/l1-docker-task-scheduling-check.sh`
- Modify: `package.json`

- [ ] Implement the Bash runner with these modes:
  - default evidence directory: `exports/l1-task-scheduling-<timestamp>`
  - `L1_DRY_RUN=1` for command preview without touching Docker/k3d/API
  - `WORKSTATION_TOKEN` optional; API task creation checks are skipped when absent
  - no destructive cluster delete/recreate by default
- [ ] Add `l1:task-scheduling` npm script.
- [ ] Run the static test again and confirm it passes.

### Task 3: Operations Documentation

**Files:**
- Create: `docs/operations/l1-docker-task-scheduling-acceptance.md`

- [ ] Document L1/L2/L3 acceptance boundaries.
- [ ] Document prerequisites and environment variables.
- [ ] Document dry-run and real run examples.
- [ ] Document expected evidence files and known limitations.

### Task 4: Verification

**Commands:**
- `node --test scripts/acceptance.static.test.cjs`
- `npm test`
- `bash scripts/l1-docker-task-scheduling-check.sh` when Bash is available

- [ ] Confirm static contract passes.
- [ ] Confirm project test suite passes.
- [ ] If local Docker/k3d is not available inside the execution environment, report that only dry-run/static verification was completed.
