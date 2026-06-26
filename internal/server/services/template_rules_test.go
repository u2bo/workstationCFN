package services

import (
	"reflect"
	"testing"
)

func TestEnvForTemplateBuildsOllamaAndOpenWebUIEnv(t *testing.T) {
	ollama := EnvForTemplate("ollama", map[string]any{"data_dir": "/data/o", "model_name": "qwen"})
	if !reflect.DeepEqual(ollama, map[string]any{"OLLAMA_DATA_DIR": "/data/o", "OLLAMA_DEFAULT_MODEL": "qwen"}) {
		t.Fatalf("ollama env=%#v", ollama)
	}
	openwebui := EnvForTemplate("openwebui", map[string]any{"ollama_base_url": "http://ollama:11434"})
	if !reflect.DeepEqual(openwebui, map[string]any{"OPENWEBUI_DATA_DIR": "/data/openwebui", "OLLAMA_BASE_URL": "http://ollama:11434"}) {
		t.Fatalf("openwebui env=%#v", openwebui)
	}
}

func TestEnvForTemplateBuildsBGERuntimeEnv(t *testing.T) {
	env := EnvForTemplate("embedding", map[string]any{
		"model_name":     "BAAI/bge-m3",
		"data_dir":       "/models",
		"model_source":   "modelscope",
		"pypi_index_url": "https://pypi.example/simple",
	})
	want := map[string]any{
		"MODEL_NAME":       "BAAI/bge-m3",
		"MODEL_DIR":        "/models",
		"MODELSCOPE_CACHE": "/models",
		"MODEL_SOURCE":     "modelscope",
		"PYPI_INDEX_URL":   "https://pypi.example/simple",
		"PORT":             "8000",
	}
	if !reflect.DeepEqual(env, want) {
		t.Fatalf("embedding env=%#v, want %#v", env, want)
	}

	rerank := EnvForTemplate("rerank", map[string]any{"container_port": 9000})
	if rerank["PORT"] != "9000" {
		t.Fatalf("rerank port=%#v", rerank["PORT"])
	}
}

func TestVolumesForTemplateUsesTemplateMountPath(t *testing.T) {
	cases := []struct {
		template string
		want     map[string]any
	}{
		{"ollama", map[string]any{"name": "data", "host_path": "/data/ollama", "mount_path": "/root/.ollama"}},
		{"openwebui", map[string]any{"name": "data", "host_path": "/data/openwebui", "mount_path": "/app/backend/data"}},
		{"embedding", map[string]any{"name": "data", "host_path": "/models", "mount_path": "/models"}},
	}
	for _, tt := range cases {
		got := VolumesForTemplate(tt.template, map[string]any{})
		if len(got) != 1 || !reflect.DeepEqual(got[0], tt.want) {
			t.Fatalf("VolumesForTemplate(%q)=%#v, want %#v", tt.template, got, tt.want)
		}
	}
}

func TestServiceDeployDeviceTypeAndNeedsGPU(t *testing.T) {
	if got := ServiceDeployDeviceType(map[string]any{}); got != "cpu" {
		t.Fatalf("default device type=%q", got)
	}
	if got := ServiceDeployDeviceType(map[string]any{"device_type": " GPU "}); got != "gpu" {
		t.Fatalf("gpu device type=%q", got)
	}
	if !NeedsGPU(map[string]any{"device_type": "gpu"}) {
		t.Fatal("gpu device with implicit count should need GPU")
	}
	if NeedsGPU(map[string]any{"device_type": "gpu", "gpu_count": 0}) {
		t.Fatal("zero gpu_count should not need GPU")
	}
	if NeedsGPU(map[string]any{"device_type": "cpu", "gpu_count": 1}) {
		t.Fatal("cpu service should not need GPU")
	}
	if got := ServiceGPUResourceName(map[string]any{"device_type": "gpu"}); got != "nvidia.com/gpu" {
		t.Fatalf("default GPU resource name=%q", got)
	}
	if got := ServiceGPUResourceName(map[string]any{"device_type": "gpu", "gpu_runtime_resource_name": "amd.com/gpu"}); got != "amd.com/gpu" {
		t.Fatalf("explicit GPU resource name=%q", got)
	}
}
