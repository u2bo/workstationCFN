# 算力任务管理实现状态与验收清单

更新时间：2026-05-30

## 当前结论

算力任务管理已完成第一版可验收闭环，并已补上 Phase 2 轻量队列与资源预留、Phase 2.1 调度治理与超时回收、Phase 2.3 运维队列管理第一版：内置任务模板、任务创建入队、队列选择、队列暂停/恢复、队列并发上限、队列优先级扫描、排队任务优先级调整、调度预检、资源预留、并发槽位控制、超时回收、k3s Job Runner Phase 1、任务列表、任务详情、日志事件、重试、取消、删除、权限控制和前端页面均已接入。

该模块当前定位为 P1 能力，不替代服务部署模块；服务部署仍然负责长期在线推理服务，算力任务管理负责一次性或批处理类算力任务。

## 已实现范围

| 能力 | 状态 | 说明 |
|---|---|---|
| 数据模型 | 已实现 | 新增 `compute_task_templates`、`compute_tasks`、`compute_task_runs`、`compute_task_events`、`compute_task_logs` |
| 迁移与 sqlc | 已实现 | 新增 `migrations/0007_compute_tasks.sql` 与 `internal/db/queries/compute_tasks.sql` |
| 任务模板 | 已实现 | LLM Batch、BGE-M3 Embedding、BGE Reranker v2 M3、OCR Batch |
| 调度预检 | 已实现 | 校验节点在线、k3s ready、调度状态、设备类型与必填参数 |
| 轻量队列与资源预留 Phase 2 | 已实现第一版 | 新增 `compute_task_reservations` 作为资源占用事实来源；任务创建后进入 `queued`，后台调度循环按优先级和排队时间启动满足资源的任务；GPU/NPU 不足时保持排队而不是失败 |
| 队列治理 Phase 2.1 | 已实现第一版 | 新增全局 active 任务上限、单节点 active 任务上限、排队/调度/运行超时处理、孤儿 active reservation 回收和调度治理可视化 |
| 运维队列管理 Phase 2.3 | 已实现第一版 | 新增 `compute_queues`、默认队列、队列列表/详情、暂停/恢复、队列最大活跃任务数、队列优先级扫描、任务 `queue_id`、排队任务优先级调整、等待原因与资源预留汇总 |
| 额度管理 Phase 2.4 | 已实现第一版 | 新增 `compute_quota_policies`、额度管理页面与 `compute_quotas:*` 权限；支持用户 + 全局/队列/算力池范围，限制 active/queued 任务数、GPU/NPU/CPU/内存；调度前实时聚合 active reservation 和 queued 任务，额度不足时保持 `queued`，单任务请求超过额度时进入 `blocked`，并在 `schedule_result_json.quota` 中记录结构化阻断原因 |
| Runner 抽象 | 已实现 | `computeJobRunner` 接口，dry-run 使用 fake runner，生产默认使用 `k3s_job` |
| k3s Job Runner Phase 1 | 已实现 | 提交 Job、按节点 `nodeSelector` 固定调度、刷新 Job/Pod 状态、拉取 Job 日志、取消时删除 Job |
| 任务创建 | 已实现 | 创建后快速返回 `queued`，后台健康巡检负责刷新运行中任务、释放终态预留并调度队列 |
| 任务详情 | 已实现 | 展示基础信息、队列位置、等待时间、资源预留、调度治理原因、运行记录、k3s namespace/job/pod、事件和日志 |
| 任务操作 | 已实现 | 支持重试、取消外部 Job、软删除 |
| 权限 | 已实现 | 新增 `tasks:create/cancel/retry/delete/logs:view` 与 `queues:view/create/update/delete/pause/operate_tasks` |
| 前端页面 | 已实现 | `#/tasks/overview`、`#/tasks`、`#/tasks/create`、`#/tasks/:id`、`#/compute-queues`、`#/compute-queues/:id` |

## 当前限制

| 限制 | 后续处理 |
|---|---|
| 调度是内置轻量队列，不做抢占和迁移 | 后续再考虑公平性、队列组、抢占、动态迁移和跨节点复杂编排 |
| 暂未接入 Kueue / Volcano | 联想后续如果需要成熟队列、公平性、抢占和配额，可在下一阶段评估引入 |
| 项目级配额与公平调度仍未实现 | 当前已补上用户级任务额度，以及全局/队列/算力池范围约束；项目级额度、部门/组织额度、公平调度、抢占和成熟批调度仍后置 |
| 运维队列不是多租户队列 | 当前队列用于现场运维控制启动节奏，不表达部门、项目、租户隔离 |
| 真实 Linux worker 闭环仍待补证据 | 本地 k3s smoke 只能证明本机 control-plane 映射 worker 链路，真实独立 Linux worker 需要等现场节点后验收 |
| 不支持训练任务 | 保持 MVP 推理/批处理边界 |
| 不支持任意 YAML | 继续走模板化参数，避免平台变成通用 K8s 控制台 |

## 本地验收命令

```powershell
npm run go:test
npm run frontend:typecheck
node --test frontend/src/pages/tasks-page.test.cjs
node --test frontend/src/pages/compute-queues-page.test.cjs
npm test
npm run frontend:build
```

## 页面验收路径

1. 登录控制台。
2. 打开 `任务管理`。
3. 进入 `任务总览`，确认任务摘要与最近任务表格可见。
4. 打开 `队列管理`，确认默认队列存在且不可删除。
5. 新建一个队列，设置 `最大活跃任务数=1`。
6. 进入 `创建任务`，选择 BGE-M3 Embedding 模板，并选择刚创建的队列。
7. 选择一个在线 GPU/CPU 节点，填写输入路径、输出路径、batch size 和资源需求。
8. 点击 `预检`，确认候选节点与预检结果可见。
9. 连续提交两个任务，确认同队列第二个任务保持排队并显示队列并发原因。
10. 暂停队列后再提交任务，确认任务保持排队并显示 `QUEUE_PAUSED`。
11. 在队列详情调整排队任务优先级，确认任务详情与列表刷新。
12. 在任务详情页查看运行记录、事件和日志。
