package compute

import (
	"strings"
	"testing"
)

func TestRenderJobManifestIncludesSchedulingResourcesEnvAndVolumes(t *testing.T) {
	manifest := RenderJobManifest(JobManifestContext{
		Namespace:    "workstation-tasks",
		JobName:      "wscfn-task-abc123-2",
		NodeSelector: "gpu-worker-01",
		Spec: RunSpec{
			TaskID:     "ctask_abc123",
			RunID:      "crun_002",
			Attempt:    2,
			TemplateID: "ctpl_embedding_batch",
			NodeID:     "node_gpu_01",
			Image:      "m.daocloud.io/docker.io/python:3.11-slim",
			Command:    []string{"sh", "-lc", "python -m pip install"},
			Env:        map[string]any{"MODEL_NAME": "Xorbits/bge-m3"},
			Parameters: map[string]any{
				"model_source":   "modelscope",
				"pypi_index_url": "https://pypi.tuna.tsinghua.edu.cn/simple",
				"input_source":   "/data/input/docs.jsonl",
				"output_dir":     "/data/output/embeddings",
				"batch_size":     32,
			},
			ResourceRequest: map[string]any{
				"device_type": "gpu",
				"cpu":         2,
				"memory_gb":   4,
				"gpu_count":   1,
			},
		},
	})
	for _, want := range []string{
		"kind: Namespace",
		"name: workstation-tasks",
		"kind: Job",
		"name: wscfn-task-abc123-2",
		"workstation.cfn/task-id: ctask_abc123",
		"workstation.cfn/run-id: crun_002",
		"workstation.cfn/template-id: ctpl_embedding_batch",
		"kubernetes.io/hostname: gpu-worker-01",
		"image: m.daocloud.io/docker.io/python:3.11-slim",
		"name: MODEL_NAME",
		"value: \"Xorbits/bge-m3\"",
		"name: MODEL_SOURCE",
		"value: \"modelscope\"",
		"cpu: \"2\"",
		"memory: 4Gi",
		"nvidia.com/gpu: 1",
		"path: /data/input/docs.jsonl",
		"path: /data/output/embeddings",
	} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("manifest missing %q:\n%s", want, manifest)
		}
	}
}

func TestRenderJobManifestUsesExplicitGPUResourceName(t *testing.T) {
	manifest := RenderJobManifest(JobManifestContext{
		Namespace:    "workstation-tasks",
		JobName:      "wscfn-task-amd-1",
		NodeSelector: "amd-worker-01",
		Spec: RunSpec{
			TaskID:     "ctask_amd",
			RunID:      "crun_amd",
			Attempt:    1,
			TemplateID: "ctpl_llm_batch",
			Image:      "rocm/dev-ubuntu-22.04:latest",
			ResourceRequest: map[string]any{
				"device_type":               "gpu",
				"gpu_count":                 2,
				"gpu_runtime_resource_name": "amd.com/gpu",
			},
		},
	})
	if !strings.Contains(manifest, "amd.com/gpu: 2") {
		t.Fatalf("manifest missing AMD GPU resource:\n%s", manifest)
	}
	if strings.Contains(manifest, "nvidia.com/gpu") {
		t.Fatalf("manifest should not include NVIDIA GPU resource when AMD is requested:\n%s", manifest)
	}
}
