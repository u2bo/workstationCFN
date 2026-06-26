const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("role permission grouping follows the current menu order", () => {
  const permissions = read("src/utils/permissions.ts");

  assert.match(permissions, /permissionGroupOrder/);
  assert.match(
    permissions,
    /"dashboard"[\s\S]*"compute-pools"[\s\S]*"queues"[\s\S]*"nodes"[\s\S]*"platform"[\s\S]*"tasks-scheduler-policy"[\s\S]*"compute_quotas"[\s\S]*"services"[\s\S]*"tasks"[\s\S]*"ops"[\s\S]*"alerts"[\s\S]*"logs"[\s\S]*"users"[\s\S]*"roles"/
  );
  assert.match(permissions, /platform:\s*"平台管理"/);
  assert.match(permissions, /permission === permissionCodes\.nodesJoin[\s\S]*"platform"/);
  assert.match(permissions, /permission\.startsWith\("backup:"\)[\s\S]*"platform"/);
  assert.match(permissions, /permissionGroupRows/);
  assert.match(permissions, /tasks:scheduler/);
});

test("role create and edit use a categorized permission table with per-group actions", () => {
  const rolesPage = read("src/pages/system/roles/RolesPage.tsx");

  assert.match(rolesPage, /<ConsoleTable<PermissionGroupRow>/);
  assert.match(rolesPage, /permissionGroupRows/);
  assert.doesNotMatch(rolesPage, /localeCompare/);
  assert.match(rolesPage, /title:\s*"分类"/);
  assert.match(rolesPage, /title:\s*"权限"/);
  assert.match(rolesPage, /全选本类/);
  assert.match(rolesPage, /清空本类/);
  assert.match(rolesPage, /className="permission-chooser-table"/);
  assert.match(rolesPage, /<PermissionChooser permissions={permissionCatalog} \/>/);
});

test("backup restore permissions are exposed for role management", () => {
  const permissions = read("src/utils/permissions.ts");

  for (const code of ["backup:view", "backup:create", "backup:download", "backup:delete", "backup:restore", "backup:policy:update"]) {
    assert.match(permissions, new RegExp(`"${code}"`));
  }
  assert.match(permissions, /\[permissionCodes\.backupView\]/);
  assert.match(permissions, /\[permissionCodes\.backupCreate\]/);
  assert.match(permissions, /\[permissionCodes\.backupDownload\]/);
  assert.match(permissions, /\[permissionCodes\.backupDelete\]/);
  assert.match(permissions, /\[permissionCodes\.backupRestore\]/);
  assert.match(permissions, /\[permissionCodes\.backupPolicyUpdate\]/);
});

test("resource topology permission appears after overview in role permission grouping", () => {
  const permissions = read("src/utils/permissions.ts");

  assert.match(
    permissions,
    /"dashboard"[\s\S]*"topology"[\s\S]*"compute-pools"[\s\S]*"queues"[\s\S]*"nodes"[\s\S]*"platform"/
  );
  assert.match(permissions, /topology:\s*"资源拓扑"/);
  assert.match(permissions, /\[permissionCodes\.topologyView\]:\s*"查看资源拓扑"/);
});
