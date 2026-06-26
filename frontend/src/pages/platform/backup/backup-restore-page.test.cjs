const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("backup restore page uses the standard vertical page spacing", () => {
  const page = read("src/pages/platform/backup/BackupRestorePage.tsx");
  const theme = read("src/styles/theme.css");

  assert.match(page, /className="page-stack backup-restore-page"/);
  assert.match(theme, /\.page-stack\s*\{[\s\S]*display:\s*flex/);
  assert.match(theme, /\.page-stack\s*\{[\s\S]*flex-direction:\s*column/);
  assert.match(theme, /\.page-stack\s*\{[\s\S]*gap:\s*18px/);
});

test("backup restore page exposes editable backup policy controls", () => {
  const page = read("src/pages/platform/backup/BackupRestorePage.tsx");
  const client = read("src/api/client.ts");

  assert.match(page, /permissionCodes\.backupPolicyUpdate/);
  assert.match(page, /apiClient\.updateBackupPolicy/);
  assert.match(client, /updateBackupPolicy:/);
  assert.match(client, /details\?:\s*Record<string,\s*unknown>/);
  assert.match(client, /envelope\.error\?\.details/);
  assert.match(page, /ApiClientError/);
  assert.match(page, /applyBackupPolicyFieldErrors/);
  assert.match(page, /backupPolicyForm\.setFields/);

  for (const field of [
    "enabled",
    "schedule_type",
    "schedule_time",
    "schedule_weekday",
    "retention_count",
    "retention_days",
    "backup_dir",
    "capacity_warning_bytes"
  ]) {
    assert.match(page, new RegExp(`name="${field}"`));
  }

  assert.match(page, /<Switch[\s\S]*disabled=\{!canUpdatePolicy\}/);
  assert.match(page, /<Select[\s\S]*disabled=\{!canUpdatePolicy\}/);
  assert.match(page, /<InputNumber[\s\S]*disabled=\{!canUpdatePolicy\}/);
  assert.match(page, /onClick=\{\(\) => backupPolicyForm\.submit\(\)\}/);
});

test("backup restore page exposes the restore center flow from the delivery design", () => {
  const page = read("src/pages/platform/backup/BackupRestorePage.tsx");
  const client = read("src/api/client.ts");

  for (const method of ["uploadRestorePackage", "validateRestore", "dryRunRestore", "executeRestore"]) {
    assert.match(page, new RegExp(`apiClient\\.${method}`));
    assert.match(client, new RegExp(`${method}:`));
  }

  assert.match(page, /permissionCodes\.backupRestore/);
  assert.match(page, /canRestore/);
  assert.match(page, /恢复中心/);
  assert.match(page, /上传备份包/);
  assert.match(page, /校验备份包/);
  assert.match(page, /恢复演练/);
  assert.match(page, /执行恢复/);
  assert.match(page, /Modal/);
  assert.match(page, /confirmationValue === restoreUpload\.file_name/);
  assert.match(page, /模型文件[\s\S]*镜像[\s\S]*k3s workloads[\s\S]*PVC/);
});
