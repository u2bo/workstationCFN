# Final Stack Structure Cleanup Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Remove temporary Node/plain-JS implementation paths and leave only the confirmed Go + React + TypeScript + Vite + Ant Design + sqlc/goose structure.

**Architecture:** Go control plane and Go agent remain the only backend runtime. SQLite schema and sqlc queries move to root-level `migrations/` and `internal/db/queries/`; frontend becomes a Vite React app served from `frontend/dist` with SPA fallback.

**Tech Stack:** Go, SQLite, sqlc, goose-compatible migrations, React, TypeScript, Vite, Ant Design, TanStack Query, Zustand.

---

### Task 1: Add Structure Guard Tests

**Files:**
- Create: `scripts/project-structure.test.cjs`
- Create: `frontend/frontend-architecture.test.cjs`
- Modify: `package.json`

- [ ] Write tests proving `backend/` is no longer part of the final tree.
- [ ] Write tests proving sqlc/goose files live under final Go-oriented paths.
- [ ] Write tests proving frontend has React/Vite/AntD package and source structure.
- [ ] Run `npm test` and verify the new tests fail before cleanup.

### Task 2: Move Database Inputs

**Files:**
- Create: `migrations/0001_init_schema.sql`
- Create: `internal/db/queries/*.sql`
- Modify: `sqlc.yaml`
- Modify: `cmd/workstation-server/store.go`

- [ ] Move goose migration out of `backend/migrations`.
- [ ] Move sqlc SQL files out of `backend/sqlc/queries`.
- [ ] Update sqlc config and Go migration root discovery.
- [ ] Run Go tests.

### Task 3: Remove Temporary Node Backend

**Files:**
- Delete: `backend/**`
- Modify: `package.json`
- Modify: docs and scripts that mention `backend/migrations`.

- [ ] Remove `dev:node` and `backend/mvp.test.js` from scripts.
- [ ] Delete Node backend files and temporary test databases.
- [ ] Update release packaging to copy `migrations/` from final location.

### Task 4: Build Standard React Frontend

**Files:**
- Create: `frontend/package.json`, `frontend/tsconfig*.json`, `frontend/vite.config.ts`
- Create: `frontend/src/**`
- Replace: `frontend/index.html`
- Remove: `frontend/app.js`, `frontend/styles.css`, `frontend/app.static.test.cjs`

- [ ] Add typed API client and auth store.
- [ ] Add Ant Design shell, login/bootstrap/logout, dashboard, nodes, node detail, join command, services, service detail, deploy wizard.
- [ ] Keep deployment templates parameter-driven and support both internal Ollama and external model URL for OpenWebUI.
- [ ] Build and serve from `frontend/dist`.

### Task 5: Verification

**Files:**
- Modify: `scripts/package-release.ps1`
- Modify: README and architecture docs as needed.

- [ ] Run `npm test`.
- [ ] Run `npm run go:test`.
- [ ] Run `npm run services:check`.
- [ ] Run frontend build.
- [ ] Run `npm run release:package`.
