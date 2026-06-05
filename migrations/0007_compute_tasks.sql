-- +goose Up
-- +goose NO TRANSACTION

CREATE TABLE IF NOT EXISTS compute_task_templates (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  version TEXT NOT NULL,
  description TEXT,
  default_image TEXT NOT NULL,
  parameters_schema_json TEXT NOT NULL DEFAULT '[]',
  default_values_json TEXT NOT NULL DEFAULT '{}',
  resource_requirements_json TEXT NOT NULL DEFAULT '{}',
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS compute_tasks (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  template_id TEXT NOT NULL,
  task_type TEXT NOT NULL,
  node_id TEXT,
  status TEXT NOT NULL,
  priority INTEGER NOT NULL DEFAULT 50,
  image TEXT NOT NULL,
  command_json TEXT NOT NULL DEFAULT '[]',
  env_json TEXT NOT NULL DEFAULT '{}',
  parameters_json TEXT NOT NULL DEFAULT '{}',
  resource_request_json TEXT NOT NULL DEFAULT '{}',
  schedule_result_json TEXT NOT NULL DEFAULT '{}',
  runner_type TEXT NOT NULL DEFAULT 'fake',
  external_job_id TEXT,
  progress_percent INTEGER NOT NULL DEFAULT 0,
  current_step TEXT,
  error_code TEXT,
  error_message TEXT,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  queued_at INTEGER,
  scheduled_at INTEGER,
  started_at INTEGER,
  finished_at INTEGER,
  deleted_at INTEGER
);

CREATE TABLE IF NOT EXISTS compute_task_runs (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  attempt INTEGER NOT NULL,
  status TEXT NOT NULL,
  runner_type TEXT NOT NULL,
  external_job_id TEXT,
  node_id TEXT,
  started_at INTEGER,
  finished_at INTEGER,
  result_json TEXT NOT NULL DEFAULT '{}',
  error_code TEXT,
  error_message TEXT,
  created_at INTEGER NOT NULL,
  UNIQUE(task_id, attempt)
);

CREATE TABLE IF NOT EXISTS compute_task_events (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  run_id TEXT,
  severity TEXT NOT NULL,
  reason TEXT NOT NULL,
  message TEXT NOT NULL,
  payload_json TEXT NOT NULL DEFAULT '{}',
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS compute_task_logs (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  run_id TEXT,
  source TEXT NOT NULL,
  message TEXT NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_compute_task_templates_type ON compute_task_templates(type);
CREATE INDEX IF NOT EXISTS idx_compute_tasks_status_created ON compute_tasks(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_compute_tasks_node_created ON compute_tasks(node_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_compute_tasks_deleted_created ON compute_tasks(deleted_at, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_compute_task_runs_task ON compute_task_runs(task_id, attempt DESC);
CREATE INDEX IF NOT EXISTS idx_compute_task_events_task_created ON compute_task_events(task_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_compute_task_logs_task_created ON compute_task_logs(task_id, created_at DESC);

INSERT OR IGNORE INTO compute_task_templates (
  id, name, type, version, description, default_image,
  parameters_schema_json, default_values_json, resource_requirements_json,
  enabled, created_at, updated_at
) VALUES
  (
    'ctpl_llm_batch', 'LLM Batch Inference', 'llm_batch', '1.0.0',
    'Run a small batch LLM inference job on a selected workstation node.',
    'm.daocloud.io/docker.io/vllm/vllm-openai:latest',
    '[{"key":"model_name","label":"Model name","type":"string","required":true},{"key":"input_source","label":"Input source","type":"string","required":true},{"key":"output_dir","label":"Output directory","type":"string","required":true},{"key":"max_tokens","label":"Max tokens","type":"number","required":false}]',
    '{"model_name":"Qwen/Qwen2.5-1.5B-Instruct","input_source":"/data/input/prompts.jsonl","output_dir":"/data/output/llm","max_tokens":1024}',
    '{"device_type":"gpu","gpu_count":1,"cpu_cores":4,"memory_gb":16}',
    1, 1700000000000, 1700000000000
  ),
  (
    'ctpl_embedding_batch', 'BGE-M3 Embedding Batch', 'embedding_batch', '1.0.0',
    'Generate embeddings with BAAI/bge-m3 for a batch input file.',
    'workstation/bge-m3-embedding:latest',
    '[{"key":"model_name","label":"Model name","type":"string","required":true},{"key":"input_source","label":"Input source","type":"string","required":true},{"key":"output_dir","label":"Output directory","type":"string","required":true},{"key":"batch_size","label":"Batch size","type":"number","required":false}]',
    '{"model_name":"BAAI/bge-m3","input_source":"/data/input/docs.jsonl","output_dir":"/data/output/embeddings","batch_size":32}',
    '{"device_type":"gpu","gpu_count":1,"cpu_cores":2,"memory_gb":8}',
    1, 1700000000000, 1700000000000
  ),
  (
    'ctpl_rerank_batch', 'BGE Reranker v2 M3 Batch', 'rerank_batch', '1.0.0',
    'Run BAAI/bge-reranker-v2-m3 against a batch of query-document pairs.',
    'workstation/bge-reranker-v2-m3:latest',
    '[{"key":"model_name","label":"Model name","type":"string","required":true},{"key":"input_source","label":"Input source","type":"string","required":true},{"key":"output_dir","label":"Output directory","type":"string","required":true},{"key":"batch_size","label":"Batch size","type":"number","required":false}]',
    '{"model_name":"BAAI/bge-reranker-v2-m3","input_source":"/data/input/pairs.jsonl","output_dir":"/data/output/rerank","batch_size":16}',
    '{"device_type":"gpu","gpu_count":1,"cpu_cores":2,"memory_gb":8}',
    1, 1700000000000, 1700000000000
  ),
  (
    'ctpl_ocr_batch', 'OCR Batch', 'ocr_batch', '1.0.0',
    'Run an OCR batch job for local files or mounted datasets.',
    'workstation/ocr-batch:latest',
    '[{"key":"input_source","label":"Input source","type":"string","required":true},{"key":"output_dir","label":"Output directory","type":"string","required":true},{"key":"language","label":"Language","type":"string","required":false}]',
    '{"input_source":"/data/input/images","output_dir":"/data/output/ocr","language":"zh,en"}',
    '{"device_type":"cpu","gpu_count":0,"cpu_cores":2,"memory_gb":4}',
    1, 1700000000000, 1700000000000
  );

-- +goose Down
DROP INDEX IF EXISTS idx_compute_task_logs_task_created;
DROP INDEX IF EXISTS idx_compute_task_events_task_created;
DROP INDEX IF EXISTS idx_compute_task_runs_task;
DROP INDEX IF EXISTS idx_compute_tasks_deleted_created;
DROP INDEX IF EXISTS idx_compute_tasks_node_created;
DROP INDEX IF EXISTS idx_compute_tasks_status_created;
DROP INDEX IF EXISTS idx_compute_task_templates_type;
DROP TABLE IF EXISTS compute_task_logs;
DROP TABLE IF EXISTS compute_task_events;
DROP TABLE IF EXISTS compute_task_runs;
DROP TABLE IF EXISTS compute_tasks;
DROP TABLE IF EXISTS compute_task_templates;
