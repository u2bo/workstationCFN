const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");

function read(file) {
  return fs.readFileSync(path.join(root, file), "utf8");
}

test("service pages derive deployment progress from Kubernetes runtime summary", () => {
  const helper = read("src/utils/serviceRuntime.ts");
  const list = read("src/pages/services/ServicesPage.tsx");
  const detail = read("src/pages/services/ServiceDetailPage.tsx");

  assert.match(helper, /function\s+serviceRuntimeStage/);
  assert.match(helper, /ImagePullBackOff|ErrImagePull/i);
  assert.match(helper, /ContainerCreating|PodInitializing|ContainersNotReady/i);
  assert.match(helper, /phase\s*===\s*"running"[\s\S]*ready\s*===\s*false/);
  assert.match(helper, /serviceDisplayStatus/);
  assert.match(helper, /serviceDisplayHealth/);
  assert.match(helper, /serviceRuntimeMessage/);

  assert.match(list, /serviceDisplayStatus\(row\)/);
  assert.match(list, /serviceDisplayHealth\(row\)/);
  assert.match(detail, /serviceDisplayStatus\(service\)/);
  assert.match(detail, /serviceDisplayHealth\(service\)/);
  assert.match(detail, /serviceRuntimeMessage\(service\)/);
});

test("service deployment supports compute pool scheduling", () => {
  const deploy = read("src/pages/services/DeployPage.tsx");
  const detail = read("src/pages/services/ServiceDetailPage.tsx");

  assert.match(deploy, /scheduling_mode/);
  assert.match(deploy, /pool_id/);
  assert.match(deploy, /computePools/);
  assert.match(deploy, /指定算力池|鎸囧畾绠楀姏姹?/);
  assert.match(deploy, /selected_node/);
  assert.match(deploy, /candidates/);
  assert.match(detail, /scheduling_mode/);
  assert.match(detail, /pool_name|pool_id/);
});

test("service deployment blocks pools rejected by admission", () => {
  const deploy = read("src/pages/services/DeployPage.tsx");

  assert.match(deploy, /admission_status/);
  assert.match(deploy, /reason_code/);
  assert.match(deploy, /disabled:\s*!pool\.admission_status\?\.allowed/);
});
