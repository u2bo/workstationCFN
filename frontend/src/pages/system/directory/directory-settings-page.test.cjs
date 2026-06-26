const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");
const exists = (file) => fs.existsSync(path.join(root, file));

test("directory settings page is wired into system menu routing and permissions", () => {
  assert.equal(exists("src/pages/system/directory/DirectorySettingsPage.tsx"), true);

  const app = read("src/App.tsx");
  const shell = read("src/app-shell-config.ts");
  const permissions = read("src/utils/permissions.ts");

  assert.match(app, /DirectorySettingsPage/);
  assert.match(app, /hash === "#\/system\/directory"/);
  assert.match(app, /permissionCodes\.directoryView/);
  assert.match(app, /"directory":\s*<ClusterOutlined \/>/);

  assert.match(shell, /directoryView:\s*"directory:view"/);
  assert.match(shell, /key:\s*"directory"/);
  assert.match(shell, /route:\s*"#\/system\/directory"/);

  for (const code of ["directory:view", "directory:manage", "directory:test"]) {
    assert.match(permissions, new RegExp(code.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
  }
  assert.match(permissions, /directory:\s*"企业账号"/);
  assert.match(permissions, /permission\.startsWith\("directory:"\)[\s\S]*"directory"/);
});

test("directory settings page calls settings tests and role mapping APIs", () => {
  const page = read("src/pages/system/directory/DirectorySettingsPage.tsx");

  for (const method of [
    "directorySettings",
    "updateDirectorySettings",
    "testDirectoryConnection",
    "testDirectoryLogin",
    "directoryRoleMappings",
    "createDirectoryRoleMapping",
    "updateDirectoryRoleMapping",
    "deleteDirectoryRoleMapping",
    "roles"
  ]) {
    assert.match(page, new RegExp(`apiClient\\.${method}`));
  }
});

test("directory settings page does not echo bind password and supports saved secret state", () => {
  const page = read("src/pages/system/directory/DirectorySettingsPage.tsx");

  assert.match(page, /bind_password_set/);
  assert.match(page, /bind_password\?:\s*string/);
  assert.match(page, /name="bind_password"/);
  assert.match(page, /Password/);
  assert.match(page, /placeholder=\{settings\?\.bind_password_set/);
  assert.match(page, /if \(values\.bind_password\)/);
  assert.doesNotMatch(page, /bind_password:\s*settings\.bind_password/);
});

test("directory role mappings use the shared table operation style", () => {
  const page = read("src/pages/system/directory/DirectorySettingsPage.tsx");

  assert.match(page, /ConsoleTable<DirectoryRoleMapping>/);
  assert.match(page, /OperationLinks/);
  assert.match(page, /fixed:\s*"right"/);
  assert.match(page, /operationColumnWidth/);
  assert.match(page, /ellipsis:\s*true/);
  assert.match(page, /<Tooltip title=\{value\}>/);
  assert.doesNotMatch(page, /<Table(?:<|\s)/);
});
