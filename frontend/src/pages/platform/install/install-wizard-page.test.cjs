const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("app sends uninitialized systems to the first-run install wizard", () => {
  const app = read("src/App.tsx");

  assert.match(app, /InstallWizardPage/);
  assert.match(app, /bootstrapQuery\.data\?\.initialized === false && hash !== "#\/install"[\s\S]*navigate\("#\/install"\)/);
  assert.match(app, /bootstrapQuery\.data\?\.initialized === false[\s\S]*<InstallWizardPage navigate=\{navigate\}/);
  assert.doesNotMatch(app, /bootstrapQuery\.data\?\.initialized === false && hash !== "#\/setup"[\s\S]*navigate\("#\/setup"\)/);
});

test("install wizard uses install APIs and prevents blocked completion", () => {
  const page = read("src/pages/platform/install/InstallWizardPage.tsx");

  assert.match(page, /apiClient\.installState/);
  assert.match(page, /apiClient\.installPreflight/);
  assert.match(page, /apiClient\.installValidateConfig/);
  assert.match(page, /apiClient\.installComplete/);
  assert.match(page, /severity === "blocked"/);
  assert.match(page, /hasBlockingPreflight/);
  assert.match(page, /disabled=\{hasBlockingPreflight \|\| completeMutation\.isPending\}/);
});

test("install wizard validates password confirmation before completion", () => {
  const page = read("src/pages/platform/install/InstallWizardPage.tsx");

  assert.match(page, /confirm_password/);
  assert.match(page, /两次输入的密码不一致/);
  assert.match(page, /dependencies=\{\["password"\]\}/);
});

test("frontend api client exposes unauthenticated install wizard endpoints", () => {
  const client = read("src/api/client.ts");

  for (const endpoint of [
    "/api/v1/install/state",
    "/api/v1/install/preflight",
    "/api/v1/install/validate-config",
    "/api/v1/install/complete"
  ]) {
    assert.match(client, new RegExp(endpoint.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
  }
  assert.match(client, /installState:\s*\(\) => request<InstallStateResponse>\([^)]*auth:\s*false/);
  assert.match(client, /installPreflight:\s*\(\) => request<PreflightReport>\([^)]*auth:\s*false/);
  assert.match(client, /installValidateConfig/);
  assert.match(client, /installComplete/);
});
