const assert = require("node:assert/strict");
const fs = require("node:fs");
const test = require("node:test");

function read(file) {
  return fs.readFileSync(file, "utf8");
}

test("Linux install script uploads install reports to the control plane", () => {
  const source = read("scripts/install-agent.sh");

  assert.match(source, /upload_install_report/);
  assert.match(source, /\/api\/agent\/v1\/install-reports/);
  assert.match(source, /registration_token/);
  assert.match(source, /"phase"/);
  assert.match(source, /"status"/);
  assert.match(source, /"summary"/);
  assert.match(source, /"checks"/);
  assert.match(source, /"remediation"/);
});

test("Windows install script uploads install reports to the control plane", () => {
  const source = read("scripts/install-agent.ps1");

  assert.match(source, /Upload-InstallReport/);
  assert.match(source, /\/api\/agent\/v1\/install-reports/);
  assert.match(source, /registration_token/);
  assert.match(source, /phase/);
  assert.match(source, /status/);
  assert.match(source, /summary/);
  assert.match(source, /checks/);
  assert.match(source, /remediation/);
});
