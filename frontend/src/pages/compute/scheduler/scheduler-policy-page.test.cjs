const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("scheduler policy page is routed and wired to API permissions", () => {
  assert.match(read("src/types.ts"), /ComputeSchedulerPolicy/);
  assert.match(read("src/types.ts"), /ComputeSchedulerPolicyResponse/);
  assert.match(read("src/api/client.ts"), /computeSchedulerPolicy/);
  assert.match(read("src/api/client.ts"), /updateComputeSchedulerPolicy/);
  assert.match(read("src/api/client.ts"), /computeReservations/);
  assert.match(read("src/api/client.ts"), /nodeComputeReservations/);
  assert.match(read("src/utils/permissions.ts"), /tasks:scheduler:view/);
  assert.match(read("src/utils/permissions.ts"), /tasks:scheduler:update/);
  assert.match(read("src/utils/permissions.ts"), /tasks:reservations:view/);
  assert.match(read("src/app-shell-config.ts"), /#\/tasks\/scheduler-policy/);
  assert.match(read("src/App.tsx"), /SchedulerPolicyPage/);
  assert.equal(fs.existsSync(path.join(root, "src/pages/compute/scheduler/SchedulerPolicyPage.tsx")), true);
});

test("scheduler policy page exposes editable governance timeout and reservation fields", () => {
  const source = read("src/pages/compute/scheduler/SchedulerPolicyPage.tsx");
  assert.match(source, /max_active_tasks/);
  assert.match(source, /max_active_tasks_per_node/);
  assert.match(source, /queued_timeout_seconds/);
  assert.match(source, /scheduling_timeout_seconds/);
  assert.match(source, /running_timeout_seconds/);
  assert.match(source, /orphan_reservation_grace_seconds/);
  assert.match(source, /manual_node_selection_enabled/);
  assert.match(source, /manual_node_unavailable_policy/);
  assert.match(source, /updateComputeSchedulerPolicy/);
});
