# WorkstationCFN 操作审计设计方案

日期：2026-06-09

状态：待评审

## 1. 背景

WorkstationCFN 已经具备用户、角色、节点、服务、任务、队列、额度、调度策略、平台配置等管理能力。随着平台从 MVP 演示走向私有化交付，客户和售后团队需要知道关键管理动作的来源、执行人、影响对象和结果。

当前系统已有日志中心、告警中心和运维工作台，但这些能力主要服务于运行排障。操作审计解决的是另一类问题：谁在什么时候通过什么客户端，对哪个平台对象做了什么管理操作，结果是否成功，失败原因是什么。

本设计把操作审计定义为 P1 交付能力，优先覆盖平台管理操作，不记录 Agent 心跳、资源采集、自动刷新、后台调度循环等系统自动事件。

## 2. 目标

1. 记录关键平台管理操作审计日志。
2. 支持按时间、用户、访问客户端、IP、模块、动作、对象、结果搜索审计记录。
3. 支持审计详情查看，包含请求上下文和脱敏后的变更摘要。
4. 支持 CSV 导出，方便现场验收、售后排障和客户留档。
5. 审计记录默认不可在页面删除，避免破坏追溯链路。
6. 与现有 JWT/RBAC、运维管理、日志中心边界保持清晰。

## 3. 非目标

第一版明确不做：

- 不记录 Agent 心跳、资源采集、硬件拓扑上报、服务健康轮询等自动事件。
- 不做完整 SIEM、外部审计平台对接、WORM 存储或合规级不可篡改存证。
- 不做审批流、双人复核、操作回放。
- 不记录请求体原文，不记录密码、token、密钥、k3s join token、镜像仓库密码等敏感字段。
- 不提供页面删除审计日志能力。
- 不把操作审计混入日志中心的运行日志模型。

## 4. 关键决策

### 4.1 采用混合审计方案

采用“请求上下文中间件 + 业务显式审计记录”的 A 方案。

- 中间件统一提取请求 ID、用户、IP、User-Agent、访问客户端、认证状态。
- 业务层在关键写操作成功或失败后显式写入审计记录。
- 登录失败、权限不足、参数校验失败等安全相关失败也需要记录。

不采用纯中间件自动记录所有写请求，因为它只能知道 API 路径，很难表达真实业务动作、对象名称和变更摘要。

不采用数据库触发器作为第一版事实源，因为触发器拿不到完整用户、IP、客户端和业务语义。

### 4.2 只记录平台管理操作

第一版审计对象限定为控制台/API 发起的平台管理操作，包括：

- 登录、登出、登录失败、刷新会话失败、权限不足。
- 用户、角色、权限配置变更。
- 节点接入令牌创建、节点删除、隔离、恢复、标签修改。
- 服务部署、启动、停止、重启、删除。
- 算力任务创建、取消、重试、删除。
- 算力池、队列、额度、调度策略创建、编辑、删除。
- 平台安装配置、运行配置、组件配置变更。

Agent 自动上报、控制面后台同步、健康检查、资源采集继续归日志中心或事件中心，不进入操作审计。

### 4.3 访问客户端字段

审计记录新增 `访问客户端` 字段，用于区分操作来源。

建议枚举：

- `web_console`：Web 控制台。
- `api_client`：外部 API 调用。
- `install_wizard`：首次安装引导。
- `system_setup`：平台初始化脚本或控制面安装流程。
- `unknown`：无法识别。

页面展示文案：

- Web 控制台
- API 调用
- 安装引导
- 系统安装
- 未知客户端

详情页保留原始 `User-Agent`，同时展示解析后的浏览器/系统摘要。解析失败不影响审计写入。

客户端识别规则：

- Web 前端请求统一携带 `X-Workstation-Client: web_console`。
- 首次安装引导请求携带 `X-Workstation-Client: install_wizard`。
- 安装脚本或控制面初始化流程携带 `X-Workstation-Client: system_setup`。
- 未携带该头但带有有效 JWT/API 请求时，归类为 `api_client`。
- 无法判断时归类为 `unknown`。

客户端 IP 识别规则：

- 默认使用 HTTP `RemoteAddr`。
- 只有显式配置可信代理网段后，才允许采信 `X-Forwarded-For` 或 `X-Real-IP`。
- 不允许默认信任客户端传入的转发头，避免伪造审计来源。

## 5. 审计事件模型

### 5.1 核心字段

建议新增 `audit_events` 表。

字段：

- `id`：审计事件 ID。
- `event_time`：事件时间，Unix 毫秒 `INTEGER`。
- `request_id`：请求 ID，用于和运行日志关联。
- `actor_user_id`：操作用户 ID，可为空。
- `actor_username`：操作用户名快照。
- `actor_display_name`：操作用户显示名快照。
- `actor_role_code`：操作时角色快照。
- `client_type`：访问客户端枚举。
- `client_name`：访问客户端展示名。
- `user_agent`：原始 User-Agent，最长截断保存。
- `ip_address`：客户端 IP。
- `module`：模块。
- `action`：动作。
- `object_type`：对象类型。
- `object_id`：对象 ID。
- `object_name`：对象名称快照。
- `result`：结果，`success / failure / denied`。
- `failure_reason`：失败原因摘要。
- `change_summary_json`：脱敏后的变更摘要。
- `metadata_json`：非敏感补充上下文。
- `created_at`：写入时间，Unix 毫秒 `INTEGER`。

索引：

- `(event_time DESC)`
- `(actor_user_id, event_time DESC)`
- `(module, action, event_time DESC)`
- `(object_type, object_id, event_time DESC)`
- `(result, event_time DESC)`
- `(client_type, event_time DESC)`

### 5.2 模块枚举

第一版模块建议：

- `auth`
- `users`
- `roles`
- `nodes`
- `services`
- `tasks`
- `compute_pools`
- `compute_queues`
- `compute_quotas`
- `scheduler_policies`
- `platform_config`
- `audit`

后续新增模块必须先在统一枚举处登记，避免前后端各自硬编码。

### 5.3 动作枚举

动作采用稳定英文编码，页面展示中文。

通用动作：

- `login`
- `logout`
- `create`
- `update`
- `delete`
- `enable`
- `disable`
- `start`
- `stop`
- `restart`
- `cancel`
- `retry`
- `isolate`
- `restore`
- `export`
- `access_denied`

不同模块可以扩展少量专用动作，例如：

- `create_join_token`
- `reset_password`
- `update_permissions`
- `complete_install`
- `update_runtime_config`

### 5.4 结果枚举

- `success`：操作完成。
- `failure`：业务或系统错误导致操作失败。
- `denied`：鉴权或权限不足。

失败操作必须记录 `failure_reason`，但只保存可展示摘要，不保存完整异常堆栈。

## 6. 变更摘要与脱敏规则

### 6.1 变更摘要格式

`change_summary_json` 建议使用结构化 JSON：

```json
{
  "before": {
    "status": "active"
  },
  "after": {
    "status": "disabled"
  },
  "changed_fields": ["status"],
  "description": "禁用用户 operator01"
}
```

对于创建动作：

- `before` 为空对象。
- `after` 记录对象关键字段。

对于删除动作：

- `before` 记录删除前快照。
- `after` 为空对象。

对于启动、停止、重启等命令类动作：

- `description` 记录动作摘要。
- `metadata_json` 可记录目标节点、服务端口、任务模板等非敏感上下文。

### 6.2 敏感字段

必须脱敏或禁止写入：

- `password`
- `password_hash`
- `token`
- `refresh_token`
- `join_token`
- `k3s_token`
- `secret`
- `api_key`
- `private_key`
- `registry_password`
- `authorization`
- `cookie`

脱敏策略：

- 对明确敏感字段保存 `***`。
- 对未知大对象只保存白名单字段。
- 请求头只允许保存 User-Agent、请求 ID 和必要来源信息。

## 7. 后端设计

### 7.1 模块归属

新增领域包建议放在：

```text
internal/server/observability/audit_*.go
```

原因：

- 审计属于运维可观测增强，但不同于运行日志。
- 可以复用运维管理菜单和 observability route 装配。
- 保持 `cmd/workstation-server` 只做 adapter 和 route binding。

建议文件边界：

- `audit_model.go`：审计事件模型、枚举、查询条件。
- `audit_store.go`：写入、查询、导出读取。
- `audit_recorder.go`：业务审计记录接口和上下文构造。
- `audit_handlers.go`：列表、详情、导出 HTTP handler。
- `audit_redaction.go`：脱敏和变更摘要 helper。
- `audit_test.go`：领域测试。

### 7.2 请求上下文

HTTP 中间件或认证层需要构造统一操作上下文：

- `request_id`
- `user_id`
- `username`
- `display_name`
- `role_code`
- `ip_address`
- `user_agent`
- `client_type`
- `client_name`

业务层不应重复解析 User-Agent 或 IP，只消费上下文对象。

### 7.3 业务写入方式

推荐提供一个领域级接口：

```go
type Recorder interface {
  Record(ctx context.Context, event AuditEventInput) error
}
```

业务模块调用时只传业务语义：

- 模块
- 动作
- 对象类型
- 对象 ID/名称
- 结果
- 失败原因
- 变更摘要
- 非敏感 metadata

Recorder 负责补齐 actor、IP、客户端、request ID、时间和脱敏。

### 7.4 写入失败处理

审计写入失败不能伪装成功，也不能让用户看到无意义内部错误。

建议策略：

- 对登录、权限、用户/角色、平台配置等高敏操作：审计写入失败时业务操作应返回失败，避免关键操作无审计。
- 对服务启停、任务创建等运行类操作：第一版可采用“业务成功 + 记录系统错误日志”的保守策略，但必须在服务端日志中暴露审计写入失败。
- 实现时用显式策略枚举控制，不要用静默 fallback。

第一版推荐把所有管理写操作都按“审计失败则整体失败”处理，降低合规争议；如果后续发现影响可用性，再按模块细化。

## 8. API 设计

### 8.1 列表查询

`GET /api/v1/audit-events`

查询参数：

- `page`
- `page_size`
- `start_time`
- `end_time`
- `actor_user_id`
- `keyword`
- `client_type`
- `module`
- `action`
- `object_type`
- `result`

响应：

- `items`
- `total`
- `page`
- `page_size`

列表项字段：

- `id`
- `event_time`
- `actor_username`
- `actor_display_name`
- `client_type`
- `client_name`
- `ip_address`
- `module`
- `action`
- `object_type`
- `object_name`
- `result`
- `failure_reason`
- `request_id`

### 8.2 详情

`GET /api/v1/audit-events/{id}`

详情额外返回：

- `user_agent`
- `actor_role_code`
- `object_id`
- `change_summary`
- `metadata`
- `created_at`

### 8.3 CSV 导出

`GET /api/v1/audit-events/export.csv`

复用列表筛选参数。

CSV 使用 UTF-8 with BOM，方便 Windows Excel 直接打开中文列名和内容。

导出列：

- 时间
- 用户
- 显示名
- 角色
- 访问客户端
- IP
- 模块
- 动作
- 对象类型
- 对象名称
- 对象 ID
- 结果
- 失败原因
- 请求 ID
- 变更摘要

导出约束：

- 默认导出当前筛选条件。
- 第一版限制最大导出行数，例如 10,000 行。
- 超出时返回明确错误，提示缩小时间范围。
- CSV 内容必须使用脱敏后的字段。
- 导出操作本身必须生成一条 `audit_events` 记录，模块为 `audit`，动作为 `export`。

## 9. 前端页面设计

### 9.1 菜单位置

新增页面：

```text
运维管理
  - 运维总览
  - 告警中心
  - 日志中心
  - 操作审计
```

页面风格沿用当前直角控制台风格、固定操作列、长文本省略和 tooltip。

### 9.2 页面结构

顶部筛选区：

- 时间范围
- 用户
- 访问客户端
- 模块
- 动作
- 结果
- 关键词
- 查询、重置、导出 CSV

列表列：

- 时间
- 用户
- 访问客户端
- IP
- 模块
- 动作
- 对象
- 结果
- 失败原因
- 请求 ID
- 操作：查看详情

详情抽屉：

- 基本信息
- 操作来源
- 对象信息
- 结果信息
- 变更摘要 JSON 只读展示
- metadata JSON 只读展示

## 10. 权限设计

新增权限点：

- `audit:view`：查看操作审计列表和详情。
- `audit:export`：导出 CSV。

预置角色建议：

- `admin`：拥有 `audit:view`、`audit:export`。
- `operator`：拥有 `audit:view`，默认不允许导出。
- `viewer`：默认不拥有审计权限。

角色编辑页面需把操作审计权限放到“运维管理”分组下。

## 11. 保留策略

第一版先提供固定保留策略配置，不做复杂页面管理。

建议默认：

- 保留 180 天。
- 单表超过阈值后可由后台清理任务按时间删除。
- 清理任务本身记录一条系统安装/平台配置类审计摘要，说明清理时间范围和数量。

如果 MVP 交付压力较大，第一版可只实现保留天数字段和文档说明，清理任务放到下一阶段。

## 12. 与日志中心的边界

操作审计和日志中心并列，但事实源不同。

操作审计：

- 用户发起的平台管理动作。
- 关注 actor、client、object、result、change。
- 面向追溯、合规、售后确认。

日志中心：

- 系统运行日志、服务日志、Agent 日志、错误日志。
- 关注 source、severity、message、payload。
- 面向排障和运行分析。

二者通过 `request_id` 关联。审计详情页可以展示请求 ID，后续可增加“跳转日志中心按 request_id 搜索”。

## 13. 验收标准

### 13.1 功能验收

- 用户登录成功、登录失败、登出均生成审计记录。
- 用户创建、编辑、禁用、删除均生成审计记录。
- 角色创建、编辑权限、删除均生成审计记录。
- 节点删除、隔离、恢复、标签修改均生成审计记录。
- 服务部署、启停、重启、删除均生成审计记录。
- 任务创建、取消、重试均生成审计记录。
- 队列、额度、调度策略、算力池变更均生成审计记录。
- 平台配置变更生成审计记录。
- Agent 心跳和资源采集不会生成操作审计记录。

### 13.2 查询验收

- 可按时间范围筛选。
- 可按用户筛选。
- 可按访问客户端筛选。
- 可按模块、动作、结果筛选。
- 可按对象名称或请求 ID 关键词搜索。

### 13.3 导出验收

- 当前筛选条件可导出 CSV。
- 导出结果与列表筛选一致。
- 导出不包含密码、token、密钥、cookie、Authorization 等敏感值。
- 超出最大导出行数时返回明确错误。

### 13.4 安全验收

- 无审计权限的用户无法访问列表、详情和导出接口。
- 只有拥有 `audit:export` 的用户可以导出。
- 审计记录页面不提供删除入口。
- 变更摘要和 metadata 均经过脱敏。

## 14. 实施顺序建议

1. 新增审计 schema、查询和领域模型。
2. 新增请求上下文提取和访问客户端识别。
3. 新增审计 Recorder 与脱敏 helper。
4. 接入认证、用户、角色模块审计。
5. 接入节点、服务、任务、队列、额度、调度策略、平台配置审计。
6. 新增审计 API、权限点和路由。
7. 新增前端操作审计页面和菜单。
8. 新增 CSV 导出。
9. 更新 API 文档、权限文档和验收清单。

## 15. 风险与取舍

- 接入点多，容易漏记。需要用测试和静态检查保护关键模块。
- 变更摘要如果记录过多会有敏感信息风险，因此第一版优先白名单字段。
- 审计写入失败是否阻断业务需要产品和交付共同确认。推荐第一版先阻断关键管理操作。
- CSV 导出可能带来大量数据压力，第一版必须限制最大行数。
- 后续如果客户提出更强合规要求，再升级为外部日志归档、签名链或不可篡改存储。
