package services

import (
	"strings"
	"testing"
)

func TestRenderManifestIncludesBGERuntimeAndNodeSelector(t *testing.T) {
	manifest := RenderManifest(ManifestContext{
		Service: ManifestService{
			TemplateType: "embedding",
			Image:        "m.daocloud.io/docker.io/python:3.11-slim",
			Ports:        []map[string]any{{"container": float64(8000), "host": float64(30081)}},
			Parameters: map[string]any{
				"model_name":     "Xorbits/bge-m3",
				"data_dir":       "/models",
				"model_source":   "modelscope",
				"pypi_index_url": "https://pypi.tuna.tsinghua.edu.cn/simple",
				"device_type":    "cpu",
			},
			Namespace:    "workstation-system",
			WorkloadName: "embedding-bge-m3",
			ServiceName:  "embedding-bge-m3-svc",
		},
		Node: ManifestNode{
			Hostname: "worker-01",
		},
	})
	for _, want := range []string{
		"kind: ConfigMap",
		"name: embedding-bge-m3-runtime",
		"kubernetes.io/hostname: worker-01",
		"snapshot_download",
		"ignore_file_pattern",
		`value: "Xorbits/bge-m3"`,
		"nodePort: 30081",
	} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("manifest missing %q:\n%s", want, manifest)
		}
	}
}

func TestRenderManifestIncludesGPUResourceLimitAndTemplateHealthPath(t *testing.T) {
	manifest := RenderManifest(ManifestContext{
		Service: ManifestService{
			TemplateType: "ollama",
			Image:        "ollama/ollama:latest",
			Ports:        []map[string]any{{"container": float64(11434), "host": float64(30034)}},
			Parameters: map[string]any{
				"data_dir":    "/data/ollama",
				"device_type": "gpu",
				"gpu_count":   float64(1),
			},
			Namespace:    "workstation-system",
			WorkloadName: "ollama-01",
			ServiceName:  "ollama-01-svc",
		},
		Node: ManifestNode{
			SchedulerStatus: map[string]any{"node_name": "gpu-node-01"},
		},
	})
	for _, want := range []string{
		"kubernetes.io/hostname: gpu-node-01",
		"path: /api/tags",
		"nvidia.com/gpu: 1",
		"name: OLLAMA_DATA_DIR",
		`value: "/data/ollama"`,
	} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("manifest missing %q:\n%s", want, manifest)
		}
	}
}

func TestRenderManifestUsesExplicitGPURuntimeResourceName(t *testing.T) {
	manifest := RenderManifest(ManifestContext{
		Service: ManifestService{
			TemplateType: "ollama",
			Image:        "rocm/ollama:latest",
			Ports:        []map[string]any{{"container": float64(11434), "host": float64(30034)}},
			Parameters: map[string]any{
				"device_type":               "gpu",
				"gpu_count":                 float64(2),
				"gpu_runtime_resource_name": "amd.com/gpu",
			},
			Namespace:    "workstation-system",
			WorkloadName: "ollama-amd",
			ServiceName:  "ollama-amd-svc",
		},
		Node: ManifestNode{Hostname: "amd-worker-01"},
	})
	if !strings.Contains(manifest, "amd.com/gpu: 2") {
		t.Fatalf("manifest missing AMD GPU resource:\n%s", manifest)
	}
	if strings.Contains(manifest, "nvidia.com/gpu") {
		t.Fatalf("manifest should not include NVIDIA GPU resource when AMD is requested:\n%s", manifest)
	}
}
