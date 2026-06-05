-- +goose Up
-- +goose NO TRANSACTION

CREATE TABLE IF NOT EXISTS compute_task_reservations (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  run_id TEXT,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL,
  cpu_milli INTEGER NOT NULL DEFAULT 0,
  memory_bytes INTEGER NOT NULL DEFAULT 0,
  gpu_count INTEGER NOT NULL DEFAULT 0,
  npu_count INTEGER NOT NULL DEFAULT 0,
  reason TEXT,
  reserved_at INTEGER NOT NULL,
  released_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_compute_task_reservations_node_status
ON compute_task_reservations(node_id, status);

CREATE INDEX IF NOT EXISTS idx_compute_task_reservations_task_status
ON compute_task_reservations(task_id, status);

CREATE UNIQUE INDEX IF NOT EXISTS idx_compute_task_reservations_one_active_task
ON compute_task_reservations(task_id)
WHERE status = 'active';

-- +goose Down
DROP INDEX IF EXISTS idx_compute_task_reservations_one_active_task;
DROP INDEX IF EXISTS idx_compute_task_reservations_task_status;
DROP INDEX IF EXISTS idx_compute_task_reservations_node_status;
DROP TABLE IF EXISTS compute_task_reservations;
