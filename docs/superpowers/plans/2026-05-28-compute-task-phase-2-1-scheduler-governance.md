# 算力任务 Phase 2.1：调度治理实现计划

状态：已执行。本文记录本阶段实现范围、影响文件和验证方式。

## 目标

为算力任务补上轻量调度治理能力：

- 全局 active 任务并发上限；
- 单节点 active 任务并发上限；
- queued / scheduling / running 超时处理；
- 孤儿 active reservation 回收；
- 前端展示调度治理配置、active 数量和治理原因。

## 架构原则

1. `compute_task_reservations.status='active'` 继续作为资源占用唯一事实来源。
2. 并发槽位只作为启动前约束，不替代资源预留。
3. 资源不足保持 `queued`，不误判失败。
4. 超时回收只处理明确超时或孤儿预留，不制造假成功。
5. 真实 Linux worker 闭环等现场 worker 可用后再补验收。

## 影响文件

- `internal/db/queries/compute_tasks.sql`
- `internal/db/compute_tasks.sql.go`
- `internal/db/querier.go`
- `cmd/workstation-server/store.go`
- `cmd/workstation-server/full.go`
- `cmd/workstation-server/compute_scheduler.go`
- `cmd/workstation-server/compute_worker.go`
- `cmd/workstation-server/compute_tasks.go`
- `cmd/workstation-server/compute_tasks_test.go`
- `cmd/workstation-server/main_test.go`
- `frontend/src/types.ts`
- `frontend/src/pages/TasksOverviewPage.tsx`
- `frontend/src/pages/TaskDetailPage.tsx`
- `frontend/src/pages/tasks-page.test.cjs`
- `docs/product/compute-task-management-implementation-status.md`
- `docs/product/lenovo-gap-checklist-v1.md`

## 实施步骤

1. 数据库查询
   - 增加 active 任务计数查询。
   - 增加按节点 active 任务计数查询。
   - 增加 queued / scheduling / running 超时任务查询。
   - 增加孤儿 active reservation 批量释放查询。
   - 运行 `sqlc generate` 更新生成代码。

2. 后端调度治理
   - 增加 `computeSchedulerConfig` 默认配置。
   - 在 queued 任务启动前检查全局并发和节点并发。
   - 命中并发限制时保持 `queued`，写入 `CONCURRENCY_LIMIT` 或 `NODE_CONCURRENCY_LIMIT`。
   - 在 `schedule_result_json` 中记录 `governance`。

3. 超时与回收
   - 增加 `recoverTimedOutComputeTasks`。
   - 增加 scheduling / running 超时失败处理。
   - 增加 orphan reservation 回收。
   - 将超时巡检和孤儿回收接入健康巡检循环。

4. API 与前端
   - 任务总览 API 增加 `scheduler_config`、`active_task_summary`、`timeout_summary`。
   - 前端类型补齐对应字段。
   - 任务总览展示 active 数量、节点并发、调度超时、运行超时。
   - 任务详情展示最近治理原因、全局并发和节点并发。

5. 测试与验证
   - 增加全局并发限制测试。
   - 增加节点并发限制测试。
   - 增加 scheduling 超时取消与释放测试。
   - 增加 running 超时取消与释放测试。
   - 增加孤儿 reservation 回收测试。
   - 增加资源不足仍保持 queued 的边界测试。
   - 增加前端静态测试，确认页面展示治理字段。

6. 环境依赖修复
   - 给 `defaultK3sChecker` 增加有界超时，避免 dashboard 被卡住的 `kubectl` 调用拖死。
   - 认证类测试显式进入 dry-run，避免依赖本机真实 k3s。

## 验证命令

```powershell
npm run go:fmt
npm run go:test -- ./cmd/workstation-server -run TestComputeTask -count=1 -timeout 60s
node --test frontend\src\pages\tasks-page.test.cjs
npm run frontend:typecheck
npm run go:test
npm test
npm run frontend:build
Invoke-WebRequest -UseBasicParsing http://localhost:63382/healthz | Select-Object -ExpandProperty Content
```

## 已知边界

- `timeout_summary` 第一版先暴露 API 结构，计数当前为占位值；后续可基于 `compute_task_events` 统计。
- 运行超时默认关闭，避免误杀长期任务。
- 真实 Linux worker 的 k3s Job Runner 完整闭环仍需现场 worker 后验证。
