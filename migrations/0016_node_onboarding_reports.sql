-- +goose Up
-- +goose NO TRANSACTION

CREATE TABLE IF NOT EXISTS agent_install_reports (
  id TEXT PRIMARY KEY,
  node_id TEXT,
  candidate_id TEXT,
  join_token_id TEXT,
  hostname TEXT,
  ip TEXT,
  os_type TEXT,
  node_type TEXT,
  phase TEXT NOT NULL,
  status TEXT NOT NULL,
  summary TEXT,
  checks_json TEXT NOT NULL DEFAULT '[]',
  logs_excerpt TEXT,
  remediation TEXT,
  started_at INTEGER,
  finished_at INTEGER,
  created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_agent_install_reports_node ON agent_install_reports(node_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_agent_install_reports_candidate ON agent_install_reports(candidate_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_agent_install_reports_token ON agent_install_reports(join_token_id, created_at DESC);

ALTER TABLE discovery_scan_jobs ADD COLUMN scanned_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE discovery_scan_jobs ADD COLUMN failed_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE discovery_scan_jobs ADD COLUMN progress_percent REAL NOT NULL DEFAULT 0;
ALTER TABLE discovery_scan_jobs ADD COLUMN cancel_requested_at INTEGER;

-- +goose Down
DROP INDEX IF EXISTS idx_agent_install_reports_token;
DROP INDEX IF EXISTS idx_agent_install_reports_candidate;
DROP INDEX IF EXISTS idx_agent_install_reports_node;
DROP TABLE IF EXISTS agent_install_reports;
