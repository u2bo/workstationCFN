package services

import (
	"database/sql"
	"encoding/json"
	"time"
)

const (
	DomesticOllamaImage    = "m.daocloud.io/docker.io/ollama/ollama:latest"
	DomesticOpenWebUIImage = "m.daocloud.io/ghcr.io/open-webui/open-webui:main"
	DomesticVLLMImage      = "m.daocloud.io/docker.io/vllm/vllm-openai:latest"
	DomesticPythonRuntime  = "m.daocloud.io/docker.io/python:3.11-slim"
	SmallOllamaModel       = "qwen2.5:1.5b"
	SmallHFModel           = "Qwen/Qwen2.5-1.5B-Instruct"
	ModelScopeEmbedding    = "Xorbits/bge-m3"
	ModelScopeRerank       = "AI-ModelScope/bge-reranker-v2-m3"
)

type ServiceTemplateSeed struct {
	ID                 string
	Name               string
	Type               string
	Version            string
	Description        string
	DefaultImage       string
	DeviceRequirements map[string]any
	ParametersSchema   []map[string]any
	DefaultValues      map[string]any
	Healthcheck        map[string]any
}

func DefaultServiceTemplates() []ServiceTemplateSeed {
	return []ServiceTemplateSeed{
		{
			ID:                 "tpl_ollama",
			Name:               "Ollama",
			Type:               "ollama",
			Version:            "1.0.0",
			Description:        "LLM 推理服务，默认暴露 Ollama API。",
			DefaultImage:       DomesticOllamaImage,
			DeviceRequirements: map[string]any{"gpu_optional": true, "npu_optional": false},
			ParametersSchema:   commonLLMParameters(),
			DefaultValues:      map[string]any{"name": "ollama-01", "image": DomesticOllamaImage, "port": 31434, "model_name": SmallOllamaModel, "data_dir": "/data/ollama", "device_type": "gpu", "gpu_count": 1},
			Healthcheck:        map[string]any{"type": "http", "path": "/api/tags", "port_key": "port"},
		},
		{
			ID:                 "tpl_openwebui",
			Name:               "OpenWebUI",
			Type:               "openwebui",
			Version:            "1.0.0",
			Description:        "面向最终用户的 Web UI，默认连接平台内 Ollama。",
			DefaultImage:       DomesticOpenWebUIImage,
			DeviceRequirements: map[string]any{"gpu_optional": false, "npu_optional": false},
			ParametersSchema: []map[string]any{
				{"key": "name", "label": "服务名称", "type": "string", "required": true},
				{"key": "image", "label": "镜像版本", "type": "string", "required": true},
				{"key": "port", "label": "访问端口", "type": "number", "required": true},
				{"key": "model_service_source", "label": "模型服务来源", "type": "select", "required": true, "options": []string{"internal_ollama", "external"}},
				{"key": "ollama_service_id", "label": "平台内 Ollama", "type": "service", "required": false},
				{"key": "external_model_url", "label": "外部模型服务地址", "type": "url", "required": false},
				{"key": "data_dir", "label": "数据目录", "type": "string", "required": true},
			},
			DefaultValues: map[string]any{"name": "openwebui-01", "image": DomesticOpenWebUIImage, "port": 30080, "model_service_source": "internal_ollama", "ollama_service_id": "", "external_model_url": "", "data_dir": "/data/openwebui"},
			Healthcheck:   map[string]any{"type": "http", "path": "/health", "port_key": "port"},
		},
		{
			ID:                 "tpl_embedding",
			Name:               "Embedding",
			Type:               "embedding",
			Version:            "1.0.0",
			Description:        "BGE-M3 向量服务，提供 OpenAI 兼容 embeddings 接口。",
			DefaultImage:       DomesticPythonRuntime,
			DeviceRequirements: map[string]any{"gpu_optional": true, "npu_optional": true},
			ParametersSchema:   commonBGEParameters(),
			DefaultValues:      map[string]any{"name": "embedding-bge-m3", "image": DomesticPythonRuntime, "port": 30081, "model_name": ModelScopeEmbedding, "model_source": "modelscope", "pypi_index_url": DomesticPyPIIndex, "data_dir": "/models", "device_type": "cpu"},
			Healthcheck:        map[string]any{"type": "http", "path": "/health", "port_key": "port"},
		},
		{
			ID:                 "tpl_rerank",
			Name:               "Rerank",
			Type:               "rerank",
			Version:            "1.0.0",
			Description:        "BGE Reranker v2 M3 重排服务，提供 /v1/rerank 接口。",
			DefaultImage:       DomesticPythonRuntime,
			DeviceRequirements: map[string]any{"gpu_optional": true, "npu_optional": true},
			ParametersSchema:   commonBGEParameters(),
			DefaultValues:      map[string]any{"name": "rerank-bge-m3", "image": DomesticPythonRuntime, "port": 30082, "model_name": ModelScopeRerank, "model_source": "modelscope", "pypi_index_url": DomesticPyPIIndex, "data_dir": "/models", "device_type": "cpu"},
			Healthcheck:        map[string]any{"type": "http", "path": "/health", "port_key": "port"},
		},
	}
}

func SeedServiceTemplates(sqlDB *sql.DB) error {
	now := time.Now().UnixMilli()
	for _, tpl := range DefaultServiceTemplates() {
		_, err := sqlDB.Exec(`
INSERT INTO service_templates (
  id, name, type, version, description, default_image, device_requirements_json,
  parameters_schema_json, default_values_json, healthcheck_json, enabled, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  name = excluded.name,
  type = excluded.type,
  version = excluded.version,
  description = excluded.description,
  default_image = excluded.default_image,
  device_requirements_json = excluded.device_requirements_json,
  parameters_schema_json = excluded.parameters_schema_json,
  default_values_json = excluded.default_values_json,
  healthcheck_json = excluded.healthcheck_json,
  enabled = excluded.enabled,
  updated_at = excluded.updated_at;
`, tpl.ID, tpl.Name, tpl.Type, tpl.Version, tpl.Description, tpl.DefaultImage, mustMarshalJSON(tpl.DeviceRequirements), mustMarshalJSON(tpl.ParametersSchema), mustMarshalJSON(tpl.DefaultValues), mustMarshalJSON(tpl.Healthcheck), now, now)
		if err != nil {
			return err
		}
	}
	return nil
}

func commonLLMParameters() []map[string]any {
	return []map[string]any{
		{"key": "name", "label": "服务名称", "type": "string", "required": true},
		{"key": "image", "label": "镜像版本", "type": "string", "required": true},
		{"key": "port", "label": "访问端口", "type": "number", "required": true},
		{"key": "model_name", "label": "默认模型", "type": "string", "required": false},
		{"key": "data_dir", "label": "模型数据目录", "type": "string", "required": true},
		{"key": "device_type", "label": "设备类型", "type": "select", "required": true, "options": []string{"gpu", "cpu"}},
		{"key": "gpu_count", "label": "GPU 数量", "type": "number", "required": false},
	}
}

func commonBGEParameters() []map[string]any {
	return []map[string]any{
		{"key": "name", "label": "服务名称", "type": "string", "required": true},
		{"key": "image", "label": "镜像版本", "type": "string", "required": true},
		{"key": "port", "label": "访问端口", "type": "number", "required": true},
		{"key": "model_name", "label": "模型名称", "type": "string", "required": true},
		{"key": "model_source", "label": "模型来源", "type": "select", "required": true, "options": []string{"modelscope", "huggingface"}},
		{"key": "pypi_index_url", "label": "Python 包镜像", "type": "string", "required": false},
		{"key": "data_dir", "label": "模型目录", "type": "string", "required": false},
		{"key": "device_type", "label": "设备类型", "type": "select", "required": true, "options": []string{"gpu", "cpu", "npu"}},
	}
}

func mustMarshalJSON(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(raw)
}
