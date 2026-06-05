# WorkstationCFN JWT + Refresh Token 与用户角色权限体系设计

日期：2026-05-24

状态：待评审

## 1. 背景

WorkstationCFN 当前控制台认证方式为服务端持久化 session token。前端将 token 放入 `Authorization: Bearer <token>` 请求头，后端按 token 哈希查询 `sessions` 表完成鉴权。当前用户模型仅包含简单 `role` 字符串，系统实际仍处于单管理员模式。

随着平台从单管理员演示形态走向可交付的私有化控制台，现有认证与权限模型已经不足以支撑以下场景：

- 管理员手动创建多名控制台用户。
- 根据售后、交付、运维等职责授予不同权限。
- 角色可扩展为预置角色和自定义角色。
- 登录态可刷新、可吊销、可强制下线。
- 角色权限变更后，已登录用户权限需要快速生效。

本设计定义控制台认证与权限体系升级方案：将控制台改造为 `JWT access token + refresh token` 模式，引入用户、角色、权限点和权限校验机制，同时保持 Agent 接口认证链路不变。

## 2. 目标

本次改造目标如下：

1. 控制台登录改为 `JWT + refresh token`。
2. 支持 access token 自动刷新、当前会话登出、全部会话失效。
3. 支持管理员创建、编辑、禁用用户并分配角色。
4. 支持系统预置角色和管理员创建自定义角色。
5. 权限粒度采用“模块 + 关键动作级”模型。
6. 权限变更、用户禁用、密码重置后，旧登录态能快速失效。
7. 保持节点 Agent 注册、心跳、指标上报的 token 机制独立，不引入 JWT。

## 3. 非目标

本次改造明确不做以下内容：

- 多租户、组织、部门、项目空间。
- 复杂企业 IAM、审批流、SSO、LDAP、OIDC 对接。
- MFA、密码找回、自助注册、邀请链接。
- 每用户多角色绑定。
- 任意 API 级逐条授权。
- Agent 鉴权体系改造为 JWT。
- 审计日志中心、登录设备管理页、权限导入导出。

## 4. 已确认的关键决策

### 4.1 认证方案

- 采用 `JWT access token + opaque refresh token`。
- access token 为短时 JWT。
- refresh token 为随机字符串，仅用于刷新 access token。
- refresh token 哈希后落库，支持轮换和吊销。

### 4.2 权限模型

- 用户只绑定一个角色。
- 系统内置 `admin / operator / viewer` 三个预置角色。
- 支持创建自定义角色。
- 权限粒度采用“模块 + 关键动作级”。

### 4.3 鉴权策略

- access token 内包含用户、角色、权限快照。
- 后端不只校验 JWT 签名，还要校验用户、会话、角色版本状态。
- 用户变更依赖 `user token version` 失效旧 token。
- 角色权限变更依赖 `role permission version` 失效旧 token。

### 4.4 数据与时间格式

- 数据库时间字段继续采用 Unix 毫秒 `INTEGER`。
- 维持现有 Go + SQLite + sqlc + goose 路线。

## 5. 总体方案

控制台认证升级为双 token 结构：

1. 登录成功后，后端返回短期 access token。
2. 后端同时下发 refresh token，并在数据库建立 refresh session。
3. 前端携带 access token 调用受保护 API。
4. access token 过期后，前端调用刷新接口换取新的 access token。
5. 后端在处理业务请求时，除了校验 JWT 签名和过期时间外，还校验：
   - 会话未吊销。
   - 用户状态为启用。
   - 用户 token 版本未变化。
   - 角色权限版本未变化。
6. 业务接口再根据权限码做细粒度访问控制。

整体上，access token 负责高频 API 访问，refresh token 负责续期与会话可控性；角色和权限体系为前后端提供统一授权依据。

## 6. 认证设计

### 6.1 Access Token

access token 采用 JWT，建议配置如下：

- 签名算法：`HS256`
- 类型：`typ=access`
- 有效期：15 分钟

JWT claim 建议包含：

- `sub`：用户 ID
- `sid`：会话 ID
- `role_id`
- `role_code`
- `perms`：权限码列表
- `uv`：用户 token version
- `rv`：角色 permission version
- `iat`
- `exp`
- `typ`

设计原则：

- JWT 是控制台访问令牌，不落库。
- JWT 中包含权限快照，便于前端和后端快速判断。
- JWT 不是唯一真实性依据，后端仍需结合数据库状态做二次校验。

### 6.2 Refresh Token

refresh token 采用随机 opaque token，不采用 JWT。

配置建议：

- 有效期：7 天
- 存储方式：明文只在首次签发时返回给客户端；数据库仅存 `hash(refresh_token)`
- 使用策略：每次刷新执行 rotation，旧 refresh token 立即失效

refresh token 的职责：

- 换取新 access token
- 表示当前可撤销会话
- 支持登出当前设备、登出全部设备、管理员强制下线

### 6.3 Token 存放策略

- access token：前端内存持有
- refresh token：通过 HttpOnly Cookie 下发

Cookie 建议：

- `HttpOnly`
- `SameSite=Lax`
- `Path=/api/v1/auth`
- `Secure`：生产环境开启；本地非 HTTPS 开发环境允许关闭

前端页面刷新后不依赖 localStorage 恢复 access token，而是优先尝试 `POST /api/v1/auth/refresh` 获取新 access token。

### 6.4 登录、刷新、登出流程

#### 登录

1. 用户提交用户名和密码。
2. 后端校验密码。
3. 创建 refresh session。
4. 生成 access JWT。
5. 返回 `user + access_token + expires_in`，并下发 refresh cookie。

#### 刷新

1. 前端调用 `/api/v1/auth/refresh`。
2. 后端从 cookie 取 refresh token。
3. 校验 session、用户状态、角色状态和版本号。
4. 轮换 refresh token。
5. 重新签发 access JWT。
6. 返回新的 `user + access_token + expires_in` 并写回 refresh cookie。

#### 登出

1. 前端调用 `/api/v1/auth/logout`。
2. 后端吊销当前 refresh session。
3. 后端清理 refresh cookie。
4. 前端清空内存中的 access token。

#### 登出全部设备

1. 当前用户自助调用 `/api/v1/auth/logout-all`，或管理员对目标用户执行“强制重新登录”。
2. 后端递增 `users.token_version`。
3. 后端吊销该用户所有 refresh session。
4. 所有旧 access token 因 `uv` 失配而快速失效。

### 6.5 认证配置项

建议新增以下控制面配置项：

- `WORKSTATION_JWT_SECRET`
  - JWT 签名密钥
  - 生产环境必填
- `WORKSTATION_JWT_ISSUER`
  - 默认值建议为 `workstation-cfn`
- `WORKSTATION_ACCESS_TOKEN_TTL`
  - 默认 `15m`
- `WORKSTATION_REFRESH_TOKEN_TTL`
  - 默认 `168h`
- `WORKSTATION_AUTH_COOKIE_SECURE`
  - 生产环境建议为 `1`
- `WORKSTATION_AUTH_COOKIE_SAMESITE`
  - 默认 `Lax`

开发环境允许使用本地默认配置，但生产环境不得依赖自动生成或硬编码密钥。

## 7. 角色与权限模型

### 7.1 角色类型

角色分为两类：

- 预置角色：`admin / operator / viewer`
- 自定义角色：管理员手动创建

字段语义：

- `is_builtin=true`：预置角色
- `is_builtin=false`：自定义角色

预置角色允许查看，不允许直接修改权限内容；若要调整预置角色能力，管理员应复制为自定义角色后修改。
预置角色也不允许删除或禁用。

### 7.2 单用户单角色

- 一个用户只绑定一个角色。
- 不支持多角色并集。
- 不支持角色叠加和附加权限。

该决策可降低认知和实现复杂度，符合当前 MVP 的交付定位。

### 7.3 权限点目录

权限采用固定权限码，按“模块 + 关键动作”组织。

#### 总览

- `dashboard:view`

#### 节点

- `nodes:view`
- `nodes:join`
- `nodes:labels:update`
- `nodes:delete`

#### 服务

- `services:view`
- `services:deploy`
- `services:action`
- `services:delete`
- `services:logs:view`

#### 任务

- `tasks:view`

#### 用户

- `users:view`
- `users:create`
- `users:update`
- `users:disable`
- `users:reset_password`

其中 `users:disable` 同时覆盖以下安全控制动作：

- 启用/禁用用户
- 管理员强制目标用户全部重新登录

#### 角色

- `roles:view`
- `roles:create`
- `roles:update`
- `roles:delete`

### 7.4 预置角色默认权限

#### admin

拥有全部权限。

#### operator

- `dashboard:view`
- `nodes:view`
- `nodes:join`
- `nodes:labels:update`
- `services:view`
- `services:deploy`
- `services:action`
- `services:logs:view`
- `tasks:view`

#### viewer

- `dashboard:view`
- `nodes:view`
- `services:view`
- `services:logs:view`
- `tasks:view`

### 7.5 自定义角色规则

- 可从空白创建。
- 可从任意已有角色克隆创建。
- 仅能勾选系统已定义权限码。
- 禁止创建“隐藏权限”或自由文本权限。
- 可禁用自定义角色。
- 被用户引用的角色不允许直接硬删除；需先解除引用或转移用户。
- 预置角色如需调整，只能通过“克隆后编辑”为自定义角色的方式完成。

## 8. 用户管理模型

### 8.1 用户字段

用户模型建议包含：

- `id`
- `username`
- `display_name`
- `password_hash`
- `role_id`
- `status`：`active / disabled`
- `token_version`
- `password_changed_at`
- `last_login_at`
- `created_at`
- `updated_at`

### 8.2 用户管理功能

第一版支持：

- 用户列表
- 创建用户
- 编辑显示名和角色
- 启用/禁用用户
- 重置密码
- 强制该用户全部重新登录

第一版不支持：

- 用户自助注册
- 用户自助修改密码页
- 密码找回
- MFA
- 用户组

### 8.3 关键约束

- 不能删除最后一个可用管理员。
- 不能禁用最后一个可用管理员。
- 不能把最后一个可用管理员切换为非管理员角色。
- 被禁用用户不能登录，也不能刷新 token。
- 重置密码会递增 `token_version` 并吊销全部 session。

## 9. 数据模型设计

### 9.1 users

在现有 `users` 表基础上进行升级：

- 保留：
  - `id`
  - `username`
  - `password_hash`
  - `last_login_at`
  - `created_at`
  - `updated_at`
- 新增：
  - `display_name`
  - `role_id`
  - `status`
  - `token_version`
  - `password_changed_at`
- 废弃：
  - `role` 直接字符串字段

### 9.2 roles

新增 `roles` 表，建议字段：

- `id`
- `code`
- `name`
- `description`
- `is_builtin`
- `status`
- `permission_version`
- `created_at`
- `updated_at`

### 9.3 role_permissions

新增 `role_permissions` 表，建议字段：

- `id`
- `role_id`
- `permission_code`
- `created_at`

约束：

- `UNIQUE(role_id, permission_code)`

### 9.4 sessions

现有 `sessions` 表升级为 refresh session 表，建议字段：

- `id`
- `user_id`
- `token_hash`
- `expires_at`
- `created_at`
- `last_used_at`
- `revoked_at`
- `user_agent`
- `ip_address`

说明：

- `token_hash` 对应 refresh token 哈希。
- access token 不落库。

### 9.5 版本字段语义

- `users.token_version`
  - 用户状态、角色、密码等变更时递增
  - 控制用户侧旧 access token 失效

- `roles.permission_version`
  - 角色权限发生变更时递增
  - 控制角色侧旧 access token 失效

## 10. 后端鉴权与权限校验

### 10.1 鉴权中间件

现有 `withAuth` 需要升级为以下逻辑：

1. 解析 `Authorization: Bearer <access_token>`。
2. 校验 JWT 签名、类型和过期时间。
3. 从 claim 读取 `sub / sid / role_id / perms / uv / rv`。
4. 查询 session、user、role 状态。
5. 校验：
   - session 未吊销
   - session 未过期
   - user 为 `active`
   - role 为 `active`
   - `user.token_version == uv`
   - `role.permission_version == rv`
6. 将当前用户、角色和权限上下文注入请求。

### 10.2 权限中间件

新增统一权限校验辅助函数，例如：

- `requirePermission("services:deploy")`
- `requirePermission("users:update")`

规则：

- 未登录、token 无效、token 过期返回 `401 UNAUTHORIZED`
- 已登录但无权限返回 `403 FORBIDDEN`

### 10.3 现有 API 权限映射

#### 认证

- `GET /api/v1/auth/me`：仅登录态
- `POST /api/v1/auth/logout`：仅登录态
- `POST /api/v1/auth/logout-all`：登录态；管理员可对指定用户执行，普通用户仅限自身

#### 总览

- `GET /api/v1/dashboard/overview` -> `dashboard:view`

#### 节点

- `GET /api/v1/nodes` -> `nodes:view`
- `GET /api/v1/nodes/:id` -> `nodes:view`
- `POST /api/v1/nodes/join-token` -> `nodes:join`
- `PATCH /api/v1/nodes/:id/labels` -> `nodes:labels:update`
- `DELETE /api/v1/nodes/:id` -> `nodes:delete`

#### 服务

- `GET /api/v1/services` -> `services:view`
- `GET /api/v1/services/:id` -> `services:view`
- `POST /api/v1/services/deploy/validate` -> `services:deploy`
- `POST /api/v1/services` -> `services:deploy`
- `POST /api/v1/services/:id/start` -> `services:action`
- `POST /api/v1/services/:id/stop` -> `services:action`
- `POST /api/v1/services/:id/restart` -> `services:action`
- `DELETE /api/v1/services/:id` -> `services:delete`
- `GET /api/v1/services/:id/logs` -> `services:logs:view`

#### 任务

- `GET /api/v1/tasks` -> `tasks:view`
- `GET /api/v1/tasks/:id` -> `tasks:view`

#### 用户

- `GET /api/v1/users` -> `users:view`
- `POST /api/v1/users` -> `users:create`
- `GET /api/v1/users/:id` -> `users:view`
- `PATCH /api/v1/users/:id` -> `users:update`
- `POST /api/v1/users/:id/reset-password` -> `users:reset_password`
- `POST /api/v1/users/:id/disable` -> `users:disable`
- `POST /api/v1/users/:id/enable` -> `users:disable`
- `POST /api/v1/users/:id/logout-all` -> `users:disable`

#### 角色

- `GET /api/v1/roles` -> `roles:view`
- `POST /api/v1/roles` -> `roles:create`
- `GET /api/v1/roles/:id` -> `roles:view`
- `PATCH /api/v1/roles/:id` -> `roles:update`
- `DELETE /api/v1/roles/:id` -> `roles:delete`
- `POST /api/v1/roles/:id/clone` -> `roles:create`
- `GET /api/v1/permission-catalog` -> `roles:view`

### 10.4 Agent 接口边界

`/api/agent/v1/*` 接口不纳入本次 JWT 改造，继续沿用独立 opaque bearer token 认证机制。

原因：

- Agent 属于机器身份，不属于控制台用户身份。
- Agent 接入、心跳、指标上报链路应尽量稳定，避免与控制台认证改造耦合。

## 11. API 规格调整

### 11.1 认证接口

- `POST /api/v1/auth/bootstrap`
  - 首次初始化管理员
  - 返回 `user + access_token + expires_in`
  - 设置 refresh cookie

- `POST /api/v1/auth/login`
  - 用户登录
  - 返回 `user + access_token + expires_in`
  - 设置 refresh cookie

- `POST /api/v1/auth/refresh`
  - 使用 refresh cookie 刷新 access token
  - 返回 `user + access_token + expires_in`
  - 轮换 refresh cookie

- `POST /api/v1/auth/logout`
  - 登出当前会话
  - 清理 refresh cookie

- `POST /api/v1/auth/logout-all`
  - 登出全部会话

- `GET /api/v1/auth/me`
  - 返回当前用户、角色与权限快照

### 11.2 用户管理接口

- `GET /api/v1/users`
- `POST /api/v1/users`
- `GET /api/v1/users/:id`
- `PATCH /api/v1/users/:id`
- `POST /api/v1/users/:id/reset-password`
- `POST /api/v1/users/:id/disable`
- `POST /api/v1/users/:id/enable`
- `POST /api/v1/users/:id/logout-all`

### 11.3 角色管理接口

- `GET /api/v1/roles`
- `POST /api/v1/roles`
- `GET /api/v1/roles/:id`
- `PATCH /api/v1/roles/:id`
- `DELETE /api/v1/roles/:id`
- `POST /api/v1/roles/:id/clone`
- `GET /api/v1/permission-catalog`

`GET /api/v1/permission-catalog` 返回的权限目录建议至少包含：

- `module`
- `code`
- `name`
- `description`
- `dangerous`

前端基于该目录渲染角色权限矩阵，不在页面中硬编码权限树。

## 12. 前端改造范围

### 12.1 登录态管理

前端认证状态改造为：

- access token 仅保存在内存
- 页面启动时优先调用 `/api/v1/auth/refresh`
- access token 过期后，接口层自动尝试一次 refresh
- refresh 失败后清空本地用户态并跳转登录页

约束：

- 不允许 refresh 失败后无限重试
- 自动刷新仅尝试一次，失败即终止当前请求链

### 12.2 页面与入口

新增页面：

- `#/users`
- `#/roles`

改造页面：

- 登录页
- 顶部用户菜单
- 全局导航

### 12.3 用户管理页

用户管理页支持：

- 用户列表
- 按状态筛选
- 创建用户
- 编辑用户基本信息
- 修改用户角色
- 启用/禁用
- 重置密码
- 强制全部重新登录

### 12.4 角色管理页

角色管理页支持：

- 查看预置角色和自定义角色
- 创建自定义角色
- 克隆已有角色
- 编辑自定义角色权限
- 删除未被使用的自定义角色

### 12.5 权限驱动 UI

前端做两层控制：

1. 可见性控制
   - 无权限不显示菜单、按钮和危险操作入口
2. 接口失败兜底
   - 若后端返回 `403`，统一提示“当前账号无此操作权限”

前端不是最终权限裁决者，后端权限校验为准。

## 13. 数据迁移策略

### 13.1 基本策略

采用一次性迁移，不长期兼容旧 session 模型。

迁移步骤：

1. 新增 `roles` 和 `role_permissions`
2. 升级 `users`
3. 升级 `sessions`
4. 初始化预置角色和默认权限
5. 将现有用户映射到 `admin`
6. 发布后强制全部用户重新登录

### 13.2 兼容性说明

- 旧 access/session 登录态不保留兼容
- 发布后重新登录是可接受行为
- 旧 Agent token 与节点注册链路不受影响

### 13.3 数据约束

- 现有 `users.role` 迁移至 `users.role_id`
- 迁移脚本需确保至少存在一个有效 `admin`
- 迁移期间若用户表为空，仍保留 bootstrap 初始化能力

## 14. 风险与控制

### 14.1 刷新死循环

风险：

- access token 过期后，前端可能因 refresh 失败陷入无限重试。

控制：

- refresh 自动重试仅允许一次。
- 失败后立即清理用户态并跳转登录。

### 14.2 权限变更不同步

风险：

- JWT 内权限快照与数据库角色权限不一致。

控制：

- 通过 `uv` 和 `rv` 强制校验版本。
- 用户、角色变更后递增版本号。

### 14.3 最后一个管理员误操作

风险：

- 删除、禁用或降权最后一个管理员导致系统失管。

控制：

- 后端硬性阻止相关操作。
- 前端仅做辅助提示，不承担最终约束。

### 14.4 Refresh Token 泄露

风险：

- refresh token 被窃取后可持续换取 access token。

控制：

- 使用 HttpOnly Cookie。
- 数据库存 hash。
- 刷新时执行 rotation。
- 支持单会话与全会话吊销。

### 14.5 前后端权限不一致

风险：

- 前端隐藏与后端权限判断不一致，造成体验混乱。

控制：

- `GET /api/v1/auth/me` 返回完整角色与权限快照。
- 前端统一依赖权限码。
- 后端作为最终裁决者。

## 15. 实施顺序

建议按以下顺序实施：

1. 数据库迁移与预置角色权限 seed
2. JWT 签发、refresh token 存储与刷新接口
3. 登录态鉴权中间件升级
4. 权限中间件与现有业务 API 权限接入
5. 用户管理 API
6. 角色管理 API
7. 前端登录态改造
8. 前端用户/角色管理页面
9. 集成回归测试与验收

## 16. 测试重点

必须覆盖以下场景：

- 登录成功
- access token 过期后 refresh 成功
- refresh token 失效后跳转登录
- 当前会话登出
- 全部会话登出
- 禁用用户后旧 token 失效
- 修改角色权限后旧 token 失效
- `admin / operator / viewer` 权限边界正确
- 自定义角色权限生效正确
- 无法删除、禁用或降权最后一个管理员
- 无法删除仍被用户引用的角色
- Agent 注册、心跳、指标链路不受影响

## 17. 验收标准

当以下条件全部满足时，本设计可进入实现计划：

1. 控制台认证已切换为 `JWT + refresh token`
2. access token 支持自动刷新
3. 管理员可创建用户并分配角色
4. 管理员可创建自定义角色并配置权限
5. 不同角色访问相同页面和接口时，行为符合权限预期
6. 用户禁用、密码重置、角色权限变更后，旧登录态快速失效
7. Agent API 认证链路无回归

## 18. 方案对比结论

本次最终采用的方案是：

- access token 使用 JWT
- refresh token 使用随机 opaque token
- 用户单角色绑定
- 权限模型采用“模块 + 关键动作级”
- 内置角色 + 自定义角色并存

未采用的方案包括：

- 纯 JWT、无 refresh 持久化状态方案
- 每请求实时查库、不在 JWT 中携带权限快照方案
- 多角色并集授权方案
- 完整细粒度企业 RBAC/IAM 方案

选择当前方案的原因是：它能在不显著推高系统复杂度的前提下，满足 WorkstationCFN 作为轻量私有化 AI 部署与纳管平台的交付需求。
