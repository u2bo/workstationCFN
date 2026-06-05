# K3s Compute Job Runner Phase 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将当前算力任务的 fake runner 升级为真实 k3s Job 执行闭环，让任务成功只代表 Kubernetes Job 实际完成。

**Architecture:** 平台继续自管任务记录、调度预检、状态机和 UI 解释；k3s 负责真实 Job/Pod 执行。第一阶段复用现有 `kubectl` 命令封装与 kubeconfig fallback，不引入 client-go，不做抢占、多租户配额或复杂队列。

**Tech Stack:** Go 1.25, SQLite, sqlc, kubectl, k3s Job, React 19, Ant Design 5.

---

## Scope

Phase 1 做真实任务闭环：

- 默认生产运行使用 `k3sComputeJobRunner`，测试和 dry-run 可继续注入 fake runner。
- 创建固定 namespace：`workstation-tasks`。
- 创建 Job，并使用 labels 关联 `task_id`、`run_id`、`template_id`。
- 使用 `nodeSelector.kubernetes.io/hostname` 固定到调度选中的 k3s 节点。
- 写入 CPU、memory、GPU resource limits。
- 轮询 Job/Pod，映射 `pulling/running/succeeded/failed`。
- 取消 running 任务时删除 k3s Job。
- 任务日志优先返回已缓存日志，并补充 kubectl logs。

Phase 1 不做：

- Kueue / Volcano。
- 抢占。
- 公平队列。
- 多租户配额。
- 训练任务。
- DAG。
- 精确 ETA。

## File Structure

- Modify `cmd/workstation-server/compute_runner.go`: 保留接口，新增 k3s runner、Job manifest、Job/Pod 状态解析和 kubectl 日志/删除。
- Modify `cmd/workstation-server/compute_worker.go`: 调整状态机，让 `succeeded` 只来自 runner 实际完成；缓存 runner 日志。
- Modify `cmd/workstation-server/store.go`: 默认非 dry-run 使用 k3s runner，dry-run 使用 fake runner。
- Modify `cmd/workstation-server/compute_tasks.go`: 详情补充 runner result 中的 k8s 元数据。
- Modify `cmd/workstation-server/compute_tasks_test.go`: 增加 runner 约束测试与 manifest 生成测试。
- Optional modify `frontend/src/pages/TaskDetailPage.tsx`: 如果后端已返回 k8s 元数据，详情页展示 Job/Pod/Namespace。

## Task 1: Backend Runner Contract

**Files:**
- Modify: `cmd/workstation-server/compute_runner.go`
- Modify: `cmd/workstation-server/compute_tasks_test.go`

- [ ] **Step 1: Write failing tests**

Add tests that assert:

- default non-dry-run app does not use `fake` runner.
- k3s runner renders Job manifest with namespace, Job, labels, nodeSelector, image, env, volumes, CPU/memory/GPU resources.
- k3s external job id is stable and parseable as `k3s:namespace:jobName`.

- [ ] **Step 2: Run tests and verify RED**

Run:

```powershell
npm run go:test
```

Expected: tests fail because default runner is fake and k3s runner does not exist.

- [ ] **Step 3: Implement minimal k3s runner**

Implement:

- `type k3sComputeJobRunner struct { dryRun bool }`
- `RunnerType() string { return "k3s_job" }`
- `Run(context.Context, computeRunSpec) computeRunResult`
- `Cancel(context.Context, externalJobID string) computeRunResult`
- `renderComputeJobManifest(spec computeRunSpec, node apiNode, runID string) string`
- `computeK3sJobName(taskID string, attempt int64) string`

- [ ] **Step 4: Verify GREEN**

Run:

```powershell
npm run go:test
```

Expected: focused backend tests pass.

## Task 2: Real Job State Mapping

**Files:**
- Modify: `cmd/workstation-server/compute_runner.go`
- Modify: `cmd/workstation-server/compute_worker.go`
- Test: `cmd/workstation-server/compute_tasks_test.go`

- [ ] **Step 1: Write failing status mapping tests**

Use fake kubectl scripts to simulate:

- `kubectl apply` success and Job Complete.
- `ImagePullBackOff` or container waiting reason.
- Job Failed.

Assert task status maps to:

- `succeeded` only when Job Complete.
- `failed` with readable error for ImagePullBackOff/Failed.
- logs include kubectl/apply/status evidence.

- [ ] **Step 2: Implement polling and mapping**

Keep Phase 1 synchronous enough for current API behavior:

- `apply -f manifest`
- poll `kubectl get job <name> -n workstation-tasks -o json`
- poll pods by label `workstation.cfn/task-id=<taskID>`
- fetch `kubectl logs job/<jobName> -n workstation-tasks --tail N`
- return `computeRunResult` with k8s metadata in `Result`.

- [ ] **Step 3: Verify**

Run:

```powershell
npm run go:test
```

Expected: task lifecycle tests pass with k3s runner simulation.

## Task 3: Cancel and Logs

**Files:**
- Modify: `cmd/workstation-server/compute_runner.go`
- Modify: `cmd/workstation-server/compute_worker.go`
- Test: `cmd/workstation-server/compute_tasks_test.go`

- [ ] **Step 1: Write failing tests**

Assert:

- cancel running task calls `kubectl delete job <jobName> -n workstation-tasks --ignore-not-found=true`.
- task logs include cached runner logs.

- [ ] **Step 2: Implement**

Parse external job id and delete the corresponding Job.

- [ ] **Step 3: Verify**

Run:

```powershell
npm run go:test
```

## Task 4: UI/Docs Alignment

**Files:**
- Modify: `frontend/src/pages/TaskDetailPage.tsx`
- Modify: `docs/product/compute-task-management-implementation-status.md`
- Test: `frontend/src/pages/tasks-page.test.cjs`

- [ ] **Step 1: Write static UI test**

Assert task detail displays runner result/k8s metadata.

- [ ] **Step 2: Implement detail display**

Show namespace, Job, Pod and output path from task run result.

- [ ] **Step 3: Update status doc**

Change current limitation from fake runner to k3s Job Runner Phase 1, while preserving explicit non-goals.

- [ ] **Step 4: Verify**

Run:

```powershell
npm test
npm run frontend:typecheck
npm run frontend:build
```

## Final Verification

Run:

```powershell
npm run go:fmt
npm run go:test
npm test
npm run frontend:typecheck
npm run frontend:build
npm run dev:background
Invoke-WebRequest -UseBasicParsing http://localhost:63382/healthz | Select-Object -ExpandProperty Content
```

Expected:

- Go tests pass.
- Static frontend tests pass.
- TypeScript and Vite build pass.
- Platform health endpoint returns Go runtime and k3s status.

