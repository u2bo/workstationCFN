-- +goose Up
-- +goose NO TRANSACTION

CREATE TABLE IF NOT EXISTS compute_quota_policies (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  subject_type TEXT NOT NULL CHECK (subject_type IN ('user')),
  subject_id TEXT NOT NULL,
  scope_type TEXT NOT NULL CHECK (scope_type IN ('global', 'queue', 'pool')),
  queue_id TEXT,
  pool_id TEXT,
  max_active_tasks INTEGER CHECK (max_active_tasks IS NULL OR max_active_tasks >= 0),
  max_queued_tasks INTEGER CHECK (max_queued_tasks IS NULL OR max_queued_tasks >= 0),
  max_gpu_count INTEGER CHECK (max_gpu_count IS NULL OR max_gpu_count >= 0),
  max_npu_count INTEGER CHECK (max_npu_count IS NULL OR max_npu_count >= 0),
  max_cpu_milli INTEGER CHECK (max_cpu_milli IS NULL OR max_cpu_milli >= 0),
  max_memory_bytes INTEGER CHECK (max_memory_bytes IS NULL OR max_memory_bytes >= 0),
  status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  deleted_at INTEGER,
  FOREIGN KEY (subject_id) REFERENCES users(id),
  FOREIGN KEY (queue_id) REFERENCES compute_queues(id),
  FOREIGN KEY (pool_id) REFERENCES compute_pools(id),
  CHECK (
    (scope_type = 'global' AND queue_id IS NULL AND pool_id IS NULL) OR
    (scope_type = 'queue' AND queue_id IS NOT NULL AND pool_id IS NULL) OR
    (scope_type = 'pool' AND pool_id IS NOT NULL AND queue_id IS NULL)
  )
);

CREATE INDEX IF NOT EXISTS idx_compute_quota_policies_subject_scope
ON compute_quota_policies(subject_type, subject_id, scope_type, status, deleted_at);

CREATE INDEX IF NOT EXISTS idx_compute_quota_policies_queue
ON compute_quota_policies(queue_id, status, deleted_at);

CREATE INDEX IF NOT EXISTS idx_compute_quota_policies_pool
ON compute_quota_policies(pool_id, status, deleted_at);

CREATE UNIQUE INDEX IF NOT EXISTS idx_compute_quota_policies_unique_active_global
ON compute_quota_policies(subject_type, subject_id, scope_type)
WHERE scope_type = 'global' AND status = 'active' AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_compute_quota_policies_unique_active_queue
ON compute_quota_policies(subject_type, subject_id, scope_type, queue_id)
WHERE scope_type = 'queue' AND status = 'active' AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_compute_quota_policies_unique_active_pool
ON compute_quota_policies(subject_type, subject_id, scope_type, pool_id)
WHERE scope_type = 'pool' AND status = 'active' AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_compute_tasks_creator_status_scope
ON compute_tasks(created_by, status, queue_id, pool_id, deleted_at);

-- +goose Down
DROP INDEX IF EXISTS idx_compute_tasks_creator_status_scope;
DROP INDEX IF EXISTS idx_compute_quota_policies_unique_active_pool;
DROP INDEX IF EXISTS idx_compute_quota_policies_unique_active_queue;
DROP INDEX IF EXISTS idx_compute_quota_policies_unique_active_global;
DROP INDEX IF EXISTS idx_compute_quota_policies_pool;
DROP INDEX IF EXISTS idx_compute_quota_policies_queue;
DROP INDEX IF EXISTS idx_compute_quota_policies_subject_scope;
DROP TABLE IF EXISTS compute_quota_policies;
