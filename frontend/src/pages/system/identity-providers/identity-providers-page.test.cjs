const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");
const exists = (file) => fs.existsSync(path.join(root, file));

test("identity providers page is wired into system routing", () => {
  assert.equal(exists("src/pages/system/identity-providers/IdentityProvidersPage.tsx"), true);
  const app = read("src/App.tsx");
  const shell = read("src/app-shell-config.ts");

  assert.match(app, /IdentityProvidersPage/);
  assert.match(app, /#\/system\/identity-providers/);
  assert.match(app, /permissionCodes\.identityProviderView/);
  assert.match(shell, /key:\s*"identity-providers"/);
  assert.match(shell, /route:\s*"#\/system\/identity-providers"/);
});

test("identity providers page exposes OIDC configuration and mapping operations", () => {
  const page = read("src/pages/system/identity-providers/IdentityProvidersPage.tsx");

  for (const text of ["身份提供商", "新建身份提供商", "Issuer URL", "Client ID", "Client Secret", "Redirect URI", "读取 Discovery", "测试连接", "角色映射"]) {
    assert.match(page, new RegExp(text));
  }
  assert.doesNotMatch(page, /新建 OIDC/);

  for (const method of [
    "identityProviders",
    "createIdentityProvider",
    "updateIdentityProvider",
    "deleteIdentityProvider",
    "testIdentityProviderConnection",
    "identityProviderMappings",
    "createIdentityProviderMapping",
    "updateIdentityProviderMapping",
    "deleteIdentityProviderMapping",
    "roles"
  ]) {
    assert.match(page, new RegExp(`apiClient\\.${method}`));
  }
});

test("identity providers page exposes SAML configuration fields", () => {
  const page = read("src/pages/system/identity-providers/IdentityProvidersPage.tsx");

  for (const text of [
    "SAML",
    "SP Entity ID",
    "ACS URL",
    "IdP Metadata XML",
    "IdP SSO URL",
    "IdP Certificate",
    "NameID Format",
    "Username Attribute",
    "Groups Attribute"
  ]) {
    assert.match(page, new RegExp(text));
  }

  assert.match(page, /provider_type/);
  assert.match(page, /providerType/);
  assert.match(page, /saml:\s*\{/);
});

test("identity providers SAML config accepts metadata XML or manual fields", () => {
  const page = read("src/pages/system/identity-providers/IdentityProvidersPage.tsx");

  assert.match(page, /validateSamlIdPConfig/);
  assert.match(page, /getFieldValue\("idp_metadata_xml"\)/);
  assert.match(page, /getFieldValue\("idp_sso_url"\)/);
  assert.match(page, /getFieldValue\("idp_certificate"\)/);
  assert.doesNotMatch(page, /name="idp_sso_url" label="IdP SSO URL" rules=\{\[\{ required:/);
  assert.doesNotMatch(page, /name="idp_certificate" label="IdP Certificate" rules=\{\[\{ required:/);
  assert.doesNotMatch(page, /name="idp_metadata_xml" label="IdP Metadata XML" rules=\{\[\{ required:/);
});

test("identity providers page uses shared enterprise table operation style", () => {
  const page = read("src/pages/system/identity-providers/IdentityProvidersPage.tsx");
  assert.match(page, /ConsoleTable<IdentityProvider>/);
  assert.match(page, /ConsoleTable<IdentityProviderMapping>/);
  assert.match(page, /OperationLinks/);
  assert.match(page, /fixed:\s*"right"/);
  assert.match(page, /ellipsis:\s*true/);
});
