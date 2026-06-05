# Go 分层架构迁移设计

日期：2026-06-02

> 归档说明（2026-06-05）：本文记录 Go 分层迁移的历史设计。后续新增功能和架构调整请以 `docs/architecture/project-architecture-guidelines.md` 为当前主规范；如与本文存在差异，以主规范为准。

## 1. 背景

WorkstationCFN 的 Go 代码已经支撑了 MVP 的核心闭环：控制台后端、节点 Agent、节点发现、服务部署、算力池、队列、额度、调度策略、拓扑和接入验收。

当前实现能运行，也有较多测试覆盖，但代码结构仍然带有 MVP 快速迭代痕迹：

- `cmd/workstation-server` 中大部分文件都是 `package main`。
- `cmd/workstation-server/full.go` 文件过大，混合了 HTTP handler、业务逻辑、数据库访问、响应组装和部分部署逻辑。
- `cmd/workstation-agent/main.go` 集中了承载配置、HTTP client、资源采集、runtime 诊断、日志、系统服务入口和平台差异处理。
- `internal/db` 已经存在，并且 sqlc 生成代码放置合理，但上层领域边界还不清晰。
- 测试大量直接依赖 `newApp`、`app.routes()` 和 `package main` 内部函数，短期方便，长期会增加重构成本。

这些问题不会立即阻塞 MVP 演示，但会影响后续继续扩展联想需求中的节点接入、算力池化、调度、队列、额度、现场验收和离线交付能力。

## 2. 目标

本次迁移目标不是重写系统，而是把现有 Go 代码逐步整理为可扩展、可读、可测试的分层结构。

核心目标：

1. `cmd/*` 只保留程序入口和依赖装配。
2. Server 按领域拆分 HTTP 层、应用服务层、基础设施适配层。
3. Agent 按配置、通信、采集、诊断、日志、系统服务拆分。
4. 保持现有 API、数据库 schema、前端调用和安装脚本兼容。
5. 每一步迁移后都能运行测试，避免大爆炸式重构。

## 3. 非目标

本次不做：

- 不改变当前产品功能范围。
- 不重写数据库 schema。
- 不替换 `net/http`、SQLite、sqlc/goose、k3s、Docker 等技术选型。
- 不引入复杂依赖注入框架。
- 不把项目拆成多个 Go module。
- 不在迁移阶段顺手重做业务规则。
- 不把 Windows 节点定位升级为默认 k3s worker。

## 4. 总体设计原则

### 4.1 依赖方向

依赖方向应保持单向：

```text
cmd
  -> internal/server 或 internal/agent
    -> internal/db、internal/k3s、internal/docker、internal/platform
```

禁止下层包反向依赖 `cmd`。

### 4.2 包边界

每个包需要回答三个问题：

- 它负责什么？
- 它对外暴露什么接口？
- 它依赖哪些外部能力？

如果一个文件同时处理 HTTP、数据库、调度规则和响应格式，就应拆分。

### 4.3 渐进迁移

迁移优先采用“搬迁 + 保持行为”的方式：

- 第一阶段尽量不改业务行为。
- 先建立包结构和接口。
- 再移动函数和测试。
- 最后清理旧入口和重复逻辑。

## 5. 目标目录结构

建议目标结构：

```text
cmd/
  workstation-server/
    main.go
  workstation-agent/
    main.go

internal/
  db/
    queries/
    *.sql.go

  server/
    app/
      app.go
      config.go
      routes.go
      middleware.go
    httpapi/
      response.go
      request.go
      errors.go
    auth/
      service.go
      tokens.go
      cookies.go
      handlers.go
      permissions.go
    nodes/
      service.go
      handlers.go
      onboarding.go
      discovery.go
      install_reports.go
      models.go
    services/
      service.go
      handlers.go
      templates.go
      runtime_status.go
    compute/
      tasks.go
      queues.go
      pools.go
      quotas.go
      reservations.go
      scheduler.go
      runner.go
      worker.go
      handlers.go
    observability/
      alerts.go
      logs.go
      ops.go
      handlers.go
    topology/
      service.go
      handlers.go
    platform/
      deployment.go
      settings.go

  agent/
    app/
      app.go
      flags.go
    config/
      config.go
      paths.go
    client/
      client.go
      register.go
      heartbeat.go
      resources.go
      install_reports.go
    collector/
      payload.go
      cpu.go
      memory.go
      disk.go
      network.go
      accelerators.go
      nvidia.go
      ascend.go
      windows_metrics.go
    diagnostics/
      docker.go
      k3s.go
      commands.go
      windows_docker.go
    logging/
      logger.go
      operation_logger.go
      rotate.go
      redaction.go
    service/
      service_stub.go
      service_windows.go

  docker/
    client.go
    compose.go

  k3s/
    client.go
    nodes.go
    jobs.go
    readiness.go

  platform/
    os.go
    command.go
    ip.go
```

## 6. Server 分层设计

### 6.1 `internal/server/app`

职责：

- 创建应用实例。
- 装配数据库、配置、路由、后台 worker。
- 对外提供 `Routes()`、`Close()` 等生命周期方法。

迁移后，`cmd/workstation-server/main.go` 应只负责：

- 解析环境变量和启动参数。
- 调用 `server/app.New(...)`。
- 启动 HTTP server。

### 6.2 `internal/server/httpapi`

职责：

- JSON 编解码。
- 标准错误响应。
- 分页参数解析。
- 通用 request helper。

收益：

- 减少各 handler 里重复的 `json.NewEncoder`、状态码和错误处理。
- 避免每个领域包都复制一套响应格式。

### 6.3 `internal/server/auth`

职责：

- JWT access token。
- refresh token session。
- RBAC 权限。
- 用户认证相关 handler。

边界：

- 可以依赖 `internal/db`。
- 不依赖 nodes、compute、services 等领域包。
- 对外提供 middleware 所需的认证结果和权限校验能力。

### 6.4 `internal/server/nodes`

职责：

- 节点注册。
- 心跳和资源上报。
- 节点列表/详情。
- 节点删除、隔离、标签。
- 节点发现。
- 接入令牌。
- 安装报告。
- onboarding 状态计算。

这是第一批从 `full.go` 和 `node_discovery.go` 中迁移的 server 领域。

关键不变量：

- Windows 在线节点默认只能判定为 `basic_collection`。
- Linux worker 只有在 Agent 在线、未隔离、调度器 Ready 时才判定为 `schedulable`。
- control-plane 节点不允许删除和隔离。
- 候选节点列表按当前扫描批次过滤，避免误用旧扫描结果。

### 6.5 `internal/server/compute`

职责：

- 算力任务。
- 队列。
- 算力池。
- 额度。
- 资源预留。
- 调度策略。
- 任务 runner/worker。

迁移时应保持一个事实来源：

- 任务状态流转只在 compute 包内定义。
- 资源预留创建、释放、过期逻辑只在 compute 包内定义。
- 队列和额度只影响算力任务，不影响服务部署，除非后续产品明确扩展。

### 6.6 `internal/server/services`

职责：

- 推理服务模板。
- 服务部署、启停、删除。
- 服务 runtime 状态。
- 服务日志和事件。

它可以依赖 `internal/k3s` 或 `internal/docker` 的接口，不应直接把 k3s/job/pod 解析细节散落在 handler 内。

## 7. Agent 分层设计

Agent 是最适合先迁移的部分，因为当前单文件过大，但边界清晰。

### 7.1 `internal/agent/app`

职责：

- 解析 flags。
- 读取配置。
- 初始化 logger。
- 创建 client、collector、diagnostics。
- 执行 once 模式或常驻模式。

### 7.2 `internal/agent/client`

职责：

- 注册节点。
- 上报心跳。
- 上报资源指标。
- 上传安装报告。
- 处理 server URL、token、HTTP 超时和响应解析。

不应包含 CPU、GPU、Docker、k3s 采集逻辑。

### 7.3 `internal/agent/collector`

职责：

- 组装资源 payload。
- 采集 CPU、内存、磁盘、IP、OS。
- 采集 NVIDIA GPU。
- 采集 Ascend NPU。
- 采集 Windows 基础资源。

接口建议：

```go
type Collector interface {
    Collect(ctx context.Context, nodeID string) (map[string]any, error)
}
```

短期可以继续返回 `map[string]any` 保持 API 兼容；后续再逐步收敛为强类型结构。

### 7.4 `internal/agent/diagnostics`

职责：

- Docker/runtime 诊断。
- k3s-agent 诊断。
- Windows Docker Desktop 诊断。
- 命令执行封装。

关键要求：

- 命令执行需要可注入，保持当前测试能力。
- 诊断失败应形成明确状态和原因，不用静默默认值掩盖失败。

### 7.5 `internal/agent/logging`

职责：

- 文件日志。
- 日志轮转。
- 操作日志摘要。
- token 和敏感信息脱敏。

### 7.6 `internal/agent/service`

职责：

- Windows Service 封装。
- Linux 继续由 systemd unit 启动，不需要 Go 内部实现 daemon。

## 8. 迁移阶段

### Phase 1：Agent 模块化

目标：

- 把 `cmd/workstation-agent/main.go` 拆成 `internal/agent/*`。
- `cmd/workstation-agent/main.go` 保留入口。
- 保持现有命令行参数、配置文件、日志路径和 API payload 不变。

优先拆分顺序：

1. `config`
2. `logging`
3. `client`
4. `diagnostics`
5. `collector`
6. `service`
7. `app`

验收：

- Agent 现有 Go 测试通过。
- Linux 和 Windows 安装脚本不需要修改命令参数。
- 生成的 agent 二进制名称和安装路径不变。

### Phase 2：Server App 与 HTTP 基础层

目标：

- 从 `cmd/workstation-server` 中抽出 `internal/server/app`。
- 抽出通用 JSON response、error response、分页解析。
- `cmd/workstation-server/main.go` 只负责启动。

验收：

- 后端所有测试通过。
- API 路径、响应字段、鉴权方式不变。

### Phase 3：节点域迁移

目标：

- 迁移节点注册、心跳、资源、发现、令牌、安装报告和 onboarding。
- 降低 `full.go` 和 `node_discovery.go` 复杂度。

验收：

- 节点接入现场验收相关测试通过。
- Linux/Windows 节点接入命令仍兼容。
- 节点列表、详情、发现、安装报告 UI 不需要改 API。

### Phase 4：Compute 域迁移

目标：

- 迁移算力池、任务、队列、额度、预留、调度策略。
- 形成统一的任务状态流转和调度决策入口。

验收：

- compute 相关测试通过。
- 服务部署和任务管理的节点选择逻辑仍正确展示在线状态、可调度状态和调度器状态。
- 资源预留和额度限制行为不改变。

### Phase 5：服务部署、观测和拓扑迁移

目标：

- 迁移服务模板、服务运行状态、日志事件。
- 迁移告警、日志、运维总览。
- 迁移资源拓扑。

验收：

- 前端静态测试和构建通过。
- 后端所有测试通过。
- 服务部署状态、任务状态和拓扑状态不产生第二事实来源。

## 9. 测试策略

每个阶段至少执行：

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server ./cmd/workstation-agent -count=1 -timeout=60s
```

涉及前端 API 字段时执行：

```powershell
node --test frontend/src/pages/*.test.cjs frontend/frontend-architecture.test.cjs
npm run build --prefix frontend
```

涉及安装脚本或 agent 参数时执行：

```powershell
node --test scripts/agent-install-report-script.test.cjs
```

以及：

```powershell
bash -n scripts/install-agent.sh
```

Windows 脚本解析检查：

```powershell
$tokens=$null
$errors=$null
[System.Management.Automation.Language.Parser]::ParseFile('scripts\install-agent.ps1',[ref]$tokens,[ref]$errors) | Out-Null
if($errors.Count){$errors; exit 1}
```

## 10. 兼容策略

迁移期间必须保持：

- API 路径不变。
- JSON 字段不变。
- 数据库 migration 不回滚、不重排。
- 默认管理员和权限模型不变。
- Agent 配置文件路径不变。
- Agent 日志路径不变。
- Agent 安装、升级、卸载脚本行为不变。
- Docker/k3s 部署底座不变。
- 前端页面不需要因为包迁移改调用路径。

## 11. 风险与控制

| 风险 | 影响 | 控制方式 |
|---|---|---|
| 大范围移动导致测试失效 | 迁移停滞 | 每阶段只迁移一个边界，先搬测试再搬代码 |
| 形成新旧两套业务逻辑 | 状态不一致 | 迁移完成后删除旧函数，不保留并行 fallback |
| 包之间循环依赖 | 编译失败 | 通过接口抽象基础设施依赖，领域包不反向依赖 app |
| API 响应字段变化 | 前端回归 | 每阶段跑前端静态测试和构建 |
| Agent 行为变化 | 现场节点断连 | 保持参数、配置、日志、payload 不变，先覆盖单测 |
| 迁移影响离线包 | 交付失败 | 每个发布前运行 release/package 相关检查 |

## 12. 成功标准

迁移完成后应满足：

- `cmd/workstation-server` 和 `cmd/workstation-agent` 只保留极薄入口。
- `full.go` 被拆除或缩小到过渡兼容文件。
- `cmd/workstation-agent/main.go` 不再承载采集、诊断、日志和 HTTP client 细节。
- 节点、服务、compute、观测、拓扑都有清晰领域包。
- 任何新功能可以优先落到对应领域包，而不是继续向 `cmd` 目录堆代码。
- 后端、Agent、前端构建和关键脚本验证均通过。

## 13. 推荐实施顺序

推荐先从 Phase 1 开始：Agent 模块化。

理由：

- Agent 当前是单文件大包，收益最直接。
- Agent 依赖面比 server 小，迁移风险较低。
- Agent 是节点接入和现场验收的核心，越早清晰越利于后续 Linux/Windows/NPU 能力扩展。
- Agent 模块化完成后，可以把同样方法复制到 server 节点域迁移中。

用户确认本设计后，下一步应生成实施计划：

```text
docs/superpowers/plans/2026-06-02-go-layered-architecture-migration.md
```

实施计划应以 Phase 1 为第一批任务，先完成 Agent 模块化，再进入 server 分层迁移。
