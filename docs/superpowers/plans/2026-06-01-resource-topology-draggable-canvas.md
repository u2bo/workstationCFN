# Resource Topology Draggable Canvas Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the current static resource topology illustration with a draggable, zoomable topology canvas while preserving the existing list view.

**Architecture:** Use React Flow in `ResourceTopologyPage.tsx` as the diagram renderer. Keep topology data sourced from the existing `/api/v1/resource-topology` response, derive visual nodes/edges in the page layer, and persist user layout only in browser `localStorage` for MVP.

**Tech Stack:** React, TypeScript, Ant Design, React Flow, localStorage, existing static contract tests.

---

### Task 1: Add Contract Test And Dependency

**Files:**
- Modify: `frontend/package.json`
- Modify: `frontend/package-lock.json`
- Modify: `frontend/src/pages/resource-topology-page.test.cjs`

- [x] Add a failing static test requiring React Flow imports, draggable canvas controls, fit/reset layout actions, and localStorage layout persistence.
- [x] Run `node --experimental-transform-types --test frontend/src/pages/resource-topology-page.test.cjs` and confirm the new assertion fails.
- [x] Install `@xyflow/react` in the frontend package.

### Task 2: Implement Draggable Topology Canvas

**Files:**
- Modify: `frontend/src/pages/ResourceTopologyPage.tsx`
- Modify: `frontend/src/styles/theme.css`

- [x] Replace the static diagram branch with React Flow.
- [x] Derive nodes for platform, pools, and workstation nodes; derive edges from platform to pools and pools to nodes.
- [x] Keep platform node fixed and allow pool/workstation nodes to drag.
- [x] Persist dragged positions to `localStorage` and load them on page open.
- [x] Keep the existing list view unchanged under the `列表` switch.

### Task 3: Verify Runtime

**Files:**
- No source changes expected.

- [x] Run `npm run frontend:typecheck`.
- [x] Run `npm test`.
- [x] Run `npm run frontend:build`.
- [x] Smoke test `http://localhost:63382/#/topology` bundle for React Flow canvas and the resource topology API.
