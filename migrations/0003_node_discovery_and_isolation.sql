-- +goose Up
-- +goose NO TRANSACTION

ALTER TABLE nodes ADD COLUMN scheduling_state TEXT NOT NULL DEFAULT 'active';
ALTER TABLE nodes ADD COLUMN isolation_reason TEXT;
ALTER TABLE nodes ADD COLUMN isolated_at INTEGER;
ALTER TABLE nodes ADD COLUMN isolated_by TEXT;

CREATE TABLE IF NOT EXISTS node_discovery_candidates (
  id TEXT PRIMARY KEY,
  source TEXT NOT NULL,
  hostname TEXT,
  ip TEXT NOT NULL UNIQUE,
  os_type TEXT NOT NULL,
  node_type TEXT NOT NULL,
  status TEXT NOT NULL,
  reachability TEXT NOT NULL DEFAULT 'unknown',
  notes TEXT,
  last_error TEXT,
  last_join_token_id TEXT,
  registered_node_id TEXT,
  metadata_json TEXT NOT NULL DEFAULT '{}',
  last_seen_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_node_discovery_status ON node_discovery_candidates(status);
CREATE INDEX IF NOT EXISTS idx_node_discovery_updated_at ON node_discovery_candidates(updated_at);

-- +goose Down
DROP INDEX IF EXISTS idx_node_discovery_updated_at;
DROP INDEX IF EXISTS idx_node_discovery_status;
DROP TABLE IF EXISTS node_discovery_candidates;
