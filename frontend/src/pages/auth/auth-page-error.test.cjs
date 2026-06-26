const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const source = fs.readFileSync(path.join(process.cwd(), "frontend", "src", "pages", "auth", "AuthPage.tsx"), "utf8");

test("login form surfaces authentication errors to the user", () => {
  assert.match(source, /useState/);
  assert.match(source, /loginError/);
  assert.match(source, /try\s*\{/);
  assert.match(source, /catch\s*\(/);
  assert.match(source, /setFields/);
  assert.match(source, /Alert/);
  assert.match(source, /账号或密码不正确|登录失败/);
});

test("login form prevents double submit while authentication is pending", () => {
  assert.match(source, /isSubmitting/);
  assert.match(source, /loading=\{isSubmitting\}/);
  assert.match(source, /disabled=\{isSubmitting\}/);
});

test("login form supports enterprise directory login switch", () => {
  assert.match(source, /apiClient\s*\.\s*loginOptions/);
  assert.match(source, /apiClient\.ldapLogin/);
  assert.match(source, /Segmented/);
  assert.match(source, /default_login_method/);
  assert.match(source, /ldap_enabled/);
  assert.match(source, /loginMethod === "ldap"/);
  assert.match(source, /mode === "setup"[\s\S]*return/);
  assert.match(source, /DIRECTORY_UNAVAILABLE/);
  assert.match(source, /ENTERPRISE_LOGIN_FAILED_MESSAGE/);
});

test("login form supports redirect identity providers", () => {
  assert.match(source, /providers/);
  assert.match(source, /login_mode/);
  assert.match(source, /apiClient\.idpAuthorizeUrl/);
  assert.match(source, /window\.location\.href/);
  assert.match(source, /external_login_error/);
});
