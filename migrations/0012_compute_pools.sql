-- +goose Up
-- +goose NO TRANSACTION

CREATE TABLE IF NOT EXISTS compute_pools (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  description TEXT NOT NULL DEFAULT '',
  pool_type TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'active',
  max_active_tasks INTEGER,
  labels_json TEXT NOT NULL DEFAULT '{}',
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS compute_pool_nodes (
  pool_id TEXT NOT NULL,
  node_id TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (pool_id, node_id),
  FOREIGN KEY (pool_id) REFERENCES compute_pools(id) ON DELETE CASCADE,
  FOREIGN KEY (node_id) REFERENCES nodes(id) ON DELETE CASCADE
);

ALTER TABLE compute_tasks ADD COLUMN pool_id TEXT;
ALTER TABLE compute_tasks ADD COLUMN scheduling_mode TEXT NOT NULL DEFAULT 'auto';
ALTER TABLE service_instances ADD COLUMN pool_id TEXT;
ALTER TABLE service_instances ADD COLUMN scheduling_mode TEXT NOT NULL DEFAULT 'node';

CREATE INDEX IF NOT EXISTS idx_compute_pool_nodes_pool ON compute_pool_nodes(pool_id);
CREATE INDEX IF NOT EXISTS idx_compute_tasks_pool_status ON compute_tasks(pool_id, status);
CREATE INDEX IF NOT EXISTS idx_service_instances_pool_status ON service_instances(pool_id, status);

INSERT OR IGNORE INTO compute_pools (
  id, name, description, pool_type, status, labels_json, created_at, updated_at
) VALUES (
  'cpool_default', '默认算力池', '系统默认算力池，接收未指定业务池的 worker 节点。', 'mixed', 'active', '{}',
  1700000000000, 1700000000000
);

INSERT OR IGNORE INTO compute_pool_nodes (pool_id, node_id, created_at)
SELECT 'cpool_default', id, 1700000000000
FROM nodes
WHERE node_role = 'worker';

-- +goose Down
DROP INDEX IF EXISTS idx_service_instances_pool_status;
DROP INDEX IF EXISTS idx_compute_tasks_pool_status;
DROP INDEX IF EXISTS idx_compute_pool_nodes_pool;
DROP TABLE IF EXISTS compute_pool_nodes;
DROP TABLE IF EXISTS compute_pools;
