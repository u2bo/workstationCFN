package services

import (
	"fmt"
	"strconv"
	"strings"

	servercompute "workstation-cfn/internal/server/compute"
)

const DomesticPyPIIndex = "https://pypi.tuna.tsinghua.edu.cn/simple"

func EnvForTemplate(templateType string, params map[string]any) map[string]any {
	env := map[string]any{}
	switch templateType {
	case "ollama":
		env["OLLAMA_DATA_DIR"] = stringDefault(params["data_dir"], "/data/ollama")
		if model := stringValue(params["model_name"]); model != "" {
			env["OLLAMA_DEFAULT_MODEL"] = model
		}
	case "openwebui":
		env["OPENWEBUI_DATA_DIR"] = stringDefault(params["data_dir"], "/data/openwebui")
		if url := stringValue(params["ollama_base_url"]); url != "" {
			env["OLLAMA_BASE_URL"] = url
		}
	case "embedding", "rerank":
		modelDir := stringDefault(firstNonNil(params["model_dir"], params["data_dir"]), "/models")
		env["MODEL_NAME"] = stringValue(params["model_name"])
		env["MODEL_DIR"] = modelDir
		env["MODELSCOPE_CACHE"] = modelDir
		env["MODEL_SOURCE"] = stringDefault(params["model_source"], "modelscope")
		env["PYPI_INDEX_URL"] = stringDefault(params["pypi_index_url"], DomesticPyPIIndex)
		if port := intValue(params["container_port"]); port > 0 {
			env["PORT"] = strconv.FormatInt(port, 10)
		} else if templateType == "embedding" {
			env["PORT"] = "8000"
		} else {
			env["PORT"] = "8001"
		}
	}
	return env
}

func VolumesForTemplate(templateType string, params map[string]any) []map[string]any {
	dataDir := stringValue(params["data_dir"])
	if dataDir == "" {
		switch templateType {
		case "ollama":
			dataDir = "/data/ollama"
		case "openwebui":
			dataDir = "/data/openwebui"
		default:
			dataDir = "/models"
		}
	}
	mountPath := dataDir
	if templateType == "ollama" {
		mountPath = "/root/.ollama"
	}
	if templateType == "openwebui" {
		mountPath = "/app/backend/data"
	}
	return []map[string]any{{"name": "data", "host_path": dataDir, "mount_path": mountPath}}
}

func ServiceDeployDeviceType(params map[string]any) string {
	deviceType := strings.ToLower(strings.TrimSpace(stringDefault(params["device_type"], "cpu")))
	if deviceType == "" {
		return "cpu"
	}
	return deviceType
}

func NeedsGPU(params map[string]any) bool {
	return stringValue(params["device_type"]) == "gpu" && intValue(firstNonNil(params["gpu_count"], 1)) > 0
}

func ServiceGPUResourceName(params map[string]any) string {
	if !NeedsGPU(params) {
		return ""
	}
	name := strings.TrimSpace(stringValue(firstNonNil(
		params["gpu_runtime_resource_name"],
		params["runtime_resource_name"],
		params["resource_name"],
	)))
	if name == "" {
		return servercompute.DefaultGPURuntimeResourceName
	}
	return name
}

func firstNonNil(values ...any) any {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func stringDefault(value any, fallback string) string {
	text := strings.TrimSpace(stringValue(value))
	if text == "" {
		return fallback
	}
	return text
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

func intValue(value any) int64 {
	switch typed := value.(type) {
	case int:
		return int64(typed)
	case int64:
		return typed
	case float64:
		return int64(typed)
	case float32:
		return int64(typed)
	case string:
		parsed, _ := strconv.ParseInt(strings.TrimSpace(typed), 10, 64)
		return parsed
	default:
		return 0
	}
}
