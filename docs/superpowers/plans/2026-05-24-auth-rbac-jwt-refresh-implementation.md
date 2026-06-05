# JWT + Refresh Token 与用户/角色权限体系 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将当前控制台从单一 opaque session token 登录升级为 JWT access token + refresh token，并补齐用户、角色、权限管理能力与前端管理界面，同时保持 Agent 鉴权链路不变。

**Architecture:** 后端继续沿用 Go + SQLite + sqlc 的单体控制面，在现有 `cmd/workstation-server` 里拆出认证、权限和用户/角色管理模块；数据库通过新增迁移引入 `roles`、`role_permissions` 与 refresh session 语义，并把 `users.role` 升级为 `users.role_id`。前端继续使用 React + Ant Design，在现有 hash 路由壳子上增加基于权限快照的会话恢复、菜单控制、用户页和角色页。

**Tech Stack:** Go 1.25, net/http, SQLite, sqlc, goose-compatible SQL migrations, React 19, TypeScript, Ant Design, Zustand, TanStack Query, browser HttpOnly cookie + in-memory access token.

---

## Scope Note

本计划覆盖三个强耦合子系统：

1. 数据模型与 SQL 查询层
2. 后端认证 / RBAC / 用户角色接口
3. 前端登录态与用户角色管理界面

这三部分共享同一套数据结构和 API 约定，拆成独立计划会导致中间状态不可运行，因此在一个计划内闭环交付。

## File Structure

### New files

- `migrations/0002_auth_rbac_jwt_refresh.sql`
  - 新增 `roles`、`role_permissions`
  - 把 `sessions` 升级为 refresh session 语义
  - 升级 `users` 为 `role_id/status/token_version/password_changed_at/display_name`
- `internal/db/queries/rbac.sql`
  - 角色、权限、用户管理相关 SQL
- `cmd/workstation-server/auth_tokens.go`
  - access token 签发、解析、版本校验、refresh token hash/rotation
- `cmd/workstation-server/auth_cookie.go`
  - refresh cookie 写入、清理、SameSite/Secure 处理
- `cmd/workstation-server/permissions.go`
  - 权限目录、权限校验、路由保护辅助函数
- `cmd/workstation-server/users_handlers.go`
  - 用户列表、创建、编辑、禁用/启用、重置密码、logout-all
- `cmd/workstation-server/roles_handlers.go`
  - 角色列表、创建、克隆、编辑、删除、权限目录
- `cmd/workstation-server/auth_rbac_test.go`
  - 迁移、登录/刷新、权限校验测试
- `cmd/workstation-server/users_roles_test.go`
  - 用户与角色管理接口测试
- `frontend/src/pages/UsersPage.tsx`
  - 用户列表与用户操作页
- `frontend/src/pages/RolesPage.tsx`
  - 角色列表、角色编辑和权限配置页
- `frontend/src/utils/permissions.ts`
  - 前端权限判断与预置角色展示辅助

### Modified files

- `cmd/workstation-server/main.go`
  - 读取 JWT / refresh cookie 相关配置
- `cmd/workstation-server/server.go`
  - 注册新路由，替换旧登录态校验链路，扩展 `apiUser`
- `cmd/workstation-server/store.go`
  - 支持按顺序执行多份迁移文件，初始化内置角色
- `cmd/workstation-server/main_test.go`
  - 替换旧 session token 断言，适配新 auth 响应结构
- `internal/db/queries/auth.sql`
  - 登录、refresh session、用户读取 SQL 升级
- `internal/db/models.go`
  - sqlc 生成，新增 role/session 相关模型
- `internal/db/auth.sql.go`
  - sqlc 生成，升级认证查询
- `internal/db/rbac.sql.go`
  - sqlc 生成，新增角色/权限/用户查询
- `internal/db/querier.go`
  - sqlc 生成，暴露新查询接口
- `frontend/src/api/client.ts`
  - access token 内存化、refresh 调用、users/roles API
- `frontend/src/store/auth.ts`
  - 去掉 localStorage token，改为内存 access token + refresh 恢复
- `frontend/src/App.tsx`
  - 启动时 refresh、403/401 收敛、菜单与路由按权限显示
- `frontend/src/pages/AuthPage.tsx`
  - 接入新 auth 响应结构
- `frontend/src/types.ts`
  - 新增用户、角色、权限、auth response 类型
- `frontend/frontend-architecture.test.cjs`
  - 覆盖新页面、新接口、新权限前端约束
- `README.md`
  - 更新登录方式、默认管理员初始化和新增用户角色页面说明
- `docs/api/mvp-data-model-and-api-spec.md`
  - 同步最终数据模型与 API 契约
- `docs/product/mvp-acceptance-checklist-and-gap-plan.md`
  - 增加认证/RBAC 验收项

### Existing files referenced during execution

- `migrations/0001_init_schema.sql`
- `sqlc.yaml`
- `package.json`
- `frontend/package.json`
- `docs/superpowers/specs/2026-05-24-auth-rbac-jwt-refresh-design.md`

## Implementation Notes

- 时间字段继续使用 Unix 毫秒 `INTEGER`，不要切换到 RFC3339 `TEXT`。
- `/api/agent/v1/*` 的 token 机制保持现状，不纳入 JWT 改造。
- 当前 `runMigration()` 只读取 `0001_init_schema.sql`；实现 `0002` 之前必须先把运行时迁移机制升级为“按文件顺序执行全部 Up migration”。
- 预置角色 `admin / operator / viewer` 不允许编辑、禁用、删除；如需调整能力，只允许克隆后生成自定义角色。
- 当前目录不是 Git 仓库，下面每个任务里的 `git add / git commit` 仅在后续进入 Git worktree 后执行。
- 执行阶段请使用 `@superpowers:subagent-driven-development` 或 `@superpowers:executing-plans`，不要跳过测试步骤直接堆实现。

## Permission Matrix Baseline

- `dashboard:view`
- `nodes:view`
- `nodes:join`
- `nodes:labels:update`
- `nodes:delete`
- `services:view`
- `services:deploy`
- `services:action`
- `services:delete`
- `services:logs:view`
- `tasks:view`
- `users:view`
- `users:create`
- `users:update`
- `users:disable`
- `users:reset_password`
- `roles:view`
- `roles:create`
- `roles:update`
- `roles:delete`

## Built-In Role Defaults

### `admin`

- 拥有全部权限

### `operator`

- `dashboard:view`
- `nodes:view`
- `nodes:join`
- `nodes:labels:update`
- `services:view`
- `services:deploy`
- `services:action`
- `services:logs:view`
- `tasks:view`

### `viewer`

- `dashboard:view`
- `nodes:view`
- `services:view`
- `services:logs:view`
- `tasks:view`

## API Shape Baseline

- `POST /api/v1/auth/bootstrap`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `POST /api/v1/auth/logout-all`
- `GET /api/v1/auth/me`
- `GET /api/v1/users`
- `POST /api/v1/users`
- `GET /api/v1/users/:id`
- `PATCH /api/v1/users/:id`
- `POST /api/v1/users/:id/reset-password`
- `POST /api/v1/users/:id/disable`
- `POST /api/v1/users/:id/enable`
- `POST /api/v1/users/:id/logout-all`
- `GET /api/v1/roles`
- `POST /api/v1/roles`
- `GET /api/v1/roles/:id`
- `PATCH /api/v1/roles/:id`
- `DELETE /api/v1/roles/:id`
- `POST /api/v1/roles/:id/clone`
- `GET /api/v1/permission-catalog`

### Task 1: Upgrade Runtime Migration Execution and Add RBAC/Auth Schema

**Files:**
- Create: `migrations/0002_auth_rbac_jwt_refresh.sql`
- Create: `cmd/workstation-server/auth_rbac_test.go`
- Modify: `cmd/workstation-server/store.go`
- Test: `cmd/workstation-server/auth_rbac_test.go`

- [ ] **Step 1: 写迁移失败测试**

在 `cmd/workstation-server/auth_rbac_test.go` 新增一个测试，例如 `TestNewAppAppliesAuthRbacSchemaMigrations`，至少断言：

- fresh database 初始化后存在 `roles` 表和 `role_permissions` 表
- `users` 表具备 `role_id`、`status`、`token_version`、`password_changed_at`、`display_name`
- `sessions` 表具备 `last_used_at`、`user_agent`、`ip_address`

- [ ] **Step 2: 跑测试确认当前实现失败**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestNewAppAppliesAuthRbacSchemaMigrations -v
```

Expected: FAIL，原因是当前运行时只执行 `0001_init_schema.sql`，新表/新字段不存在。

- [ ] **Step 3: 以最小实现升级迁移执行器并新增 `0002`**

实现要点：

- `store.go` 中把 `runMigration()` 改为按文件名顺序加载 `migrations/*.sql`
- 仅执行每个文件的 Up 段，继续忽略 `-- +goose` 注释本身
- `0002_auth_rbac_jwt_refresh.sql` 完成：
  - 新建 `roles`
  - 新建 `role_permissions`
  - 升级 `users`
  - 升级 `sessions`
  - 把旧 `users.role` 数据迁移到新 `role_id`
  - 为必要字段与关联关系补充索引

- [ ] **Step 4: 重跑测试确认通过**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestNewAppAppliesAuthRbacSchemaMigrations -v
```

Expected: PASS

- [ ] **Step 5: 做一次迁移冒烟验证**

Run:

```powershell
D:\AppGallery\Software\go\bin\goose.exe -dir migrations sqlite3 .cache\goose-smoke-auth-rbac.db up
```

Expected: 输出 `OK` 或等价成功信息，数据库成功升级到 `0002`。

- [ ] **Step 6: Commit**

```bash
git add migrations/0002_auth_rbac_jwt_refresh.sql cmd/workstation-server/auth_rbac_test.go cmd/workstation-server/store.go
git commit -m "feat: add auth rbac schema migration"
```

### Task 2: Add sqlc Query Surface and Seed Built-In Roles

**Files:**
- Create: `internal/db/queries/rbac.sql`
- Modify: `internal/db/queries/auth.sql`
- Modify: `cmd/workstation-server/store.go`
- Modify: `sqlc.yaml`
- Modify: `internal/db/auth.sql.go` (generated)
- Create: `internal/db/rbac.sql.go` (generated)
- Modify: `internal/db/models.go` (generated)
- Modify: `internal/db/querier.go` (generated)
- Test: `cmd/workstation-server/auth_rbac_test.go`

- [ ] **Step 1: 写内置角色种子失败测试**

在 `cmd/workstation-server/auth_rbac_test.go` 新增 `TestBuiltinRolesSeededOnStartup`，断言：

- `newApp()` 后数据库里存在 `admin`、`operator`、`viewer`
- `is_builtin=true`
- `admin` 至少拥有全部权限条目

- [ ] **Step 2: 跑测试确认失败**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestBuiltinRolesSeededOnStartup -v
```

Expected: FAIL，因为当前没有 `roles` 查询、没有种子逻辑。

- [ ] **Step 3: 补 SQL 查询和种子逻辑**

实现要点：

- `internal/db/queries/auth.sql` 增加 refresh session 相关查询
- `internal/db/queries/rbac.sql` 增加：
  - 角色列表/详情
  - 角色权限读取/写入
  - 用户列表/详情
  - 用户按 `role_id` 创建与更新
  - session 按 user 查询与批量吊销
- `store.go` 增加 `seedBuiltinRoles()`：
  - 插入三类内置角色
  - 按本计划 `Built-In Role Defaults` 写入默认权限矩阵
  - 幂等执行
- `sqlc.yaml` 补充 `migrations/0002_auth_rbac_jwt_refresh.sql`，或改为能覆盖 `0001 + 0002` 的 schema 列表
- 使用 `npm run sqlc:generate` 更新生成代码，不手工改 generated 文件

- [ ] **Step 4: 重新生成 sqlc 代码**

Run:

```powershell
npm run sqlc:generate
```

Expected: 成功生成 `internal/db/rbac.sql.go`，且无 schema / query 错误。

- [ ] **Step 5: 重跑种子测试确认通过**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestBuiltinRolesSeededOnStartup -v
```

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/db/queries/auth.sql internal/db/queries/rbac.sql internal/db/auth.sql.go internal/db/rbac.sql.go internal/db/models.go internal/db/querier.go cmd/workstation-server/store.go sqlc.yaml
git commit -m "feat: add rbac query layer and builtin role seed"
```

### Task 3: Replace Opaque Login with JWT Access + Refresh Token Flow

**Files:**
- Create: `cmd/workstation-server/auth_tokens.go`
- Create: `cmd/workstation-server/auth_cookie.go`
- Modify: `cmd/workstation-server/main.go`
- Modify: `cmd/workstation-server/server.go`
- Modify: `cmd/workstation-server/main_test.go`
- Modify: `cmd/workstation-server/auth_rbac_test.go`
- Test: `cmd/workstation-server/auth_rbac_test.go`

- [ ] **Step 1: 写新的 auth 流程失败测试**

在 `cmd/workstation-server/auth_rbac_test.go` 新增 `TestBootstrapLoginRefreshLogoutFlow`，覆盖：

- `POST /api/v1/auth/bootstrap` 返回 `user + access_token + expires_in`
- 响应头带 refresh cookie
- `GET /api/v1/auth/me` 可用 access token 访问
- `POST /api/v1/auth/refresh` 轮换 refresh cookie 并返回新的 access token
- `POST /api/v1/auth/logout` 后 refresh cookie 被清理
- 旧 refresh token 再调用 refresh 返回 401

- [ ] **Step 2: 跑测试确认失败**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestBootstrapLoginRefreshLogoutFlow -v
```

Expected: FAIL，因为当前仍返回旧 `token` 字段且没有 refresh 接口和 cookie。

- [ ] **Step 3: 以最小实现完成 JWT + refresh 链路**

实现要点：

- 新增 auth 配置读取：
  - `WORKSTATION_JWT_SECRET`
  - `WORKSTATION_JWT_ISSUER`
  - `WORKSTATION_ACCESS_TOKEN_TTL`
  - `WORKSTATION_REFRESH_TOKEN_TTL`
  - `WORKSTATION_AUTH_COOKIE_SECURE`
  - `WORKSTATION_AUTH_COOKIE_SAMESITE`
- access token 使用 HS256，claim 至少包含：
  - `sub`
  - `sid`
  - `role_id`
  - `role_code`
  - `perms`
  - `uv`
  - `rv`
  - `iat`
  - `exp`
  - `typ=access`
- refresh token：
  - 仅明文下发一次
  - 数据库存 hash
  - refresh 时执行 rotation
- 重写：
  - `handleBootstrap`
  - `handleLogin`
  - `handleLogout`
  - `handleMe`
  - 新增 `handleRefresh`
  - 新增 `handleLogoutAll`

- [ ] **Step 4: 重跑目标测试确认通过**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestBootstrapLoginRefreshLogoutFlow -v
```

Expected: PASS

- [ ] **Step 5: 跑旧 auth 主测试并修正响应结构**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run TestGoControlPlaneAuthTemplatesAndEmptyState -v
```

Expected: 先 FAIL，再在更新 `main_test.go` 断言后变为 PASS。

- [ ] **Step 6: Commit**

```bash
git add cmd/workstation-server/auth_tokens.go cmd/workstation-server/auth_cookie.go cmd/workstation-server/main.go cmd/workstation-server/server.go cmd/workstation-server/main_test.go cmd/workstation-server/auth_rbac_test.go
git commit -m "feat: add jwt access and refresh token auth flow"
```

### Task 4: Add Permission Snapshot Validation and Route Guards

**Files:**
- Create: `cmd/workstation-server/permissions.go`
- Modify: `cmd/workstation-server/server.go`
- Modify: `cmd/workstation-server/auth_tokens.go`
- Modify: `cmd/workstation-server/auth_rbac_test.go`
- Test: `cmd/workstation-server/auth_rbac_test.go`

- [ ] **Step 1: 写权限与版本失效失败测试**

在 `cmd/workstation-server/auth_rbac_test.go` 新增两个测试：

- `TestViewerCannotJoinDeleteOrDeploy`
- `TestAccessTokenRejectedAfterUserOrRoleVersionChanges`

至少断言：

- viewer 能看 dashboard / nodes / services，但不能 join node、delete node、deploy service
- role 权限版本或 user token 版本变化后，旧 access token 被拒绝

- [ ] **Step 2: 跑测试确认失败**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestViewerCannotJoinDeleteOrDeploy|TestAccessTokenRejectedAfterUserOrRoleVersionChanges" -v
```

Expected: FAIL，因为当前 `withAuth` 只做 session hash 查库，没有权限矩阵和版本校验。

- [ ] **Step 3: 实现权限目录、鉴权上下文与路由保护**

实现要点：

- `permissions.go` 中固化权限目录
- `withAuth` 改为：
  - 验签 JWT
  - 读取 refresh session / user / role 当前状态
  - 校验 `uv` 与 `rv`
  - 构建带权限集合的 `apiUser`
- 引入 `withPermission(permissionCode, handler)` 或等价封装
- 为现有控制台路由补权限：
  - dashboard / nodes / services / tasks
  - delete / labels / deploy / action / logs
- 保持 `/api/agent/v1/*` 不走这套逻辑

- [ ] **Step 4: 重跑权限测试确认通过**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestViewerCannotJoinDeleteOrDeploy|TestAccessTokenRejectedAfterUserOrRoleVersionChanges" -v
```

Expected: PASS

- [ ] **Step 5: 跑控制面回归测试**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestGoControlPlaneAgentNodeAndServiceLifecycle|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType" -v
```

Expected: PASS，证明权限改造未破坏已有 P0/P1 核心链路。

- [ ] **Step 6: Commit**

```bash
git add cmd/workstation-server/permissions.go cmd/workstation-server/server.go cmd/workstation-server/auth_tokens.go cmd/workstation-server/auth_rbac_test.go
git commit -m "feat: enforce permission snapshot and route guards"
```

### Task 5: Implement User Management APIs and Admin Safety Guards

**Files:**
- Create: `cmd/workstation-server/users_handlers.go`
- Modify: `cmd/workstation-server/server.go`
- Modify: `cmd/workstation-server/users_roles_test.go`
- Test: `cmd/workstation-server/users_roles_test.go`

- [ ] **Step 1: 写用户管理失败测试**

在 `cmd/workstation-server/users_roles_test.go` 新增测试，至少覆盖：

- `TestAdminCanCreateAndUpdateUser`
- `TestDisableResetPasswordAndLogoutAllInvalidateUserSessions`
- `TestCannotDisableOrDemoteLastActiveAdmin`

- [ ] **Step 2: 跑测试确认失败**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestAdminCanCreateAndUpdateUser|TestDisableResetPasswordAndLogoutAllInvalidateUserSessions|TestCannotDisableOrDemoteLastActiveAdmin" -v
```

Expected: FAIL，因为 `/api/v1/users*` 尚未实现。

- [ ] **Step 3: 以最小实现完成用户管理**

实现要点：

- 路由：
  - `GET /api/v1/users`
  - `POST /api/v1/users`
  - `GET /api/v1/users/:id`
  - `PATCH /api/v1/users/:id`
  - `POST /api/v1/users/:id/reset-password`
  - `POST /api/v1/users/:id/disable`
  - `POST /api/v1/users/:id/enable`
  - `POST /api/v1/users/:id/logout-all`
- 约束：
  - 用户必须绑定一个 role
  - 禁用用户后 refresh 与 access 都失效
  - reset password 递增 `token_version` 并吊销 refresh session
  - 不允许把最后一个可用 admin 禁用、改成非 admin、或从 `admin` 角色移走

- [ ] **Step 4: 重跑用户测试确认通过**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestAdminCanCreateAndUpdateUser|TestDisableResetPasswordAndLogoutAllInvalidateUserSessions|TestCannotDisableOrDemoteLastActiveAdmin" -v
```

Expected: PASS

- [ ] **Step 5: 跑一次 auth + user 联合回归**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestBootstrapLoginRefreshLogoutFlow|TestAdminCanCreateAndUpdateUser" -v
```

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add cmd/workstation-server/users_handlers.go cmd/workstation-server/server.go cmd/workstation-server/users_roles_test.go
git commit -m "feat: add user management apis"
```

### Task 6: Implement Role APIs, Clone Flow, and Permission Catalog

**Files:**
- Create: `cmd/workstation-server/roles_handlers.go`
- Modify: `cmd/workstation-server/server.go`
- Modify: `cmd/workstation-server/users_roles_test.go`
- Test: `cmd/workstation-server/users_roles_test.go`

- [ ] **Step 1: 写角色管理失败测试**

在 `cmd/workstation-server/users_roles_test.go` 新增：

- `TestPermissionCatalogAndBuiltinRolesVisible`
- `TestCustomRoleCanBeCreatedClonedAndUpdated`
- `TestDisabledCustomRoleBlocksLoginAndRefresh`
- `TestBuiltinRoleCannotBeEditedOrDeleted`
- `TestRoleInUseCannotBeDeleted`

- [ ] **Step 2: 跑测试确认失败**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestPermissionCatalogAndBuiltinRolesVisible|TestCustomRoleCanBeCreatedClonedAndUpdated|TestBuiltinRoleCannotBeEditedOrDeleted|TestRoleInUseCannotBeDeleted" -v
```

Expected: FAIL，因为 `/api/v1/roles*` 与 `/api/v1/permission-catalog` 还不存在。

- [ ] **Step 3: 以最小实现补齐角色能力**

实现要点：

- 路由：
  - `GET /api/v1/roles`
  - `POST /api/v1/roles`
  - `GET /api/v1/roles/:id`
  - `PATCH /api/v1/roles/:id`
  - `DELETE /api/v1/roles/:id`
  - `POST /api/v1/roles/:id/clone`
  - `GET /api/v1/permission-catalog`
- 规则：
  - 内置角色只读
  - 自定义角色可禁用、可重新启用、可编辑权限
  - 被用户引用的角色不可删除
  - 权限只能从固定 catalog 中选
  - 更新角色权限时递增角色权限版本，触发旧 token 失效
  - 角色被禁用后：
    - 该角色用户新登录与 refresh 失败
    - 该角色对应旧 access token 因 `rv` / 角色状态校验失效

- [ ] **Step 4: 重跑角色测试确认通过**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestPermissionCatalogAndBuiltinRolesVisible|TestCustomRoleCanBeCreatedClonedAndUpdated|TestDisabledCustomRoleBlocksLoginAndRefresh|TestBuiltinRoleCannotBeEditedOrDeleted|TestRoleInUseCannotBeDeleted" -v
```

Expected: PASS

- [ ] **Step 5: 跑 users/roles 综合回归**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server -run "TestAdminCanCreateAndUpdateUser|TestCustomRoleCanBeCreatedClonedAndUpdated|TestAccessTokenRejectedAfterUserOrRoleVersionChanges" -v
```

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add cmd/workstation-server/roles_handlers.go cmd/workstation-server/server.go cmd/workstation-server/users_roles_test.go
git commit -m "feat: add role management apis"
```

### Task 7: Refactor Frontend Session Model to Access Token In Memory + Refresh Recovery

**Files:**
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/store/auth.ts`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/pages/AuthPage.tsx`
- Modify: `frontend/src/types.ts`
- Modify: `frontend/frontend-architecture.test.cjs`
- Test: `frontend/frontend-architecture.test.cjs`

- [ ] **Step 1: 先写前端鉴权结构失败测试**

在 `frontend/frontend-architecture.test.cjs` 增加断言：

- 存在 `/api/v1/auth/refresh`
- `api/client.ts` 不再使用 `localStorage` 保存 token
- refresh 请求带 cookie（例如 `credentials: "include"`）
- `AuthResponse` / 登录页面不再只依赖旧 `token` 字段

- [ ] **Step 2: 跑测试确认失败**

Run:

```powershell
node --test frontend/frontend-architecture.test.cjs
```

Expected: FAIL，因为当前仍使用 `localStorage` 保存 `workstation_token`。

- [ ] **Step 3: 用最小改动完成前端 session 重构**

实现要点：

- `api/client.ts`
  - access token 改为模块内内存变量或由 store 注入
  - `fetch` 默认 `credentials: "include"`
  - 增加 `refresh()`、`logoutAll()` 等 auth API
- `store/auth.ts`
  - 去掉 localStorage token 初始化
  - 保存 `accessToken/user/permissions/expiresAt`
- `App.tsx`
  - 启动时先调 refresh 恢复会话
  - 401 时清理内存会话并跳回登录页
- `AuthPage.tsx`
  - 适配新 auth 响应结构

- [ ] **Step 4: 重跑结构测试确认通过**

Run:

```powershell
node --test frontend/frontend-architecture.test.cjs
```

Expected: PASS

- [ ] **Step 5: 跑前端类型检查**

Run:

```powershell
npm run frontend:typecheck
```

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add frontend/src/api/client.ts frontend/src/store/auth.ts frontend/src/App.tsx frontend/src/pages/AuthPage.tsx frontend/src/types.ts frontend/frontend-architecture.test.cjs
git commit -m "feat: refactor frontend auth session flow"
```

### Task 8: Add Permission-Aware Shell and Users/Roles Management Pages

**Files:**
- Create: `frontend/src/pages/UsersPage.tsx`
- Create: `frontend/src/pages/RolesPage.tsx`
- Create: `frontend/src/utils/permissions.ts`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/types.ts`
- Modify: `frontend/frontend-architecture.test.cjs`
- Test: `frontend/frontend-architecture.test.cjs`

- [ ] **Step 1: 写页面与路由失败测试**

在 `frontend/frontend-architecture.test.cjs` 增加断言：

- 存在 `src/pages/UsersPage.tsx` 与 `src/pages/RolesPage.tsx`
- `App.tsx` 支持 `#/users`、`#/roles`
- `api/client.ts` 覆盖 users/roles/permission-catalog 相关接口
- `App.tsx` 或页面代码里存在基于权限的显示控制，而不是无条件暴露操作按钮

- [ ] **Step 2: 跑测试确认失败**

Run:

```powershell
node --test frontend/frontend-architecture.test.cjs
```

Expected: FAIL，因为页面和路由都还不存在。

- [ ] **Step 3: 以最小可用实现交付管理页面**

实现要点：

- `App.tsx`
  - 菜单按权限显示 `用户`、`角色`
  - 路由支持 `#/users` 和 `#/roles`
- `UsersPage.tsx`
  - 用户列表
  - 创建用户弹窗
  - 编辑用户
  - 启用/禁用
  - 重置密码
  - logout-all
- `RolesPage.tsx`
  - 角色列表
  - 查看内置角色
  - 创建自定义角色
  - 克隆角色
  - 编辑自定义角色权限
  - 禁用 / 启用自定义角色
  - 删除未被使用的角色
- 操作按钮按权限显示，403 错误统一提示

- [ ] **Step 4: 重跑结构测试确认通过**

Run:

```powershell
node --test frontend/frontend-architecture.test.cjs
```

Expected: PASS

- [ ] **Step 5: 再跑一次类型检查**

Run:

```powershell
npm run frontend:typecheck
```

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add frontend/src/pages/UsersPage.tsx frontend/src/pages/RolesPage.tsx frontend/src/utils/permissions.ts frontend/src/App.tsx frontend/src/api/client.ts frontend/src/types.ts frontend/frontend-architecture.test.cjs
git commit -m "feat: add users and roles frontend pages"
```

### Task 9: Sync Docs and Run Full Regression

**Files:**
- Modify: `README.md`
- Modify: `docs/api/mvp-data-model-and-api-spec.md`
- Modify: `docs/product/mvp-acceptance-checklist-and-gap-plan.md`
- Test: `cmd/workstation-server/auth_rbac_test.go`, `cmd/workstation-server/users_roles_test.go`, `frontend/frontend-architecture.test.cjs`

- [ ] **Step 1: 先跑全量测试，记录剩余失败点**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./...
```

Expected: 若仍有失败，输出聚焦在本次 auth/RBAC 改造相关断言，而不是无关模块。

- [ ] **Step 2: 补足文档与验收清单**

文档至少更新：

- 新登录态说明：JWT access token + refresh cookie
- 新增用户/角色页面与权限矩阵
- 默认管理员初始化后的二次用户创建流程
- 验收项：
  - access token 15 分钟内可用
  - refresh 可自动续期
  - operator/viewer 权限边界正确
  - 角色更新后旧 token 快速失效

- [ ] **Step 3: 跑完整回归**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./...
npm run frontend:typecheck
npm test
```

Expected:

- Go tests PASS
- frontend typecheck PASS
- repo-level node tests PASS

- [ ] **Step 4: 手动做一次关键路径冒烟**

手动验证：

1. 初始化 `admin`
2. 登录后台
3. 创建 `viewer` 用户
4. 用 viewer 登录，仅能查看 dashboard / nodes / services / tasks
5. 创建自定义角色并赋予 `services:deploy`
6. 用该角色用户验证可部署服务但不能管理用户/角色
7. 修改角色权限后，旧登录态在下一次请求或 refresh 时失效

- [ ] **Step 5: Commit**

```bash
git add README.md docs/api/mvp-data-model-and-api-spec.md docs/product/mvp-acceptance-checklist-and-gap-plan.md
git commit -m "docs: sync auth rbac implementation and acceptance"
```

## Final Verification Checklist

- [ ] `0002` 迁移对新库和已有库都可执行
- [ ] 内置角色与权限种子幂等
- [ ] access token 只存内存，refresh token 只走 HttpOnly cookie
- [ ] `/api/agent/v1/*` 行为未回归
- [ ] 最后一个 active admin 保护生效
- [ ] 角色权限更新会让旧 access token 快速失效
- [ ] 前端菜单、按钮、页面入口与后端权限一致
- [ ] `go test ./...`、`npm run frontend:typecheck`、`npm test` 全通过

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-05-24-auth-rbac-jwt-refresh-implementation.md`.

Two execution options:

**1. Subagent-Driven (recommended)** - 我按任务拆分执行、逐段回收结果并做集成复核。

**2. Inline Execution** - 我在当前会话里按这个计划连续实现，并在关键节点做检查。
