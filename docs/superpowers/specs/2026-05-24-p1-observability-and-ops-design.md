# P1 可观测性与售后运维增强设计方案

**目标：** 在现有 WorkstationCFN 控制台上补齐 P1-01、P1-04、P1-05、P1-09，形成“深度发现 - 告警 - 日志 - 运维工作台”的闭环。

**范围：** 仅覆盖联想当前对标需求中的 P1 增强，不扩展到自动调度、多租户、应用商店、复杂编排。

---

## 1. 设计结论

当前系统已经具备基础节点纳管、服务部署、健康检查、任务记录和轻量发现能力，但它更像“能跑的 MVP”，还不是“可交付的售后运维平台”。

本次 P1 增强采用一条主线：

1. 发现层从“轻量 TCP 扫描”升级为“带证据的候选资产识别”。
2. 观测层从“分散事件”升级为“统一告警中心 + 统一日志中心”。
3. 运维层从“首页概览”升级为“售后运维工作台”。

实现方式保持保守：

- 继续复用现有 Go 单体后端与 React 前端。
- 继续沿用 SQLite / goose / sqlc。
- 优先复用 `system_events`、`service_events`、`service_logs`、`node_diagnostics` 的既有数据来源。
- 新增少量专用表，避免重构现有核心流程。

## 2. 四项能力的产品定义

### 2.1 P1-01 深度自动发现与资产识别

发现页不只展示“扫到哪些 IP”，而是展示“这个候选节点为什么像 Linux / Windows / 工位 / GPU 主机”。

核心输出：

- 候选节点列表
- 扫描任务历史
- 候选节点详情
- 证据项：端口、协议、管理面特征、加速器线索、置信度

### 2.2 P1-04 告警中心

告警中心统一承接以下来源：

- 节点离线
- 节点诊断失败
- 服务健康检查失败
- 部署/启停/删除失败
- 发现异常

核心输出：

- 告警列表
- 告警状态：未确认 / 已确认 / 已恢复
- 告警详情
- 一键确认 / 恢复

### 2.3 P1-05 集中日志与检索

日志中心提供跨节点、跨服务、跨事件类型的统一检索，而不是只看某个服务的尾日志。

核心输出：

- 全局日志检索
- 按来源、级别、节点、服务、时间过滤
- 结果聚合到统一时间线
- 可跳转到节点 / 服务 / 告警详情

### 2.4 P1-09 售后运维工作台

售后工作台是面向交付和支持工程师的“排障入口页”，聚合最关键的异常线索。

核心输出：

- 当前未处理告警
- 异常节点
- 异常服务
- 最近失败任务
- 快速跳转到发现、日志、节点详情、服务详情

## 3. 总体架构

### 3.1 数据流

1. Agent 继续上报心跳、指标、加速器、诊断。
2. 后端在既有写入点记录事件、日志、诊断。
3. 告警聚合器把离线、健康失败、任务失败等统一为告警记录。
4. 日志聚合器把 service logs、service events、node diagnostics 等写入统一日志索引。
5. 前端通过四个页面消费统一 API。

### 3.2 代码边界

- `cmd/workstation-server/full.go`
  - 保持业务编排与现有服务生命周期逻辑
  - 新增告警同步、日志写入辅助、发现增强
- `cmd/workstation-server/server.go`
  - 新增 API 路由
- `migrations/0004_p1_observability_ops.sql`
  - 新增表和索引
- `frontend/src/pages/*`
  - 新增告警页、日志页、运维工作台页
  - 强化发现页
- `frontend/src/api/client.ts`
  - 补齐新 API
- `frontend/src/types.ts`
  - 补齐前后端数据模型

## 4. 数据模型设计

### 4.1 深度发现

新增 `discovery_scan_jobs`：

- `id`
- `subnet`
- `node_type`
- `status`
- `candidate_count`
- `created_by`
- `created_at`
- `finished_at`
- `error_message`

扩展 `node_discovery_candidates`：

- `scan_job_id`
- `confidence_score`
- `management_protocol`
- `open_ports_json`
- `evidence_json`
- `accelerator_hints_json`
- `management_hints_json`
- `asset_fingerprint_json`
- `last_seen_at`

设计原则：

- 扫描任务和候选资产分离，保留历史。
- 候选资产保留证据，方便解释“为什么判定为 Linux / Windows / GPU 主机”。
- 当前扫描仍以局域网轻量探测为主，不做全网自动发现。

### 4.2 告警中心

新增 `alerts`：

- `id`
- `severity`
- `category`
- `source_type`
- `source_id`
- `source_name`
- `title`
- `message`
- `status`
- `dedupe_key`
- `first_seen_at`
- `last_seen_at`
- `acked_at`
- `acked_by`
- `resolved_at`
- `resolved_by`
- `occurrence_count`
- `payload_json`
- `created_at`
- `updated_at`

建议状态：

- `open`
- `acknowledged`
- `resolved`

### 4.3 集中日志

新增 `platform_logs`：

- `id`
- `log_time`
- `source_type`
- `source_id`
- `source_name`
- `node_id`
- `service_id`
- `severity`
- `category`
- `message`
- `payload_json`
- `created_at`

日志来源：

- `service_logs`
- `service_events`
- `node_diagnostics`
- 后续新增的告警事件

### 4.4 运维工作台

不强制新增专用表。工作台采用聚合视图：

- 未恢复告警
- 异常节点
- 异常服务
- 最近失败任务
- 最近关键日志

## 5. API 设计

### 5.1 发现

- `POST /api/v1/nodes/discovery/scan`
- `GET /api/v1/nodes/discovery/jobs`
- `GET /api/v1/nodes/discovery/candidates`
- `GET /api/v1/nodes/discovery/candidates/:id`
- `POST /api/v1/nodes/discovery/candidates`
- `POST /api/v1/nodes/discovery/candidates/:id/invite`

### 5.2 告警

- `GET /api/v1/alerts`
- `GET /api/v1/alerts/:id`
- `POST /api/v1/alerts/:id/ack`
- `POST /api/v1/alerts/:id/resolve`

### 5.3 日志

- `GET /api/v1/logs`
- `GET /api/v1/logs/summary`

### 5.4 运维工作台

- `GET /api/v1/ops/workbench`

## 6. 前端页面

### 6.1 P1-01 发现页

页面内容：

- 扫描任务面板
- 候选资产列表
- 候选资产详情抽屉
- 证据展开区
- 置信度、协议、端口、加速器线索

### 6.2 P1-04 告警中心

页面内容：

- 告警筛选
- 告警表格
- 告警详情面板
- 确认 / 恢复操作

### 6.3 P1-05 日志中心

页面内容：

- 全局检索框
- 来源筛选
- 时间范围
- 严重级别
- 日志结果时间线

### 6.4 P1-09 运维工作台

页面内容：

- 顶部关键指标
- 未处理告警
- 异常节点 / 服务
- 最近失败任务
- 快捷跳转区
- 支持导出运维摘要

## 7. 兼容与取舍

### 7.1 为什么不直接上完整可观测平台

原因很简单：

- 当前目标是交付可演示、可售后、可落地的小规模私有化方案。
- 引入完整 Prometheus / Loki / OpenSearch 会拉高安装、运维和调试成本。
- 现在先把“看得清、找得到、能解释”做出来，比堆基础设施更重要。

### 7.2 为什么保留现有事件表

因为当前已有写入点：

- `service_events`
- `service_logs`
- `node_diagnostics`
- `system_events`

复用它们可以最快形成闭环，并减少迁移风险。

## 8. 验收标准

- 发现页能展示扫描任务和候选资产证据。
- 告警中心能看到节点离线、服务失败、部署失败等统一告警。
- 日志中心能跨节点/服务检索关键日志。
- 运维工作台能在一个页面判断“哪里坏了、为什么坏、先处理什么”。

## 9. 实施顺序

1. 先补数据表和 sqlc 查询。
2. 再补后端告警聚合、日志聚合、发现增强接口。
3. 再补前端四个页面和路由。
4. 最后跑测试和构建，修细节。

