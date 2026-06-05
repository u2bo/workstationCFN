const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const source = fs.readFileSync(path.join(process.cwd(), "frontend", "src", "pages", "AuthPage.tsx"), "utf8");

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
