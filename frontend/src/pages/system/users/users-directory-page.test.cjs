const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("users page displays local and directory account identity fields", () => {
  const page = read("src/pages/system/users/UsersPage.tsx");
  const types = read("src/types.ts");

  for (const field of ["source", "external_dn", "external_username", "email", "last_directory_login_at"]) {
    assert.match(types, new RegExp(`${field}\\?:`));
    assert.match(page, new RegExp(`row\\.${field}|user\\.${field}|${field}`));
  }

  assert.match(page, /function isDirectoryUser/);
  assert.match(page, /function userSourceTag/);
  assert.match(page, /title:\s*"来源"/);
  assert.match(page, /title:\s*"企业账号"/);
  assert.match(page, /Tooltip/);
  assert.match(page, /ellipsis/);
});

test("users page does not offer local password reset for directory users", () => {
  const page = read("src/pages/system/users/UsersPage.tsx");

  assert.match(page, /directoryUserPasswordDisabledReason/);
  assert.match(page, /isDirectoryUser\(row\)/);
  assert.match(page, /canResetPassword\s*&&\s*!isDirectoryUser\(row\)/);
  assert.match(page, /企业账号密码由外部目录管理/);
});
