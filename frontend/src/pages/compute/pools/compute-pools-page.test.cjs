const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("compute pool management is wired into frontend shell API and permissions", () => {
  assert.match(read("src/types.ts"), /ComputePool/);
  assert.match(read("src/api/client.ts"), /computePools/);
  assert.match(read("src/api/client.ts"), /computePoolDetail/);
  assert.match(read("src/api/client.ts"), /updateComputePoolNodes/);
  assert.match(read("src/utils/permissions.ts"), /compute-pools:view/);
  assert.match(read("src/app-shell-config.ts"), /compute-pools/);
  assert.match(read("src/App.tsx"), /ComputePoolsPage/);
  assert.match(read("src/App.tsx"), /ComputePoolDetailPage/);
  assert.equal(fs.existsSync(path.join(root, "src/pages/compute/pools/ComputePoolsPage.tsx")), true);
  assert.equal(fs.existsSync(path.join(root, "src/pages/compute/pools/ComputePoolDetailPage.tsx")), true);
});

test("compute pool pages expose overview detail membership and reservation state", () => {
  const list = read("src/pages/compute/pools/ComputePoolsPage.tsx");
  const detail = read("src/pages/compute/pools/ComputePoolDetailPage.tsx");
  assert.match(list, /title="算力池化"/);
  assert.match(list, /ConsoleTable/);
  assert.match(list, /createComputePool/);
  assert.match(list, /deleteComputePool/);
  assert.match(list, /node_count/);
  assert.match(list, /schedulable_node_count/);
  assert.match(list, /reserved_gpu_count/);
  assert.match(detail, /updateComputePoolNodes/);
  assert.match(detail, /reservations/);
  assert.match(detail, /active_task_count/);
});

test("compute pool overview supports deletion and localized modal actions", () => {
  const list = read("src/pages/compute/pools/ComputePoolsPage.tsx");
  const detail = read("src/pages/compute/pools/ComputePoolDetailPage.tsx");
  const operationLinks = read("src/components/OperationLinks.tsx");

  assert.match(list, /canDelete/);
  assert.match(list, /deleteComputePool/);
  assert.match(list, /key:\s*"delete"/);
  assert.match(list, /label:\s*"删除"/);
  assert.match(list, /computePoolDeleteDisabledReason/);
  assert.match(list, /DEFAULT_POOL_PROTECTED/);
  assert.match(list, /tooltip:\s*deleteDisabledReason/);
  assert.match(detail, /deleteComputePool/);
  assert.match(detail, /computePoolDeleteDisabledReason/);
  assert.match(operationLinks, /tooltip\?:/);
  assert.match(list, /okText="确认"/);
  assert.match(list, /cancelText="取消"/);
});

test("compute pool pages expose admission rules and resource model", () => {
  const list = read("src/pages/compute/pools/ComputePoolsPage.tsx");
  const detail = read("src/pages/compute/pools/ComputePoolDetailPage.tsx");
  const types = read("src/types.ts");

  assert.match(types, /ComputePoolAdmissionStatus/);
  assert.match(types, /ComputePoolResourceModel/);
  assert.match(list, /schedulable/);
  assert.match(list, /maintenance_enabled/);
  assert.match(list, /allowed_task_types/);
  assert.match(list, /default_queue_id/);
  assert.match(detail, /admission_status/);
  assert.match(detail, /resource_model/);
});

test("compute pool detail surfaces topology readiness in resource model", () => {
  const detail = read("src/pages/compute/pools/ComputePoolDetailPage.tsx");
  const types = read("src/types.ts");

  assert.match(types, /topology_ready_node_count/);
  assert.match(types, /high_speed_nic_count/);
  assert.match(types, /rdma_capable_node_count/);
  assert.match(detail, /拓扑就绪节点/);
  assert.match(detail, /高速网卡\/RDMA/);
});
