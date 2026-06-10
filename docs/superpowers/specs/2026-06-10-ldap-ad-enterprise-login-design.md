# WorkstationCFN LDAP/AD 企业目录登录设计

日期：2026-06-10

状态：待评审

## 1. 背景

WorkstationCFN 当前已经具备本地用户、角色、权限、JWT access token、refresh token、审计日志和系统管理能力。随着平台面向企业私有化交付、硬件厂商随设备交付、集成商项目交付等场景推进，客户通常希望控制台接入企业统一账号体系，减少单独维护平台账号的成本，并满足企业账号生命周期、离职禁用、组织权限治理和审计要求。

本设计新增 LDAP/AD 企业目录登录能力。第一版采用“本地账号 + LDAP/AD 企业账号并存切换”的方式：本地账号继续保留作为兜底登录方式，LDAP/AD 负责认证用户身份，平台本地 RBAC 继续负责授权和审计归属。

## 2. 目标

1. 登录页支持本地账号登录和企业账号登录并存切换。
2. 支持 LDAP/AD 连接配置、连接测试和登录测试。
3. 支持通过 LDAP/AD 用户名密码完成认证。
4. 支持首次企业账号登录后自动创建本地影子用户。
5. 支持 LDAP/AD 组映射到平台角色。
6. 支持未命中组映射时使用默认角色。
7. 支持本地禁用 LDAP 影子用户，从平台侧阻断访问。
8. 登录成功后继续签发平台统一的 JWT access token 和 refresh token。
9. 审计日志记录登录来源、访问客户端、LDAP DN、命中组和映射角色。
10. 保留本地管理员兜底登录，避免 LDAP/AD 配置错误导致平台失管。

## 3. 非目标

第一版明确不做：

- SAML SSO。
- OIDC / OAuth2 企业单点登录。
- Kerberos / NTLM 免密登录。
- 多 LDAP/AD 身份源。
- 从 LDAP/AD 同步完整组织树。
- 从 LDAP/AD 自动创建平台自定义角色。
- LDAP/AD 权限点直接映射平台权限点。
- 定时全量同步企业目录用户。
- 用户自助修改 LDAP/AD 密码。
- MFA、多因子认证和条件访问。

这些能力可作为后续企业版能力继续扩展。

## 4. 核心决策

### 4.1 并存登录

登录页提供两种方式：

- 本地账号登录
- 企业账号登录

本地账号继续使用现有 `POST /api/v1/auth/login` 链路。企业账号新增独立登录入口，完成 LDAP/AD bind 认证后，仍然进入平台统一 session 体系。

### 4.2 影子用户

LDAP/AD 用户不会直接替代平台用户。LDAP/AD 首次认证成功后，平台创建本地影子用户，作为平台内的用户实体。

影子用户用于：

- 绑定平台角色。
- 控制启用/禁用。
- 记录最近登录。
- 关联 refresh session。
- 写入审计日志。
- 作为任务、服务、节点、平台管理操作的操作者。

影子用户不保存 LDAP/AD 密码，不允许本地重置密码。

### 4.3 LDAP 负责认证，平台负责授权

LDAP/AD 只回答“这个用户是谁、属于哪些组”。平台本地角色和权限继续回答“这个用户能做什么”。

授权策略：

1. 优先根据 LDAP/AD 组映射平台角色。
2. 如果命中多个组映射，按映射优先级选择一个角色。
3. 如果没有命中任何组映射，使用配置的默认角色。
4. 如果默认角色为空或不可用，拒绝登录。

平台继续保持“单用户单角色”模型，避免引入多角色并集带来的权限解释复杂度。

### 4.4 本地管理员兜底

本地 `admin` 账号能力必须保留。即使 LDAP/AD 被启用，平台也必须允许本地管理员登录。

原因：

- 交付现场 LDAP/AD 地址、证书、Base DN、Filter 配错很常见。
- 企业目录服务可能不可达。
- 网络或 DNS 变更可能导致企业登录临时不可用。
- 平台必须有可恢复的管理入口。

## 5. 用户体验设计

### 5.1 登录页

登录页增加登录方式切换控件：

- 默认显示本地账号登录，除非管理员配置“默认企业账号登录”。
- 企业账号登录启用后展示“企业账号登录”入口。
- LDAP/AD 未启用时，不显示企业登录入口。

本地账号登录字段：

- 用户名
- 密码

企业账号登录字段：

- 企业账号
- 企业密码

企业账号输入支持两种模式：

- 简短账号，例如 `zhangsan`
- UPN，例如 `zhangsan@example.com`

具体使用哪个字段匹配，由 LDAP 用户搜索过滤器决定。

### 5.2 企业账号配置页

建议菜单位置：`系统管理 / 企业账号`。

页面分区：

1. 启用状态
   - 是否启用 LDAP/AD
   - 登录页默认方式：本地账号 / 企业账号
   - 企业登录显示名称，例如“企业账号登录”

2. 连接配置
   - LDAP 地址，例如 `ldap://ad.example.com:389`
   - 是否启用 LDAPS
   - 连接超时
   - StartTLS 是否启用
   - 是否跳过证书校验，仅允许测试环境使用
   - CA 证书配置，P1 可做

3. Bind 配置
   - Bind DN
   - Bind Password
   - 密码保存时加密或使用平台密钥保护

4. 用户搜索配置
   - User Base DN
   - User Filter
   - 用户名字段
   - 显示名字段
   - 邮箱字段

5. 组搜索配置
   - Group Base DN
   - Group Filter
   - Group Name Attribute
   - Group Member Attribute
   - 是否递归解析嵌套组，P1 可做

6. 角色映射
   - LDAP/AD 组 DN 或组名
   - 映射到平台角色
   - 优先级
   - 启用/停用

7. 默认角色
   - 未命中组映射时使用的角色
   - 可选择不设置；不设置时未命中映射拒绝登录

8. 测试工具
   - 连接测试
   - 用户搜索测试
   - 登录测试
   - 组映射预览

### 5.3 用户管理页调整

用户列表增加字段：

- 账号来源：本地 / LDAP
- 企业账号 DN，详情页展示
- 最近企业登录时间
- 最近命中的 LDAP 组，详情页展示

LDAP 影子用户限制：

- 不显示“重置密码”操作。
- 禁用/启用仍允许。
- 删除策略建议 P0 不允许硬删除，避免审计主体丢失；可仅允许禁用。
- 角色可否手动修改取决于配置策略。P0 建议只读展示最终映射角色，不支持手动覆盖，避免与组映射冲突。

## 6. 登录流程

### 6.1 本地账号登录

沿用现有流程：

1. 用户提交本地用户名和密码。
2. 后端校验本地 `password_hash`。
3. 校验用户状态和角色状态。
4. 创建 refresh session。
5. 签发 JWT access token。
6. 返回 `user + access_token + expires_in`，并写入 refresh cookie。

### 6.2 企业账号登录

流程：

1. 用户在登录页选择企业账号登录。
2. 前端提交企业账号和密码到企业登录接口。
3. 后端读取启用的 LDAP/AD 配置。
4. 后端使用服务账号执行 bind。
5. 后端按 User Base DN 和 User Filter 搜索用户。
6. 搜索结果必须唯一。
7. 后端使用用户 DN 和用户输入密码执行 bind，验证密码。
8. 后端查询用户所属 LDAP/AD 组。
9. 后端根据组映射计算平台角色。
10. 后端创建或更新本地影子用户。
11. 后端检查影子用户状态是否为 `active`。
12. 后端检查角色状态是否为 `active`。
13. 后端创建 refresh session。
14. 后端签发 JWT access token。
15. 后端写入审计日志。
16. 返回 `user + access_token + expires_in`，并写入 refresh cookie。

### 6.3 企业账号刷新 token

刷新 token 不再访问 LDAP/AD。

原因：

- refresh 是平台会话续期行为，不应每次都依赖企业目录可用性。
- 会话有效期由平台 refresh session 控制。
- 用户禁用、角色变化、影子用户状态变化仍由平台本地状态控制。

刷新时继续校验：

- session 未吊销。
- session 未过期。
- 影子用户状态为 `active`。
- 角色状态为 `active`。
- `user.token_version` 未变化。
- `role.permission_version` 未变化。

如果客户要求“AD 禁用后立即失效”，可在 P1 增加登录态定期回查或同步任务。

## 7. 数据模型设计

### 7.1 users 表扩展

建议在现有 `users` 表新增字段：

- `source`：`local` / `ldap`
- `external_id`：LDAP objectGUID、objectSid 或 DN 哈希
- `external_dn`：LDAP 用户 DN
- `external_username`：企业账号
- `email`
- `last_directory_login_at`

约束建议：

- `source` 默认 `local`
- `UNIQUE(source, external_id)`
- `UNIQUE(source, external_dn)` 可选，取决于 DN 是否稳定

说明：

- 本地用户 `password_hash` 必填。
- LDAP 影子用户 `password_hash` 为空或写入不可登录占位值，但本地登录接口必须禁止 `source != local` 的用户走本地密码登录。

### 7.2 directory_settings 表

保存 LDAP/AD 全局配置。

字段建议：

- `id`
- `enabled`
- `login_label`
- `default_login_method`
- `server_url`
- `start_tls_enabled`
- `tls_skip_verify`
- `bind_dn`
- `bind_password_secret`
- `user_base_dn`
- `user_filter`
- `username_attribute`
- `display_name_attribute`
- `email_attribute`
- `group_base_dn`
- `group_filter`
- `group_name_attribute`
- `group_member_attribute`
- `default_role_id`
- `created_at`
- `updated_at`

密码字段不保存明文。P0 可先使用平台 server secret 派生密钥加密保存；如果生产交付有外部密钥系统，再扩展为 KMS/Vault。

### 7.3 directory_role_mappings 表

保存 LDAP/AD 组到平台角色的映射。

字段建议：

- `id`
- `group_match_type`：`dn` / `name`
- `group_value`
- `role_id`
- `priority`
- `enabled`
- `created_at`
- `updated_at`

约束建议：

- `UNIQUE(group_match_type, group_value)`
- `priority` 越小优先级越高

### 7.4 directory_login_events 表（可选）

如果现有审计日志足够承载，可不新增该表，直接写审计日志。

若需要结构化保存企业登录诊断，可新增：

- `id`
- `username`
- `result`
- `failure_reason`
- `matched_user_dn`
- `matched_groups_json`
- `mapped_role_id`
- `client_ip`
- `user_agent`
- `created_at`

P0 推荐先复用审计日志，避免重复事实来源。

## 8. API 设计

### 8.1 企业登录

`POST /api/v1/auth/ldap-login`

请求：

```json
{
  "username": "zhangsan",
  "password": "secret"
}
```

响应沿用本地登录：

```json
{
  "user": {
    "id": "user_xxx",
    "username": "zhangsan",
    "display_name": "张三",
    "source": "ldap",
    "role": {
      "id": "role_operator",
      "code": "operator",
      "name": "运维"
    },
    "permissions": ["dashboard:view"]
  },
  "access_token": "jwt",
  "expires_in": 900
}
```

### 8.2 查询企业账号配置

`GET /api/v1/directory/settings`

权限：`directory:view`

敏感字段如 bind password 不返回明文。

### 8.3 保存企业账号配置

`PUT /api/v1/directory/settings`

权限：`directory:manage`

保存配置后建议递增目录配置版本，并写入审计日志。

### 8.4 连接测试

`POST /api/v1/directory/test-connection`

权限：`directory:manage`

返回：

- 是否可连接。
- bind 是否成功。
- 延迟。
- 错误原因。

错误信息要可诊断，但不能泄露 bind password。

### 8.5 登录测试

`POST /api/v1/directory/test-login`

权限：`directory:manage`

请求：

```json
{
  "username": "zhangsan",
  "password": "secret"
}
```

返回：

- 是否认证成功。
- 匹配到的用户 DN。
- 显示名。
- 邮箱。
- 匹配到的组。
- 最终映射角色。

测试登录不创建 refresh session，但可以选择是否创建或更新影子用户。P0 推荐不创建，避免测试数据污染。

### 8.6 角色映射管理

- `GET /api/v1/directory/role-mappings`
- `POST /api/v1/directory/role-mappings`
- `PATCH /api/v1/directory/role-mappings/:id`
- `DELETE /api/v1/directory/role-mappings/:id`

权限：`directory:manage`

## 9. 权限目录调整

新增权限点：

- `directory:view`
- `directory:manage`
- `directory:test`

角色默认建议：

- `admin`：全部拥有。
- `operator`：不默认拥有。
- `viewer`：不默认拥有。

如果后续希望交付工程师可查看企业账号状态，可给自定义角色授予 `directory:view`，但不授予 `directory:manage`。

## 10. 错误处理

企业登录错误需要区分内部日志和用户提示。

用户侧提示建议统一：

- “企业账号或密码错误”
- “企业账号登录暂不可用，请联系管理员”
- “当前账号无平台访问权限，请联系管理员”
- “当前账号已被平台禁用”

服务端日志和审计可记录更具体原因：

- LDAP disabled
- LDAP bind failed
- User search returned zero result
- User search returned multiple results
- User password bind failed
- No role mapping and no default role
- Mapped role disabled
- Shadow user disabled
- LDAP timeout
- TLS certificate error

禁止在前端或普通日志中输出：

- 用户输入密码
- Bind password
- 完整连接密码串
- refresh token
- JWT secret

## 11. 审计设计

企业账号相关操作都需要写审计。

配置类审计：

- 启用/停用 LDAP/AD。
- 修改连接配置。
- 修改用户搜索配置。
- 修改组搜索配置。
- 新增/修改/删除组角色映射。
- 执行连接测试。
- 执行登录测试。

登录类审计：

- 企业账号登录成功。
- 企业账号登录失败。
- 登录来源：`ldap`
- 访问客户端：IP + User-Agent
- 企业账号。
- 用户 DN，成功时记录。
- 命中的组，成功时记录。
- 映射角色。

审计日志中敏感值必须脱敏。

## 12. 安全设计

### 12.1 密码与密钥

- LDAP bind password 必须加密存储。
- 用户登录密码只用于当次 LDAP bind，不落库、不写日志。
- 平台继续只保存 refresh token hash。
- JWT 签名密钥继续由平台配置管理。

### 12.2 LDAP 注入防护

用户输入拼接 LDAP filter 前必须转义特殊字符。

需要处理：

- `*`
- `(`
- `)`
- `\`
- NUL

禁止直接字符串拼接未经转义的用户名。

### 12.3 TLS

生产建议使用 LDAPS 或 StartTLS。

`tls_skip_verify` 仅用于测试环境，页面需要明确标注风险，并写审计。

### 12.4 防爆破

企业登录接口应接入登录失败限制策略。

P0 可先按 IP + username 做基础限流，后续再接入更完整的安全策略。

### 12.5 兜底管理员

平台必须阻止删除、禁用或降权最后一个可用本地管理员。该约束已存在时，需要确认 LDAP 引入后仍然成立。

## 13. 配置示例

### 13.1 AD 用户过滤器示例

```text
(&(objectClass=user)(sAMAccountName={username}))
```

或：

```text
(&(objectClass=user)(userPrincipalName={username}))
```

### 13.2 组过滤器示例

```text
(&(objectClass=group)(member={user_dn}))
```

### 13.3 角色映射示例

| LDAP/AD 组 | 平台角色 | 优先级 |
| --- | --- | --- |
| CN=WorkstationCFN-Admins,OU=Groups,DC=example,DC=com | admin | 10 |
| CN=WorkstationCFN-Ops,OU=Groups,DC=example,DC=com | operator | 20 |
| CN=WorkstationCFN-Viewers,OU=Groups,DC=example,DC=com | viewer | 30 |

## 14. 前端页面范围

新增或调整页面：

1. 登录页
   - 登录方式切换。
   - 企业账号登录错误提示。

2. 企业账号配置页
   - 启用状态。
   - LDAP/AD 连接配置。
   - 用户搜索配置。
   - 组搜索配置。
   - 角色映射表。
   - 测试工具。

3. 用户管理页
   - 展示账号来源。
   - LDAP 影子用户详情。
   - 禁止对 LDAP 用户重置本地密码。

4. 角色管理页
   - 无强制调整，但需要在角色详情提示可被 LDAP 组映射引用。

5. 审计日志页
   - 支持筛选企业账号相关事件，P1 可做。

## 15. 后端模块边界

建议新增独立目录：

```text
internal/server/directory
```

建议职责拆分：

- `config_store.go`：LDAP/AD 配置持久化。
- `role_mapping_store.go`：组角色映射持久化。
- `ldap_client.go`：LDAP 协议适配。
- `auth_service.go`：企业登录认证流程。
- `shadow_user_service.go`：影子用户创建和更新。
- `handlers.go`：HTTP API。
- `audit.go`：审计事件封装。

IAM 模块继续负责：

- JWT 签发。
- refresh session。
- 权限校验。
- 用户状态校验。
- 角色状态校验。

Directory 模块不直接绕过 IAM，而是认证成功后调用 IAM 现有会话能力。

## 16. 数据流

```mermaid
sequenceDiagram
    participant U as 用户
    participant FE as 前端登录页
    participant API as WorkstationCFN API
    participant LDAP as LDAP/AD
    participant IAM as IAM/RBAC
    participant DB as SQLite/PostgreSQL

    U->>FE: 选择企业账号登录
    FE->>API: POST /api/v1/auth/ldap-login
    API->>DB: 读取 LDAP/AD 配置
    API->>LDAP: 服务账号 Bind
    API->>LDAP: 搜索用户 DN
    API->>LDAP: 用户 DN + 密码 Bind
    API->>LDAP: 查询用户组
    API->>DB: 查询组角色映射
    API->>DB: 创建/更新影子用户
    API->>IAM: 创建 refresh session + JWT
    IAM->>DB: 写 session
    API->>DB: 写审计日志
    API->>FE: 返回 user + access_token
```

## 17. 测试策略

后端单元测试：

- LDAP 配置校验。
- LDAP filter 转义。
- 用户搜索结果为 0 时拒绝登录。
- 用户搜索结果大于 1 时拒绝登录。
- 密码 bind 失败时拒绝登录。
- 命中组映射时选择正确角色。
- 命中多个组映射时按优先级选择角色。
- 未命中组映射但有默认角色时允许登录。
- 未命中组映射且无默认角色时拒绝登录。
- 影子用户禁用时拒绝登录。
- 映射角色禁用时拒绝登录。
- LDAP 用户不能通过本地密码登录。
- LDAP 用户不能重置本地密码。
- 企业登录成功后 refresh token 流程保持可用。

前端测试：

- 登录页切换本地账号/企业账号。
- 企业登录失败展示错误。
- LDAP 未启用时不展示企业登录入口。
- 企业账号配置表单必填校验。
- 角色映射新增、编辑、删除交互。
- LDAP 用户详情不展示重置密码操作。

集成验证：

- 使用测试 LDAP 容器或 mock LDAP server 跑通企业登录。
- 使用 AD 兼容字段验证 `sAMAccountName`、`userPrincipalName` 两种登录方式。
- 验证审计日志记录访问客户端和登录来源。

## 18. 验收标准

1. 管理员可启用 LDAP/AD 并保存配置。
2. 管理员可执行连接测试并看到明确结果。
3. 管理员可执行企业账号登录测试并看到用户 DN、组和映射角色。
4. 登录页支持本地账号和企业账号并存切换。
5. LDAP/AD 用户可使用企业账号密码登录平台。
6. 首次企业登录成功后，本地自动生成影子用户。
7. LDAP/AD 组可映射到平台角色。
8. 未命中映射时可按默认角色处理。
9. LDAP 影子用户被平台禁用后无法登录。
10. LDAP 用户不能通过本地密码登录。
11. LDAP 用户不能被本地重置密码。
12. 企业登录成功后使用现有 JWT + refresh token 会话体系。
13. 审计日志记录企业登录来源、访问客户端、DN、组和映射角色。
14. LDAP/AD 配置不可用时，本地管理员仍可登录平台。

## 19. 实施顺序建议

1. 数据库迁移：扩展用户来源字段，新增目录配置和角色映射表。
2. 新增目录权限点和内置角色 seed 更新。
3. 新增 Directory 后端模块和配置 API。
4. 新增 LDAP client 适配和 filter 转义。
5. 新增企业登录 API。
6. 接入 IAM 会话签发。
7. 新增审计事件。
8. 前端登录页增加并存切换。
9. 前端新增企业账号配置页。
10. 用户管理页适配 LDAP 影子用户。
11. 增加单元测试、前端测试和 mock LDAP 集成测试。

## 20. 后续扩展

P1 可扩展：

- 定时同步 LDAP/AD 用户状态。
- 手动同步用户和组。
- 嵌套组解析。
- 多 LDAP/AD 身份源。
- CA 证书上传和证书链校验。
- 企业账号登录失败锁定策略。
- 目录配置导入/导出。
- OIDC/SAML 单点登录。

## 21. 结论

LDAP/AD 企业目录登录适合作为 WorkstationCFN 从 MVP 走向企业交付的增强能力。第一版应采用轻量、可恢复、边界清晰的方案：本地账号与企业账号并存，LDAP/AD 负责认证，平台本地影子用户负责授权、状态控制和审计归属。

该方案可以满足企业目录登录、用户组到角色映射、本地兜底管理和审计可追溯，同时避免把平台权限体系直接耦合到企业目录结构中。
