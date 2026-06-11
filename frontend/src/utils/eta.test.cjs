const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");

function read(file) {
  return fs.readFileSync(path.join(root, file), "utf8");
}

function exists(file) {
  return fs.existsSync(path.join(root, file));
}

test("compute task ETA helpers centralize labels and tooltips", () => {
  assert.equal(exists("src/utils/eta.ts"), true, "src/utils/eta.ts should exist");
  const source = read("src/utils/eta.ts");

  assert.match(source, /formatEtaWaitRange/);
  assert.match(source, /etaStatusLabel/);
  assert.match(source, /etaConfidenceLabel/);
  assert.match(source, /etaTooltipText/);
  assert.match(source, /estimated_wait_seconds_min/);
  assert.match(source, /estimated_wait_seconds_max/);
  assert.match(source, /blocking_reason/);
});

test("compute task types expose structured ETA response", () => {
  const types = read("src/types.ts");

  assert.match(types, /interface ComputeTaskEta/);
  assert.match(types, /"estimated"/);
  assert.match(types, /"insufficient_data"/);
  assert.match(types, /"blocked"/);
  assert.match(types, /eta\?: ComputeTaskEta/);
});

test("shared formatting exposes duration range formatter", () => {
  const format = read("src/utils/format.ts");

  assert.match(format, /formatDurationRangeSeconds/);
  assert.match(format, /formatDurationSeconds\(min\)/);
  assert.match(format, /formatDurationSeconds\(max\)/);
});
