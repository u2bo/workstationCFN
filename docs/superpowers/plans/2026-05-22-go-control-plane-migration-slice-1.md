# Go Control Plane Migration Slice 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 启动 Go 控制面迁移第一切片，让 Go 服务具备真实 SQLite 持久化、管理员初始化/登录/session、模板读取和前端空态所需的基础 API。

**Architecture:** 保留 Node MVP 作为当前完整运行版本，同时在 `cmd/workstation-server` 建立 Go 控制面。Go 服务使用 `database/sql` + `modernc.org/sqlite` 执行现有 migration，并通过 sqlc 生成的 `internal/db` 查询读写核心数据。

**Tech Stack:** Go 1.25.5、SQLite、sqlc、goose、原生 `net/http`。

---

### Task 1: Go API Tests

**Files:**
- Modify: `cmd/workstation-server/main_test.go`

- [ ] **Step 1: Write failing tests**

覆盖：
- `GET /api/v1/auth/bootstrap`
- `POST /api/v1/auth/bootstrap`
- `POST /api/v1/auth/login`
- `GET /api/v1/auth/me`
- `POST /api/v1/auth/logout`
- `GET /api/v1/service-templates`
- `GET /api/v1/dashboard/overview`
- `GET /api/v1/nodes`
- `GET /api/v1/services`
- `GET /api/v1/tasks`

- [ ] **Step 2: Run Go tests to verify RED**

Run: `npm run go:test`
Expected: FAIL because Go scaffold only exposes `/healthz`.

### Task 2: Go App Server

**Files:**
- Create: `cmd/workstation-server/server.go`
- Create: `cmd/workstation-server/store.go`
- Modify: `cmd/workstation-server/main.go`

- [ ] **Step 1: Implement SQLite opener and migration runner**

Use `backend/migrations/0001_init_schema.sql`.

- [ ] **Step 2: Seed service templates**

Seed the four P0 templates: Ollama, OpenWebUI, Embedding BGE-M3, Rerank BGE Reranker v2 M3.

- [ ] **Step 3: Implement auth API**

Use bearer token sessions, hashed token storage, and basic password hash.

- [ ] **Step 4: Implement base read APIs**

Return real templates and empty-state dashboard/nodes/services/tasks when no data exists.

### Task 3: Tooling and Verification

**Files:**
- Modify: `go.mod`
- Modify: `package.json`
- Modify: `README.md`

- [ ] **Step 1: Add SQLite driver dependency**

Use `modernc.org/sqlite`.

- [ ] **Step 2: Run sqlc and Go tests**

Run: `npm run sqlc:generate` and `npm run go:test`.

- [ ] **Step 3: Preserve Node MVP regression**

Run: `npm test`.
