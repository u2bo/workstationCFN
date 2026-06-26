# Frontend Pages Module Structure Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Do not use subagents for this work because the user explicitly requested mainline execution.

**Goal:** Move `frontend/src/pages` from one flat directory into business-domain page modules without changing routes, permissions, API behavior, or UI behavior.

**Architecture:** Keep the existing `React + TypeScript + Vite + Ant Design` app structure. Only reorganize page-level files under `frontend/src/pages/*`, add local `index.ts` module entrypoints, and update imports/tests to point at the new paths.

**Tech Stack:** React 19, TypeScript, Vite, Ant Design, Node built-in test runner, PowerShell on Windows.

---

## File Structure

### Create Directories

```text
frontend/src/pages/auth/
frontend/src/pages/dashboard/
frontend/src/pages/nodes/
frontend/src/pages/services/
frontend/src/pages/tasks/
frontend/src/pages/compute/pools/
frontend/src/pages/compute/queues/
frontend/src/pages/compute/quotas/
frontend/src/pages/compute/scheduler/
frontend/src/pages/topology/
frontend/src/pages/ops/alerts/
frontend/src/pages/ops/logs/
frontend/src/pages/ops/audit/
frontend/src/pages/ops/workbench/
frontend/src/pages/platform/install/
frontend/src/pages/platform/deployment/
frontend/src/pages/platform/status/
frontend/src/pages/platform/backup/
frontend/src/pages/system/users/
frontend/src/pages/system/roles/
frontend/src/pages/system/directory/
frontend/src/pages/system/identity-providers/
```

### Move Files

```text
frontend/src/pages/AuthPage.tsx -> frontend/src/pages/auth/AuthPage.tsx
frontend/src/pages/AuthCallbackPage.tsx -> frontend/src/pages/auth/AuthCallbackPage.tsx
frontend/src/pages/auth-page-error.test.cjs -> frontend/src/pages/auth/auth-page-error.test.cjs
frontend/src/pages/auth-callback-page.test.cjs -> frontend/src/pages/auth/auth-callback-page.test.cjs

frontend/src/pages/DashboardPage.tsx -> frontend/src/pages/dashboard/DashboardPage.tsx
frontend/src/pages/dashboard-page.test.cjs -> frontend/src/pages/dashboard/dashboard-page.test.cjs

frontend/src/pages/NodesPage.tsx -> frontend/src/pages/nodes/NodesPage.tsx
frontend/src/pages/NodeDetailPage.tsx -> frontend/src/pages/nodes/NodeDetailPage.tsx
frontend/src/pages/NodeJoinPage.tsx -> frontend/src/pages/nodes/NodeJoinPage.tsx
frontend/src/pages/NodeDiscoveryPage.tsx -> frontend/src/pages/nodes/NodeDiscoveryPage.tsx
frontend/src/pages/node-metrics-display.test.cjs -> frontend/src/pages/nodes/node-metrics-display.test.cjs
frontend/src/pages/node-onboarding-field-acceptance.test.cjs -> frontend/src/pages/nodes/node-onboarding-field-acceptance.test.cjs

frontend/src/pages/ServicesPage.tsx -> frontend/src/pages/services/ServicesPage.tsx
frontend/src/pages/ServiceDetailPage.tsx -> frontend/src/pages/services/ServiceDetailPage.tsx
frontend/src/pages/DeployPage.tsx -> frontend/src/pages/services/DeployPage.tsx
frontend/src/pages/services-runtime-display.test.cjs -> frontend/src/pages/services/services-runtime-display.test.cjs

frontend/src/pages/TasksPage.tsx -> frontend/src/pages/tasks/TasksPage.tsx
frontend/src/pages/TaskCreatePage.tsx -> frontend/src/pages/tasks/TaskCreatePage.tsx
frontend/src/pages/TaskDetailPage.tsx -> frontend/src/pages/tasks/TaskDetailPage.tsx
frontend/src/pages/TasksOverviewPage.tsx -> frontend/src/pages/tasks/TasksOverviewPage.tsx
frontend/src/pages/tasks-page.test.cjs -> frontend/src/pages/tasks/tasks-page.test.cjs

frontend/src/pages/ComputePoolsPage.tsx -> frontend/src/pages/compute/pools/ComputePoolsPage.tsx
frontend/src/pages/ComputePoolDetailPage.tsx -> frontend/src/pages/compute/pools/ComputePoolDetailPage.tsx
frontend/src/pages/compute-pools-page.test.cjs -> frontend/src/pages/compute/pools/compute-pools-page.test.cjs

frontend/src/pages/ComputeQueuesPage.tsx -> frontend/src/pages/compute/queues/ComputeQueuesPage.tsx
frontend/src/pages/ComputeQueueDetailPage.tsx -> frontend/src/pages/compute/queues/ComputeQueueDetailPage.tsx
frontend/src/pages/compute-queues-page.test.cjs -> frontend/src/pages/compute/queues/compute-queues-page.test.cjs

frontend/src/pages/ComputeQuotasPage.tsx -> frontend/src/pages/compute/quotas/ComputeQuotasPage.tsx
frontend/src/pages/ComputeQuotaDetailPage.tsx -> frontend/src/pages/compute/quotas/ComputeQuotaDetailPage.tsx
frontend/src/pages/compute-quotas-page.test.cjs -> frontend/src/pages/compute/quotas/compute-quotas-page.test.cjs

frontend/src/pages/SchedulerPolicyPage.tsx -> frontend/src/pages/compute/scheduler/SchedulerPolicyPage.tsx
frontend/src/pages/scheduler-policy-page.test.cjs -> frontend/src/pages/compute/scheduler/scheduler-policy-page.test.cjs

frontend/src/pages/ResourceTopologyPage.tsx -> frontend/src/pages/topology/ResourceTopologyPage.tsx
frontend/src/pages/resource-topology-page.test.cjs -> frontend/src/pages/topology/resource-topology-page.test.cjs

frontend/src/pages/AlertsPage.tsx -> frontend/src/pages/ops/alerts/AlertsPage.tsx
frontend/src/pages/LogsPage.tsx -> frontend/src/pages/ops/logs/LogsPage.tsx
frontend/src/pages/AuditEventsPage.tsx -> frontend/src/pages/ops/audit/AuditEventsPage.tsx
frontend/src/pages/audit-events-page.test.cjs -> frontend/src/pages/ops/audit/audit-events-page.test.cjs
frontend/src/pages/OpsWorkbenchPage.tsx -> frontend/src/pages/ops/workbench/OpsWorkbenchPage.tsx

frontend/src/pages/InstallWizardPage.tsx -> frontend/src/pages/platform/install/InstallWizardPage.tsx
frontend/src/pages/install-wizard-page.test.cjs -> frontend/src/pages/platform/install/install-wizard-page.test.cjs
frontend/src/pages/PlatformDeploymentPage.tsx -> frontend/src/pages/platform/deployment/PlatformDeploymentPage.tsx
frontend/src/pages/PlatformServerStatusPage.tsx -> frontend/src/pages/platform/status/PlatformServerStatusPage.tsx
frontend/src/pages/platform-server-status-page.test.cjs -> frontend/src/pages/platform/status/platform-server-status-page.test.cjs
frontend/src/pages/BackupRestorePage.tsx -> frontend/src/pages/platform/backup/BackupRestorePage.tsx
frontend/src/pages/backup-restore-page.test.cjs -> frontend/src/pages/platform/backup/backup-restore-page.test.cjs

frontend/src/pages/UsersPage.tsx -> frontend/src/pages/system/users/UsersPage.tsx
frontend/src/pages/users-directory-page.test.cjs -> frontend/src/pages/system/users/users-directory-page.test.cjs
frontend/src/pages/RolesPage.tsx -> frontend/src/pages/system/roles/RolesPage.tsx
frontend/src/pages/roles-page.test.cjs -> frontend/src/pages/system/roles/roles-page.test.cjs
frontend/src/pages/DirectorySettingsPage.tsx -> frontend/src/pages/system/directory/DirectorySettingsPage.tsx
frontend/src/pages/directory-settings-page.test.cjs -> frontend/src/pages/system/directory/directory-settings-page.test.cjs
frontend/src/pages/IdentityProvidersPage.tsx -> frontend/src/pages/system/identity-providers/IdentityProvidersPage.tsx
frontend/src/pages/identity-providers-page.test.cjs -> frontend/src/pages/system/identity-providers/identity-providers-page.test.cjs
```

### Modify Files

- `frontend/src/App.tsx`: update page imports to module entrypoints.
- `frontend/frontend-architecture.test.cjs`: update expected page paths and add a guard against new root-level page files.
- `package.json`: update `npm test` page test paths.
- `docs/architecture/project-architecture-guidelines.md`: reference the adopted pages module structure.
- Create `index.ts` in every page module listed above.

---

## Task 1: Add Architecture Guard For New Page Layout

**Files:**
- Modify: `frontend/frontend-architecture.test.cjs`

- [ ] **Step 1: Update the architecture test to expect module paths**

Change the complete MVP surface test to check examples such as:

```js
"src/pages/auth/AuthPage.tsx",
"src/pages/dashboard/DashboardPage.tsx",
"src/pages/nodes/NodesPage.tsx",
"src/pages/services/ServicesPage.tsx",
"src/pages/tasks/TasksPage.tsx",
"src/pages/system/identity-providers/IdentityProvidersPage.tsx"
```

- [ ] **Step 2: Add a root-level page guard**

Add a test that scans `frontend/src/pages` root and rejects new page files except temporary none. After migration, the allowlist should be empty:

```js
test("page components are organized by domain modules", () => {
  const rootFiles = fs.readdirSync(pageDir, { withFileTypes: true })
    .filter((entry) => entry.isFile())
    .map((entry) => entry.name)
    .filter((name) => /Page\.tsx$|page\.test\.cjs$/.test(name));
  assert.deepEqual(rootFiles, []);
});
```

- [ ] **Step 3: Run the guard and confirm it fails before moving files**

Run:

```powershell
node --test frontend/frontend-architecture.test.cjs
```

Expected: fail because files still live under `frontend/src/pages` root.

---

## Task 2: Migrate Low-Risk Entry Pages

**Files:**
- Move: `AuthPage.tsx`, `AuthCallbackPage.tsx`, auth tests, `DashboardPage.tsx`, dashboard test, ops alerts/logs/workbench pages.
- Create: `index.ts` for `auth`, `dashboard`, `ops/alerts`, `ops/logs`, `ops/workbench`.
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/frontend-architecture.test.cjs`
- Modify: `package.json`

- [ ] **Step 1: Create target directories**

Use PowerShell `New-Item -ItemType Directory -Force` for the batch 1 directories.

- [ ] **Step 2: Move files with PowerShell `Move-Item`**

Move only files listed in batch 1. Do not move unrelated pages.

- [ ] **Step 3: Add module entrypoints**

Example:

```ts
export { AuthPage } from "./AuthPage";
export { AuthCallbackPage } from "./AuthCallbackPage";
```

- [ ] **Step 4: Update `App.tsx` imports**

Replace:

```ts
import { AuthPage } from "./pages/AuthPage";
```

with:

```ts
import { AuthPage, AuthCallbackPage } from "./pages/auth";
```

- [ ] **Step 5: Update test paths**

Update `package.json` script entries for moved tests:

```text
frontend/src/pages/auth/auth-page-error.test.cjs
frontend/src/pages/auth/auth-callback-page.test.cjs
frontend/src/pages/dashboard/dashboard-page.test.cjs
```

- [ ] **Step 6: Run targeted verification**

Run:

```powershell
node --test frontend/src/pages/auth/auth-page-error.test.cjs frontend/src/pages/auth/auth-callback-page.test.cjs frontend/src/pages/dashboard/dashboard-page.test.cjs
npm run frontend:typecheck
```

Expected: all pass.

---

## Task 3: Migrate Platform And System Management Pages

**Files:**
- Move: platform install/deployment/status/backup pages and tests.
- Move: system users/roles/directory/identity-provider pages and tests.
- Create: `index.ts` per module.
- Modify: `frontend/src/App.tsx`
- Modify: `package.json`
- Modify: static tests whose `read("src/pages/...")` paths reference moved files.

- [ ] **Step 1: Move platform files**

Create directories and move:

```text
platform/install
platform/deployment
platform/status
platform/backup
```

- [ ] **Step 2: Move system files**

Create directories and move:

```text
system/users
system/roles
system/directory
system/identity-providers
```

- [ ] **Step 3: Add module entrypoints**

Each directory exports its page component, for example:

```ts
export { IdentityProvidersPage } from "./IdentityProvidersPage";
```

- [ ] **Step 4: Update `App.tsx` imports**

Use module entrypoints:

```ts
import { BackupRestorePage } from "./pages/platform/backup";
import { IdentityProvidersPage } from "./pages/system/identity-providers";
```

- [ ] **Step 5: Update static tests**

Update tests that read moved files. Examples:

```js
read("src/pages/system/identity-providers/IdentityProvidersPage.tsx")
read("src/pages/platform/backup/BackupRestorePage.tsx")
```

- [ ] **Step 6: Update `package.json` test script paths**

Update all moved platform/system page tests.

- [ ] **Step 7: Run targeted verification**

Run:

```powershell
node --test frontend/src/pages/platform/backup/backup-restore-page.test.cjs frontend/src/pages/platform/status/platform-server-status-page.test.cjs frontend/src/pages/system/identity-providers/identity-providers-page.test.cjs frontend/src/pages/system/directory/directory-settings-page.test.cjs frontend/src/pages/system/users/users-directory-page.test.cjs frontend/src/pages/system/roles/roles-page.test.cjs
npm run frontend:typecheck
```

Expected: all pass.

---

## Task 4: Migrate Nodes, Services, Tasks, And Compute Pages

**Files:**
- Move: nodes pages/tests.
- Move: services pages/tests.
- Move: tasks pages/tests.
- Move: compute pools/queues/quotas/scheduler pages/tests.
- Create: module `index.ts` files.
- Modify: `frontend/src/App.tsx`
- Modify: `package.json`
- Modify: page/static tests that read moved paths.

- [ ] **Step 1: Move nodes files and add `pages/nodes/index.ts`**

```ts
export { NodesPage } from "./NodesPage";
export { NodeDetailPage } from "./NodeDetailPage";
export { NodeJoinPage } from "./NodeJoinPage";
export { NodeDiscoveryPage } from "./NodeDiscoveryPage";
```

- [ ] **Step 2: Move services files and add `pages/services/index.ts`**

```ts
export { ServicesPage } from "./ServicesPage";
export { ServiceDetailPage } from "./ServiceDetailPage";
export { DeployPage } from "./DeployPage";
```

- [ ] **Step 3: Move tasks files and add `pages/tasks/index.ts`**

```ts
export { TasksPage } from "./TasksPage";
export { TasksOverviewPage } from "./TasksOverviewPage";
export { TaskCreatePage } from "./TaskCreatePage";
export { TaskDetailPage } from "./TaskDetailPage";
```

- [ ] **Step 4: Move compute domain files and add entrypoints**

Create `index.ts` in each compute submodule.

- [ ] **Step 5: Update `App.tsx` imports**

Import from:

```ts
./pages/nodes
./pages/services
./pages/tasks
./pages/compute/pools
./pages/compute/queues
./pages/compute/quotas
./pages/compute/scheduler
```

- [ ] **Step 6: Update static tests and package test paths**

Search for old paths:

```powershell
Select-String -Path 'frontend/**/*.cjs','frontend/**/*.mjs','frontend/**/*.ts','frontend/**/*.tsx','package.json' -SimpleMatch -Pattern 'src/pages/NodesPage.tsx','src/pages/DeployPage.tsx','src/pages/tasks-page.test.cjs'
```

Replace with new module paths.

- [ ] **Step 7: Run targeted verification**

Run:

```powershell
node --test frontend/frontend-architecture.test.cjs frontend/src/pages/nodes/node-metrics-display.test.cjs frontend/src/pages/services/services-runtime-display.test.cjs frontend/src/pages/tasks/tasks-page.test.cjs frontend/src/pages/compute/pools/compute-pools-page.test.cjs frontend/src/pages/compute/queues/compute-queues-page.test.cjs frontend/src/pages/compute/quotas/compute-quotas-page.test.cjs frontend/src/pages/compute/scheduler/scheduler-policy-page.test.cjs
npm run frontend:typecheck
```

Expected: all pass.

---

## Task 5: Migrate Topology And Audit Pages, Then Enforce Empty Root

**Files:**
- Move: `ResourceTopologyPage.tsx`, `resource-topology-page.test.cjs`.
- Move: `AuditEventsPage.tsx`, `audit-events-page.test.cjs` if not already moved.
- Create: `pages/topology/index.ts`, `pages/ops/audit/index.ts`.
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/frontend-architecture.test.cjs`
- Modify: `package.json`

- [ ] **Step 1: Move topology files**

Create `frontend/src/pages/topology` and move topology page/test.

- [ ] **Step 2: Add topology entrypoint**

```ts
export { ResourceTopologyPage } from "./ResourceTopologyPage";
```

- [ ] **Step 3: Ensure audit files are under `ops/audit`**

If not moved in an earlier batch, move `AuditEventsPage.tsx` and its test now.

- [ ] **Step 4: Update `App.tsx` imports**

Import:

```ts
import { ResourceTopologyPage } from "./pages/topology";
import { AuditEventsPage } from "./pages/ops/audit";
```

- [ ] **Step 5: Run root-level page guard**

Run:

```powershell
node --test frontend/frontend-architecture.test.cjs
```

Expected: pass and confirm no root-level page files remain.

---

## Task 6: Update Documentation

**Files:**
- Modify: `docs/architecture/project-architecture-guidelines.md`
- Reference: `docs/superpowers/specs/2026-06-12-frontend-pages-module-structure-design.md`

- [ ] **Step 1: Update the frontend structure section**

In section `7. 前端结构规范`, replace the generic `pages` sentence with the adopted module rule:

```markdown
- `frontend/src/pages`：页面级组件，必须按菜单/业务域分组；页面、页面测试和页面私有组件就近放置。具体结构见 `docs/superpowers/specs/2026-06-12-frontend-pages-module-structure-design.md`。
```

- [ ] **Step 2: Add new page placement rule**

Add:

```markdown
后续新增页面不得直接放在 `frontend/src/pages` 根目录；无法归类时先更新前端 pages 模块化设计或本规范。
```

- [ ] **Step 3: Run docs and architecture checks**

Run:

```powershell
node --test frontend/frontend-architecture.test.cjs scripts/project-structure.test.cjs
```

Expected: pass.

---

## Task 7: Full Verification And Local Service Refresh

**Files:**
- No source changes expected unless verification exposes missed paths.

- [ ] **Step 1: Run frontend typecheck**

```powershell
npm run frontend:typecheck
```

Expected: exit code 0.

- [ ] **Step 2: Run full frontend/static test suite**

```powershell
npm test
```

Expected: all tests pass.

- [ ] **Step 3: Build frontend**

```powershell
npm run frontend:build
```

Expected: Vite build succeeds and writes `frontend/build`.

- [ ] **Step 4: Restart local dev server if the user wants to inspect UI**

```powershell
npm run dev:background
```

Expected: app available at `http://localhost:63382/`.

- [ ] **Step 5: Verify route smoke paths**

Open or request the SPA root and ensure the built bundle contains representative module pages:

```powershell
Invoke-WebRequest -UseBasicParsing -Uri 'http://localhost:63382/' -TimeoutSec 5
Select-String -Path 'frontend/build/assets/*.js' -SimpleMatch -Pattern '身份提供商','资源拓扑','备份恢复'
```

Expected: status 200 and strings found in built JS.

---

## Rollback Plan

If a batch causes unexpected failures:

1. Stop after that batch; do not continue moving more files.
2. Use `git diff --name-status` to list moved files.
3. Move only the files from the failed batch back to their previous paths.
4. Revert import/path updates from that batch manually with `apply_patch`.
5. Re-run the targeted tests for the previous stable batch.

Do not use `git reset --hard` or destructive checkout commands.

## Completion Criteria

- [ ] `frontend/src/pages` root has no page component or page test files.
- [ ] Every page module has an `index.ts` entrypoint.
- [ ] `App.tsx` imports pages from module entrypoints.
- [ ] `package.json` test script references new test paths.
- [ ] `frontend/frontend-architecture.test.cjs` enforces the new structure.
- [ ] `docs/architecture/project-architecture-guidelines.md` references the new rule.
- [ ] `npm run frontend:typecheck` passes.
- [ ] `npm test` passes.
- [ ] `npm run frontend:build` passes.
