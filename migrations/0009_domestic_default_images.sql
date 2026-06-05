-- +goose Up
UPDATE service_templates
SET
  default_image = 'm.daocloud.io/docker.io/ollama/ollama:latest',
  default_values_json = '{"name":"ollama-01","image":"m.daocloud.io/docker.io/ollama/ollama:latest","port":31434,"model_name":"qwen2.5:1.5b","data_dir":"/data/ollama","device_type":"gpu","gpu_count":1}',
  updated_at = 1700000000000
WHERE id = 'tpl_ollama';

UPDATE service_templates
SET
  default_image = 'm.daocloud.io/ghcr.io/open-webui/open-webui:main',
  default_values_json = '{"name":"openwebui-01","image":"m.daocloud.io/ghcr.io/open-webui/open-webui:main","port":30080,"model_service_source":"internal_ollama","ollama_service_id":"","external_model_url":"","data_dir":"/data/openwebui"}',
  updated_at = 1700000000000
WHERE id = 'tpl_openwebui';

UPDATE compute_task_templates
SET
  default_image = 'm.daocloud.io/docker.io/vllm/vllm-openai:latest',
  default_values_json = '{"model_name":"Qwen/Qwen2.5-1.5B-Instruct","input_source":"/data/input/prompts.jsonl","output_dir":"/data/output/llm","max_tokens":1024}',
  updated_at = 1700000000000
WHERE id = 'ctpl_llm_batch';

-- +goose Down
UPDATE service_templates
SET
  default_image = 'ollama/ollama:latest',
  default_values_json = '{"name":"ollama-01","image":"ollama/ollama:latest","port":31434,"model_name":"llama3.1:8b","data_dir":"/data/ollama","device_type":"gpu","gpu_count":1}',
  updated_at = 1700000000000
WHERE id = 'tpl_ollama';

UPDATE service_templates
SET
  default_image = 'ghcr.io/open-webui/open-webui:main',
  default_values_json = '{"name":"openwebui-01","image":"ghcr.io/open-webui/open-webui:main","port":30080,"model_service_source":"internal_ollama","ollama_service_id":"","external_model_url":"","data_dir":"/data/openwebui"}',
  updated_at = 1700000000000
WHERE id = 'tpl_openwebui';

UPDATE compute_task_templates
SET
  default_image = 'vllm/vllm-openai:latest',
  default_values_json = '{"model_name":"Qwen/Qwen2.5-7B-Instruct","input_source":"/data/input/prompts.jsonl","output_dir":"/data/output/llm","max_tokens":1024}',
  updated_at = 1700000000000
WHERE id = 'ctpl_llm_batch';
