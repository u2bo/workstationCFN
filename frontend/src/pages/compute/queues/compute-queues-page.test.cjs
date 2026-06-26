const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");
const exists = (file) => fs.existsSync(path.join(root, file));

test("compute queue management pages are wired into routes navigation API and permissions", () => {
  assert.equal(exists("src/pages/compute/queues/ComputeQueuesPage.tsx"), true);
  assert.equal(exists("src/pages/compute/queues/ComputeQueueDetailPage.tsx"), true);

  const app = read("src/App.tsx");
  assert.match(app, /ComputeQueuesPage/);
  assert.match(app, /ComputeQueueDetailPage/);
  assert.match(app, /#\/compute-queues/);

  const shell = read("src/app-shell-config.ts");
  assert.match(shell, /key:\s*"compute-queues"/);
  assert.match(shell, /label:\s*"队列管理"/);

  const client = read("src/api/client.ts");
  assert.match(client, /computeQueues/);
  assert.match(client, /\/api\/v1\/compute-queues/);
  assert.match(client, /updateComputeTaskPriority/);

  const permissions = read("src/utils/permissions.ts");
  for (const code of ["queues:view", "queues:create", "queues:update", "queues:delete", "queues:pause", "queues:operate_tasks"]) {
    assert.match(permissions, new RegExp(code.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
  }
});

test("compute queue pages use shared console table and fixed operation links", () => {
  for (const file of ["src/pages/compute/queues/ComputeQueuesPage.tsx", "src/pages/compute/queues/ComputeQueueDetailPage.tsx"]) {
    const source = read(file);
    assert.match(source, /ConsoleTable/);
    assert.match(source, /OperationLinks/);
    assert.match(source, /fixed:\s*"right"/);
    assert.doesNotMatch(source, /<Table(?:<|\s)/);
  }
});

test("compute queue pages expose protected delete actions in list and detail", () => {
  const list = read("src/pages/compute/queues/ComputeQueuesPage.tsx");
  const detail = read("src/pages/compute/queues/ComputeQueueDetailPage.tsx");
  const operationLinks = read("src/components/OperationLinks.tsx");

  assert.match(list, /canDelete/);
  assert.match(list, /deleteQueue/);
  assert.match(list, /computeQueueDeleteDisabledReason/);
  assert.match(list, /DEFAULT_QUEUE_PROTECTED/);
  assert.match(list, /tooltip:\s*deleteDisabledReason/);
  assert.match(detail, /deleteQueue/);
  assert.match(detail, /computeQueueDeleteDisabledReason/);
  assert.match(operationLinks, /tooltip\?:/);
});
