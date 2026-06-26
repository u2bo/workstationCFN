# WorkstationCFN 企业身份提供商 IdP 管理设计

日期：2026-06-12

状态：待评审

## 1. 背景

WorkstationCFN 当前已经具备本地用户、角色、权限、JWT access token、refresh token、审计日志，以及 LDAP/AD 企业目录登录设计与部分实现。联想 Team AI 场景存在第三方登录对接需求，通常要求平台能快速接入客户已有统一身份系统，减少单独维护平台账号，并满足企业账号生命周期、SSO、审计与权限治理要求。

本设计将现有“LDAP/AD 企业账号登录”升级为统一的“身份提供商管理”能力。平台不再把不同协议视为割裂登录模块，而是统一抽象为 IdP Provider，并继续沿用平台本地用户、角色、权限和 JWT 会话体系。

## 2. 目标

1. 新增“身份提供商管理”能力，统一管理本地登录、LDAP/AD、OIDC、OAuth2 和 SAML。
2. P0 支持 OIDC 企业 SSO 快速接入，优先覆盖 Team AI 和现代企业 IAM。
3. 复用已有 LDAP/AD 能力，将 LDAP/AD 迁移到统一 IdP 配置视图。
4. 登录成功后统一创建或更新本地影子用户。
5. 外部身份源负责认证，平台本地 RBAC 负责授权。
6. 支持外部组、claim 或 attribute 映射到平台角色。
7. 支持本地管理员兜底登录，避免 IdP 配置错误导致平台失管。
8. 继续签发平台 JWT access token 和 refresh token，不把外部 token 作为平台 API 凭据。
9. 审计日志记录登录来源、IdP 名称、外部用户 ID、访问客户端和映射角色。
10. 提供连接测试、登录测试、回调配置提示和故障诊断信息。

## 3. 非目标

第一阶段不做：

- 复杂多租户、组织、部门、项目空间。
- 每用户绑定多个平台角色。
- 外部 IdP 权限点直接映射平台权限点。
- SCIM 全量用户生命周期同步。
- MFA、条件访问策略和设备信任策略。
- Kerberos、NTLM、SPNEGO 免密登录。
- OAuth2 任意第三方 API 授权。
- 把外部 access token 直接透传给平台业务 API。
- 删除本地管理员兜底登录。

## 4. 当前基础

现有基础如下：

1. 本地账号登录已经采用平台认证链路。
2. 平台已规划并实现 JWT access token + opaque refresh token 的会话模式。
3. 用户、角色、权限、预置角色和自定义角色已经存在。
4. 登录页已具备本地账号和 LDAP 企业账号切换能力。
5. 后端已有 `directory` 模块，支持 LDAP/AD 设置、登录测试、组映射和影子用户。
6. 审计日志已经可记录平台管理操作，后续可扩展登录事件字段。

因此，本次设计不另起一套认证系统，而是在现有认证和目录能力之上增加统一 IdP 抽象。

## 5. 核心决策

### 5.1 协议优先级

推荐优先级：

1. OIDC：P0 必做。
2. LDAP/AD：纳入统一 IdP 管理，沿用现有能力。
3. OAuth2：P1 作为兼容层。
4. SAML：P1/P2 面向传统企业 IAM。

原因：

- OIDC 是现代企业 SSO 主流协议，基于 OAuth2，但提供标准身份声明。
- OAuth2 本身偏授权协议，不天然等同登录，必须依赖稳定 userinfo 接口。
- SAML 在传统企业中仍常见，但实现复杂度和配置诊断成本更高。

### 5.2 平台会话统一

无论用户来自本地、LDAP/AD、OIDC、OAuth2 还是 SAML，登录成功后都必须进入平台自己的会话体系：

- access token：平台签发的 JWT。
- refresh token：平台签发的 opaque token。
- 权限来源：平台本地角色权限。
- 会话吊销：平台本地 refresh session。

外部 IdP token 不作为平台业务 API 的鉴权凭据。

### 5.3 影子用户统一

所有外部身份用户都落成本地影子用户。

影子用户用于：

- 绑定平台角色。
- 记录启用、禁用状态。
- 记录最近登录时间。
- 关联 refresh session。
- 写入审计日志。
- 作为任务、服务、节点、备份恢复等操作的操作者。

影子用户不保存外部密码，不允许走本地密码登录。

### 5.4 外部认证，平台授权

外部 IdP 只回答“这个用户是谁、有哪些外部组或属性”。平台本地 RBAC 回答“这个用户能做什么”。

授权策略：

1. 优先根据 IdP 映射规则计算平台角色。
2. 多条映射命中时，按优先级选择一个角色。
3. 未命中映射时，可使用默认角色。
4. 没有默认角色或默认角色不可用时，拒绝登录。
5. 继续保持“单用户单角色”，避免多角色并集导致权限解释复杂。

### 5.5 本地管理员兜底

本地 `admin` 必须保留并可登录。

原因：

- 交付现场 IdP 地址、证书、Client Secret、回调地址配置错误很常见。
- 企业 IdP 可能临时不可用。
- 网络、DNS、反向代理变化可能导致 SSO 回调失败。
- 平台必须有可恢复的管理入口。

## 6. 用户体验设计

### 6.1 菜单位置

建议菜单：

```text
系统管理
  - 用户管理
  - 角色管理
  - 身份提供商
```

如果后续系统管理菜单过多，可以将“身份提供商”归入“安全与访问”分组。

### 6.2 身份提供商列表

列表字段：

- 名称
- 类型：LDAP/AD、OIDC、OAuth2、SAML
- 启用状态
- 登录页展示名称
- 默认登录方式
- 默认角色
- 最近测试结果
- 最近登录时间
- 更新时间
- 操作：编辑、测试、启用/停用、删除

规则：

- 本地账号不作为可删除 IdP 展示，但登录策略中必须可见。
- P0 可只允许启用一个外部 IdP。
- P1 再支持多个外部 IdP 并存。

### 6.3 登录页

登录页展示策略：

1. 本地账号登录始终可用。
2. 启用外部 IdP 后，展示“企业账号登录”入口。
3. 对 OIDC/SAML 这类跳转式登录，展示按钮，例如“使用 Team AI 登录”。
4. 对 LDAP/AD 这类账号密码式登录，展示企业账号和企业密码表单。
5. 支持管理员配置默认登录方式，但不能隐藏本地管理员入口。

示例：

```text
[本地账号] [企业账号]

本地账号：用户名 / 密码
OIDC：使用 Team AI 登录
LDAP：企业账号 / 企业密码
```

### 6.4 IdP 配置页

公共配置：

- 名称
- 类型
- 是否启用
- 登录页显示名称
- 是否作为默认企业登录方式
- 默认角色
- 失败时用户提示文案

OIDC 配置：

- Issuer URL
- Client ID
- Client Secret
- Redirect URI，平台自动生成，只读展示
- Scope，默认 `openid profile email`
- Authorization Endpoint，可由 discovery 自动填充
- Token Endpoint，可由 discovery 自动填充
- UserInfo Endpoint，可由 discovery 自动填充
- JWKS URI，可由 discovery 自动填充
- 用户唯一标识 claim，默认 `sub`
- 用户名 claim，默认 `preferred_username`
- 显示名 claim，默认 `name`
- 邮箱 claim，默认 `email`
- 组 claim，默认 `groups`
- 是否校验 nonce
- 是否允许未验证邮箱

LDAP/AD 配置：

- 沿用现有 LDAP/AD 设计字段。
- 在统一 IdP 页面中展示，不再单独割裂成另一套入口。

OAuth2 配置：

- Authorization Endpoint
- Token Endpoint
- UserInfo Endpoint
- Client ID
- Client Secret
- Scope
- 用户 ID JSON path
- 用户名 JSON path
- 邮箱 JSON path
- 组 JSON path

SAML 配置：

- SP Entity ID
- ACS URL，平台自动生成，只读展示
- IdP Metadata XML 上传
- IdP SSO URL
- IdP 证书
- NameID 映射
- Attribute 映射
- 是否要求 Response 签名
- 是否要求 Assertion 签名

### 6.5 映射规则

映射规则字段：

- IdP ID
- 映射类型：group、claim、attribute
- 匹配字段，例如 `groups`、`department`、`memberOf`
- 匹配方式：equals、contains、regex
- 匹配值
- 目标平台角色
- 优先级
- 启用状态

P0 推荐只做：

- OIDC group equals / contains。
- LDAP group DN / group name。

regex 可后置，避免配置难度过高。

### 6.6 测试工具

每个 IdP 配置页提供：

- 连接测试。
- Discovery 测试，OIDC 专用。
- 回调地址检查。
- 登录测试。
- 用户信息解析预览。
- 角色映射预览。

测试结果展示：

- 成功/失败。
- 失败阶段。
- 错误摘要。
- 建议处理方式。
- 不展示 client secret、用户密码、token 明文。

## 7. 登录流程

### 7.1 OIDC 登录

流程：

1. 用户点击“使用企业 SSO 登录”。
2. 前端请求 `GET /api/v1/auth/idp/{id}/authorize-url`。
3. 后端生成 `state`、`nonce` 和 PKCE verifier，写入短期登录事务。
4. 前端跳转到 IdP Authorization Endpoint。
5. 用户在 IdP 完成认证。
6. IdP 回调平台 `GET /api/v1/auth/oidc/callback`。
7. 后端校验 `state`。
8. 后端使用 authorization code 换取 token。
9. 后端校验 ID Token 签名、issuer、audience、exp、nonce。
10. 必要时调用 UserInfo Endpoint。
11. 后端提取外部用户 ID、用户名、邮箱、显示名和组。
12. 后端根据映射规则计算平台角色。
13. 后端创建或更新影子用户。
14. 后端检查影子用户和角色状态。
15. 后端创建 refresh session。
16. 后端签发平台 access token。
17. 后端写入审计日志。
18. 前端进入控制台。

### 7.2 LDAP/AD 登录

沿用现有企业账号登录流程，但归入 IdP 抽象：

1. 用户选择 LDAP/AD 企业账号登录。
2. 用户提交企业账号和密码。
3. 后端查找启用的 LDAP/AD IdP。
4. 执行服务账号 bind。
5. 搜索用户。
6. 使用用户 DN 和密码 bind。
7. 查询组。
8. 映射角色。
9. 创建或更新影子用户。
10. 签发平台 JWT + refresh token。

### 7.3 OAuth2 登录

OAuth2 兼容流程与 OIDC 类似，但缺少标准 ID Token 校验。

要求：

- 必须配置 UserInfo Endpoint。
- 必须配置用户唯一 ID 解析路径。
- 必须验证 `state`。
- 必须使用 HTTPS，开发环境除外。

OAuth2 只作为兼容能力，不作为 P0 主路径。

### 7.4 SAML 登录

SAML 流程：

1. 用户点击 SAML 登录。
2. 平台生成 AuthnRequest。
3. 跳转 IdP SSO URL。
4. IdP POST SAMLResponse 到 ACS URL。
5. 平台校验签名、Issuer、Audience、时间窗口。
6. 提取 NameID 和 attributes。
7. 映射角色。
8. 创建或更新影子用户。
9. 签发平台 JWT + refresh token。

SAML 后置到 P1/P2。

## 8. 数据模型设计

### 8.1 users 表扩展复用

沿用现有 LDAP/AD 影子用户扩展思路，建议统一字段语义：

- `source`：`local` / `ldap` / `oidc` / `oauth2` / `saml`
- `external_id`：外部用户稳定唯一 ID
- `external_dn`：LDAP DN 或 SAML NameID，可为空
- `external_username`：外部用户名
- `email`
- `last_directory_login_at`：后续可改名为 `last_external_login_at`

如果字段已落库且改名成本较高，可以先保持 `last_directory_login_at` 名称，在代码层包装为外部登录时间，后续大版本再迁移命名。

约束：

- `UNIQUE(source, external_id)`
- 本地登录接口禁止 `source != local` 的用户通过本地密码登录。
- 外部用户的 `password_hash` 不保存真实密码。

### 8.2 identity_providers

新增统一 IdP 表：

- `id`
- `name`
- `provider_type`：`ldap` / `oidc` / `oauth2` / `saml`
- `enabled`
- `login_label`
- `default_login`
- `default_role_id`
- `config_json`
- `secret_ref`
- `last_test_status`
- `last_test_message`
- `last_test_at`
- `created_at`
- `updated_at`
- `updated_by`

说明：

- 非敏感配置放在 `config_json`。
- client secret、bind password、SAML 私钥等敏感信息不放明文。
- P0 可使用平台 secret 派生密钥加密后存储。
- 后续可扩展 KMS/Vault。

### 8.3 identity_provider_secrets

可选独立表：

- `id`
- `provider_id`
- `secret_type`
- `ciphertext`
- `created_at`
- `updated_at`

如果当前 `directory_settings` 已有 secret 加密机制，P0 可复用同一加密工具，不必立即拆表。

### 8.4 identity_provider_mappings

新增统一映射表：

- `id`
- `provider_id`
- `mapping_type`：`group` / `claim` / `attribute`
- `source_key`
- `match_type`：`equals` / `contains` / `regex`
- `match_value`
- `role_id`
- `priority`
- `enabled`
- `created_at`
- `updated_at`

约束：

- 同一 provider 下 `priority` 可重复，但排序必须稳定。
- 推荐按 `priority ASC, created_at ASC` 命中第一条。

### 8.5 identity_login_transactions

OIDC/SAML 跳转式登录需要短期事务表：

- `id`
- `provider_id`
- `state_hash`
- `nonce_hash`
- `pkce_verifier_ciphertext`
- `redirect_after_login`
- `expires_at`
- `consumed_at`
- `client_ip`
- `user_agent`
- `created_at`

规则：

- `state` 和 `nonce` 不明文落库，保存哈希。
- 事务短期有效，例如 5 分钟。
- 回调成功或失败后标记 consumed，防止重放。

## 9. API 设计

### 9.1 登录选项

`GET /api/v1/auth/login-options`

响应建议扩展：

```json
{
  "local_enabled": true,
  "default_login_method": "local",
  "providers": [
    {
      "id": "idp_team_ai",
      "type": "oidc",
      "label": "Team AI 登录",
      "login_mode": "redirect",
      "default": true
    }
  ],
  "ldap_enabled": true,
  "ldap_label": "企业账号"
}
```

兼容说明：

- 保留现有 `ldap_enabled` 和 `ldap_label` 字段，避免前端一次性大改。
- 新前端优先使用 `providers`。

### 9.2 OIDC 登录跳转

`GET /api/v1/auth/idp/{provider_id}/authorize-url`

响应：

```json
{
  "authorize_url": "https://idp.example.com/oauth2/authorize?...",
  "state": "opaque-state"
}
```

也可以由后端直接 302 跳转。P0 推荐返回 URL，前端控制跳转更清晰。

### 9.3 OIDC 回调

`GET /api/v1/auth/oidc/callback?state=...&code=...`

处理成功后：

- 写 refresh cookie。
- 重定向到前端 `/#/auth/callback?token_exchange=...`，或直接返回一个短期 exchange code。

推荐：

- 不把 access token 放在 URL。
- 后端生成短期 `login_exchange_code`。
- 前端调用 `POST /api/v1/auth/idp/exchange` 换取平台 access token。

### 9.4 Login Exchange

`POST /api/v1/auth/idp/exchange`

请求：

```json
{
  "code": "login_exchange_code"
}
```

响应沿用本地登录：

```json
{
  "user": {},
  "access_token": "platform-jwt",
  "expires_in": 900
}
```

### 9.5 IdP 管理

权限：

- `identity_provider:view`
- `identity_provider:manage`
- `identity_provider:test`

接口：

```text
GET    /api/v1/identity-providers
POST   /api/v1/identity-providers
GET    /api/v1/identity-providers/{id}
PATCH  /api/v1/identity-providers/{id}
DELETE /api/v1/identity-providers/{id}
POST   /api/v1/identity-providers/{id}/test-connection
POST   /api/v1/identity-providers/{id}/test-login
GET    /api/v1/identity-providers/{id}/mappings
POST   /api/v1/identity-providers/{id}/mappings
PATCH  /api/v1/identity-providers/{id}/mappings/{mapping_id}
DELETE /api/v1/identity-providers/{id}/mappings/{mapping_id}
```

删除规则：

- 已有影子用户的 IdP 不建议硬删除。
- P0 可只允许停用，不允许删除。
- 如允许删除，必须保留历史审计和用户来源字段。

## 10. 权限设计

新增权限点：

```text
identity_provider:view
identity_provider:manage
identity_provider:test
```

默认分配：

- admin：全部拥有。
- operator：默认不拥有。
- viewer：默认不拥有。

可选：

- 交付工程师自定义角色可授予 `identity_provider:view` 和 `identity_provider:test`，但不授予 `identity_provider:manage`。

## 11. 安全设计

### 11.1 OIDC 安全要求

- 必须校验 `state`。
- 必须校验 `nonce`。
- 必须校验 ID Token 签名。
- 必须校验 `iss`、`aud`、`exp`、`iat`。
- 必须使用 JWKS，并支持缓存和刷新。
- client secret 不明文展示。
- 回调地址必须精确匹配配置。
- 生产环境必须使用 HTTPS。

### 11.2 OAuth2 安全要求

- 必须校验 `state`。
- 必须调用 UserInfo Endpoint。
- 必须配置用户唯一 ID 字段。
- 不支持没有用户唯一 ID 的 OAuth2 提供商。
- 不把 OAuth2 access token 存入平台会话。

### 11.3 SAML 安全要求

- 必须校验 Response 或 Assertion 签名。
- 必须校验 Audience。
- 必须校验 NotBefore / NotOnOrAfter。
- 必须限制 clock skew。
- 必须防止 SAMLResponse 重放。

### 11.4 本地安全要求

- 本地 admin 不能被外部 IdP 覆盖。
- 外部用户不能本地重置密码。
- 禁用影子用户后，刷新 token 必须失败。
- 映射角色变更后，旧 token 必须按 role permission version 失效。
- IdP 配置变更必须写入审计日志。
- 登录失败细节只写服务端日志，前端提示保持克制。

## 12. 错误处理

用户侧提示：

- “企业登录暂不可用，请联系管理员。”
- “企业登录失败，请检查账号状态或联系管理员。”
- “当前账号无平台访问权限，请联系管理员。”
- “当前账号已被平台禁用。”
- “身份提供商配置异常，请使用本地管理员登录后检查配置。”

服务端诊断原因：

- Provider disabled
- Provider config invalid
- OIDC discovery failed
- OIDC state mismatch
- OIDC nonce mismatch
- OIDC token exchange failed
- OIDC ID token invalid
- UserInfo request failed
- No stable external user id
- No role mapping and no default role
- Mapped role disabled
- Shadow user disabled
- SAML signature invalid
- SAML audience mismatch
- LDAP bind failed

禁止输出：

- client secret
- bind password
- 用户密码
- access token
- refresh token
- SAML assertion 原文
- ID Token 原文

## 13. 审计设计

新增或扩展审计事件：

- `identity_provider.created`
- `identity_provider.updated`
- `identity_provider.enabled`
- `identity_provider.disabled`
- `identity_provider.tested`
- `identity_provider.mapping.created`
- `identity_provider.mapping.updated`
- `identity_provider.mapping.deleted`
- `auth.external_login.succeeded`
- `auth.external_login.failed`

审计字段建议：

- actor_user_id
- target_provider_id
- provider_type
- provider_name
- external_subject
- external_username
- matched_mapping_id
- mapped_role_id
- result
- failure_reason
- client_ip
- user_agent
- access_client
- created_at

注意：

- 审计不记录敏感 token 和密码。
- 登录失败事件要限流，避免爆破时写爆日志。

## 14. 前端页面设计

### 14.1 身份提供商列表页

能力：

- 查看 IdP 列表。
- 新建 OIDC/LDAP/SAML/OAuth2。
- 启用/停用。
- 查看最近测试状态。
- 进入配置详情。

P0 页面可先支持：

- LDAP/AD 配置入口。
- OIDC 配置入口。

### 14.2 OIDC 配置页

布局：

1. 基本信息。
2. OIDC Discovery。
3. Client 配置。
4. Claim 映射。
5. 角色映射。
6. 测试工具。
7. 回调地址。

表单体验：

- 输入 Issuer 后可点击“读取 Discovery”。
- Discovery 成功自动填充端点。
- Redirect URI 只读展示，并支持复制。
- Client Secret 保存后不回显。
- 测试失败展示阶段和建议。

### 14.3 登录页

调整：

- 从 `login-options` 获取 providers。
- redirect 型 IdP 展示按钮。
- password 型 IdP 展示账号密码表单。
- 保留本地账号入口。

## 15. 后端模块设计

建议新增：

```text
internal/server/identity
  provider_store.go
  provider_service.go
  mapping_service.go
  oidc_service.go
  oauth2_service.go
  saml_service.go
  login_transaction_store.go
  handlers.go
```

职责：

- `provider_store`：IdP 配置持久化。
- `provider_service`：配置校验、启停、测试。
- `mapping_service`：外部身份属性到平台角色映射。
- `oidc_service`：OIDC discovery、authorize URL、callback、token 校验。
- `oauth2_service`：OAuth2 兼容登录。
- `saml_service`：SAML metadata、request、response 校验。
- `login_transaction_store`：state、nonce、PKCE 登录事务。
- `handlers`：HTTP API。

LDAP/AD 迁移策略：

- P0 可保留 `internal/server/directory` 作为 LDAP 实现模块。
- 统一 IdP 层调用 directory service。
- 后续再把 directory store 合并到 identity provider store。

这样可以减少一次性迁移风险。

## 16. 交付与配置

容器化交付需要关注：

- 平台外部访问地址必须正确，否则 OIDC/SAML 回调失败。
- 安装引导或平台状态页应展示 Public Base URL。
- Redirect URI 根据 Public Base URL 自动生成。
- 反向代理场景要正确处理 `X-Forwarded-Proto` 和 `X-Forwarded-Host`。
- 生产环境要求 HTTPS。

建议新增配置：

- `WORKSTATION_PUBLIC_BASE_URL`
- `WORKSTATION_IDP_SECRET`
- `WORKSTATION_OIDC_STATE_TTL`
- `WORKSTATION_IDP_HTTP_TIMEOUT`
- `WORKSTATION_IDP_TLS_SKIP_VERIFY`，仅测试环境允许

## 17. 分期计划

### Phase 0：设计与基础梳理

- 确认统一 IdP 抽象。
- 确认 OIDC P0。
- 确认 LDAP/AD 纳入统一管理。
- 确认本地 admin 兜底。

### Phase 1：P0 OIDC + 统一入口

- 新增身份提供商菜单。
- 新增 IdP 数据模型。
- 新增 OIDC 配置、测试、Discovery。
- 新增 OIDC 登录跳转与回调。
- 新增外部用户影子用户创建/更新。
- 新增 claim/group 到角色映射。
- 登录页支持 redirect 型企业登录按钮。
- 审计记录 IdP 登录和配置变更。

### Phase 2：LDAP/AD 统一迁移

- 将现有 LDAP/AD 配置迁移到身份提供商页。
- 保持旧 API 兼容。
- 前端逐步改用 `providers` 登录选项。
- 后端保留 directory service 作为 LDAP adapter。

### Phase 3：OAuth2 兼容

- 支持自定义 UserInfo Endpoint。
- 支持 JSON path 提取用户和组。
- 支持登录测试和映射预览。

### Phase 4：SAML

- 支持 IdP metadata 上传。
- 支持 SP metadata 生成。
- 支持 SAMLResponse 校验。
- 支持 attribute 到角色映射。

## 18. 验收标准

P0 验收：

1. 管理员能创建并启用一个 OIDC 身份提供商。
2. 平台能根据 Issuer URL 获取 discovery 配置。
3. 页面能展示并复制 Redirect URI。
4. 用户能通过 OIDC 跳转完成登录。
5. OIDC 登录用户会创建或更新平台影子用户。
6. 外部组或 claim 能映射到平台角色。
7. 未命中映射时按默认角色处理，未配置默认角色时拒绝登录。
8. 登录成功后平台签发自己的 JWT access token 和 refresh token。
9. 禁用影子用户后，该用户无法继续刷新或登录。
10. 本地 admin 始终可登录。
11. 审计日志能看到登录来源、IdP、外部用户、映射角色和访问客户端。
12. Client Secret 不在前端回显。
13. state/nonce 校验失败时拒绝登录并记录诊断日志。

## 19. 风险与对策

风险：客户现场 Public Base URL 配错，导致回调失败。

对策：安装引导、平台状态页和 IdP 配置页都展示当前回调地址，并提供复制和连通性提示。

风险：OAuth2 提供商没有稳定用户 ID。

对策：P0 不支持纯 OAuth2 登录；P1 要求显式配置用户唯一 ID 路径。

风险：多个 IdP 同时启用导致登录入口和用户来源复杂。

对策：P0 只允许一个外部 IdP 作为默认企业登录；P1 再开放多 IdP。

风险：外部组映射错误导致权限过大。

对策：映射预览、默认角色保守、配置变更审计、本地 admin 兜底。

风险：SAML 配置复杂，现场排障困难。

对策：SAML 后置，先把 OIDC 跑顺；SAML 必须提供 metadata 检查、签名检查和错误阶段提示。

## 20. 结论

身份提供商能力应该作为 WorkstationCFN 企业交付能力的一部分，而不是一次性的第三方登录补丁。

推荐路线是：

1. 建立统一 IdP 管理模型。
2. P0 优先实现 OIDC，满足 Team AI 和现代企业 SSO。
3. 现有 LDAP/AD 作为 provider adapter 纳入统一页面。
4. SAML 和 OAuth2 作为后续兼容能力。

这条路线能最大化复用现有 JWT、refresh token、影子用户、RBAC 和审计能力，同时避免引入第二套权限体系。
