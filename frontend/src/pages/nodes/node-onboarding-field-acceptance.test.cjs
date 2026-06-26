const assert = require("node:assert/strict");
const fs = require("node:fs");
const test = require("node:test");

function read(file) {
  return fs.readFileSync(file, "utf8");
}

test("node onboarding types and API client expose install reports and scan controls", () => {
  const types = read("frontend/src/types.ts");
  const client = read("frontend/src/api/client.ts");

  assert.match(types, /interface AgentInstallReport/);
  assert.match(types, /interface NodeOnboardingState/);
  assert.match(types, /AgentInstallReportsResponse/);
  assert.match(types, /progress_percent/);
  assert.match(types, /scanned_count/);
  assert.match(types, /cancel_requested_at/);

  assert.match(client, /nodeInstallReports/);
  assert.match(client, /discoveryCandidateInstallReports/);
  assert.match(client, /cancelDiscoveryScan/);
  assert.match(client, /scan_job_id/);
});

test("discovery page shows scan progress, onboarding state, and report summaries", () => {
  const source = read("frontend/src/pages/nodes/NodeDiscoveryPage.tsx");

  assert.match(source, /activeScanJobId/);
  assert.match(source, /progress_percent/);
  assert.match(source, /scanned_count/);
  assert.match(source, /cancelDiscoveryScan/);
  assert.match(source, /onboarding\??\.stage/);
  assert.match(source, /onboarding\??\.next_action/);
  assert.match(source, /installReports/);
  assert.match(source, /scan_job_id/);
});

test("node detail page shows onboarding and recent install reports", () => {
  const source = read("frontend/src/pages/nodes/NodeDetailPage.tsx");

  assert.match(source, /nodeInstallReports/);
  assert.match(source, /installReports/);
  assert.match(source, /onboarding\??\.stage/);
  assert.match(source, /onboarding\??\.next_action/);
  assert.match(source, /basic collection/i);
  assert.match(source, /k3s/i);
});
