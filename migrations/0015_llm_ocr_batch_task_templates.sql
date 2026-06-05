-- +goose Up
UPDATE compute_task_templates
SET
  parameters_schema_json = '[{"key":"model_name","label":"模型名称","type":"string","required":true,"help":"ModelScope 模型 ID，默认使用 2B 以下 Qwen 指令模型，适合 MVP 验证。"},{"key":"model_source","label":"模型来源","type":"select","required":true,"options":["modelscope","local_path"],"help":"modelscope 会在任务容器内下载模型；local_path 表示 model_name 是容器内已挂载模型目录。"},{"key":"model_dir","label":"模型缓存目录","type":"string","required":false,"help":"任务容器内模型缓存目录，建议挂载到节点本地数据盘。"},{"key":"pypi_index_url","label":"PyPI 镜像地址","type":"string","required":false,"help":"默认使用清华 PyPI 镜像，便于国内网络环境安装 modelscope。"},{"key":"ignore_file_pattern","label":"忽略文件模式","type":"string","required":false,"help":"逗号分隔的 ModelScope 忽略规则，例如 *.bin，避免重复下载 bin 与 safetensors 权重。"},{"key":"input_source","label":"输入 JSONL 文件","type":"string","required":true,"help":"容器内 JSONL 路径。每行支持 prompt/text/query/messages 字段。"},{"key":"prompt_field","label":"提示词字段","type":"string","required":false,"help":"优先读取的 JSON 字段名，默认 prompt。"},{"key":"system_prompt","label":"系统提示词","type":"textarea","required":false,"help":"可选，会拼接到每条用户提示词之前。"},{"key":"output_dir","label":"输出目录","type":"string","required":true,"help":"输出 llm-results.jsonl 的容器内目录。"},{"key":"batch_size","label":"批大小","type":"number","required":false},{"key":"max_tokens","label":"最大输出 Token","type":"number","required":false},{"key":"temperature","label":"Temperature","type":"number","required":false},{"key":"top_p","label":"Top P","type":"number","required":false},{"key":"tensor_parallel_size","label":"张量并行数","type":"number","required":false},{"key":"trust_remote_code","label":"信任远程模型代码","type":"boolean","required":false}]',
  default_values_json = '{"model_name":"Qwen/Qwen2.5-1.5B-Instruct","model_source":"modelscope","model_dir":"/models","pypi_index_url":"https://pypi.tuna.tsinghua.edu.cn/simple","ignore_file_pattern":"*.bin","input_source":"/data/input/prompts.jsonl","prompt_field":"prompt","system_prompt":"","output_dir":"/data/output/llm","batch_size":4,"max_tokens":1024,"temperature":0.2,"top_p":0.9,"tensor_parallel_size":1,"trust_remote_code":true}',
  updated_at = 1700000000000
WHERE id = 'ctpl_llm_batch';

UPDATE compute_task_templates
SET
  default_image = 'm.daocloud.io/docker.io/paddlepaddle/paddle:2.6.2',
  parameters_schema_json = '[{"key":"ocr_engine","label":"OCR 引擎","type":"select","required":true,"options":["paddleocr"],"help":"MVP 默认使用 PaddleOCR，适合中文和英文图片批处理。"},{"key":"pypi_index_url","label":"PyPI 镜像地址","type":"string","required":false,"help":"默认使用清华 PyPI 镜像安装 paddleocr。"},{"key":"input_source","label":"输入路径","type":"string","required":true,"help":"容器内图片目录、单张图片路径，或包含 image/path/image_path 字段的 JSONL 文件。"},{"key":"output_dir","label":"输出目录","type":"string","required":true,"help":"输出 ocr-results.jsonl 的容器内目录。"},{"key":"language","label":"识别语言","type":"select","required":false,"options":["ch","en","korean","japan"],"help":"PaddleOCR 语言代码，中文用 ch，英文用 en。"},{"key":"use_angle_cls","label":"启用方向分类","type":"boolean","required":false,"help":"开启后可更好处理旋转文本，速度会略慢。"}]',
  default_values_json = '{"ocr_engine":"paddleocr","pypi_index_url":"https://pypi.tuna.tsinghua.edu.cn/simple","input_source":"/data/input/images","output_dir":"/data/output/ocr","language":"ch","use_angle_cls":true}',
  resource_requirements_json = '{"device_type":"cpu","gpu_count":0,"cpu_cores":2,"memory_gb":4}',
  updated_at = 1700000000000
WHERE id = 'ctpl_ocr_batch';

-- +goose Down
UPDATE compute_task_templates
SET
  parameters_schema_json = '[{"key":"model_name","label":"Model name","type":"string","required":true},{"key":"input_source","label":"Input source","type":"string","required":true},{"key":"output_dir","label":"Output directory","type":"string","required":true},{"key":"max_tokens","label":"Max tokens","type":"number","required":false}]',
  default_values_json = '{"model_name":"Qwen/Qwen2.5-1.5B-Instruct","input_source":"/data/input/prompts.jsonl","output_dir":"/data/output/llm","max_tokens":1024}',
  updated_at = 1700000000000
WHERE id = 'ctpl_llm_batch';

UPDATE compute_task_templates
SET
  default_image = 'workstation/ocr-batch:latest',
  parameters_schema_json = '[{"key":"input_source","label":"Input source","type":"string","required":true},{"key":"output_dir","label":"Output directory","type":"string","required":true},{"key":"language","label":"Language","type":"string","required":false}]',
  default_values_json = '{"input_source":"/data/input/images","output_dir":"/data/output/ocr","language":"zh,en"}',
  resource_requirements_json = '{"device_type":"cpu","gpu_count":0,"cpu_cores":2,"memory_gb":4}',
  updated_at = 1700000000000
WHERE id = 'ctpl_ocr_batch';
