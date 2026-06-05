-- +goose Up
-- +goose NO TRANSACTION

CREATE TABLE IF NOT EXISTS platform_installation (
  id TEXT PRIMARY KEY,
  status TEXT NOT NULL,
  initialized_at INTEGER,
  initialized_by TEXT,
  install_mode TEXT NOT NULL,
  admin_user_id TEXT,
  last_preflight_status TEXT,
  last_preflight_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  CHECK (status IN ('uninitialized', 'initialized')),
  CHECK (install_mode IN ('docker'))
);

CREATE TABLE IF NOT EXISTS platform_server_config (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL,
  pending_value TEXT,
  value_type TEXT NOT NULL,
  scope TEXT NOT NULL,
  editable INTEGER NOT NULL,
  requires_restart INTEGER NOT NULL,
  description TEXT NOT NULL,
  updated_at INTEGER NOT NULL,
  updated_by TEXT,
  CHECK (value_type IN ('string', 'number', 'boolean', 'json')),
  CHECK (scope IN ('runtime', 'storage', 'source', 'logging', 'security'))
);

CREATE TABLE IF NOT EXISTS platform_preflight_reports (
  id TEXT PRIMARY KEY,
  trigger TEXT NOT NULL,
  status TEXT NOT NULL,
  summary TEXT NOT NULL,
  checks_json TEXT NOT NULL,
  config_snapshot_json TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  created_by TEXT,
  CHECK (trigger IN ('install_wizard', 'manual', 'startup')),
  CHECK (status IN ('passed', 'warning', 'blocked'))
);

-- +goose Down
DROP TABLE IF EXISTS platform_preflight_reports;
DROP TABLE IF EXISTS platform_server_config;
DROP TABLE IF EXISTS platform_installation;
