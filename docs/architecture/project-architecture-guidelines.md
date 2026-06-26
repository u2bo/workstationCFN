# WorkstationCFN 项目架构规范

状态：已采纳  
最后更新：2026-06-05  
适用范围：后续所有后端、Agent、数据库、前端和交付脚本相关新特性开发

## 1. 规范目标

本规范是 WorkstationCFN 后续开发的架构入口文档。新增功能、修复跨模块问题、补充测试和整理代码时，应优先遵循这里的边界，而不是继续沿用早期 MVP 快速迭代时形成的临时结构。

核心目标：

1. `cmd/*` 只做进程入口和依赖装配。
2. 业务事实来源沉到 `internal/server/*` 和 `internal/agent/*`。
3. 按服务模块组织代码，不按单函数、单 helper、单 read model 拆碎文件。
4. SQL、迁移、API 合约、权限、调度、额度、队列、节点接入等规则只保留一个事实来源。
5. 测试保护职责边界和业务不变量，而不是保护碎片化文件结构。

## 2. 当前顶层结构

```text
cmd/
  workstation-server/   # Go 控制面入口与薄适配
  workstation-agent/    # Go Agent 入口

internal/
  server/               # 控制面领域模块和 HTTP API 实现
  agent/                # Agent 启动、采集、诊断、上报、服务封装
  db/                   # sqlc 生成代码与 SQL 查询
  architecture/         # 架构门禁测试

frontend/
  src/
    api/
    components/
    hooks/
    pages/
    store/
    styles/
    utils/

migrations/             # 数据库 schema 迁移
scripts/                # 构建、安装、打包、交付脚本
docs/                   # 产品、架构、运维、历史设计文档
services/               # 任务/服务相关容器镜像与脚本资产
```

当前 Go module 保持单模块：`workstation-cfn`。不要为了局部整洁把项目拆成多个 Go module，也不要引入复杂依赖注入框架。

## 3. 后端分层原则

依赖方向保持单向：

```text
cmd/workstation-server
  -> internal/server/*
    -> internal/db
    -> 外部命令或 runtime 适配，例如 kubectl、k3s、Docker
```

禁止 `internal/server/*` 反向依赖 `cmd/workstation-server`。如果某个领域模块需要复用能力，应先判断它是否属于 `internal/server/shared`、`internal/server/httpapi` 或该领域内部服务，而不是从 `cmd` 拿 helper。

### 3.1 `cmd/workstation-server` 允许的职责

`cmd/workstation-server` 是控制面进程入口和适配层，只允许保留：

- `main` 启动入口。
- app 初始化和依赖装配。
- route binding。
- permission wrapper。
- 对 `internal/server/*` handler/service 的薄委托。
- 短期兼容需要的类型别名、请求/响应模型别名。
- 少量模块级 adapter，服务于旧测试或旧路由逐步迁移。

### 3.2 `cmd/workstation-server` 禁止的职责

不得在 `cmd/workstation-server` 新增或回流以下内容：

- 直接 SQL 查询、事务业务逻辑、`QueryContext`、`ExecContext`、`.DB.Query`、`.DB.Exec`。
- 节点注册、心跳、资源采集落库、节点发现、安装报告等业务持久化规则。
- 服务部署模板解析、部署状态机、健康检查映射、运行态刷新规则。
- 算力任务、队列、额度、预留、池化、调度策略、runner/worker 的业务判断。
- IAM/RBAC 权限计算、角色权限树生成、用户状态规则。
- 大段 JSON/map 转换、response assembly、状态汇总逻辑。
- 只有 `package main` 的空壳文件。

发现这些内容时，应迁移到对应 `internal/server/*` 模块，而不是在 `cmd` 下继续拆更小文件。

### 3.3 adapter 粒度

后续 adapter 只能按模块级保留。允许的方向示例：

```text
compute_pool_adapter.go
compute_queue_adapter.go
compute_quota_adapter.go
compute_scheduler_adapter.go
compute_task_adapter.go
compute_worker_adapter.go

nodes_agent_adapter.go
nodes_detail_adapter.go
nodes_discovery_adapter.go
nodes_handlers_adapter.go

services_adapter.go
services_creator_adapter.go
services_deploy_adapter.go
services_runtime_adapter.go

resource_topology_adapter.go
platform_adapter.go
observability_adapter.go
permissions.go
```

不允许为了一个函数、一个 helper、一个 read model、一个临时 wrapper 单独创建 adapter 文件。文件可以比早期碎片化阶段略长，但必须只做装配和委托。

## 4. `internal/server` 领域边界

`internal/server/*` 是控制面业务事实来源。新增功能优先放到对应领域包内。

| 包 | 职责 |
|---|---|
| `app` | 应用组装、配置、生命周期、后台 worker 启动 |
| `httpapi` | JSON 响应、错误响应、分页、请求解析、通用 HTTP helper |
| `iam` | JWT、refresh token、RBAC、用户、角色、权限解析 |
| `nodes` | 节点注册、心跳、指标、加速器、诊断、发现、接入令牌、安装报告、删除、隔离、详情 |
| `services` | 服务模板、部署、启停删、运行态、健康、日志、事件、参数解析 |
| `compute` | 任务、算力池、队列、额度、预留、调度策略、runner、worker |
| `observability` | 总览、告警、日志中心、运维快照、操作审计 `audit_events` |
| `platform` | k3s/kubectl、控制面安装、Agent 接入命令、平台部署规则 |
| `topology` | 资源拓扑图、节点/服务/任务/池/队列/告警关系 |
| `shared` | 跨领域小型通用值、状态 helper、不可放置业务规则 |

模块内可以按业务边界拆文件，例如 `handlers.go`、`service.go`、`models.go`、`runtime.go`、`scheduler.go`。但不要把同一业务概念拆成多个事实来源。

## 5. Agent 架构边界

`cmd/workstation-agent/main.go` 只负责入口，Agent 业务在 `internal/agent/*`。

| 包 | 职责 |
|---|---|
| `app` | 启动编排、flags、配置读取、once/常驻模式调度 |
| `config` | 配置结构、默认路径、平台差异路径 |
| `client` | 节点注册、心跳、资源上报、安装报告上报、HTTP 超时和响应解析 |
| `collector` | CPU、内存、磁盘、网络、GPU/NPU、Windows/Linux 基础指标采集 |
| `diagnostics` | Docker、k3s、runtime、命令探测和诊断状态 |
| `logging` | 文件日志、操作日志、脱敏、日志轮转 |
| `service` | Windows Service 和 Linux systemd 相关封装 |

Agent 不应把上报协议、资源采集、runtime 诊断和系统服务安装逻辑重新塞回入口文件。

## 6. 数据库与迁移规范

当前数据访问采用 `SQLite + sqlc + goose/migrate`。

规则：

- SQL 查询写在 `internal/db/queries/*.sql`。
- sqlc 生成文件不手改。
- schema 变更必须新增 migration，不重排、不改写历史 migration。
- 数据库访问必须参数化，不拼接外部输入生成 SQL。
- 领域模块通过 `internal/db` 生成的查询接口访问数据，不在 `cmd` 中访问数据库。
- 涉及 API 合约、schema、状态枚举、序列化格式时，必须同步更新文档和测试。

## 7. 前端结构规范

前端采用 `React + TypeScript + Vite + Ant Design`。

目录约定：

- `frontend/src/api`：API client、请求/响应类型转换、接口聚合。
- `frontend/src/pages`：页面级组件，必须按菜单/业务域分组；页面、页面测试和页面私有组件就近放置。具体结构见 `docs/superpowers/specs/2026-06-12-frontend-pages-module-structure-design.md`。
- `frontend/src/components`：跨页面复用组件。
- `frontend/src/hooks`：复用 hooks。
- `frontend/src/store`：全局轻状态，例如登录态、布局状态。
- `frontend/src/styles`：全局样式、主题、表格/布局风格规范。
- `frontend/src/utils`：纯函数工具，不放页面业务状态。

新增页面应复用当前控制台风格：左侧固定菜单、右侧内容滚动、直角风格表格、固定操作列、长文本省略和 tooltip。不要新增与现有设计冲突的独立视觉体系。

后续新增页面不得直接放在 `frontend/src/pages` 根目录；无法归类时先更新前端 pages 模块化设计或本规范。

## 8. 测试规范

### 8.1 Go 测试放置

Go 单元测试和模块测试默认与被测包同目录，用 `*_test.go`。这是 Go 标准做法，不需要单独迁移到全局 `tests` 目录。

原因：

- 可以测试包内非导出行为，适合保护领域不变量。
- 与被测代码一起移动，维护成本低。
- Go 工具链天然支持 `go test ./包路径`。

`internal/architecture` 用于放架构门禁测试，它不是业务测试目录。

### 8.2 架构门禁

当前应持续保护的门禁：

- `cmd/workstation-server` 非测试文件不得直接 SQL 访问。
- `cmd/workstation-server` 不得出现只有 `package main` 的空壳 adapter。
- adapter 数量不得回升到碎片化状态。
- route/permission/adapter 只能做装配和委托，不能承载领域规则。
- 架构测试保护职责边界，不保护“小文件必须存在”。

新增功能至少运行：

```powershell
go test ./internal/architecture -count=1 -timeout=60s
```

涉及具体领域时，补充对应包测试：

```powershell
go test ./internal/server/compute -count=1 -timeout=60s
go test ./internal/server/nodes -count=1 -timeout=60s
go test ./internal/server/services -count=1 -timeout=60s
```

跨模块或交付前运行：

```powershell
go test ./... -count=1 -timeout=60s
```

前端变更按影响范围运行相关 `node --test ...`、`npm test` 或：

```powershell
npm run build --prefix frontend
```

## 9. 新特性开发流程

新增功能按以下顺序落地：

1. 先确定所属领域模块，例如 `compute`、`nodes`、`services`、`platform`。
2. 更新或新增必要文档，明确数据模型、API、权限、状态流和运维影响。
3. 如涉及数据库，先写 migration 和 sqlc query，再生成代码。
4. 在 `internal/server/*` 或 `internal/agent/*` 实现业务规则。
5. 在 `cmd` 只补 route binding、adapter 委托或入口装配。
6. 在前端对应菜单/页面模块接入 API。
7. 补充领域测试、架构门禁测试和必要的前端测试。
8. 运行与变更范围匹配的验证命令。

如果发现“最小补丁”会制造第二事实来源，应优先做结构性修复。

## 10. 需要更新文档的触发条件

出现以下变化时，必须同步更新文档：

- 技术选型变化，例如 Web 框架、Kubernetes 集成方式、数据库、认证方式。
- 新增一级菜单、核心领域模块或对外 API。
- 数据库 schema、状态枚举、权限点、任务/服务模板参数变化。
- Agent 安装、升级、卸载、日志、采集指标、平台支持矩阵变化。
- 部署方式、离线包、镜像仓库、k3s 接入流程变化。
- 架构门禁规则变化。

历史方案文档可以保留为决策过程，但当前开发应以本文档和 ADR 为准。

## 11. 反模式清单

后续开发中应避免：

- 在 `cmd/workstation-server` 内写业务分支来“临时解决”。
- 同一个状态枚举在前端、后端、数据库各写一套解释。
- 同一权限点在路由、菜单和角色编辑页各自硬编码。
- 用静默默认值掩盖坏数据或外部命令失败。
- 为了通过测试创建空壳 adapter。
- 把架构测试写成鼓励碎片化的小文件门禁。
- 在 sqlc 生成文件里手改逻辑。
- 修改历史 migration 来“整理”数据库。

## 12. 相关历史文档

- `docs/superpowers/specs/2026-06-02-go-layered-architecture-migration-design.md`
- `docs/superpowers/specs/2026-06-05-go-cmd-adapter-consolidation-design.md`
- `docs/superpowers/plans/2026-06-05-go-cmd-adapter-consolidation.md`
- `docs/architecture/adr-002-use-go-react-sqlc-and-agent-based-k3s-integration.md`

这些文档记录迁移背景和过程。若与本文档冲突，以本文档和最新 ADR 修正为准。
