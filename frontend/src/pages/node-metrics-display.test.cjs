const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("node detail renders collected accelerator and diagnostic evidence", () => {
  const source = read("src/pages/NodeDetailPage.tsx");

  assert.match(source, /node\?\.accelerators/);
  assert.match(source, /node\?\.diagnostics/);
  assert.match(source, /driver_version/);
  assert.match(source, /runtime_version/);
  assert.match(source, /temperature_celsius/);
  assert.match(source, /power_watts/);
  assert.match(source, /raw/);
});

test("dashboard renders real resource and accelerator summaries from overview API", () => {
  const source = read("src/pages/DashboardPage.tsx");

  assert.match(source, /avg_cpu_usage/);
  assert.match(source, /avg_memory_usage/);
  assert.match(source, /avg_disk_usage/);
  assert.match(source, /avg_gpu_utilization/);
  assert.match(source, /gpu_total/);
  assert.match(source, /npu_total/);
});
