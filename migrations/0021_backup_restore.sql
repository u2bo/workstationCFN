CREATE TABLE backup_jobs (
  id TEXT PRIMARY KEY,
  job_type TEXT NOT NULL CHECK(job_type IN ('manual', 'scheduled', 'pre_restore_snapshot')),
  status TEXT NOT NULL CHECK(status IN ('pending', 'running', 'succeeded', 'failed', 'canceled')),
  backup_file_name TEXT NOT NULL DEFAULT '',
  backup_file_path TEXT NOT NULL DEFAULT '',
  backup_size_bytes INTEGER NOT NULL DEFAULT 0,
  backup_scope_json TEXT NOT NULL DEFAULT '[]',
  manifest_json TEXT NOT NULL DEFAULT '{}',
  checksum_json TEXT NOT NULL DEFAULT '{}',
  failure_reason TEXT NOT NULL DEFAULT '',
  started_at INTEGER,
  finished_at INTEGER,
  created_by TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE INDEX idx_backup_jobs_created_at ON backup_jobs(created_at DESC);
CREATE INDEX idx_backup_jobs_status ON backup_jobs(status, created_at DESC);
CREATE INDEX idx_backup_jobs_type ON backup_jobs(job_type, created_at DESC);

CREATE TABLE restore_jobs (
  id TEXT PRIMARY KEY,
  job_type TEXT NOT NULL CHECK(job_type IN ('validate', 'dry_run', 'restore_current', 'restore_migration')),
  status TEXT NOT NULL CHECK(status IN ('pending', 'running', 'succeeded', 'failed', 'canceled')),
  backup_job_id TEXT NOT NULL DEFAULT '',
  uploaded_file_path TEXT NOT NULL DEFAULT '',
  manifest_json TEXT NOT NULL DEFAULT '{}',
  precheck_report_json TEXT NOT NULL DEFAULT '{}',
  impact_summary_json TEXT NOT NULL DEFAULT '{}',
  failure_reason TEXT NOT NULL DEFAULT '',
  started_at INTEGER,
  finished_at INTEGER,
  created_by TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE INDEX idx_restore_jobs_created_at ON restore_jobs(created_at DESC);
CREATE INDEX idx_restore_jobs_status ON restore_jobs(status, created_at DESC);
CREATE INDEX idx_restore_jobs_backup ON restore_jobs(backup_job_id, created_at DESC);

CREATE TABLE backup_policies (
  id TEXT PRIMARY KEY,
  enabled INTEGER NOT NULL DEFAULT 0,
  schedule_type TEXT NOT NULL DEFAULT 'daily' CHECK(schedule_type IN ('daily', 'weekly')),
  schedule_time TEXT NOT NULL DEFAULT '02:00',
  schedule_weekday INTEGER NOT NULL DEFAULT 1,
  retention_count INTEGER NOT NULL DEFAULT 7,
  retention_days INTEGER NOT NULL DEFAULT 30,
  backup_dir TEXT NOT NULL DEFAULT '',
  capacity_warning_bytes INTEGER NOT NULL DEFAULT 5368709120,
  last_run_at INTEGER,
  last_status TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  updated_by TEXT NOT NULL DEFAULT ''
);
