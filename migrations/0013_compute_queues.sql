-- +goose Up
-- +goose NO TRANSACTION

CREATE TABLE IF NOT EXISTS compute_queues (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL CHECK (status IN ('active', 'paused')),
  priority INTEGER NOT NULL DEFAULT 50 CHECK (priority BETWEEN 1 AND 100),
  max_active_tasks INTEGER NOT NULL DEFAULT 0 CHECK (max_active_tasks >= 0),
  compute_pool_id TEXT,
  is_default INTEGER NOT NULL DEFAULT 0 CHECK (is_default IN (0, 1)),
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  FOREIGN KEY (compute_pool_id) REFERENCES compute_pools(id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_compute_queues_single_default
ON compute_queues(is_default)
WHERE is_default = 1;

CREATE INDEX IF NOT EXISTS idx_compute_queues_status_priority
ON compute_queues(status, priority DESC, updated_at ASC);

ALTER TABLE compute_tasks ADD COLUMN queue_id TEXT;

INSERT OR IGNORE INTO compute_queues (
  id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
) VALUES (
  'cqueue_default', '默认队列', '系统默认运维队列。', 'active', 50, 0, NULL, 1,
  1700000000000, 1700000000000
);

UPDATE compute_tasks
SET queue_id = 'cqueue_default'
WHERE queue_id IS NULL OR TRIM(queue_id) = '';

CREATE INDEX IF NOT EXISTS idx_compute_tasks_queue_status_priority
ON compute_tasks(queue_id, status, priority DESC, queued_at ASC, created_at ASC);

-- +goose Down
DROP INDEX IF EXISTS idx_compute_tasks_queue_status_priority;
DROP INDEX IF EXISTS idx_compute_queues_status_priority;
DROP INDEX IF EXISTS idx_compute_queues_single_default;
DROP TABLE IF EXISTS compute_queues;
