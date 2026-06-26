const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");

test("compute quota management pages are wired into routes navigation API and permissions", () => {
  const app = fs.readFileSync("frontend/src/App.tsx", "utf8");
  const shell = fs.readFileSync("frontend/src/app-shell-config.ts", "utf8");
  const types = fs.readFileSync("frontend/src/types.ts", "utf8");
  const client = fs.readFileSync("frontend/src/api/client.ts", "utf8");
  const permissions = fs.readFileSync("frontend/src/utils/permissions.ts", "utf8");
  const page = fs.existsSync("frontend/src/pages/compute/quotas/ComputeQuotasPage.tsx")
    ? fs.readFileSync("frontend/src/pages/compute/quotas/ComputeQuotasPage.tsx", "utf8")
    : "";
  const detail = fs.existsSync("frontend/src/pages/compute/quotas/ComputeQuotaDetailPage.tsx")
    ? fs.readFileSync("frontend/src/pages/compute/quotas/ComputeQuotaDetailPage.tsx", "utf8")
    : "";

  assert.match(app, /ComputeQuotasPage/);
  assert.match(app, /ComputeQuotaDetailPage/);
  assert.match(app, /compute-quotas/);
  assert.match(shell, /额度管理/);
  assert.match(shell, /compute_quotas:view/);
  assert.match(permissions, /computeQuotasView/);
  assert.match(types, /ComputeQuotaPolicy/);
  assert.match(client, /computeQuotas/);
  assert.match(client, /computeQuotaDetail/);
  assert.match(client, /createComputeQuota/);
  assert.match(client, /updateComputeQuota/);
  assert.match(client, /deleteComputeQuota/);
  assert.match(page, /apiClient\.computeQuotas/);
  assert.match(page, /apiClient\.createComputeQuota/);
  assert.match(page, /apiClient\.updateComputeQuota/);
  assert.match(page, /apiClient\.deleteComputeQuota/);
  assert.match(detail, /apiClient\.computeQuotaDetail/);
});

test("compute quota pages use shared console table and quota scope controls", () => {
  const page = fs.existsSync("frontend/src/pages/compute/quotas/ComputeQuotasPage.tsx")
    ? fs.readFileSync("frontend/src/pages/compute/quotas/ComputeQuotasPage.tsx", "utf8")
    : "";
  const detail = fs.existsSync("frontend/src/pages/compute/quotas/ComputeQuotaDetailPage.tsx")
    ? fs.readFileSync("frontend/src/pages/compute/quotas/ComputeQuotaDetailPage.tsx", "utf8")
    : "";

  assert.match(page, /ConsoleTable/);
  assert.match(page, /scope_type/);
  assert.match(page, /max_active_tasks/);
  assert.match(page, /max_queued_tasks/);
  assert.match(page, /max_gpu_count/);
  assert.match(page, /max_npu_count/);
  assert.match(page, /max_cpu_milli/);
  assert.match(page, /max_memory_bytes/);
  assert.match(page, /Select/);
  assert.match(page, /InputNumber/);
  assert.match(detail, /blocked_tasks/);
  assert.match(detail, /usage/);
  assert.match(detail, /remaining/);
});
