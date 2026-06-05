-- +goose Up
-- +goose NO TRANSACTION

ALTER TABLE node_discovery_candidates ADD COLUMN scan_job_id TEXT;
ALTER TABLE node_discovery_candidates ADD COLUMN confidence_score REAL NOT NULL DEFAULT 0;
ALTER TABLE node_discovery_candidates ADD COLUMN management_protocol TEXT;
ALTER TABLE node_discovery_candidates ADD COLUMN open_ports_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE node_discovery_candidates ADD COLUMN evidence_json TEXT NOT NULL DEFAULT '{}';

CREATE TABLE IF NOT EXISTS discovery_scan_jobs (
  id TEXT PRIMARY KEY,
  subnet TEXT NOT NULL,
  node_type TEXT NOT NULL,
  status TEXT NOT NULL,
  candidate_count INTEGER NOT NULL DEFAULT 0,
  created_by TEXT,
  error_message TEXT,
  created_at INTEGER NOT NULL,
  finished_at INTEGER
);

CREATE TABLE IF NOT EXISTS alerts (
  id TEXT PRIMARY KEY,
  severity TEXT NOT NULL,
  category TEXT NOT NULL,
  source_type TEXT NOT NULL,
  source_id TEXT,
  source_name TEXT,
  title TEXT NOT NULL,
  message TEXT NOT NULL,
  status TEXT NOT NULL,
  dedupe_key TEXT NOT NULL,
  first_seen_at INTEGER NOT NULL,
  last_seen_at INTEGER NOT NULL,
  acked_at INTEGER,
  acked_by TEXT,
  resolved_at INTEGER,
  resolved_by TEXT,
  occurrence_count INTEGER NOT NULL DEFAULT 1,
  payload_json TEXT NOT NULL DEFAULT '{}',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_alerts_dedupe_key ON alerts(dedupe_key);
CREATE INDEX IF NOT EXISTS idx_alerts_status_last_seen ON alerts(status, last_seen_at DESC);

CREATE TABLE IF NOT EXISTS platform_logs (
  id TEXT PRIMARY KEY,
  log_time INTEGER NOT NULL,
  source_type TEXT NOT NULL,
  source_id TEXT,
  source_name TEXT,
  node_id TEXT,
  service_id TEXT,
  severity TEXT NOT NULL,
  category TEXT NOT NULL,
  message TEXT NOT NULL,
  payload_json TEXT NOT NULL DEFAULT '{}',
  created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_platform_logs_time ON platform_logs(log_time DESC);
CREATE INDEX IF NOT EXISTS idx_platform_logs_source ON platform_logs(source_type, source_id);
CREATE INDEX IF NOT EXISTS idx_platform_logs_node_time ON platform_logs(node_id, log_time DESC);
CREATE INDEX IF NOT EXISTS idx_platform_logs_service_time ON platform_logs(service_id, log_time DESC);
CREATE INDEX IF NOT EXISTS idx_discovery_jobs_created ON discovery_scan_jobs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_node_discovery_scan_job ON node_discovery_candidates(scan_job_id);

-- +goose Down
DROP INDEX IF EXISTS idx_node_discovery_scan_job;
DROP INDEX IF EXISTS idx_discovery_jobs_created;
DROP INDEX IF EXISTS idx_platform_logs_service_time;
DROP INDEX IF EXISTS idx_platform_logs_node_time;
DROP INDEX IF EXISTS idx_platform_logs_source;
DROP INDEX IF EXISTS idx_platform_logs_time;
DROP TABLE IF EXISTS platform_logs;
DROP INDEX IF EXISTS idx_alerts_status_last_seen;
DROP INDEX IF EXISTS idx_alerts_dedupe_key;
DROP TABLE IF EXISTS alerts;
DROP TABLE IF EXISTS discovery_scan_jobs;
