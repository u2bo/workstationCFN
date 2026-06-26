# SAML 身份提供商冒烟验证

本文用于验证 WorkstationCFN 的 SAML 2.0 SP-Initiated 登录能力。

## 前置条件

- 平台已完成初始化并可访问控制台。
- 已准备一个支持 SAML 2.0 的 IdP，例如 Team AI、Keycloak、ADFS、Okta。
- 平台 `PUBLIC_BASE_URL` 或等价访问地址必须是浏览器和 IdP 都能访问的地址。

## 1. 创建 SAML 身份提供商

1. 进入 `系统管理 / 身份提供商`。
2. 点击 `新建身份提供商`。
3. `协议类型` 选择 `SAML 2.0`。
4. 填写：
   - `名称`
   - `登录按钮文案`
   - `默认角色`
   - `IdP Metadata XML`，优先推荐粘贴 IdP metadata XML。
5. 如没有 metadata XML，也可以填写：
   - `IdP Entity ID`
   - `IdP SSO URL`
   - `IdP Certificate`
6. 确认属性映射：
   - `Subject Attribute` 留空时使用 `NameID`
   - `Username Attribute` 默认 `uid`
   - `Display Name Attribute` 默认 `displayName`
   - `Email Attribute` 默认 `mail`
   - `Groups Attribute` 默认 `groups`

## 2. 配置 IdP 应用

保存平台侧配置后，复制页面展示的 SP 信息到 IdP：

- `SP Entity ID`
- `ACS URL`

IdP 侧建议开启：

- Response 或 Assertion 签名，P0 默认要求 Assertion 签名。
- NameID 可用作稳定用户标识。
- 下发用户组属性，用于平台角色映射。

## 3. 测试连接

在身份提供商列表点击 `测试连接`。

成功标准：

- 状态返回成功。
- `last_test_status` 为 `success`。
- 不会在审计中记录原始 `SAMLResponse`、Assertion XML、证书私密材料或 token。

## 4. 登录验证

1. 退出当前账号。
2. 登录页点击 SAML 登录按钮。
3. 跳转到 IdP 完成认证。
4. IdP POST 回平台 ACS。
5. 平台跳转到 `/#/auth/callback?code=...` 并换取平台 JWT/refresh token。
6. 登录后检查当前用户：
   - `source` 应为 `saml:<provider_id>`。
   - 角色应来自角色映射或默认角色。

## 故障定位

- `identity provider unavailable`：检查 IdP metadata、SSO URL、证书、平台公网地址。
- `saml login state not found`：通常是 RelayState 丢失、过期或不是从平台发起的登录。
- `saml request validation failed`：通常是 `InResponseTo` 与平台发起的 AuthnRequest 不匹配。
- 登录成功但角色错误：检查角色映射的 `source_key` 是否与 `Groups Attribute` 一致。

## 当前边界

- 仅支持 SP-Initiated。
- 暂不支持 IdP-Initiated。
- 暂不支持 Single Logout。
- 暂不支持加密 Assertion。
- 暂不支持平台签名 AuthnRequest。
