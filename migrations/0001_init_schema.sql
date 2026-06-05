-- +goose Up
-- +goose NO TRANSACTION
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  last_login_at INTEGER
);

CREATE TABLE IF NOT EXISTS sessions (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  expires_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  revoked_at INTEGER
);

CREATE TABLE IF NOT EXISTS agent_registration_tokens (
  id TEXT PRIMARY KEY,
  token_hash TEXT NOT NULL UNIQUE,
  name TEXT,
  expires_at INTEGER NOT NULL,
  used_count INTEGER NOT NULL DEFAULT 0,
  max_uses INTEGER,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  revoked_at INTEGER
);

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

CREATE TABLE IF NOT EXISTS nodes (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  hostname TEXT,
  ip TEXT,
  os TEXT,
  os_version TEXT,
  arch TEXT,
  node_type TEXT NOT NULL,
  status TEXT NOT NULL,
  labels_json TEXT NOT NULL DEFAULT '{}',
  k8s_node_name TEXT,
  k8s_ready INTEGER NOT NULL DEFAULT 0,
  agent_version TEXT,
  agent_online INTEGER NOT NULL DEFAULT 0,
  agent_token_hash TEXT,
  last_heartbeat_at INTEGER,
  joined_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS node_heartbeats (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  agent_version TEXT,
  reported_ip TEXT,
  status TEXT NOT NULL,
  payload_json TEXT,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS node_metrics (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  cpu_usage_percent REAL,
  memory_total_bytes INTEGER,
  memory_used_bytes INTEGER,
  disk_total_bytes INTEGER,
  disk_used_bytes INTEGER,
  network_rx_bytes INTEGER,
  network_tx_bytes INTEGER,
  collected_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS accelerators (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  type TEXT NOT NULL,
  vendor TEXT,
  model TEXT,
  device_index INTEGER,
  uuid TEXT,
  memory_total_bytes INTEGER,
  driver_version TEXT,
  runtime_version TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(node_id, uuid),
  UNIQUE(node_id, device_index)
);

CREATE TABLE IF NOT EXISTS accelerator_metrics (
  id TEXT PRIMARY KEY,
  accelerator_id TEXT NOT NULL,
  node_id TEXT NOT NULL,
  utilization_percent REAL,
  memory_used_bytes INTEGER,
  temperature_celsius REAL,
  power_watts REAL,
  collected_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS node_diagnostics (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  check_key TEXT NOT NULL,
  status TEXT NOT NULL,
  severity TEXT NOT NULL,
  message TEXT NOT NULL,
  raw_json TEXT,
  checked_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  UNIQUE(node_id, check_key)
);

CREATE TABLE IF NOT EXISTS service_templates (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  version TEXT NOT NULL,
  description TEXT,
  default_image TEXT NOT NULL,
  device_requirements_json TEXT NOT NULL,
  parameters_schema_json TEXT NOT NULL,
  default_values_json TEXT NOT NULL,
  healthcheck_json TEXT,
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS service_instances (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  template_id TEXT NOT NULL,
  template_type TEXT NOT NULL,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL,
  desired_status TEXT NOT NULL,
  image TEXT NOT NULL,
  version TEXT,
  ports_json TEXT NOT NULL,
  volumes_json TEXT NOT NULL,
  env_json TEXT NOT NULL,
  parameters_json TEXT NOT NULL,
  access_url TEXT,
  namespace TEXT NOT NULL,
  workload_kind TEXT NOT NULL,
  workload_name TEXT NOT NULL,
  service_name TEXT,
  health_status TEXT NOT NULL,
  last_error TEXT,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  deleted_at INTEGER
);

CREATE TABLE IF NOT EXISTS service_logs (
  id TEXT PRIMARY KEY,
  service_id TEXT NOT NULL,
  source TEXT NOT NULL,
  message TEXT NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS service_runtime_status (
  id TEXT PRIMARY KEY,
  service_id TEXT NOT NULL,
  pod_name TEXT,
  phase TEXT,
  ready INTEGER NOT NULL DEFAULT 0,
  restart_count INTEGER NOT NULL DEFAULT 0,
  cpu_usage_percent REAL,
  memory_used_bytes INTEGER,
  accelerator_usage_json TEXT,
  checked_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS service_events (
  id TEXT PRIMARY KEY,
  service_id TEXT NOT NULL,
  node_id TEXT,
  severity TEXT NOT NULL,
  reason TEXT NOT NULL,
  message TEXT NOT NULL,
  source TEXT NOT NULL,
  raw_json TEXT,
  occurred_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS deploy_tasks (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  target_type TEXT NOT NULL,
  target_id TEXT,
  status TEXT NOT NULL,
  progress_percent INTEGER NOT NULL DEFAULT 0,
  current_step TEXT,
  request_json TEXT,
  result_json TEXT,
  error_code TEXT,
  error_message TEXT,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  started_at INTEGER,
  finished_at INTEGER
);

CREATE TABLE IF NOT EXISTS system_events (
  id TEXT PRIMARY KEY,
  severity TEXT NOT NULL,
  category TEXT NOT NULL,
  object_type TEXT,
  object_id TEXT,
  title TEXT NOT NULL,
  message TEXT NOT NULL,
  resolved INTEGER NOT NULL DEFAULT 0,
  occurred_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_nodes_status ON nodes(status);
CREATE INDEX IF NOT EXISTS idx_nodes_node_type ON nodes(node_type);
CREATE INDEX IF NOT EXISTS idx_nodes_last_heartbeat_at ON nodes(last_heartbeat_at);
CREATE INDEX IF NOT EXISTS idx_agent_install_reports_node ON agent_install_reports(node_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_agent_install_reports_candidate ON agent_install_reports(candidate_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_agent_install_reports_token ON agent_install_reports(join_token_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_node_metrics_node_collected ON node_metrics(node_id, collected_at);
CREATE INDEX IF NOT EXISTS idx_accelerator_metrics_node_collected ON accelerator_metrics(node_id, collected_at);
CREATE INDEX IF NOT EXISTS idx_service_instances_status ON service_instances(status);
CREATE INDEX IF NOT EXISTS idx_service_instances_node_id ON service_instances(node_id);
CREATE INDEX IF NOT EXISTS idx_service_runtime_service_checked ON service_runtime_status(service_id, checked_at);
CREATE INDEX IF NOT EXISTS idx_deploy_tasks_created ON deploy_tasks(created_at);

-- +goose Down
DROP TABLE IF EXISTS system_events;
DROP TABLE IF EXISTS deploy_tasks;
DROP TABLE IF EXISTS service_events;
DROP TABLE IF EXISTS service_runtime_status;
DROP TABLE IF EXISTS service_logs;
DROP TABLE IF EXISTS service_instances;
DROP TABLE IF EXISTS service_templates;
DROP TABLE IF EXISTS node_diagnostics;
DROP TABLE IF EXISTS accelerator_metrics;
DROP TABLE IF EXISTS accelerators;
DROP TABLE IF EXISTS node_metrics;
DROP TABLE IF EXISTS node_heartbeats;
DROP TABLE IF EXISTS nodes;
DROP TABLE IF EXISTS agent_install_reports;
DROP TABLE IF EXISTS agent_registration_tokens;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
