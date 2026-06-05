# 算力池管理 Phase 3：轻量算力池化设计

日期：2026-05-30

## 1. 背景

WorkstationCFN 当前已经具备节点纳管、节点标签、节点隔离、k3s worker 状态、任务队列、资源请求、资源预留、调度策略和任务运行详情。Phase 2 到 Phase 2.2 已经把“算力任务”从简单提交升级为轻量队列与可解释调度，但当前资源视图仍然以“全局”和“单节点”为主。

面向工作站、一体机和边缘盒子的小规模私有化场景，用户会自然把设备按用途或硬件能力分组：

- GPU 推理池；
- CPU 批处理池；
- NPU 试点池；
- 研发测试池；
- 交付演示池；
- 某个机柜、实验室或项目现场的一组节点。

如果没有算力池，用户只能在节点列表里手动判断可用节点，任务和服务部署也缺少“指定一组节点自动调度”的产品表达。算力池管理的目标不是做企业级多租户资源平台，而是在现有轻量调度内核上增加一个清晰的资源分组和调度约束层。

## 2. 决策

采用 B 方案：轻量算力池管理。

一句话定义：

> 算力池是一组可统一查看、分配和调度的 worker 节点集合。

第一版新增一级菜单：

```text
算力池管理
```

第一版页面：

```text
算力池管理
  - 算力池总览
  - 算力池详情
```

第一版核心能力：

1. 创建、编辑、删除算力池。
2. 将 worker 节点加入或移出算力池。
3. 聚合展示池内节点、资源容量、已预留资源、运行任务和健康状态。
4. 任务创建时支持选择调度范围：全局自动、指定算力池、指定节点。
5. 服务部署时支持选择目标算力池，由平台在池内选择可调度节点。
6. 调度器按算力池过滤候选节点，避免任务或服务跑到错误资源组。
7. 保留现有资源预留唯一事实源，不新增第二套资源占用状态。

## 3. 目标

本阶段交付以下能力：

1. 用户能在控制台创建逻辑算力池，并给池命名、描述和指定类型。
2. 用户能把已有 worker 节点加入算力池，control-plane 不能加入业务算力池。
3. 用户能在算力池总览看到每个池的节点数、在线节点、可调度节点、资源容量、已预留资源和运行任务。
4. 用户能进入算力池详情查看池内节点、当前资源预留、运行任务、最近失败任务和不可调度原因。
5. 任务创建支持按算力池调度，后端只在池内节点中做候选筛选。
6. 服务部署支持按算力池选择节点，后端在池内选一个可部署节点。
7. 默认所有未归属 worker 节点进入 `default` 池的统计口径，避免升级后页面为空。
8. 权限体系能区分查看算力池、管理算力池、管理池节点关系。

## 4. 非目标

本阶段明确不做：

1. 不做多租户。
2. 不做用户级、项目级、部门级 quota。
3. 不做抢占式调度。
4. 不做公平队列和池权重。
5. 不做跨池自动迁移任务。
6. 不做一个节点加入多个业务池。
7. 不做池级计费、账单、成本核算。
8. 不做 GPU MIG、显存切片、NPU 拓扑和卡级绑定。
9. 不引入 Kueue、Volcano 或完整批调度系统。
10. 不把 Windows 基础采集节点伪装成可承载 k3s 工作负载的池节点。

## 5. 核心概念

### 5.1 算力池

算力池是平台内的逻辑分组，不等于 Kubernetes namespace，也不等于独立集群。第一版只服务于控制台展示和调度候选过滤。

字段语义：

| 概念 | 说明 |
|---|---|
| 池类型 | `cpu` / `gpu` / `npu` / `mixed`，用于展示和默认过滤提示 |
| 池状态 | `active` / `disabled` / `maintenance` |
| 池节点 | 加入该池的 worker 节点 |
| 可调度节点 | 在线、未隔离、k3s ready、非 control-plane 的池内节点 |
| 池资源容量 | 池内节点最近指标和加速器清单聚合 |
| 池资源预留 | 池内节点 active `compute_task_reservations` 聚合 |

### 5.2 默认池

系统内置一个不可删除的默认池：

```text
id: cpool_default
name: 默认算力池
type: mixed
status: active
```

默认池用于两个目的：

1. 升级兼容：历史节点没有池归属时，仍可在默认池视图中被看到。
2. 操作兜底：新接入的 worker 节点默认加入默认池，用户后续可以移动到其他池。

默认池可以编辑描述和并发上限，但不能删除，不能停用到导致全平台无可用池。

### 5.3 节点归属

第一版一个 worker 节点最多归属一个业务算力池。原因：

- 避免同一个 GPU 在多个池里重复统计；
- 避免资源预留在多个池维度重复计算；
- 避免调度器需要处理复杂池优先级。

节点移动规则：

| 场景 | 行为 |
|---|---|
| control-plane 加入池 | 拒绝 |
| 离线 worker 加入池 | 允许，但显示不可用 |
| isolated worker 加入池 | 允许，但不可调度 |
| 节点从 A 池移到 B 池 | 更新唯一归属，历史任务不回溯 |
| 节点有 active reservation 时移动池 | 第一版拒绝，提示先等待任务结束或取消任务 |
| 删除节点 | 同时释放池节点关系 |

## 6. 产品信息架构

新增导航：

```text
算力池管理
```

路由：

```text
#/compute-pools
#/compute-pools/:id
```

增强页面：

- `节点管理 / 节点列表`：展示所属算力池。
- `节点管理 / 节点详情`：展示所属算力池，并提供加入或移动入口。
- `任务管理 / 创建任务`：增加调度范围和目标算力池。
- `任务管理 / 任务详情`：展示任务所属或命中的算力池。
- `服务管理 / 部署服务`：增加目标算力池。
- `服务管理 / 服务详情`：展示部署时使用的算力池。

## 7. 页面设计

### 7.1 算力池总览

页面目标：让用户一眼知道有哪些算力池、每个池是否可用、池内资源是否紧张。

顶部操作：

- 新建算力池
- 刷新

总览卡片：

| 指标 | 说明 |
|---|---|
| 算力池总数 | 包含默认池 |
| 可调度池数 | `status=active` 且至少 1 个可调度节点 |
| 总 GPU / NPU | 所有 active 池聚合 |
| 已预留 GPU / NPU | 来自 active reservation |
| 运行中任务 | 池内节点 active 任务数 |

列表列：

| 列 | 说明 |
|---|---|
| 池名称 | 点击进入详情 |
| 类型 | CPU / GPU / NPU / 混合 |
| 状态 | active / disabled / maintenance |
| 节点数 | 总节点数 |
| 在线节点 | 池内在线节点数 |
| 可调度节点 | 满足调度条件的节点数 |
| CPU / 内存 | 总量和已预留 |
| GPU / NPU | 总量和已预留 |
| 运行任务 | 当前 active 任务数 |
| 健康 | 正常 / 资源紧张 / 不可用 |
| 操作 | 详情、编辑、启用/停用、删除 |

健康状态计算：

| 状态 | 条件 |
|---|---|
| 正常 | active 且有可调度节点 |
| 资源紧张 | active 且可调度节点存在，但 GPU/NPU 或内存余量低于阈值 |
| 不可用 | active 但没有可调度节点 |
| 停用 | disabled 或 maintenance |

资源紧张阈值第一版固定：

- 可用 GPU / 总 GPU 小于 20%；
- 或可用 NPU / 总 NPU 小于 20%；
- 或可用内存 / 总内存小于 20%。

### 7.2 创建和编辑算力池

字段：

| 字段 | 必填 | 说明 |
|---|---|---|
| 名称 | 是 | 2 到 64 个字符，唯一 |
| 类型 | 是 | CPU / GPU / NPU / 混合 |
| 状态 | 是 | active / disabled / maintenance |
| 描述 | 否 | 用途说明 |
| 最大 active 任务数 | 否 | 池级并发上限，空值表示继承全局 |
| 标签 | 否 | `key=value`，用于展示和后续扩展 |

编辑限制：

- 默认池不能删除。
- 默认池不能改成 `disabled`。
- 池名称唯一。
- 删除非空池时必须先移出节点。
- 删除有 active 任务或 active reservation 的池时拒绝。

### 7.3 算力池详情

顶部信息：

- 名称
- 类型
- 状态
- 描述
- 创建时间
- 更新时间

资源摘要：

| 指标 | 说明 |
|---|---|
| 节点数 | 总节点 |
| 在线节点 | `status=online` |
| 可调度节点 | 非 control-plane、online、active、k3s ready |
| CPU 总量 / 已预留 | CPU capacity 第一版可为 unknown，已预留来自 reservation |
| 内存总量 / 已预留 | 来自节点最近内存指标和 reservation |
| GPU 总量 / 已预留 | 来自 accelerators 和 reservation |
| NPU 总量 / 已预留 | 来自 accelerators 和 reservation |

池内节点表：

- 节点名称
- IP
- OS
- 算力类型
- 节点状态
- 调度状态
- k3s 状态
- GPU / NPU
- 最近心跳
- 操作：查看节点、移出池

当前资源预留表：

- 任务名称
- 任务状态
- 节点
- 预留 CPU
- 预留内存
- 预留 GPU
- 预留 NPU
- 预留时间
- 操作：查看任务

最近任务表：

- 任务名称
- 类型
- 状态
- 调度节点
- 错误码
- 当前步骤
- 更新时间

不可调度原因分布：

- 离线节点数
- 节点隔离数
- k3s 未就绪数
- 加速器不匹配数
- 资源不足次数

### 7.4 节点管理联动

节点列表新增列：

```text
所属算力池
```

节点详情新增字段：

```text
所属算力池
```

节点详情新增操作：

- 加入算力池
- 移动算力池
- 移出算力池

操作限制：

- control-plane 不显示加入或移动入口。
- 有 active reservation 的节点不允许移动。
- 如果当前用户没有 `compute-pools:nodes:update`，只读展示。

### 7.5 任务创建联动

当前任务创建已有目标节点和资源请求。新增“调度范围”：

| 字段 | 说明 |
|---|---|
| 调度范围 | 全局自动 / 指定算力池 / 指定节点 |
| 目标算力池 | 调度范围为指定算力池时必填 |
| 目标节点 | 调度范围为指定节点时必填 |

推荐交互：

```text
调度范围
  ○ 全局自动
  ○ 指定算力池
  ○ 指定节点
```

规则：

1. 全局自动：`pool_id` 和 `node_id` 均为空。
2. 指定算力池：写入 `pool_id`，`node_id` 为空。
3. 指定节点：写入 `node_id`，可选写入节点所在 `pool_id` 作为展示字段，但调度以节点为准。

调度优先级：

```text
指定节点 > 指定算力池 > 全局自动
```

预检候选节点表增加：

- 所属算力池
- 池状态
- 是否在目标池内

### 7.6 服务部署联动

服务部署当前需要选择目标节点。增强为：

| 字段 | 说明 |
|---|---|
| 部署方式 | 指定节点 / 指定算力池 |
| 目标算力池 | 部署方式为指定算力池时必填 |
| 目标节点 | 部署方式为指定节点时必填 |

第一版服务部署的池调度策略可以比任务调度更保守：

1. 只从目标池内 active worker 节点中选择。
2. 排除离线、隔离、k3s 未就绪节点。
3. 匹配服务模板的设备类型。
4. 使用现有部署预检检查端口、runtime、k3s 状态。
5. 默认选择“可调度节点中资源预留最少”的节点。

服务部署不是批任务，不进入 `compute_task_reservations`。如果后续要给长期服务也做资源占用，需要新增 `service_resource_reservations` 或统一抽象，但本阶段不做，避免混淆。

## 8. 数据模型

### 8.1 `compute_pools`

```sql
CREATE TABLE compute_pools (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  description TEXT NOT NULL DEFAULT '',
  pool_type TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'active',
  max_active_tasks INTEGER,
  labels_json TEXT NOT NULL DEFAULT '{}',
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
```

约束：

- `pool_type` 允许值：`cpu`、`gpu`、`npu`、`mixed`。
- `status` 允许值：`active`、`disabled`、`maintenance`。
- `max_active_tasks` 为空表示继承全局策略。

### 8.2 `compute_pool_nodes`

```sql
CREATE TABLE compute_pool_nodes (
  pool_id TEXT NOT NULL,
  node_id TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (pool_id, node_id),
  FOREIGN KEY (pool_id) REFERENCES compute_pools(id) ON DELETE CASCADE,
  FOREIGN KEY (node_id) REFERENCES nodes(id) ON DELETE CASCADE
);
```

`node_id UNIQUE` 用于保证一个节点只属于一个池。

### 8.3 `compute_tasks` 增强

```sql
ALTER TABLE compute_tasks ADD COLUMN pool_id TEXT;
ALTER TABLE compute_tasks ADD COLUMN scheduling_mode TEXT NOT NULL DEFAULT 'auto';
```

`scheduling_mode` 允许值：

- `auto`
- `pool`
- `node`

兼容逻辑：

- 历史任务没有 `pool_id` 时视为全局自动。
- 如果历史任务有 `node_id`，展示时可推断为手动节点，但不回写历史数据。

### 8.4 服务实例增强

如果当前服务实例表为 `service_instances`，新增：

```sql
ALTER TABLE service_instances ADD COLUMN pool_id TEXT;
ALTER TABLE service_instances ADD COLUMN scheduling_mode TEXT NOT NULL DEFAULT 'node';
```

第一版兼容：

- 既有服务保持 `scheduling_mode=node`。
- 新服务选择池时写入 `pool_id` 和最终选中的 `node_id`。

## 9. API 设计

### 9.1 算力池

```text
GET    /api/v1/compute-pools
POST   /api/v1/compute-pools
GET    /api/v1/compute-pools/{id}
PATCH  /api/v1/compute-pools/{id}
DELETE /api/v1/compute-pools/{id}
```

`GET /api/v1/compute-pools` 返回列表和汇总：

```json
{
  "items": [
    {
      "id": "cpool_default",
      "name": "默认算力池",
      "pool_type": "mixed",
      "status": "active",
      "node_count": 3,
      "online_node_count": 2,
      "schedulable_node_count": 2,
      "capacity": {},
      "reserved": {},
      "available": {},
      "active_task_count": 1,
      "health": "normal"
    }
  ],
  "summary": {
    "pool_count": 1,
    "active_pool_count": 1,
    "schedulable_pool_count": 1,
    "total_gpu_count": 2,
    "reserved_gpu_count": 1
  }
}
```

`POST /api/v1/compute-pools`：

```json
{
  "name": "GPU 推理池",
  "description": "用于 Ollama 和 Embedding 任务",
  "pool_type": "gpu",
  "status": "active",
  "max_active_tasks": 4,
  "labels": {
    "site": "lab-a"
  }
}
```

### 9.2 池节点关系

```text
GET    /api/v1/compute-pools/{id}/nodes
PUT    /api/v1/compute-pools/{id}/nodes
POST   /api/v1/compute-pools/{id}/nodes/{node_id}
DELETE /api/v1/compute-pools/{id}/nodes/{node_id}
```

第一版推荐使用 `PUT /nodes` 批量保存池内节点：

```json
{
  "node_ids": ["node_a", "node_b"]
}
```

后端保存时需要：

1. 校验节点存在。
2. 拒绝 control-plane。
3. 拒绝有 active reservation 的节点被移出或移动。
4. 使用事务更新关系。

### 9.3 池内预留与任务

```text
GET /api/v1/compute-pools/{id}/reservations
GET /api/v1/compute-pools/{id}/tasks
```

`reservations` 返回 active reservation 汇总和列表。

`tasks` 支持查询：

```text
?status=running,queued,failed&limit=20
```

### 9.4 任务 API 增强

`POST /api/v1/compute-tasks/validate` 和 `POST /api/v1/compute-tasks` 增加：

```json
{
  "scheduling_mode": "pool",
  "pool_id": "cpool_gpu"
}
```

校验规则：

| 条件 | 行为 |
|---|---|
| `scheduling_mode=auto` | `pool_id` 和 `node_id` 可为空 |
| `scheduling_mode=pool` | `pool_id` 必填，`node_id` 必须为空 |
| `scheduling_mode=node` | `node_id` 必填，`pool_id` 可为空 |
| `pool_id` 不存在 | 400 |
| 池状态非 active | 400 或预检不可行 |
| 池内无可调度节点 | 预检返回不可行 |

### 9.5 服务部署 API 增强

`POST /api/v1/services/deploy/validate` 和 `POST /api/v1/services` 增加：

```json
{
  "scheduling_mode": "pool",
  "pool_id": "cpool_gpu"
}
```

最终创建服务时仍写入确定的 `node_id`，避免服务后续状态刷新缺少节点事实源。

## 10. 调度设计

### 10.1 任务调度输入

调度器读取：

- 任务 `scheduling_mode`
- 任务 `pool_id`
- 任务 `node_id`
- 节点状态
- 节点调度状态
- k3s ready 状态
- 节点算力类型
- active `compute_task_reservations`
- 全局调度策略
- 池级 `max_active_tasks`

### 10.2 候选节点过滤

候选节点过滤顺序：

1. 如果 `scheduling_mode=node`，候选集合只包含指定节点。
2. 如果 `scheduling_mode=pool`，候选集合只包含池内节点。
3. 如果 `scheduling_mode=auto`，候选集合包含所有 worker 节点。
4. 排除 control-plane。
5. 排除离线节点。
6. 排除 `scheduling_state != active`。
7. 排除 k3s 未 ready 节点。
8. 匹配设备类型和加速器。
9. 检查全局并发上限。
10. 检查池级 active 任务上限。
11. 检查单节点并发上限。
12. 检查资源预留余量。

资源不足仍保持 queued，不进入 blocked。池不存在、池停用、指定节点不合法属于配置错误，可进入 blocked 或预检失败。

### 10.3 池级并发

池级并发是对全局并发的补充，不替代全局并发。

调度启动任务时必须同时满足：

```text
global_active_count < global_limit
pool_active_count < pool_limit 或 pool_limit 为空
node_active_count < node_limit
```

池级阻塞原因：

```text
POOL_CONCURRENCY_LIMIT
```

### 10.4 调度解释

`schedule_result_json` 增加：

```json
{
  "pool": {
    "scheduling_mode": "pool",
    "pool_id": "cpool_gpu",
    "pool_name": "GPU 推理池",
    "pool_status": "active",
    "pool_active_count": 2,
    "pool_active_limit": 4
  }
}
```

候选节点增加：

```json
{
  "pool_id": "cpool_gpu",
  "pool_name": "GPU 推理池",
  "in_target_pool": true
}
```

### 10.5 服务部署选节点

服务部署第一版不进入任务队列，因此需要一个轻量选择器：

1. 获取目标池节点。
2. 复用节点状态、调度状态、k3s ready、设备类型检查。
3. 按 active 服务数和 active task reservation 数升序排序。
4. 选择第一个候选节点。
5. 将选择结果写入服务实例 `node_id` 和 `pool_id`。

如果没有候选节点，部署预检失败，并展示池内节点不可用原因。

## 11. 权限设计

新增权限：

```text
compute-pools:view
compute-pools:create
compute-pools:update
compute-pools:delete
compute-pools:nodes:update
```

内置角色建议：

| 角色 | 权限 |
|---|---|
| 管理员 | 全部 |
| 运维 | view / create / update / nodes:update |
| 只读 | view |

页面行为：

- 无 `compute-pools:view`：菜单不可见。
- 无 `compute-pools:create`：隐藏新建按钮。
- 无 `compute-pools:update`：隐藏编辑、启停按钮。
- 无 `compute-pools:delete`：隐藏删除按钮。
- 无 `compute-pools:nodes:update`：隐藏加入、移出、移动节点操作。

## 12. 错误处理

| 场景 | 行为 |
|---|---|
| 创建重名池 | 400，提示名称已存在 |
| 删除默认池 | 400，提示默认池不可删除 |
| 删除非空池 | 400，提示先移出节点 |
| 删除有 active 任务的池 | 400，提示等待任务结束 |
| 停用默认池 | 400，提示默认池不可停用 |
| control-plane 加入池 | 400，提示控制节点不能加入业务池 |
| 节点有 active reservation 时移动 | 409，提示节点正在被任务占用 |
| 指定停用池创建任务 | 400 或预检失败，提示算力池不可调度 |
| 池内无可用节点 | 预检失败，候选表展示原因 |
| 池级并发达到上限 | 任务保持 queued，错误码 `POOL_CONCURRENCY_LIMIT` |

不得使用静默默认池掩盖用户指定的坏 `pool_id`。用户显式指定池时，池不存在必须报错。

## 13. 兼容与迁移

迁移步骤：

1. 新增 `compute_pools`。
2. 新增 `compute_pool_nodes`。
3. 插入默认池 `cpool_default`。
4. 将现有 `node_role='worker'` 的节点加入默认池。
5. `compute_tasks` 增加 `pool_id` 和 `scheduling_mode`。
6. 服务实例表增加 `pool_id` 和 `scheduling_mode`。

兼容要求：

- 历史任务、历史服务仍可正常查看。
- 未设置池的历史任务显示为“全局自动”。
- 未设置池的历史服务显示为“未指定算力池”。
- 节点接入后默认加入默认池。

## 14. 验收标准

### 14.1 后端验收

1. 默认池在迁移后自动存在。
2. worker 节点默认归入默认池，control-plane 不归入业务池。
3. 可以创建、编辑、删除非默认且空的算力池。
4. 删除默认池失败。
5. 删除非空池失败。
6. 节点有 active reservation 时移动池失败。
7. 池列表返回节点数、在线数、可调度数、资源容量、已预留和 active 任务数。
8. 池详情返回节点列表、active reservation 和最近任务。
9. 任务选择指定池时，候选节点只来自该池。
10. 池级并发达到上限时，任务保持 queued，并写入 `POOL_CONCURRENCY_LIMIT`。
11. 服务部署选择池时，后端能在池内选择可用节点并写入服务实例。
12. 无权限用户不能管理算力池和节点关系。

### 14.2 前端验收

1. 左侧菜单展示“算力池管理”。
2. 算力池总览表格展示池健康、节点、资源、预留、任务信息。
3. 可以新建和编辑算力池。
4. 默认池删除按钮不可用或不展示。
5. 算力池详情展示池内节点、当前资源预留和最近任务。
6. 节点列表和节点详情展示所属算力池。
7. 任务创建可以选择全局自动、指定算力池、指定节点。
8. 服务部署可以选择指定算力池或指定节点。
9. 预检失败时展示池内节点不可用原因。
10. 只读用户只可查看，不可编辑。

### 14.3 验证命令

```powershell
npm run go:fmt
npm run go:test
npm test
npm run frontend:typecheck
npm run frontend:build
```

## 15. 实施顺序建议

1. 新增数据库迁移和 sqlc 查询。
2. 后端实现 `compute_pools` CRUD、默认池初始化和节点关系 API。
3. 后端实现池资源汇总、池 active reservation 汇总和池任务查询。
4. 后端改造任务 validate/create/scheduler，支持 `scheduling_mode` 和 `pool_id`。
5. 后端改造服务部署 validate/create，支持池内选节点。
6. 前端新增类型、API client、权限点和菜单。
7. 前端新增算力池总览和详情。
8. 前端增强节点列表、节点详情。
9. 前端增强任务创建、任务详情。
10. 前端增强服务部署、服务详情。
11. 补后端调度测试、权限测试和前端静态结构测试。
12. 跑完整验证命令。

## 16. 后续扩展

后续可在该模型上继续扩展：

- 池级 quota；
- 用户或项目绑定默认池；
- 多池优先级；
- 池级公平队列；
- 池级抢占策略；
- 池级告警；
- 池级离线交付包；
- 多站点池；
- Kueue / Volcano 接入；
- GPU 显存和 NPU 拓扑感知。

这些能力不进入本阶段，避免把轻量算力池管理扩成完整云资源平台。
