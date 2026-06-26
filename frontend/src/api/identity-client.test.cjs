const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const source = fs.readFileSync(path.join(process.cwd(), "frontend", "src", "api", "client.ts"), "utf8");

test("api client exposes identity provider management and login APIs", () => {
  for (const name of [
    "identityProviders",
    "createIdentityProvider",
    "updateIdentityProvider",
    "testIdentityProviderConnection",
    "identityProviderMappings",
    "createIdentityProviderMapping",
    "updateIdentityProviderMapping",
    "deleteIdentityProviderMapping",
    "idpAuthorizeUrl",
    "exchangeIdentityLogin"
  ]) {
    assert.match(source, new RegExp(`${name}\\s*:`), `${name} is missing`);
  }
  assert.match(source, /\/api\/v1\/identity-providers/);
  assert.match(source, /\/api\/v1\/auth\/idp\/\$\{providerId\}\/authorize-url/);
  assert.match(source, /\/api\/v1\/auth\/idp\/exchange/);
});

const types = fs.readFileSync(path.join(process.cwd(), "frontend", "src", "types.ts"), "utf8");

test("frontend identity provider contract includes SAML configuration", () => {
  assert.match(types, /IdentityProviderSAMLConfig/);
  assert.match(types, /type:\s*"oidc"\s*\|\s*"ldap"\s*\|\s*"oauth2"\s*\|\s*"saml"/);
  assert.match(types, /saml\?:\s*IdentityProviderSAMLConfig/);
  for (const field of [
    "sp_entity_id",
    "acs_url",
    "idp_metadata_xml",
    "idp_sso_url",
    "idp_certificate",
    "username_attribute",
    "groups_attribute",
    "require_signed_assertion"
  ]) {
    assert.match(types, new RegExp(field));
  }
});
