# 算力任务 ETA 估算能力设计

日期：2026-06-11

## 1. 背景

联想算力调度需求中包含“ETA 估算 / 队列等待时间估算”能力：用户提交任务后，需要知道任务大概还要等多久才能被调度执行，以及为什么会等待。

当前平台已经具备任务管理、队列管理、算力池、资源预留、额度管理和调度策略等基础能力。任务数据中已经包含队列位置、排队时间、调度时间、启动时间、完成时间、资源请求、调度结果等字段。因此 ETA 不应做成独立预测模块，而应作为任务队列与调度可解释性的一部分。

## 2. 目标

第一版 ETA 能力只解决一个问题：

> 对排队中、调度中、阻塞中的算力任务，给出可解释的预计等待时间区间。

具体目标：

- 在任务列表中展示预计等待时间。
- 在任务详情中展示 ETA 估算卡片和估算依据。
- 在队列详情的排队任务列表中展示每个任务的 ETA。
- 数据不足或任务被阻塞时明确说明原因，不伪造估算结果。
- 使用区间表达，例如 `10-25 分钟`，不承诺精确开始时间。

## 3. 非目标

本阶段不做以下内容：

- 不估算运行中任务的完成时间。
- 不做机器学习预测模型。
- 不做跨队列全局调度仿真。
- 不做精确到秒的 ETA。
- 不新增独立菜单或预测中心。
- 不把 ETA 作为强调度决策依据，第一版只用于展示和解释。

## 4. 推荐方案

采用“轻量启发式 ETA”：

- 基于队列位置、前方任务、队列并发上限、当前活跃任务数计算基础等待。
- 基于同模板或同任务类型历史成功任务耗时计算 P50/P90。
- 基于资源请求和阻塞原因决定是否可估算。
- 输出等待时间区间、预计开始时间区间、置信度和估算依据。

该方案与当前 MVP 和联想演示阶段匹配：实现成本可控，可解释性强，可以在历史数据不足时安全降级。

## 5. 状态模型

新增结构化字段 `eta`，挂载在算力任务对象上。

```json
{
  "eta": {
    "status": "estimated",
    "queue_position": 3,
    "estimated_wait_seconds_min": 600,
    "estimated_wait_seconds_max": 1500,
    "estimated_start_at_min": "2026-06-11T10:20:00+08:00",
    "estimated_start_at_max": "2026-06-11T10:35:00+08:00",
    "confidence": "medium",
    "basis": [
      "前方 3 个任务",
      "队列并发上限 2",
      "同模板最近 8 次成功任务 P50=6m/P90=14m",
      "请求 GPU 1 卡"
    ],
    "blocking_reason": ""
  }
}
```

### 5.1 ETA 状态

| 状态 | 含义 | 页面展示 |
| --- | --- | --- |
| `estimated` | 已估算出等待区间 | `10-25 分钟` |
| `insufficient_data` | 历史数据不足，无法可信估算 | `历史数据不足` |
| `blocked` | 任务受额度、资源、队列或算力池限制阻塞 | `暂不可估算` + 原因 |
| `not_applicable` | 当前任务状态不适用等待 ETA | `-` |
| `unknown` | 数据异常或估算失败 | `无法估算` |

### 5.2 置信度

| 置信度 | 判定建议 |
| --- | --- |
| `high` | 同模板成功样本数充足，且当前资源请求与历史样本相近 |
| `medium` | 同任务类型或同队列样本可用，但样本量一般 |
| `low` | 使用默认模板估计、样本很少或资源差异较大 |

## 6. 估算算法

### 6.1 适用任务

只对以下状态计算等待 ETA：

- `queued`
- `scheduling`
- `blocked`

以下状态返回 `not_applicable`：

- `running`
- `succeeded`
- `failed`
- `canceled`

### 6.2 阻塞优先

如果任务当前调度结果或准入结果显示存在硬阻塞，优先返回 `blocked`：

- 队列暂停。
- 算力池不可用。
- 节点资源不满足。
- GPU/NPU 资源不可用。
- 额度超限。
- 资源预留失败。

阻塞状态不计算假 ETA，只展示阻塞原因和用户可理解的说明。

### 6.3 历史耗时来源

耗时定义：

```text
duration = finished_at - started_at
```

样本优先级：

1. 同 `template_id` 最近 N 个成功任务。
2. 同 `task_type` 最近 N 个成功任务。
3. 同 `queue_id` 最近 N 个成功任务。
4. 模板默认估算值。

第一版建议 N=20。样本不足 3 个时，置信度降为 `low`；完全没有样本和默认估算值时返回 `insufficient_data`。

### 6.4 排队位置与并发

使用当前已有 `queue_position` 作为基础位置。队列内任务顺序遵循现有规则：

- 优先级高的任务在前。
- 同优先级按 `queued_at` 升序。
- 缺失 `queued_at` 时按 `created_at` 升序兜底。

有效并发：

```text
effective_concurrency = max(1, queue.max_active_tasks)
```

如果队列未配置并发上限，则使用调度策略中的全局 `max_active_tasks`。如果仍无可用值，第一版按 1 处理并降低置信度。

### 6.5 等待区间计算

对目标任务前方的排队任务按有效并发分桶。

基础公式：

```text
wait_min = sum(P50_duration of preceding tasks in prior waves)
wait_max = sum(P90_duration of preceding tasks in prior waves)
```

示例：

- 当前任务队列位置为 5。
- 队列并发为 2。
- 前方有 4 个任务。
- 目标任务需要等待前 2 波任务释放资源。

则 ETA 基于前 2 波任务的 P50/P90 耗时累计得到。

如果已有活跃任务占满并发，则把活跃任务也计入第一波等待，但活跃任务剩余耗时第一版不做精确估算，按该任务模板 P50/P90 的保守值计入，并在 `basis` 中说明。

### 6.6 资源请求影响

第一版资源影响以解释和保守调整为主：

- 任务请求 GPU/NPU 时，若当前可调度节点中该类资源紧张，等待上限乘以保守系数，例如 1.2。
- 如果资源准入已明确失败，返回 `blocked`。
- 如果算力池绑定明确且池内可用资源为 0，返回 `blocked` 或低置信估算，取决于调度结果是否为硬阻塞。

不要把资源估算写成第二套调度器。资源是否可调度仍以现有调度策略和准入判断为事实来源。

## 7. API 影响

### 7.1 任务列表

`GET /api/v1/compute-tasks`

每条任务新增 `eta` 字段。

### 7.2 任务详情

`GET /api/v1/compute-tasks/:id`

返回完整 `eta` 字段，包括 `basis` 和 `blocking_reason`。

### 7.3 队列详情

如果队列详情接口已返回排队任务列表，则每个任务复用同一个 `eta` 字段。不要在队列详情中定义第二套 ETA 字段。

### 7.4 兼容性

前端应容忍旧服务端缺少 `eta` 字段：

- 缺失时展示 `-`。
- 不把缺失字段当作错误。

后端新增字段为响应增强，不改变已有请求结构。

## 8. 后端设计

### 8.1 模块边界

建议在现有算力任务模块中新增 ETA 估算器，不放入 `cmd/workstation-server`：

```text
internal/server/compute/
  eta.go
  eta_test.go
```

职责划分：

- `TaskRead`：负责读取任务，并调用 ETA 估算器补充响应字段。
- `ETAEstimator`：负责计算 ETA。
- `ReadStore` 或现有查询层：提供任务历史样本、队列任务、活跃任务等数据。

### 8.2 关键接口

```go
type ETAEstimator struct {
    DB        *sql.DB
    NowMillis func() int64
}

type ETARequest struct {
    Task  ComputeTaskRecord
    Queue *ComputeQueueRecord
}

type ETAResult struct {
    Status                  string
    QueuePosition           *int64
    EstimatedWaitSecondsMin *int64
    EstimatedWaitSecondsMax *int64
    EstimatedStartAtMin     *int64
    EstimatedStartAtMax     *int64
    Confidence              string
    Basis                   []string
    BlockingReason          string
}
```

实际实现时可按项目现有命名调整，但应保持 ETA 估算器独立可测。

### 8.3 数据库

第一版不新增表。

依赖现有字段：

- `compute_tasks.template_id`
- `compute_tasks.task_type`
- `compute_tasks.queue_id`
- `compute_tasks.priority`
- `compute_tasks.status`
- `compute_tasks.queued_at`
- `compute_tasks.started_at`
- `compute_tasks.finished_at`
- `compute_tasks.resource_request_json`
- `compute_tasks.schedule_result_json`
- `compute_queues.max_active_tasks`

如果后续需要模板默认耗时，可以把默认值放入模板参数或后续迁移新增字段。第一版优先用代码内模板默认值，并集中在一个常量表中，避免散落在页面和 API 中。

## 9. 前端设计

### 9.1 类型

在 `frontend/src/types.ts` 增加：

```ts
export interface ComputeTaskEta {
  status: "estimated" | "insufficient_data" | "blocked" | "not_applicable" | "unknown";
  queue_position?: number;
  estimated_wait_seconds_min?: number;
  estimated_wait_seconds_max?: number;
  estimated_start_at_min?: string | number;
  estimated_start_at_max?: string | number;
  confidence?: "low" | "medium" | "high";
  basis?: string[];
  blocking_reason?: string;
}
```

并在 `ComputeTask` 上增加：

```ts
eta?: ComputeTaskEta;
```

### 9.2 任务列表

在 `TasksPage.tsx` 增加“预计等待”列：

- `estimated`：显示 `10-25 分钟` 和置信度标签。
- `insufficient_data`：显示 `历史数据不足`。
- `blocked`：显示 `暂不可估算`，Tooltip 展示原因。
- `not_applicable`：显示 `-`。

列宽固定，超长原因用 Tooltip，不撑开表格。

### 9.3 任务详情

在 `TaskDetailPage.tsx` 增加“ETA 估算”信息块：

- 预计等待区间。
- 预计开始时间区间。
- 队列位置。
- 置信度。
- 估算依据。
- 阻塞原因。

如果任务状态不适用 ETA，则展示“当前状态不适用等待估算”。

### 9.4 队列详情

在 `ComputeQueueDetailPage.tsx` 的任务列表增加“预计等待”列，复用任务列表渲染逻辑。

## 10. 错误处理与边界

- 历史样本不足：返回 `insufficient_data`，不使用看似精确的默认值。
- 时间字段异常：忽略异常样本，并在样本不足时降级。
- 队列不存在：返回 `unknown`，并记录后端日志。
- 队列并发小于等于 0：使用 1 作为保护值，置信度降为 `low`。
- 任务阻塞：优先展示阻塞原因。
- ETA 计算失败：不影响任务列表接口整体返回，但该任务 ETA 为 `unknown`，并记录错误。

## 11. 权限与审计

ETA 是只读展示能力，不新增操作权限。

不需要单独审计 ETA 查看行为；如果后续新增手动刷新估算或修改默认估算参数，再接入平台管理操作审计。

## 12. 验收标准

### 12.1 后端

- 排队任务返回 `eta.status=estimated` 时，包含等待区间和置信度。
- 历史数据不足时返回 `insufficient_data`。
- 阻塞任务返回 `blocked` 和阻塞原因。
- 非排队类终态任务返回 `not_applicable`。
- ETA 估算器有单元测试覆盖队列位置、并发、历史样本、阻塞、数据不足。

### 12.2 前端

- 任务列表显示“预计等待”列。
- 任务详情显示 ETA 卡片。
- 队列详情中的任务列表显示 ETA。
- 缺失 `eta` 字段时页面不报错。
- 表格列宽稳定，阻塞原因和估算依据不会撑破页面。

### 12.3 演示

可构造以下演示数据：

- 一个队列并发为 1。
- 两个历史成功任务提供耗时样本。
- 一个新任务进入排队状态。
- 页面显示预计等待区间、队列位置和估算依据。

## 13. 实施顺序建议

1. 后端新增 ETA 数据结构和估算器单元测试。
2. 后端在任务列表、任务详情、队列详情任务响应中挂载 `eta`。
3. 前端新增类型和 ETA 格式化工具。
4. 前端改造任务列表、任务详情、队列详情。
5. 补充前端页面静态测试。
6. 执行 Go 目标测试、前端 typecheck 和必要构建。

## 14. 风险

- 初期真实任务样本少，ETA 会频繁显示历史数据不足或低置信。
- WSL / Docker / k3s 测试环境的任务耗时波动较大，不宜作为精确能力宣传。
- 如果现有调度结果中的阻塞原因不规范，ETA 卡片的解释质量会受影响。

## 15. 后续演进

V2 可加入：

- 模板级默认耗时配置。
- 队列 ETA 分布图。
- 等待时间最长任务提醒。
- 活跃任务剩余时间估算。
- 基于算力池资源释放的轻量仿真。

V3 再考虑：

- 跨队列全局调度仿真。
- 基于历史样本的自动校准。
- SLA 与超时风险预测。

