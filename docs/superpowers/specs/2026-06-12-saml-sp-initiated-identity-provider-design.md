# WorkstationCFN SAML SP-Initiated 身份提供商设计

日期：2026-06-12

状态：待评审

## 1. 背景

WorkstationCFN 已经具备统一身份提供商基础模型，并完成 OIDC 管理、跳转登录、callback、影子用户、角色映射与平台 JWT/refresh token 换发链路。联想 Team AI 和传统企业 IAM 场景中，SAML 2.0 仍是常见 SSO 协议。为了让企业身份接入能力完整覆盖 OIDC 与 SAML，本阶段增加 SAML SP-Initiated 登录。

本设计不新增第二套认证体系。SAML 仅负责证明外部用户身份，平台继续使用本地用户、角色、权限、审计、JWT access token 和 opaque refresh token。

## 2. 目标

1. 支持 SAML 2.0 SP-Initiated 登录。
2. 复用现有 `identity_providers`、`identity_provider_mappings`、`identity_login_transactions` 与 `identity_login_exchanges`。
3. 登录成功后创建或更新本地影子用户，来源为 `saml:<provider_id>`。
4. 角色授权继续由平台本地 RBAC 决定。
5. 前端身份提供商页面支持 SAML 配置、测试连接、角色映射。
6. 登录页展示 SAML redirect provider 按钮。
7. 校验 SAML Response / Assertion 签名、Audience、Destination、Recipient、时间窗口和 InResponseTo。
8. 不记录原始 SAMLResponse、Assertion、证书私钥或其他敏感内容到日志和审计。

## 3. 非目标

本阶段不做：

- IdP-Initiated 登录。
- Single Logout。
- 加密 Assertion。
- SP metadata 签名发布。
- 多证书轮换高级管理。
- 多租户 IdP 策略。
- 复杂 NameID 策略编辑器。

这些能力可以在 SAML 登录主链路稳定后进入后续商业版或企业增强阶段。

## 4. 总体方案

SAML provider 继续使用统一 IdP 模型：

- `identity_providers.provider_type = "saml"`
- 非敏感 SAML 配置写入 `config_json`
- IdP 证书作为配置内容保存，不属于密钥；若后续支持 SP 私钥，必须进入 `identity_provider_secrets`
- 角色映射继续使用 `identity_provider_mappings`
- 跳转登录事务继续使用 `identity_login_transactions`
- 登录完成后通过 `identity_login_exchanges` 把短期 exchange code 交给前端

登录成功后的平台会话与 OIDC 保持一致：

1. SAML 解析出外部身份。
2. 计算平台角色。
3. upsert 本地影子用户。
4. 创建短期 exchange code。
5. 前端调用 `POST /api/v1/auth/idp/exchange` 换平台 access token 与 refresh cookie。

## 5. SAML 配置模型

新增 `SAMLConfig`，序列化到 `identity_providers.config_json`。

字段建议：

```go
type SAMLConfig struct {
  SPEntityID              string `json:"sp_entity_id"`
  ACSURL                  string `json:"acs_url"`
  IDPMetadataURL          string `json:"idp_metadata_url"`
  IDPMetadataXML          string `json:"idp_metadata_xml"`
  IDPEntityID             string `json:"idp_entity_id"`
  IDPSSOURL               string `json:"idp_sso_url"`
  IDPCertificate          string `json:"idp_certificate"`
  NameIDFormat            string `json:"name_id_format"`
  SubjectAttribute        string `json:"subject_attribute"`
  UsernameAttribute       string `json:"username_attribute"`
  DisplayNameAttribute    string `json:"display_name_attribute"`
  EmailAttribute          string `json:"email_attribute"`
  GroupsAttribute         string `json:"groups_attribute"`
  RequireSignedResponse   bool   `json:"require_signed_response"`
  RequireSignedAssertion  bool   `json:"require_signed_assertion"`
  ClockSkewSeconds        int    `json:"clock_skew_seconds"`
}
```

默认值：

- `SP Entity ID`：`<PUBLIC_BASE_URL>/api/v1/auth/saml/metadata/{provider_id}`
- `ACS URL`：`<PUBLIC_BASE_URL>/api/v1/auth/saml/acs/{provider_id}`
- `NameID Format`：`urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified`
- `Subject Attribute`：空，默认使用 NameID
- `Username Attribute`：`uid`
- `Display Name Attribute`：`displayName`
- `Email Attribute`：`mail`
- `Groups Attribute`：`groups`
- `Require Signed Assertion`：true
- `Require Signed Response`：false
- `Clock Skew Seconds`：120

说明：

- 如果提供 Metadata URL，后端测试连接时可以拉取并解析 metadata。
- 如果提供 Metadata XML，优先使用本地 XML。
- 如果 metadata 中可解析 `entityID`、`SingleSignOnService` 和证书，可自动填充 `IDP Entity ID`、`IdP SSO URL`、`IdP Certificate`。

## 6. 登录流程

### 6.1 AuthnRequest

1. 用户在登录页点击 SAML provider 按钮。
2. 前端调用 `GET /api/v1/auth/idp/{provider_id}/authorize-url`。
3. 后端加载 provider 并确认：
   - 类型为 `saml`
   - 已启用
   - SSO URL 有效
   - IdP 证书可解析
4. 后端生成：
   - `state`
   - `request_id`
   - `AuthnRequest`
5. 后端把 `state` 与 `request_id` 哈希后写入 `identity_login_transactions`。
6. 后端返回跳转 URL。
7. 前端跳转到 IdP SSO URL。

SAML HTTP-Redirect binding 建议作为 P0 默认方式：

- `SAMLRequest`：Deflate + Base64 + URL encode
- `RelayState`：使用 `state`
- P0 不签名 AuthnRequest

如果客户 IdP 强制要求 signed AuthnRequest，则后续再补 SP 私钥与证书管理。

### 6.2 ACS Callback

1. IdP 完成认证后 POST `SAMLResponse` 与 `RelayState` 到 ACS URL。
2. 后端使用 `RelayState` 查询登录事务。
3. 校验事务：
   - 存在
   - 未过期
   - 未消费
4. 解码并解析 `SAMLResponse`。
5. 校验：
   - Response 或 Assertion 签名满足配置要求
   - 证书匹配 IdP 证书
   - Audience 包含 SP Entity ID
   - Destination / Recipient 等于 ACS URL
   - NotBefore / NotOnOrAfter 在允许时间窗内
   - InResponseTo 匹配事务 request id
6. 提取 NameID 与 Attributes。
7. 转换为统一 `ExternalIdentityClaims`。
8. 角色映射。
9. upsert SAML 影子用户。
10. 创建 exchange code。
11. 标记事务 consumed。
12. 重定向到 `/#/auth/callback?code=<exchange_code>`。

## 7. 统一 Claims 映射

SAML 解析后转换为现有结构：

```go
ExternalIdentityClaims{
  Subject:     subject,
  Username:    username,
  DisplayName: displayName,
  Email:       email,
  Groups:      groups,
  RawClaims:   attributes,
}
```

提取规则：

1. `Subject` 优先使用 `SubjectAttribute`；为空时使用 `NameID`。
2. `Username` 使用 `UsernameAttribute`；为空时退回 `Subject`。
3. `DisplayName` 使用 `DisplayNameAttribute`；为空时退回 `Username`。
4. `Email` 使用 `EmailAttribute`。
5. `Groups` 使用 `GroupsAttribute`，支持单值、多值 attribute。

角色映射仍使用：

- `mapping_type = group`：匹配 `Groups`
- `mapping_type = attribute`：匹配 `RawClaims[source_key]`
- `mapping_type = claim`：兼容 OIDC 命名，可等价匹配 `RawClaims[source_key]`

## 8. API 设计

### 8.1 生成登录跳转地址

复用：

```text
GET /api/v1/auth/idp/{provider_id}/authorize-url
```

行为：

- OIDC provider：走 OIDC authorize URL。
- SAML provider：走 SAML AuthnRequest URL。
- 其他 provider：返回不支持。

响应保持：

```json
{
  "authorize_url": "https://idp.example.com/sso?SAMLRequest=...&RelayState=..."
}
```

### 8.2 SAML ACS

新增：

```text
POST /api/v1/auth/saml/acs/{provider_id}
```

表单字段：

- `SAMLResponse`
- `RelayState`

成功：

```text
302 /#/auth/callback?code=<exchange_code>
```

失败：

```text
302 /#/login?external_login_error=<safe_error>
```

### 8.3 SP Metadata

新增：

```text
GET /api/v1/auth/saml/metadata/{provider_id}
```

返回 SP metadata XML，至少包括：

- EntityID
- ACS URL
- NameIDFormat

P0 不发布 SP signing certificate。

### 8.4 管理 API

继续复用：

```text
GET    /api/v1/identity-providers
POST   /api/v1/identity-providers
GET    /api/v1/identity-providers/{id}
PATCH  /api/v1/identity-providers/{id}
DELETE /api/v1/identity-providers/{id}
POST   /api/v1/identity-providers/{id}/test-connection
GET    /api/v1/identity-providers/{id}/mappings
POST   /api/v1/identity-providers/{id}/mappings
PATCH  /api/v1/identity-providers/{id}/mappings/{mapping_id}
DELETE /api/v1/identity-providers/{id}/mappings/{mapping_id}
```

`test-connection` 对 SAML 的行为：

1. Metadata URL 可访问时拉取 metadata。
2. Metadata XML 存在时解析 XML。
3. 校验 EntityID、SSO URL、证书。
4. 校验 ACS URL 与 SP Entity ID 可生成。
5. 更新 `last_test_status`、`last_test_message`、`last_test_at`。

## 9. 前端页面设计

身份提供商页面从“新建 OIDC”扩展为“新建身份提供商”。

Provider 类型：

- OIDC
- SAML

SAML 表单分区：

1. 基本信息
   - 名称
   - 登录按钮文案
   - 启用
   - 默认登录入口
   - 默认角色

2. SP 信息
   - SP Entity ID，只读/可覆盖
   - ACS URL，只读
   - SP Metadata URL，只读，可复制

3. IdP Metadata
   - Metadata URL
   - Metadata XML
   - 读取 Metadata
   - 测试连接

4. IdP 解析结果
   - IdP Entity ID
   - IdP SSO URL
   - IdP Certificate 指纹展示

5. Attribute 映射
   - Subject Attribute
   - Username Attribute
   - Display Name Attribute
   - Email Attribute
   - Groups Attribute

6. 安全选项
   - Require Signed Response
   - Require Signed Assertion
   - Clock Skew Seconds

角色映射表继续复用现有区域。

## 10. 后端模块设计

新增或扩展：

```text
internal/server/identity
  saml_service.go
  saml_service_test.go
  saml_metadata.go
  saml_metadata_test.go
  saml_shadow_user.go 或复用现有 shadow_user.go
```

建议接口：

```go
type SAMLService struct {
  Store        *Store
  PublicBaseURL string
  StateTTL     time.Duration
  NowMillis    func(context.Context) int64
  RandomString func(int) (string, error)
  RandomID     func(prefix string) (string, error)
}

func (s SAMLService) AuthorizeURL(ctx context.Context, providerID string, req AuthorizeRequest) (AuthorizeResponse, error)

func (s SAMLService) HandleACS(ctx context.Context, providerID string, req SAMLACSRequest) (CallbackResult, error)

func (s SAMLService) Metadata(ctx context.Context, providerID string) (string, error)
```

Provider 分发：

- 当前 `Handlers.HandleAuthorizeURL` 先查 provider type
- `oidc` 调 `OIDCService.AuthorizeURL`
- `saml` 调 `SAMLService.AuthorizeURL`

影子用户：

- 现有 OIDC `UpsertOIDCShadowUser` 应抽象为通用 `UpsertExternalShadowUser`
- 入参包含 `Source` 或 `ProviderType`
- 避免复制一份 SAML 用户写入逻辑

## 11. SAML 库选择

推荐使用成熟 Go SAML 库，而不是手写 XML 签名校验。

候选：

1. `github.com/crewjam/saml`
   - Go 社区常见 SAML SP 库。
   - 支持 SP、metadata、ACS。
   - 适合本阶段快速落地。

2. `github.com/russellhaering/gosaml2`
   - 也可用，但集成风格与 metadata 生成可能需要更多包装。

推荐：`github.com/crewjam/saml`。

原因：

- 能减少 XML Signature、canonicalization、Response 解析的自研风险。
- 与 SP-Initiated 登录模型接近。
- 便于后续支持 metadata。

约束：

- 不直接暴露库对象到 handler。
- 在 `identity` 模块内包装成小接口，便于测试 fake 和后续替换。

## 12. 安全要求

必须满足：

1. `RelayState` 必须匹配平台生成的登录事务。
2. `InResponseTo` 必须匹配事务中的 request id。
3. 事务单次使用。
4. 事务过期后拒绝。
5. 校验 Audience。
6. 校验 Destination / Recipient。
7. 校验 NotBefore / NotOnOrAfter，允许小范围 clock skew。
8. 默认要求 Assertion 签名。
9. 不能接受无证书 provider。
10. 不能把原始 SAMLResponse 写入日志、审计或前端错误。
11. 本地 admin 不可被 SAML 影子用户覆盖。
12. SAML 影子用户不可走本地密码登录。

## 13. 错误处理

前端安全提示保持克制：

- “企业登录失败，请联系管理员检查身份提供商配置。”
- “当前企业账号无平台访问权限。”
- “企业登录会话已过期，请重新发起登录。”

服务端诊断原因可记录安全摘要：

- saml metadata invalid
- saml sso url missing
- saml certificate invalid
- saml relay state not found
- saml relay state expired
- saml response signature invalid
- saml assertion signature missing
- saml audience mismatch
- saml destination mismatch
- saml recipient mismatch
- saml in_response_to mismatch
- saml assertion expired
- saml subject missing
- saml role mapping denied
- saml shadow user disabled

禁止记录：

- 原始 SAMLResponse
- 原始 Assertion XML
- 用户敏感 attribute 全量
- 私钥
- refresh token
- access token

## 14. 测试策略

后端测试：

1. SAML provider 配置保存、读取、隐藏敏感字段。
2. Metadata XML 解析：entityID、SSO URL、证书。
3. AuthnRequest 生成：RelayState、SAMLRequest、事务写入。
4. ACS 成功：解析 claims、映射角色、创建影子用户、生成 exchange code。
5. ACS 失败：
   - missing RelayState
   - expired transaction
   - consumed transaction
   - audience mismatch
   - signature invalid
   - no subject
   - no role mapping/default role
6. SAML 影子用户 username 冲突保护。
7. 本地 admin 不被覆盖。

前端测试：

1. 身份提供商页面支持 OIDC/SAML 类型切换。
2. SAML 表单字段存在。
3. ACS URL / Metadata URL 可复制。
4. 登录页显示 SAML redirect provider。
5. API client 包含 SAML metadata / ACS 相关契约。

集成验证：

1. 使用本地 mock SAML IdP 或 Keycloak SAML client。
2. 创建 SAML provider。
3. 读取或粘贴 metadata。
4. 测试连接通过。
5. 点击登录跳转 IdP。
6. ACS callback 成功。
7. 前端 exchange 成功进入控制台。
8. 用户管理中能看到 `source = saml:<provider_id>` 影子用户。

## 15. 验收标准

1. 管理员能创建并启用 SAML provider。
2. 页面能展示并复制 SP Entity ID、ACS URL、SP Metadata URL。
3. 管理员能通过 Metadata URL 或 XML 配置 IdP。
4. 测试连接能识别 metadata、SSO URL、证书缺失或格式错误。
5. 登录页展示 SAML provider 按钮。
6. 用户能通过 SP-Initiated SAML 登录进入控制台。
7. SAML 登录创建或更新本地影子用户。
8. SAML attribute/group 能映射到平台角色。
9. 未命中映射且无默认角色时拒绝登录。
10. 禁用影子用户后拒绝再次登录。
11. 回调失败不会泄露 SAMLResponse 或 Assertion。
12. 本地 admin 登录不受影响。
13. OIDC 登录链路不被破坏。

## 16. 实施顺序

1. 扩展模型与配置序列化，新增 `SAMLConfig`。
2. 抽象通用外部影子用户 upsert。
3. 引入 SAML 库并封装 `SAMLService`。
4. 实现 metadata 解析与 SP metadata 生成。
5. 实现 SAML AuthnRequest URL。
6. 实现 ACS callback。
7. 扩展 handler/provider type 分发。
8. 扩展 login options 返回 SAML provider。
9. 扩展前端 IdP 管理页 SAML 表单。
10. 增加测试与本地 SAML IdP 验证说明。

## 17. 风险与对策

风险：SAML XML 签名校验复杂，手写容易出现安全漏洞。

对策：使用成熟 SAML 库，并在 identity 模块内封装，不在 handler 中手写 XML 签名逻辑。

风险：客户 IdP 对 signed AuthnRequest 有强制要求。

对策：P0 明确不支持 signed AuthnRequest。若目标客户强制要求，单独进入 P1，增加 SP 私钥、证书、签名算法和密钥轮换设计。

风险：metadata 格式差异导致接入失败。

对策：支持 Metadata URL 与 XML 粘贴两种方式，并提供测试连接诊断。

风险：SAML attribute 名称不统一。

对策：允许管理员配置 subject、username、display name、email、groups attribute 名称。

风险：SAML 与 OIDC 共用 authorize-url endpoint 后分发逻辑变复杂。

对策：handler 只做 provider type 分发，协议细节全部放在 OIDC/SAML service 内。

## 18. 结论

SAML SP-Initiated 登录应作为统一身份提供商能力的第二条企业登录主链路，与 OIDC 共用平台本地会话、影子用户、角色映射和审计能力。本阶段只做 SP-Initiated 主路径和必要安全校验，先满足企业 SSO 接入与联想场景验证，再逐步扩展 IdP-Initiated、Single Logout、加密 Assertion 和 signed AuthnRequest。
