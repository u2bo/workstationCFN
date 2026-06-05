---
artifact: adr
version: "1.0"
created: 2026-05-22
status: accepted
---

# ADR-002：MVP 采用 Go、React、sqlc 和轻量 Agent 的技术栈

## 状态

已接受

**日期：** 2026-05-22

**决策人：** 产品负责人、Codex

## 背景

ADR-001 已确认 MVP 使用 k3s 作为编排底座。基于这个前提，产品仍需要确定控制面后端、前端、数据库、数据访问、Agent、实时状态和服务模板等更细技术选型。

MVP 的主要约束是：

- 面向私有化、小规模、多设备 AI 工作站和边缘环境。
- 需要同时管理产品领域对象和 Kubernetes 资源。
- 需要长期运行的节点 Agent 采集硬件、GPU/NPU、runtime 和诊断信息。
- 需要尽量减少部署依赖，方便交付和演示。
- 第一版不做复杂 RBAC、多租户和开放应用商店。
- 第一版应优先保证可维护、可演进，而不是只追求最快原型。

## 决策

MVP 采用以下技术栈：

| 模块 | 决策 |
|---|---|
| 后端语言 | Go |
| 后端 Web 框架 | Gin |
| Kubernetes 集成 | client-go |
| 数据库 | SQLite |
| 数据访问 | sqlc + goose/migrate |
| 前端 | React + TypeScript + Vite |
| UI 组件库 | Ant Design |
| 请求状态 | TanStack Query |
| 前端轻状态 | Zustand |
| 图表 | ECharts |
| 节点 Agent | Go 单二进制 |
| Agent 通信 | HTTP 主动上报 + 任务轮询 |
| 页面实时状态 | SSE |
| 服务模板 | 自定义模板 schema，后端渲染 Kubernetes 资源 |
| GPU 支持 | NVIDIA 优先，nvidia-smi 起步，后续可切换 NVML |
| 安装策略 | 在线安装优先，离线包后置 |

### 当前落地修正（2026-06-05）

MVP 工程在落地过程中做了更轻量的实现取舍：

- 后端 Web 层当前使用 Go 标准库 `net/http`，没有引入 Gin。后续除非出现明确收益，不应为了贴合早期 ADR 文案而额外引入 Web 框架。
- Kubernetes/k3s 集成当前以 `kubectl`、k3s 命令和 `internal/server/platform`、`internal/server/compute`、`internal/server/services` 内部封装为主。`client-go` 保留为后续演进选项，不是当前 MVP 的已落地依赖。
- 当前架构边界以 [WorkstationCFN 项目架构规范](./project-architecture-guidelines.md) 为准：`cmd/*` 只做入口和装配，领域规则沉到 `internal/server/*` 和 `internal/agent/*`。

## 影响

### 正向影响

- Go 与 Kubernetes 生态契合，client-go 是标准集成方式。
- 控制面后端和节点 Agent 使用同一语言，便于复用协议、数据结构、错误码和诊断逻辑。
- Go 单二进制 Agent 适合私有化交付和长期运行。
- SQLite 降低 MVP 安装复杂度，不需要额外数据库服务。
- sqlc 让 SQL 显式、类型安全，适合维护节点、服务、模板、任务和状态映射等核心数据模型。
- goose/migrate 保留清晰迁移历史，便于后续升级和私有化交付。
- React + TypeScript + Vite 适合构建中后台控制台。
- Ant Design 能快速覆盖表格、表单、步骤条、详情页、抽屉和弹窗等 MVP 页面需求。
- TanStack Query 适合处理节点状态、服务状态、任务进度等服务端状态。
- SSE 比 WebSocket 更简单，足够支撑 MVP 的状态变化推送。

### 负向影响

- sqlc 相比 ORM 初期开发速度略慢，需要维护 SQL 文件和生成代码。
- Go + React 是前后端分离技术栈，对工程结构和接口契约要求更高。
- Ant Design 默认视觉较通用，后续需要通过设计规范形成产品辨识度。
- 使用 client-go 意味着后端需要处理 Kubernetes 资源状态和产品领域状态之间的映射复杂度。
- SQLite 适合 MVP 单主控部署，但后续如果做高可用或多控制面，需要迁移 PostgreSQL。

### 中性影响

- 该技术栈不改变 ADR-001 中 k3s 作为编排底座的决策。
- 产品 UI 仍不暴露 Kubernetes 心智，Kubernetes 资源由后端内部管理。
- 离线安装包仍作为后续阶段能力，不阻塞 MVP。

## 备选方案

### Python FastAPI 后端 + Python Agent

该方案原型速度快，AI 团队熟悉度高。

未采用原因：

- Agent 打包、依赖管理和长期运行稳定性不如 Go 简洁。
- 与 Kubernetes API 的工程化集成不如 Go 生态自然。
- 私有化部署时 Python 运行时和依赖链更容易引入交付变量。

### Node 后端 + Go Agent

该方案 Web API 开发快，前后端团队协作可能更顺。

未采用原因：

- 后端与 Agent 技术栈分裂。
- 系统管理、Kubernetes 控制、节点诊断等能力与 Go 后端更匹配。
- 长期维护时会增加跨语言模型和协议同步成本。

### GORM

GORM 可以更快完成 CRUD，适合快速原型。

未采用原因：

- MVP 虽然要快，但产品核心数据会长期演进。
- 服务状态映射、任务记录、模板参数、节点指标等数据模型需要更清晰的 SQL 边界。
- sqlc + goose/migrate 更适合后续版本升级、数据迁移和私有化交付排障。

## 实施说明

### 后端模块

后端建议按领域拆分：

- auth：管理员初始化、登录、session/token。
- nodes：节点注册、节点状态、节点详情、标签。
- agents：Agent 心跳、指标上报、诊断上报、任务接口。
- templates：服务模板定义和参数 schema。
- services：服务实例、部署、启停、删除、状态映射。
- kube：Kubernetes API 封装。
- logs：服务日志查询与聚合。
- events：系统事件、错误摘要、状态变更。
- settings：系统基础设置。

### 数据迁移

- 使用 goose/migrate 管理 schema 迁移。
- 每个版本的 schema 变化必须有迁移文件。
- sqlc 查询文件应按领域拆分，例如 nodes.sql、services.sql、templates.sql、events.sql。
- 领域表结构应避免直接泄漏 Kubernetes 原始对象，必要时通过引用和摘要字段关联。

### Agent 通信

- Agent 默认主动上报，降低网络穿透复杂度。
- 心跳、指标、诊断通过 HTTP 上报。
- 任务执行采用轮询或长轮询。
- 后端把 Agent 状态与 Kubernetes 状态合并为产品状态。

### 前端

- 使用 React Router 管理页面。
- 使用 TanStack Query 管理 API 请求、缓存、轮询和操作后的数据刷新。
- 使用 Zustand 存储登录态、布局状态和少量全局 UI 状态。
- 使用 ECharts 展示 CPU、内存、磁盘、GPU 等资源图表。
- 使用 Ant Design 快速构建控制台体验。

## 参考

- [ADR-001：使用 k3s 作为 MVP 编排底座](./adr-001-use-k3s-as-mvp-orchestration-foundation.md)
- [MVP 详细技术选型建议](./mvp-detailed-technology-selection.md)
- [Workstation AI Management MVP Product Plan](../product/workstation-ai-management-mvp-product-plan.md)
