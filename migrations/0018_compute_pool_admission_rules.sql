-- +goose Up
-- +goose NO TRANSACTION

ALTER TABLE compute_pools ADD COLUMN schedulable INTEGER NOT NULL DEFAULT 1 CHECK (schedulable IN (0, 1));
ALTER TABLE compute_pools ADD COLUMN maintenance_enabled INTEGER NOT NULL DEFAULT 0 CHECK (maintenance_enabled IN (0, 1));
ALTER TABLE compute_pools ADD COLUMN maintenance_starts_at TEXT;
ALTER TABLE compute_pools ADD COLUMN maintenance_ends_at TEXT;
ALTER TABLE compute_pools ADD COLUMN allowed_task_types_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE compute_pools ADD COLUMN default_queue_id TEXT;
ALTER TABLE compute_pools ADD COLUMN admission_rules_json TEXT NOT NULL DEFAULT '{}';
ALTER TABLE compute_pools ADD COLUMN resource_mapping_json TEXT NOT NULL DEFAULT '{}';

UPDATE compute_pools
SET default_queue_id = 'cqueue_default'
WHERE default_queue_id IS NULL
  AND EXISTS (SELECT 1 FROM compute_queues WHERE id = 'cqueue_default');

CREATE INDEX IF NOT EXISTS idx_compute_pools_admission
ON compute_pools(status, schedulable, maintenance_enabled);

CREATE INDEX IF NOT EXISTS idx_compute_pools_default_queue
ON compute_pools(default_queue_id);

-- +goose Down
DROP INDEX IF EXISTS idx_compute_pools_default_queue;
DROP INDEX IF EXISTS idx_compute_pools_admission;
