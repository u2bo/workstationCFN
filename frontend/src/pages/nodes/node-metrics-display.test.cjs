const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("node detail renders collected accelerator and diagnostic evidence", () => {
  const source = read("src/pages/nodes/NodeDetailPage.tsx");
  const types = read("src/types.ts");

  assert.match(source, /node\?\.accelerators/);
  assert.match(source, /node\?\.diagnostics/);
  assert.match(source, /driver_version/);
  assert.match(source, /runtime_version/);
  assert.match(source, /temperature_celsius/);
  assert.match(source, /power_watts/);
  assert.match(source, /硬件拓扑/);
  assert.match(source, /能耗与温度/);
  assert.match(source, /network_rx_bytes/);
  assert.match(source, /fan_speed_percent/);
  assert.match(source, /pci_bus_id/);
  assert.match(types, /interface NodeNetworkInterface/);
  assert.match(types, /interface NodeHardwareTopologySummary/);
  assert.match(source, /raw/);
});

test("node accelerator type includes extended topology and energy fields", () => {
  const source = read("src/types.ts");

  assert.match(source, /pci_bus_id\?: string/);
  assert.match(source, /numa_node\?: number/);
  assert.match(source, /fan_speed_percent\?: number/);
  assert.match(source, /power_limit_watts\?: number/);
  assert.match(source, /vbios_version\?: string/);
  assert.match(source, /compute_mode\?: string/);
  assert.match(source, /mig_mode\?: string/);
});

test("dashboard renders real resource and accelerator summaries from overview API", () => {
  const source = read("src/pages/dashboard/DashboardPage.tsx");

  assert.match(source, /avg_cpu_usage/);
  assert.match(source, /avg_memory_usage/);
  assert.match(source, /avg_disk_usage/);
  assert.match(source, /avg_gpu_utilization/);
  assert.match(source, /gpu_total/);
  assert.match(source, /npu_total/);
});
