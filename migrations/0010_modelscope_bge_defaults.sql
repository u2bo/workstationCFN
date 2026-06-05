-- +goose Up
UPDATE service_templates
SET
  default_image = 'm.daocloud.io/docker.io/python:3.11-slim',
  default_values_json = '{"name":"embedding-bge-m3","image":"m.daocloud.io/docker.io/python:3.11-slim","port":30081,"model_name":"Xorbits/bge-m3","model_source":"modelscope","pypi_index_url":"https://pypi.tuna.tsinghua.edu.cn/simple","data_dir":"/models","device_type":"cpu"}',
  updated_at = 1700000000000
WHERE id = 'tpl_embedding';

UPDATE service_templates
SET
  default_image = 'm.daocloud.io/docker.io/python:3.11-slim',
  default_values_json = '{"name":"rerank-bge-m3","image":"m.daocloud.io/docker.io/python:3.11-slim","port":30082,"model_name":"AI-ModelScope/bge-reranker-v2-m3","model_source":"modelscope","pypi_index_url":"https://pypi.tuna.tsinghua.edu.cn/simple","data_dir":"/models","device_type":"cpu"}',
  updated_at = 1700000000000
WHERE id = 'tpl_rerank';

UPDATE compute_task_templates
SET
  default_image = 'm.daocloud.io/docker.io/python:3.11-slim',
  parameters_schema_json = '[{"key":"model_name","label":"Model name","type":"string","required":true},{"key":"model_source","label":"Model source","type":"select","required":true,"options":["modelscope","huggingface"]},{"key":"model_dir","label":"Model cache directory","type":"string","required":false},{"key":"pypi_index_url","label":"PyPI index URL","type":"string","required":false},{"key":"input_source","label":"Input source","type":"string","required":true},{"key":"output_dir","label":"Output directory","type":"string","required":true},{"key":"batch_size","label":"Batch size","type":"number","required":false}]',
  default_values_json = '{"model_name":"Xorbits/bge-m3","model_source":"modelscope","model_dir":"/models","pypi_index_url":"https://pypi.tuna.tsinghua.edu.cn/simple","input_source":"/data/input/docs.jsonl","output_dir":"/data/output/embeddings","batch_size":32}',
  updated_at = 1700000000000
WHERE id = 'ctpl_embedding_batch';

UPDATE compute_task_templates
SET
  default_image = 'm.daocloud.io/docker.io/python:3.11-slim',
  parameters_schema_json = '[{"key":"model_name","label":"Model name","type":"string","required":true},{"key":"model_source","label":"Model source","type":"select","required":true,"options":["modelscope","huggingface"]},{"key":"model_dir","label":"Model cache directory","type":"string","required":false},{"key":"pypi_index_url","label":"PyPI index URL","type":"string","required":false},{"key":"input_source","label":"Input source","type":"string","required":true},{"key":"output_dir","label":"Output directory","type":"string","required":true},{"key":"batch_size","label":"Batch size","type":"number","required":false},{"key":"top_n","label":"Top N","type":"number","required":false}]',
  default_values_json = '{"model_name":"AI-ModelScope/bge-reranker-v2-m3","model_source":"modelscope","model_dir":"/models","pypi_index_url":"https://pypi.tuna.tsinghua.edu.cn/simple","input_source":"/data/input/pairs.jsonl","output_dir":"/data/output/rerank","batch_size":16,"top_n":10}',
  updated_at = 1700000000000
WHERE id = 'ctpl_rerank_batch';

-- +goose Down
UPDATE service_templates
SET
  default_image = 'workstation/bge-m3-embedding:latest',
  default_values_json = '{"name":"embedding-bge-m3","image":"workstation/bge-m3-embedding:latest","port":30081,"model_name":"BAAI/bge-m3","data_dir":"/models","device_type":"gpu"}',
  updated_at = 1700000000000
WHERE id = 'tpl_embedding';

UPDATE service_templates
SET
  default_image = 'workstation/bge-reranker-v2-m3:latest',
  default_values_json = '{"name":"rerank-bge-m3","image":"workstation/bge-reranker-v2-m3:latest","port":30082,"model_name":"BAAI/bge-reranker-v2-m3","data_dir":"/models","device_type":"gpu"}',
  updated_at = 1700000000000
WHERE id = 'tpl_rerank';

UPDATE compute_task_templates
SET
  default_image = 'workstation/bge-m3-embedding:latest',
  parameters_schema_json = '[{"key":"model_name","label":"Model name","type":"string","required":true},{"key":"input_source","label":"Input source","type":"string","required":true},{"key":"output_dir","label":"Output directory","type":"string","required":true},{"key":"batch_size","label":"Batch size","type":"number","required":false}]',
  default_values_json = '{"model_name":"BAAI/bge-m3","input_source":"/data/input/docs.jsonl","output_dir":"/data/output/embeddings","batch_size":32}',
  updated_at = 1700000000000
WHERE id = 'ctpl_embedding_batch';

UPDATE compute_task_templates
SET
  default_image = 'workstation/bge-reranker-v2-m3:latest',
  parameters_schema_json = '[{"key":"model_name","label":"Model name","type":"string","required":true},{"key":"input_source","label":"Input source","type":"string","required":true},{"key":"output_dir","label":"Output directory","type":"string","required":true},{"key":"batch_size","label":"Batch size","type":"number","required":false}]',
  default_values_json = '{"model_name":"BAAI/bge-reranker-v2-m3","input_source":"/data/input/pairs.jsonl","output_dir":"/data/output/rerank","batch_size":16}',
  updated_at = 1700000000000
WHERE id = 'ctpl_rerank_batch';
