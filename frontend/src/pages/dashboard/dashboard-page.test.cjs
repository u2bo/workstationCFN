const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const pagePath = path.join(process.cwd(), "frontend", "src", "pages", "dashboard", "DashboardPage.tsx");

function readDashboardPage() {
  return fs.readFileSync(pagePath, "utf8");
}

test("dashboard surfaces hardware resource warning count", () => {
  const source = readDashboardPage();
  assert.match(source, /warning_count/);
  assert.match(source, /硬件风险/);
});

test("dashboard online node metric is derived from current node list instead of stale summary fallback", () => {
  const source = readDashboardPage();
  assert.match(source, /const onlineNodeCount\s*=\s*nodes\.filter\(\(item\)\s*=>\s*item\.status\s*===\s*"online"\)\.length/);
  assert.match(source, /<MetricCard\s+title="在线节点"\s+value=\{onlineNodeCount\}/);
  assert.doesNotMatch(source, /dashboard\?\.node_health\?\.online\s*\|\|\s*nodes\.filter/);
});

test("dashboard overview keeps recent tasks under node status and uses an equal-height scrollable incident panel", () => {
  const source = readDashboardPage();
  assert.match(source, /className="[^"]*dashboard-main-grid[^"]*"/);
  assert.match(source, /className="[^"]*dashboard-left-column[^"]*"/);
  assert.match(source, /className="[^"]*dashboard-recent-card[^"]*"/);
  assert.match(source, /className="[^"]*dashboard-alert-card[^"]*"/);
  assert.match(source, /className="[^"]*dashboard-alert-scroll[^"]*"/);
  assert.match(source, /title="节点状态"[\s\S]*title="最近任务"[\s\S]*title="异常与告警"/);
});

test("dashboard recent tasks render a non-empty action label from task type", () => {
  const source = readDashboardPage();
  assert.match(source, /function taskActionLabel/);
  assert.match(source, /row\.action\s*\|\|\s*row\.type\s*\|\|\s*row\.name/);
  assert.match(source, /title:\s*"动作"[\s\S]*render:\s*\(_,\s*row\)\s*=>\s*taskActionLabel\(row\)/);
  assert.doesNotMatch(source, /title:\s*"动作",\s*dataIndex:\s*"action"/);
});
