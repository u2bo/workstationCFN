# Go cmd Adapter 模块级收敛设计

日期：2026-06-05

> 归档说明（2026-06-05）：本文记录 `cmd/workstation-server` adapter 收敛过程。后续新增模块、adapter 粒度、架构门禁和测试放置规则请以 `docs/architecture/project-architecture-guidelines.md` 为当前主规范。

## 1. 背景

`cmd/workstation-server` 在前期 Go 分层迁移中承担了大量过渡桥接职责。这个方向解决了早期 `full.go`、`server.go` 等大文件混杂业务逻辑的问题，但后续拆分粒度过细，导致入口层出现大量 `*_adapter.go` 文件。

当前已观察到的问题：

- `cmd/workstation-server` 文件数量过多，曾达到约 198 个文件。
- `*_adapter.go` 文件数量过多，曾达到约 150 个文件。
- 部分文件只有 `package main`，属于兼容空壳，没有维护价值。
- 架构测试一度把“文件必须存在且足够小”当作门禁，客观上鼓励了空壳文件长期存在。
- 入口层职责从“程序入口和依赖装配”扩散成大量碎片化桥接文件，不利于阅读、定位和维护。

已完成的初步纠偏：

- 删除第一批纯空壳 adapter 文件。
- 将 `routes_compute_*` 收敛回模块级 `routes_compute_adapter.go`。
- 将 `routes_nodes_*` 收敛回模块级 `routes_nodes_adapter.go`。
- 架构测试已开始调整为“旧文件不存在也可以通过，存在时检查职责是否回流”。
- 全量 `go test ./... -count=1 -timeout=60s` 已通过。

## 2. 目标

本次收敛目标不是回退分层迁移，而是把入口层从“函数级碎片化”调整成“模块级装配”。

核心目标：

1. `cmd/workstation-server` 只负责程序入口、依赖装配、模块级路由绑定和极薄兼容适配。
2. 不再按单函数、单 helper、单 read model 在 `cmd/workstation-server` 下拆文件。
3. 业务逻辑、查询组装、状态流转、校验规则、响应模型组装继续下沉到 `internal/server/*`。
4. 架构门禁从“文件大小驱动”调整为“职责边界驱动”。
5. 在每个收敛步骤后保持 Go 测试通过，避免大范围一次性重排。

## 3. 非目标

本次不做：

- 不重写业务功能。
- 不改变 API 路由、请求响应结构、数据库 schema 或前端调用契约。
- 不把项目拆成多个 Go module。
- 不引入复杂依赖注入框架。
- 不追求一次性把 `cmd/workstation-server` 文件数降到理论最少。
- 不把所有 adapter 粗暴合并回一个大文件。

## 4. 目标结构

### 4.1 `cmd/workstation-server`

目标是少量模块级文件，而不是大量单函数 adapter。

建议保留的入口层文件类型：

```text
cmd/workstation-server/
  main.go
  app_factory.go
  app_state.go

  routes_adapter.go
  routes_compute_adapter.go
  routes_nodes_adapter.go
  routes_services_adapter.go
  routes_observability_adapter.go
  routes_access_adapter.go

  permissions.go
  permissions_compute_adapter.go
  permissions_nodes_services_adapter.go
  permissions_ops_access_adapter.go

  compute_adapter.go
  compute_pool_adapter.go
  compute_queue_adapter.go
  compute_quota_adapter.go
  compute_task_adapter.go
  compute_worker_adapter.go

  nodes_adapter.go
  nodes_agent_adapter.go
  nodes_discovery_adapter.go
  nodes_detail_adapter.go

  services_adapter.go
  services_deploy_adapter.go
  services_runtime_adapter.go

  topology_adapter.go
  platform_adapter.go
  observability_adapter.go
```

说明：

- 上述是方向性结构，不要求一次性完全改成这些文件名。
- 同一模块下只有一两个函数的 adapter 应优先合并。
- 文件允许比之前略长，但必须只做装配和委托。
- 如果某个文件开始出现业务分支、SQL、复杂转换或状态流转，应继续下沉到 `internal/server/*`，而不是在 `cmd` 内再拆小文件。

### 4.2 `internal/server/*`

领域模块继续作为业务事实来源：

```text
internal/server/
  compute/
  nodes/
  services/
  observability/
  platform/
  topology/
  iam/
  httpapi/
  shared/
```

这些包可以继续按职责拆分，例如：

- `compute/task_handlers.go`
- `compute/resource_handlers.go`
- `compute/policy_handlers.go`
- `services/catalog_handlers.go`
- `nodes/discovery_handlers.go`
- `platform/agent_plan.go`

这里的拆分可以比 `cmd` 更细，因为它们承载领域逻辑，文件名能表达业务边界。

## 5. 收敛规则

### 5.1 允许保留在 `cmd/workstation-server` 的内容

允许：

- `main` 启动入口。
- app 初始化和依赖装配。
- route binding。
- permission wrapper。
- 领域 handler/service 的薄委托。
- 为保持测试兼容所需的短期类型别名或模型别名。

### 5.2 禁止保留在 `cmd/workstation-server` 的内容

禁止：

- SQL 查询或事务业务逻辑。
- 状态机流转逻辑。
- 资源调度、额度、队列、池化等业务判断。
- 节点接入、发现、Agent 注册的业务持久化逻辑。
- 服务部署模板解析、运行时状态刷新、健康检查细节。
- 大段 response assembly。
- 复杂 JSON/map 转换 helper。
- 只有 `package main` 的空壳文件。

### 5.3 文件合并原则

优先合并：

- 只有 `package main` 的空壳。
- 小于 500 字节、且只有一个简单委托函数的 adapter。
- 同一模块下命名高度相似的文件。
- 只为满足旧 architecture size guard 而存在的中间文件。

暂不合并：

- 已经承载清晰模块入口且仍较易读的文件。
- 合并后会超过合理阅读长度的文件。
- 合并会引入循环依赖或大量测试改写的文件。

## 6. 架构测试调整

测试目标应从“文件必须存在且很小”改为“职责不能回流”。

推荐门禁：

1. `cmd/workstation-server` 下不允许出现 SQL 访问：
   - `database/sql`
   - `.DB.Query`
   - `.DB.Exec`
   - `QueryContext`
   - `ExecContext`
2. 路由文件不允许出现领域业务函数实现，只允许调用领域 handler。
3. 删除旧 adapter 文件时，相关 architecture test 应把“文件不存在”视为通过。
4. 对模块级文件设置更现实的大小基线，例如 5KB 到 8KB，而不是为了小于 500 字节继续制造碎片。
5. 对 `cmd/workstation-server` 总 adapter 数量增加趋势门禁，避免后续再次膨胀。

## 7. 执行顺序

建议分阶段执行，每阶段都要跑测试。

### Phase 1：清理空壳和测试门禁

目标：

- 删除所有只有 `package main` 的空壳 adapter。
- 将对应 architecture test 改成 optional source。
- 将 size guard 调整为“文件存在则检查”。

验证：

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/architecture -count=1 -timeout=60s
go test ./cmd/workstation-server -count=1 -timeout=60s
go test ./... -count=1 -timeout=60s
```

### Phase 2：收敛模块级路由文件

目标：

- `routes_compute_*` 合并到 `routes_compute_adapter.go`。
- `routes_nodes_*` 合并到 `routes_nodes_adapter.go`。
- 继续评估 `routes_services_*`、`routes_observability_*`、`routes_access_*` 是否已有合理边界。

验证：

```powershell
go test ./internal/architecture -run 'TestRoutes|TestCmdPackagesStayThin' -count=1 -timeout=60s
go test ./cmd/workstation-server -run 'TestRoutes|TestCompute|TestNode|TestService|TestRole|TestUser' -count=1 -timeout=60s
```

### Phase 3：按服务模块收敛薄 adapter

建议顺序：

1. `compute`：合并 queue/pool/quota/task 的极薄桥接文件，保留模块级装配边界。
2. `services`：合并 deploy/runtime/read/action 相关薄 adapter。
3. `nodes`：合并 agent/discovery/detail 相关薄 adapter。
4. `topology/platform/observability`：合并明显碎片化但职责相近的文件。
5. `permissions`：按菜单/领域保留少量权限别名文件，不再按小组拆碎。

每次只处理一个模块，避免多个领域同时变动。

### Phase 4：建立数量和职责双门禁

目标：

- `cmd/workstation-server` adapter 文件数量不再反弹。
- 新增 adapter 必须解释模块边界，不能因为函数变多就拆文件。
- 架构测试继续阻止业务逻辑回流到 `cmd`。

可选门禁：

```go
func TestCmdWorkstationServerAdapterCountDoesNotRegress(t *testing.T) {
    // adapter 文件数量应持续下降或保持在约定上限内。
}
```

## 8. 验收标准

阶段性验收：

- `cmd/workstation-server` 文件数持续下降。
- `*_adapter.go` 文件数持续下降。
- 不再存在只有 `package main` 的空壳文件。
- `go test ./... -count=1 -timeout=60s` 通过。
- 新的 architecture test 不再鼓励空壳文件存在。

最终验收：

- `cmd/workstation-server` 主要由入口、装配、模块级路由和少量模块级 adapter 组成。
- 业务逻辑集中在 `internal/server/*`。
- 开发者可以通过文件名快速定位模块入口，不需要在数十个单函数 adapter 中搜索。
- 架构测试保护职责边界，而不是保护碎片化文件结构。

## 9. 风险与控制

风险：

- 合并过度可能让模块级文件重新变大。
- 修改 architecture test 时可能放松了真正有价值的边界。
- 同步删除旧文件可能影响测试或隐式引用。

控制：

- 每次只收敛一个模块。
- 保留“禁止 SQL/业务逻辑回流到 cmd”的测试。
- 每阶段跑架构测试、服务端定向测试和必要的全量 Go 测试。
- 文件合并以模块级可读性为准，不追求极端少文件。
