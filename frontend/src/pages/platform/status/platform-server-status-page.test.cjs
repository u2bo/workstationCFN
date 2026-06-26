const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("platform server status page is wired into menu route permissions and app routing", () => {
  const app = read("src/App.tsx");
  const shellConfig = read("src/app-shell-config.ts");
  const permissions = read("src/utils/permissions.ts");

  assert.match(app, /PlatformServerStatusPage/);
  assert.match(app, /hash === "#\/platform\/server"/);
  assert.match(app, /permissionCodes\.platformServerView/);

  assert.match(shellConfig, /platformServerView:\s*"platform\.server\.view"/);
  assert.match(shellConfig, /platform-server/);
  assert.match(shellConfig, /服务状态配置/);
  assert.match(shellConfig, /平台管理/);

  assert.match(permissions, /platformServerView:\s*"platform\.server\.view"/);
  assert.match(permissions, /platformServerManage:\s*"platform\.server\.manage"/);
  assert.match(permissions, /查看服务状态配置/);
  assert.match(permissions, /修改服务状态配置/);
});

test("platform server status page calls status config component and preflight APIs", () => {
  const page = read("src/pages/platform/status/PlatformServerStatusPage.tsx");
  const client = read("src/api/client.ts");

  for (const method of [
    "platformServerStatus",
    "platformServerConfig",
    "platformUpdateServerConfig",
    "platformServerPreflight",
    "platformPreflightReports",
    "platformServerComponents"
  ]) {
    assert.match(page, new RegExp(`apiClient\\.${method}`));
    assert.match(client, new RegExp(`${method}:`));
  }
});

test("platform server status page uses the standard vertical page spacing", () => {
  const page = read("src/pages/platform/status/PlatformServerStatusPage.tsx");
  const theme = read("src/styles/theme.css");

  assert.match(page, /className="page-stack platform-server-page"/);
  assert.match(theme, /\.page-stack\s*\{[\s\S]*gap:\s*18px/);
});

test("platform server status page protects readonly fields and pending restart state", () => {
  const page = read("src/pages/platform/status/PlatformServerStatusPage.tsx");

  assert.match(page, /disabled=\{!item\.editable \|\| !canManage\}/);
  assert.match(page, /待重启生效/);
  assert.match(page, /requires_restart/);
  assert.match(page, /has_pending_restart/);
  assert.match(page, /onClick=\{\(\) => saveConfigMutation\.mutate\(\)\}/);
});

test("platform server status types describe runtime config components and preflight reports", () => {
  const types = read("src/types.ts");

  assert.match(types, /export interface PlatformServerStatus/);
  assert.match(types, /has_pending_restart: boolean/);
  assert.match(types, /export interface ComponentStatus/);
  assert.match(types, /export interface PreflightReportListResponse/);
});
