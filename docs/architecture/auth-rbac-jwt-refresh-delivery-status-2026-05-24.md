# Auth / RBAC / JWT 交付状态

日期：2026-05-24  
工作区：`D:\opc\WorkstationCFN`

## 1. 文档目的

这份文档用于说明当前用户、角色、权限、JWT 与 refresh token 改造的实际交付状态，并给出对应的代码入口与验证证据，便于验收。

相关设计与实施文档：

- 设计：`docs/superpowers/specs/2026-05-24-auth-rbac-jwt-refresh-design.md`
- 计划：`docs/superpowers/plans/2026-05-24-auth-rbac-jwt-refresh-implementation.md`

## 2. 当前已交付范围

### 2.1 认证链路

已交付接口：

- `GET /api/v1/auth/bootstrap`
- `POST /api/v1/auth/bootstrap`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `POST /api/v1/auth/logout-all`
- `GET /api/v1/auth/me`

当前认证模式：

- access token：JWT
- refresh token：HttpOnly Cookie
- 用户版本或角色版本变化后，旧 access token 会失效
- 退出当前会话和退出全部会话都会让对应 session 失效

### 2.2 用户与角色管理

已交付能力：

- 用户列表、详情、创建、编辑
- 禁用/启用用户
- 重置用户密码
- 强制用户退出全部会话
- 角色列表、详情、创建、克隆、编辑、删除
- 权限目录查询
- 内置角色自动种子化

### 2.3 内置角色

- `admin`
- `operator`
- `viewer`

### 2.4 当前权限目录

总计 `21` 项权限：

#### 总览

- `dashboard:view`

#### 节点

- `nodes:view`
- `nodes:join`
- `nodes:labels:update`
- `nodes:isolate`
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

#### 角色

- `roles:view`
- `roles:create`
- `roles:update`
- `roles:delete`

## 3. 本轮重点新增

这轮相对于此前版本，重点新增并收口了：

1. JWT + refresh token 认证主链路
2. 用户/角色/权限管理能力
3. 内置角色 `admin / operator / viewer`
4. 新权限 `nodes:isolate`
5. 节点隔离/恢复的权限控制
6. 用户/角色版本变化后 access token 失效验证

## 4. 角色默认权限

### 4.1 admin

拥有全部 21 项权限。

### 4.2 operator

- `dashboard:view`
- `nodes:view`
- `nodes:join`
- `nodes:labels:update`
- `nodes:isolate`
- `services:view`
- `services:deploy`
- `services:action`
- `services:logs:view`
- `tasks:view`

### 4.3 viewer

- `dashboard:view`
- `nodes:view`
- `services:view`
- `services:logs:view`
- `tasks:view`

## 5. 主要代码入口

后端：

- 认证与路由：`cmd/workstation-server/server.go`
- JWT / refresh token：`cmd/workstation-server/auth_tokens.go`
- refresh cookie：`cmd/workstation-server/auth_cookie.go`
- 权限与角色：`cmd/workstation-server/permissions.go`
- 用户接口：`cmd/workstation-server/users_handlers.go`
- 角色接口：`cmd/workstation-server/roles_handlers.go`

前端：

- API 客户端：`frontend/src/api/client.ts`
- 会话存储：`frontend/src/store/auth.ts`
- 权限工具：`frontend/src/utils/permissions.ts`
- 用户页面：`frontend/src/pages/UsersPage.tsx`
- 角色页面：`frontend/src/pages/RolesPage.tsx`

## 6. 验证证据

本轮已重新执行并通过：

```text
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./...
npm run frontend:build
npm test
```

其中与本项最直接相关的 Go 测试包括：

- `TestGoControlPlaneAuthTemplatesAndEmptyState`
- `TestGoControlPlaneRefreshAndLogoutAll`
- `TestBuiltinRolesSeededOnStartup`
- `TestViewerCannotJoinDeleteOrDeploy`
- `TestAccessTokenRejectedAfterUserOrRoleVersionChanges`
- `TestAdminCanCreateAndUpdateUser`
- `TestDisableResetPasswordAndLogoutAllInvalidateUserSessions`
- `TestPermissionCatalogAndBuiltinRolesVisible`
- `TestCustomRoleCanBeCreatedClonedAndUpdated`
- `TestDisabledCustomRoleBlocksLoginAndRefresh`
- `TestBuiltinRoleCannotBeEditedOrDeleted`
- `TestRoleInUseCannotBeDeleted`

## 7. 当前已知差距

当前仍有一个实现与更严格设计目标的差距：

- 前端 access token 仍保存在 `localStorage`

如果要完全收口到“access token 仅保存在内存、页面刷新后只依赖 refresh cookie 恢复”的更严格模型，还需要单独做一次前端会话层改造。

## 8. 结论

用户、角色、权限、JWT 与 refresh token 的主链路已经完成并通过验证，可用于当前 MVP 的实际验收。

当前这部分尚未闭环的唯一明确缺口，是 access token 的前端持久化策略仍然偏保守；除此之外，用户与权限改造目标对应的后端能力、前端页面与验证证据都已经具备。
