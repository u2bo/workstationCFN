const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("audit events page exposes filters, table, detail drawer and csv export", () => {
  const page = read("src/pages/ops/audit/AuditEventsPage.tsx");
  const client = read("src/api/client.ts");
  const types = read("src/types.ts");
  const shell = read("src/app-shell-config.ts");
  const app = read("src/App.tsx");

  assert.match(page, /AuditEventsPage/);
  assert.match(page, /auditEvents/);
  assert.match(page, /auditEventsExportUrl/);
  assert.match(page, /Drawer/);
  assert.match(page, /ConsoleTable<AuditEvent>/);
  assert.match(page, /client_type/);
  assert.match(page, /change_summary/);
  assert.match(page, /metadata/);
  assert.match(client, /x-workstation-client/);
  assert.match(client, /auditEvents/);
  assert.match(client, /auditEvent/);
  assert.match(client, /audit-events\/export\.csv/);
  assert.match(types, /export interface AuditEvent/);
  assert.match(types, /export interface AuditEventDetail/);
  assert.match(types, /export interface AuditEventsResponse/);
  assert.match(shell, /auditView:\s*"audit:view"/);
  assert.match(shell, /audit-events/);
  assert.match(app, /AuditEventsPage/);
  assert.match(app, /#\/audit-events/);
});

