const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("directory frontend types and api client are exposed", () => {
  const types = read("src/types.ts");
  const client = read("src/api/client.ts");

  for (const typeName of [
    "LoginOptions",
    "DirectorySettings",
    "DirectoryRoleMapping",
    "DirectoryLoginTestResult"
  ]) {
    assert.match(types, new RegExp(`interface\\s+${typeName}`));
  }

  for (const field of [
    "source",
    "external_dn",
    "external_username",
    "email",
    "last_directory_login_at"
  ]) {
    assert.match(types, new RegExp(`${field}\\??:`));
  }

  for (const method of [
    "loginOptions",
    "ldapLogin",
    "directorySettings",
    "updateDirectorySettings",
    "testDirectoryConnection",
    "testDirectoryLogin",
    "directoryRoleMappings",
    "createDirectoryRoleMapping",
    "updateDirectoryRoleMapping",
    "deleteDirectoryRoleMapping"
  ]) {
    assert.match(client, new RegExp(`${method}:`));
  }

  for (const route of [
    "/api/v1/auth/login-options",
    "/api/v1/auth/ldap-login",
    "/api/v1/directory/settings",
    "/api/v1/directory/test-connection",
    "/api/v1/directory/test-login",
    "/api/v1/directory/role-mappings"
  ]) {
    assert.match(client, new RegExp(route.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
  }
});
