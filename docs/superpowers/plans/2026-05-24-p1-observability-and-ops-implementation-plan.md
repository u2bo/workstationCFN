# P1 可观测性与售后运维增强 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 完成 P1-01、P1-04、P1-05、P1-09 的后端接口、数据模型和前端页面，实现发现、告警、日志、运维工作台闭环。

**Architecture:** 继续沿用 Go 单体后端 + SQLite + sqlc + goose + React + Ant Design。后端以现有事件/日志/诊断表为基础，新增少量专用表做聚合索引；前端新增四个独立页面，并在现有侧边栏与路由中接入。

**Tech Stack:** Go, SQLite, goose, sqlc, React, Ant Design, TanStack Query, TypeScript

---

### Task 1: 数据模型与迁移

**Files:**
- Create: `migrations/0004_p1_observability_ops.sql`
- Modify: `internal/db/queries/nodes.sql`
- Modify: `internal/db/queries/services.sql`
- Modify: `internal/db/queries/rbac.sql`

- [ ] **Step 1: Write the failing test**

新增数据库迁移测试，验证：

```go
func TestP1MigrationCreatesDiscoveryJobsAlertsAndPlatformLogs(t *testing.T)
```

断言新表存在，且关键索引创建成功。

- [ ] **Step 2: Run test to verify it fails**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestP1MigrationCreatesDiscoveryJobsAlertsAndPlatformLogs -v`

Expected: FAIL，提示表或列不存在。

- [ ] **Step 3: Write minimal implementation**

新增：

- `discovery_scan_jobs`
- 扩展 `node_discovery_candidates`
- `alerts`
- `platform_logs`

并补齐必要索引。

- [ ] **Step 4: Run test to verify it passes**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestP1MigrationCreatesDiscoveryJobsAlertsAndPlatformLogs -v`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add migrations/0004_p1_observability_ops.sql internal/db/queries/*.sql
git commit -m "feat: add p1 observability data model"
```

### Task 2: 发现增强后端

**Files:**
- Modify: `cmd/workstation-server/node_discovery.go`
- Modify: `cmd/workstation-server/server.go`
- Modify: `cmd/workstation-server/full.go`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/types.ts`

- [ ] **Step 1: Write the failing test**

新增发现测试：

```go
func TestDiscoveryStoresEvidenceAndJobHistory(t *testing.T)
```

断言扫描后能保存任务历史、置信度和证据字段。

- [ ] **Step 2: Run test to verify it fails**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestDiscoveryStoresEvidenceAndJobHistory -v`

Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

实现：

- 扫描任务记录
- 证据 JSON
- 置信度评分
- `GET /api/v1/nodes/discovery/jobs`
- `GET /api/v1/nodes/discovery/candidates/:id`

- [ ] **Step 4: Run test to verify it passes**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestDiscoveryStoresEvidenceAndJobHistory -v`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/workstation-server/node_discovery.go cmd/workstation-server/server.go cmd/workstation-server/full.go frontend/src/api/client.ts frontend/src/types.ts
git commit -m "feat: improve node discovery evidence"
```

### Task 3: 告警中心后端

**Files:**
- Modify: `cmd/workstation-server/full.go`
- Modify: `cmd/workstation-server/server.go`
- Modify: `cmd/workstation-server/permissions.go`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/types.ts`

- [ ] **Step 1: Write the failing test**

新增告警测试：

```go
func TestAlertCenterAggregatesNodeServiceAndTaskFailures(t *testing.T)
```

断言节点离线、服务健康失败、任务失败会生成告警，并且 ack/resolve 可用。

- [ ] **Step 2: Run test to verify it fails**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestAlertCenterAggregatesNodeServiceAndTaskFailures -v`

Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

新增告警聚合器与 API：

- `GET /api/v1/alerts`
- `GET /api/v1/alerts/:id`
- `POST /api/v1/alerts/:id/ack`
- `POST /api/v1/alerts/:id/resolve`

- [ ] **Step 4: Run test to verify it passes**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestAlertCenterAggregatesNodeServiceAndTaskFailures -v`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/workstation-server/full.go cmd/workstation-server/server.go cmd/workstation-server/permissions.go frontend/src/api/client.ts frontend/src/types.ts
git commit -m "feat: add alert center backend"
```

### Task 4: 集中日志后端

**Files:**
- Modify: `cmd/workstation-server/full.go`
- Modify: `cmd/workstation-server/server.go`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/types.ts`

- [ ] **Step 1: Write the failing test**

新增日志检索测试：

```go
func TestPlatformLogSearchCombinesServiceAndDiagnosticSources(t *testing.T)
```

断言能按关键字、节点、服务、来源查询统一日志结果。

- [ ] **Step 2: Run test to verify it fails**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestPlatformLogSearchCombinesServiceAndDiagnosticSources -v`

Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

实现：

- `GET /api/v1/logs`
- `GET /api/v1/logs/summary`
- 写入 `platform_logs`
- 在服务日志、诊断、事件写入点追加统一日志索引

- [ ] **Step 4: Run test to verify it passes**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestPlatformLogSearchCombinesServiceAndDiagnosticSources -v`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/workstation-server/full.go cmd/workstation-server/server.go frontend/src/api/client.ts frontend/src/types.ts
git commit -m "feat: add centralized logs"
```

### Task 5: 运维工作台后端

**Files:**
- Modify: `cmd/workstation-server/full.go`
- Modify: `cmd/workstation-server/server.go`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/types.ts`

- [ ] **Step 1: Write the failing test**

新增工作台聚合测试：

```go
func TestOpsWorkbenchSummarizesOpenAlertsUnhealthyNodesAndRecentFailures(t *testing.T)
```

- [ ] **Step 2: Run test to verify it fails**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestOpsWorkbenchSummarizesOpenAlertsUnhealthyNodesAndRecentFailures -v`

Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

实现：

- `GET /api/v1/ops/workbench`
- 汇总告警、节点、服务、任务、日志

- [ ] **Step 4: Run test to verify it passes**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestOpsWorkbenchSummarizesOpenAlertsUnhealthyNodesAndRecentFailures -v`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/workstation-server/full.go cmd/workstation-server/server.go frontend/src/api/client.ts frontend/src/types.ts
git commit -m "feat: add ops workbench backend"
```

### Task 6: 前端页面与路由

**Files:**
- Modify: `frontend/src/App.tsx`
- Create: `frontend/src/pages/AlertsPage.tsx`
- Create: `frontend/src/pages/LogsPage.tsx`
- Create: `frontend/src/pages/OpsWorkbenchPage.tsx`
- Modify: `frontend/src/pages/NodeDiscoveryPage.tsx`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/types.ts`

- [ ] **Step 1: Write the failing test**

新增前端路由与渲染测试，确认新菜单项、页面入口和数据卡片存在。

- [ ] **Step 2: Run test to verify it fails**

Run: `corepack pnpm test`

Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

实现：

- 发现页增强
- 告警中心
- 日志中心
- 运维工作台

- [ ] **Step 4: Run test to verify it passes**

Run: `corepack pnpm test`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend/src/App.tsx frontend/src/pages/AlertsPage.tsx frontend/src/pages/LogsPage.tsx frontend/src/pages/OpsWorkbenchPage.tsx frontend/src/pages/NodeDiscoveryPage.tsx frontend/src/api/client.ts frontend/src/types.ts
git commit -m "feat: add p1 observability pages"
```

### Task 7: 端到端验证

**Files:**
- Modify: none

- [ ] **Step 1: Run backend test suite**

Run: `powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server ./internal/...`

Expected: PASS

- [ ] **Step 2: Run frontend test suite**

Run: `corepack pnpm test`

Expected: PASS

- [ ] **Step 3: Build verification**

Run: `corepack pnpm build`

Expected: PASS

- [ ] **Step 4: Final smoke check**

验证：

- 发现页能看到任务历史与证据
- 告警中心能 ack / resolve
- 日志中心能搜索
- 运维工作台能聚合异常

