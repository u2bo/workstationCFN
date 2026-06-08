package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	servercompute "workstation-cfn/internal/server/compute"
)

type computeRunSpec = servercompute.RunSpec
type computeRunResult = servercompute.RunnerResult
type computeJobRunner = servercompute.JobRunner
type k3sComputeJobRunner = servercompute.K3sJobRunner
type computeJobManifestContext = servercompute.JobManifestContext
type computeJobSnapshot = servercompute.JobSnapshot

func defaultComputeTaskCommand(taskType string, params map[string]any) []string {
	return servercompute.DefaultTaskCommand(taskType, params)
}

func renderComputeJobManifest(ctx computeJobManifestContext) string {
	return servercompute.RenderJobManifest(ctx)
}

func TestComputeTaskSchemaSeedsDefaultTemplates(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	rows, err := app.sqlDB.Query(`SELECT id, type, default_image, default_values_json, enabled FROM compute_task_templates ORDER BY id`)
	if err != nil {
		t.Fatalf("query compute task templates: %v", err)
	}
	defer rows.Close()

	templates := map[string]string{}
	defaultImages := map[string]string{}
	defaultValues := map[string]map[string]any{}
	for rows.Next() {
		var id, typ, defaultImage, defaultValuesJSON string
		var enabled int
		if err := rows.Scan(&id, &typ, &defaultImage, &defaultValuesJSON, &enabled); err != nil {
			t.Fatalf("scan template: %v", err)
		}
		if enabled != 1 {
			t.Fatalf("expected seeded template %s to be enabled", id)
		}
		templates[id] = typ
		defaultImages[id] = defaultImage
		var values map[string]any
		if err := json.Unmarshal([]byte(defaultValuesJSON), &values); err != nil {
			t.Fatalf("parse default values for %s: %v", id, err)
		}
		defaultValues[id] = values
	}
	for id, typ := range map[string]string{
		"ctpl_llm_batch":       "llm_batch",
		"ctpl_embedding_batch": "embedding_batch",
		"ctpl_rerank_batch":    "rerank_batch",
		"ctpl_ocr_batch":       "ocr_batch",
	} {
		if templates[id] != typ {
			t.Fatalf("expected template %s type %s in %+v", id, typ, templates)
		}
	}
	if defaultImages["ctpl_llm_batch"] != "m.daocloud.io/docker.io/vllm/vllm-openai:latest" {
		t.Fatalf("expected domestic vLLM mirror for LLM task, got %q", defaultImages["ctpl_llm_batch"])
	}
	if defaultValues["ctpl_llm_batch"]["model_name"] != "Qwen/Qwen2.5-1.5B-Instruct" {
		t.Fatalf("expected sub-2B default LLM task model, got %+v", defaultValues["ctpl_llm_batch"])
	}
	if defaultValues["ctpl_llm_batch"]["model_source"] != "modelscope" || defaultValues["ctpl_llm_batch"]["pypi_index_url"] != "https://pypi.tuna.tsinghua.edu.cn/simple" {
		t.Fatalf("expected LLM task to default to ModelScope and domestic PyPI, got %+v", defaultValues["ctpl_llm_batch"])
	}
	if defaultImages["ctpl_ocr_batch"] != "m.daocloud.io/docker.io/paddlepaddle/paddle:2.6.2" {
		t.Fatalf("expected domestic Paddle OCR base image, got %q", defaultImages["ctpl_ocr_batch"])
	}
	if defaultValues["ctpl_ocr_batch"]["ocr_engine"] != "paddleocr" || defaultValues["ctpl_ocr_batch"]["pypi_index_url"] != "https://pypi.tuna.tsinghua.edu.cn/simple" {
		t.Fatalf("expected OCR task to default to PaddleOCR and domestic PyPI, got %+v", defaultValues["ctpl_ocr_batch"])
	}
	for _, id := range []string{"ctpl_embedding_batch", "ctpl_rerank_batch"} {
		if defaultImages[id] != "m.daocloud.io/docker.io/python:3.11-slim" {
			t.Fatalf("expected %s to use public domestic Python runtime image, got %q", id, defaultImages[id])
		}
		if defaultValues[id]["model_source"] != "modelscope" || defaultValues[id]["pypi_index_url"] != "https://pypi.tuna.tsinghua.edu.cn/simple" {
			t.Fatalf("expected %s to default to ModelScope and domestic PyPI, got %+v", id, defaultValues[id])
		}
	}
	if defaultValues["ctpl_embedding_batch"]["model_name"] != "Xorbits/bge-m3" {
		t.Fatalf("expected ModelScope BGE-M3 embedding task model, got %+v", defaultValues["ctpl_embedding_batch"])
	}
	if defaultValues["ctpl_rerank_batch"]["model_name"] != "AI-ModelScope/bge-reranker-v2-m3" {
		t.Fatalf("expected ModelScope BGE reranker task model, got %+v", defaultValues["ctpl_rerank_batch"])
	}
}

func TestDefaultComputeTaskCommandIncludesLLMAndOCRBatchImplementations(t *testing.T) {
	llmCommand := strings.Join(defaultComputeTaskCommand("llm_batch", map[string]any{
		"model_name":          "Qwen/Qwen2.5-1.5B-Instruct",
		"model_source":        "modelscope",
		"ignore_file_pattern": "*.bin",
		"input_source":        "/data/input/prompts.jsonl",
		"output_dir":          "/data/output/llm",
	}), " ")
	for _, want := range []string{
		"python -m pip install",
		"modelscope",
		"from vllm import LLM",
		"snapshot_download",
		"IGNORE_FILE_PATTERN",
		"llm-results.jsonl",
		"llm batch complete",
	} {
		if !strings.Contains(llmCommand, want) {
			t.Fatalf("expected LLM command to contain %q, got:\n%s", want, llmCommand)
		}
	}
	if strings.Contains(llmCommand, "run-llm_batch") {
		t.Fatalf("expected LLM command to be real implementation, got %s", llmCommand)
	}

	ocrCommand := strings.Join(defaultComputeTaskCommand("ocr_batch", map[string]any{
		"input_source": "/data/input/images",
		"output_dir":   "/data/output/ocr",
		"language":     "ch",
	}), " ")
	for _, want := range []string{
		"python -m pip install",
		"paddleocr",
		"from paddleocr import PaddleOCR",
		"INPUT_SOURCE",
		"ocr-results.jsonl",
		"ocr batch complete",
	} {
		if !strings.Contains(ocrCommand, want) {
			t.Fatalf("expected OCR command to contain %q, got:\n%s", want, ocrCommand)
		}
	}
	if strings.Contains(ocrCommand, "run-ocr_batch") {
		t.Fatalf("expected OCR command to be real implementation, got %s", ocrCommand)
	}
}

func TestDefaultComputeRunnerUsesK3sJobOutsideDryRun(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	if app.computeRunner.RunnerType() != "k3s_job" {
		t.Fatalf("expected default non-dry-run compute runner to be k3s_job, got %q", app.computeRunner.RunnerType())
	}
}

func TestRenderComputeJobManifestIncludesSchedulingAndResources(t *testing.T) {
	params := map[string]any{
		"model_name":     "Xorbits/bge-m3",
		"model_source":   "modelscope",
		"model_dir":      "/models",
		"pypi_index_url": "https://pypi.tuna.tsinghua.edu.cn/simple",
		"input_source":   "/data/input/docs.jsonl",
		"output_dir":     "/data/output/embeddings",
		"batch_size":     32,
	}
	manifest := renderComputeJobManifest(computeJobManifestContext{
		Namespace:    "workstation-tasks",
		JobName:      "wscfn-task-abc123-2",
		NodeSelector: "gpu-worker-01",
		Spec: computeRunSpec{
			TaskID:     "ctask_abc123",
			RunID:      "crun_002",
			Attempt:    2,
			Name:       "embedding-batch-001",
			TemplateID: "ctpl_embedding_batch",
			TaskType:   "embedding_batch",
			NodeID:     "node_gpu_01",
			Image:      "m.daocloud.io/docker.io/python:3.11-slim",
			Command:    defaultComputeTaskCommand("embedding_batch", params),
			Env: map[string]any{
				"MODEL_NAME": "Xorbits/bge-m3",
			},
			Parameters: params,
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
		"python -m pip install",
		"snapshot_download",
		"name: MODEL_NAME",
		"value: \"Xorbits/bge-m3\"",
		"name: MODEL_SOURCE",
		"value: \"modelscope\"",
		"name: PYPI_INDEX_URL",
		"value: \"https://pypi.tuna.tsinghua.edu.cn/simple\"",
		"name: BATCH_SIZE",
		"value: \"32\"",
		"cpu: \"2\"",
		"memory: 4Gi",
		"nvidia.com/gpu: 1",
		"path: /data/input/docs.jsonl",
		"path: /data/output/embeddings",
	} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("expected manifest to contain %q, got:\n%s", want, manifest)
		}
	}
}

func TestK3sComputeJobRunnerWaitsForJobCompletionAndCollectsLogs(t *testing.T) {
	binDir := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "kubectl.log")
	writeFakeComputeKubectl(t, binDir, logPath)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("KUBECTL_LOG", logPath)
	t.Setenv("WORKSTATION_DRY_RUN", "")

	runner := k3sComputeJobRunner{Timeout: 2 * time.Second, PollInterval: 10 * time.Millisecond}
	result := runner.Run(contextBackground(), computeRunSpec{
		TaskID:       "ctask_abc123",
		RunID:        "crun_001",
		Attempt:      1,
		TemplateID:   "ctpl_embedding_batch",
		TaskType:     "embedding_batch",
		NodeID:       "node_gpu_01",
		NodeSelector: "gpu-worker-01",
		Image:        "workstation/bge-m3-embedding:latest",
		Parameters:   map[string]any{"output_dir": "/data/output/embeddings"},
		ResourceRequest: map[string]any{
			"device_type": "gpu",
			"gpu_count":   1,
		},
	})
	if !result.OK || result.ExternalJobID != "k3s:workstation-tasks:wscfn-task-abc123-1" {
		t.Fatalf("expected completed k3s job result, got %+v", result)
	}
	if result.Result["pod_name"] != "wscfn-task-abc123-1-pod" {
		t.Fatalf("expected pod metadata in result, got %+v", result.Result)
	}
	if !contains(mustJSON(result.Logs), "batch complete") {
		t.Fatalf("expected kubectl logs in runner result, got %+v", result.Logs)
	}
	rawLog, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read kubectl log: %v", err)
	}
	logText := string(rawLog)
	for _, want := range []string{
		"apply -f",
		"get job wscfn-task-abc123-1 -n workstation-tasks -o json",
		"get pods -n workstation-tasks -l workstation.cfn/task-id=ctask_abc123 -o json",
		"logs job/wscfn-task-abc123-1 -n workstation-tasks --tail 200",
	} {
		if !strings.Contains(logText, want) {
			t.Fatalf("expected kubectl command %q in log, got:\n%s", want, logText)
		}
	}
}

func TestK3sComputeJobRunnerRefreshMapsCompletedJob(t *testing.T) {
	binDir := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "kubectl.log")
	writeFakeComputeKubectl(t, binDir, logPath)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("KUBECTL_LOG", logPath)
	t.Setenv("WORKSTATION_DRY_RUN", "")

	runner := k3sComputeJobRunner{}
	result := runner.Refresh(contextBackground(), "k3s:workstation-tasks:wscfn-task-abc123-1")
	if !result.OK || !result.Terminal || result.Status != "succeeded" {
		t.Fatalf("expected refresh to return terminal succeeded job, got %+v", result)
	}
	if result.Result["pod_name"] != "wscfn-task-abc123-1-pod" || result.Result["namespace"] != "workstation-tasks" {
		t.Fatalf("expected k3s metadata in refresh result, got %+v", result.Result)
	}
	if !contains(mustJSON(result.Logs), "batch complete") {
		t.Fatalf("expected kubectl logs in refresh result, got %+v", result.Logs)
	}
}

func TestComputeTaskCreationQueuesUntilSchedulerTick(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)

	payload := map[string]any{
		"name":        "embedding-async-001",
		"template_id": "ctpl_embedding_batch",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "gpu", "gpu_count": 1},
	}

	type createResult struct {
		status int
		body   []byte
	}
	done := make(chan createResult, 1)
	go func() {
		res := request(t, handler, "/api/v1/compute-tasks", http.MethodPost, adminToken, mustJSONBytes(payload))
		done <- createResult{status: res.Code, body: append([]byte(nil), res.Body.Bytes()...)}
	}()

	var result createResult
	select {
	case result = <-done:
	case <-time.After(250 * time.Millisecond):
		close(runner.releaseRun)
		result = <-done
		t.Fatalf("expected compute task create to return before runner completes; got status=%d body=%s", result.status, string(result.body))
	}
	if result.status != http.StatusCreated {
		t.Fatalf("expected created response, got status=%d body=%s", result.status, string(result.body))
	}
	var created map[string]any
	decodeEnvelope(t, result.body, &created)
	if created["status"] != "queued" || created["external_job_id"] != "" {
		t.Fatalf("expected created task to wait in queue without external job, got %+v", created)
	}
	select {
	case <-runner.submitCalled:
		t.Fatal("expected compute runner not to be called during HTTP create")
	default:
	}

	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued compute tasks: %v", err)
	}
	select {
	case <-runner.submitCalled:
	case <-time.After(time.Second):
		t.Fatal("expected scheduler tick to submit queued task")
	}
	var scheduled map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+created["id"].(string), adminToken, &scheduled)
	if scheduled["status"] != "running" || scheduled["external_job_id"] != "probe-job-ctask" {
		t.Fatalf("expected scheduler to start task with external job id, got %+v", scheduled)
	}
}

func TestComputeResourceRequestParsing(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]any
		want computeResourceRequest
	}{
		{
			name: "cpu cores and memory gb",
			in:   map[string]any{"device_type": "cpu", "cpu_cores": 2, "memory_gb": 4},
			want: computeResourceRequest{DeviceType: "cpu", CPUMilli: 2000, MemoryBytes: 4 * 1024 * 1024 * 1024},
		},
		{
			name: "explicit memory string overrides template memory gb",
			in:   map[string]any{"device_type": "cpu", "cpu_cores": 1, "memory": "64Mi", "memory_gb": 4},
			want: computeResourceRequest{DeviceType: "cpu", CPUMilli: 1000, MemoryBytes: 64 * 1024 * 1024},
		},
		{
			name: "milli cpu string",
			in:   map[string]any{"device_type": "cpu", "cpu": "500m"},
			want: computeResourceRequest{DeviceType: "cpu", CPUMilli: 500},
		},
		{
			name: "gpu default count",
			in:   map[string]any{"device_type": "gpu"},
			want: computeResourceRequest{DeviceType: "gpu", GPUCount: 1},
		},
		{
			name: "npu default count",
			in:   map[string]any{"device_type": "npu"},
			want: computeResourceRequest{DeviceType: "npu", NPUCount: 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseComputeResourceRequest(tt.in)
			if got != tt.want {
				t.Fatalf("expected %+v, got %+v", tt.want, got)
			}
		})
	}
}

func TestHealthChecksRefreshRunningComputeTaskToTerminalState(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
		refreshResult: computeRunResult{
			OK:            true,
			Status:        "succeeded",
			Progress:      100,
			CurrentStep:   "completed",
			Terminal:      true,
			ExternalJobID: "probe-job-ctask",
			Result:        map[string]any{"namespace": "workstation-tasks", "job_name": "probe-job"},
			Logs:          []string{"probe job completed"},
		},
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)

	payload := map[string]any{
		"name":        "embedding-refresh-001",
		"template_id": "ctpl_embedding_batch",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "gpu", "gpu_count": 1},
	}
	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", adminToken, payload, http.StatusCreated, &created)
	taskID := created["id"].(string)
	if created["status"] != "queued" {
		t.Fatalf("expected newly created task to be queued, got %+v", created)
	}

	if err := app.runHealthChecksOnce(); err != nil {
		t.Fatalf("run health checks: %v", err)
	}
	if runner.submitCount != 1 {
		t.Fatalf("expected first health check to submit queued task, got %d", runner.submitCount)
	}
	if err := app.runHealthChecksOnce(); err != nil {
		t.Fatalf("run health checks again: %v", err)
	}
	if runner.refreshCount != 1 {
		t.Fatalf("expected second health check to refresh active task, got %d", runner.refreshCount)
	}

	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &detail)
	if detail["status"] != "succeeded" || detail["current_step"] != "completed" {
		t.Fatalf("expected refreshed task to be succeeded, got %+v", detail)
	}
	runs := detail["runs"].([]any)
	run := runs[0].(map[string]any)
	if run["status"] != "succeeded" || run["finished_at"] == nil {
		t.Fatalf("expected active run to be completed, got %+v", run)
	}

	var logs map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID+"/logs?tail=20", adminToken, &logs)
	if !contains(mustJSON(logs), "probe job completed") {
		t.Fatalf("expected refreshed runner logs, got %+v", logs)
	}
}

func TestCancelRunningComputeTaskCancelsExternalJobAndActiveRun(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)

	payload := map[string]any{
		"name":        "embedding-cancel-001",
		"template_id": "ctpl_embedding_batch",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "gpu", "gpu_count": 1},
	}
	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", adminToken, payload, http.StatusCreated, &created)
	taskID := created["id"].(string)
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued task: %v", err)
	}

	var canceled map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks/"+taskID+"/cancel", adminToken, map[string]any{}, http.StatusOK, &canceled)
	if canceled["status"] != "canceled" || runner.cancelCount != 1 || runner.lastCanceledJob != "probe-job-ctask" {
		t.Fatalf("expected cancel to update task and external job, got task=%+v cancelCount=%d last=%q", canceled, runner.cancelCount, runner.lastCanceledJob)
	}
	runs := canceled["runs"].([]any)
	run := runs[0].(map[string]any)
	if run["status"] != "canceled" || run["finished_at"] == nil {
		t.Fatalf("expected active run to be canceled, got %+v", run)
	}
}

func TestQueuedComputeTasksReserveResourcesAndWaitForRelease(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
		refreshResult: computeRunResult{
			OK:            true,
			Status:        "running",
			Progress:      60,
			CurrentStep:   "running",
			ExternalJobID: "probe-job-ctask",
			Result:        map[string]any{"namespace": "workstation-tasks"},
		},
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)

	first := createQueuedEmbeddingTask(t, handler, adminToken, registered.NodeID, "gpu-queue-first")
	second := createQueuedEmbeddingTask(t, handler, adminToken, registered.NodeID, "gpu-queue-second")

	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}
	if runner.submitCount != 1 {
		t.Fatalf("expected only first task to start while GPU is reserved, got submitCount=%d", runner.submitCount)
	}
	var firstDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+first, adminToken, &firstDetail)
	if firstDetail["status"] != "running" || firstDetail["reservation"] == nil {
		t.Fatalf("expected first task running with active reservation, got %+v", firstDetail)
	}
	var secondDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+second, adminToken, &secondDetail)
	if secondDetail["status"] != "queued" || secondDetail["error_code"] != "INSUFFICIENT_RESOURCES" {
		t.Fatalf("expected second task queued for resource shortage, got %+v", secondDetail)
	}

	runner.refreshResult = computeRunResult{
		OK:            true,
		Status:        "succeeded",
		Progress:      100,
		CurrentStep:   "completed",
		Terminal:      true,
		ExternalJobID: "probe-job-ctask",
		Result:        map[string]any{"namespace": "workstation-tasks"},
	}
	if err := app.runHealthChecksOnce(); err != nil {
		t.Fatalf("refresh first task: %v", err)
	}
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule second task: %v", err)
	}
	if runner.submitCount != 2 {
		t.Fatalf("expected second task to start after first releases reservation, got submitCount=%d", runner.submitCount)
	}
	getJSON(t, handler, "/api/v1/compute-tasks/"+second, adminToken, &secondDetail)
	if secondDetail["status"] != "running" || secondDetail["reservation"] == nil {
		t.Fatalf("expected second task running after reservation release, got %+v", secondDetail)
	}
}

func TestQueuedTaskWaitsWhenGlobalConcurrencyLimitReached(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 1, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	first := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "cpu-global-first")
	second := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "cpu-global-second")

	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}
	if runner.submitCount != 1 {
		t.Fatalf("expected only one task to submit under global concurrency limit, got %d", runner.submitCount)
	}
	var firstDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+first, adminToken, &firstDetail)
	if firstDetail["status"] != "running" {
		t.Fatalf("expected first task running, got %+v", firstDetail)
	}
	var secondDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+second, adminToken, &secondDetail)
	if secondDetail["status"] != "queued" || secondDetail["error_code"] != "CONCURRENCY_LIMIT" {
		t.Fatalf("expected second task queued by global concurrency limit, got %+v", secondDetail)
	}
}

func TestComputeTaskOverviewIncludesWaitingReasonSummary(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 1, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	_ = createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "overview-wait-first")
	_ = createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "overview-wait-second")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}

	var overview map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/overview", adminToken, &overview)
	waiting := overview["waiting_reason_summary"].(map[string]any)
	if waiting["CONCURRENCY_LIMIT"] != float64(1) {
		t.Fatalf("expected concurrency waiting summary, got %+v", overview)
	}
}

func TestQueuedTaskWaitsWhenNodeConcurrencyLimitReached(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 1}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	first := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "cpu-node-first")
	second := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "cpu-node-second")

	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}
	if runner.submitCount != 1 {
		t.Fatalf("expected only one task to submit under node concurrency limit, got %d", runner.submitCount)
	}
	var firstDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+first, adminToken, &firstDetail)
	if firstDetail["status"] != "running" {
		t.Fatalf("expected first task running, got %+v", firstDetail)
	}
	var secondDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+second, adminToken, &secondDetail)
	if secondDetail["status"] != "queued" || secondDetail["error_code"] != "NODE_CONCURRENCY_LIMIT" {
		t.Fatalf("expected second task queued by node concurrency limit, got %+v", secondDetail)
	}
}

func TestSchedulingTimeoutCancelsRunnerAndReleasesReservation(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10, SchedulingTimeoutSeconds: 1}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	taskID := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "cpu-scheduling-timeout")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued task: %v", err)
	}
	old := time.Now().Add(-2 * time.Minute).UnixMilli()
	if _, err := app.sqlDB.Exec(`UPDATE compute_tasks SET status='scheduling', scheduled_at=?, started_at=?, updated_at=?, external_job_id='probe-job-ctask' WHERE id=?`, old, old, old, taskID); err != nil {
		t.Fatalf("age scheduling task: %v", err)
	}
	if _, err := app.sqlDB.Exec(`UPDATE compute_task_runs SET status='scheduling', external_job_id='probe-job-ctask', finished_at=NULL WHERE task_id=?`, taskID); err != nil {
		t.Fatalf("age scheduling run: %v", err)
	}
	if err := app.recoverTimedOutComputeTasks(contextBackground()); err != nil {
		t.Fatalf("recover timed out tasks: %v", err)
	}
	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &detail)
	if detail["status"] != "failed" || detail["error_code"] != "SCHEDULING_TIMEOUT" || runner.cancelCount != 1 {
		t.Fatalf("expected scheduling timeout failure and runner cancel, detail=%+v cancelCount=%d", detail, runner.cancelCount)
	}
	reservations := detail["reservations"].([]any)
	if reservations[0].(map[string]any)["status"] != "released" {
		t.Fatalf("expected scheduling timeout to release reservation, got %+v", reservations)
	}
}

func TestRunningTimeoutCancelsRunnerAndReleasesReservation(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10, RunningTimeoutSeconds: 1}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	taskID := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "cpu-running-timeout")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued task: %v", err)
	}
	old := time.Now().Add(-2 * time.Minute).UnixMilli()
	if _, err := app.sqlDB.Exec(`UPDATE compute_tasks SET status='running', started_at=?, updated_at=?, external_job_id='probe-job-ctask' WHERE id=?`, old, old, taskID); err != nil {
		t.Fatalf("age running task: %v", err)
	}
	if err := app.recoverTimedOutComputeTasks(contextBackground()); err != nil {
		t.Fatalf("recover timed out tasks: %v", err)
	}
	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &detail)
	if detail["status"] != "failed" || detail["error_code"] != "RUNNING_TIMEOUT" || runner.cancelCount != 1 {
		t.Fatalf("expected running timeout failure and runner cancel, detail=%+v cancelCount=%d", detail, runner.cancelCount)
	}
	reservations := detail["reservations"].([]any)
	if reservations[0].(map[string]any)["status"] != "released" {
		t.Fatalf("expected running timeout to release reservation, got %+v", reservations)
	}
}

func TestOrphanReservationIsReleasedByHealthCheck(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10, OrphanReservationGraceSeconds: 1}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	taskID := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "cpu-orphan-reservation")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued task: %v", err)
	}
	old := time.Now().Add(-2 * time.Minute).UnixMilli()
	if _, err := app.sqlDB.Exec(`UPDATE compute_tasks SET status='queued', updated_at=? WHERE id=?`, old, taskID); err != nil {
		t.Fatalf("make task non-active: %v", err)
	}
	if _, err := app.sqlDB.Exec(`UPDATE compute_task_reservations SET reserved_at=?, updated_at=? WHERE task_id=?`, old, old, taskID); err != nil {
		t.Fatalf("age reservation: %v", err)
	}
	if err := app.releaseOrphanComputeTaskReservations(contextBackground()); err != nil {
		t.Fatalf("release orphan reservations: %v", err)
	}
	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &detail)
	reservations := detail["reservations"].([]any)
	latest := reservations[0].(map[string]any)
	if latest["status"] != "released" || latest["reason"] != "ORPHAN_RESERVATION_RELEASED" {
		t.Fatalf("expected orphan reservation release, got %+v", latest)
	}
}

func TestResourceInsufficientStillStaysQueued(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)

	first := createQueuedEmbeddingTask(t, handler, adminToken, registered.NodeID, "gpu-resource-first")
	second := createQueuedEmbeddingTask(t, handler, adminToken, registered.NodeID, "gpu-resource-second")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}
	var firstDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+first, adminToken, &firstDetail)
	if firstDetail["status"] != "running" {
		t.Fatalf("expected first task running, got %+v", firstDetail)
	}
	var secondDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+second, adminToken, &secondDetail)
	if secondDetail["status"] != "queued" || secondDetail["error_code"] != "INSUFFICIENT_RESOURCES" {
		t.Fatalf("expected resource shortage to stay queued, got %+v", secondDetail)
	}
}

func TestComputeTaskLifecycleAndSchedulerPreview(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)

	payload := map[string]any{
		"name":        "embedding-batch-001",
		"template_id": "ctpl_embedding_batch",
		"node_id":     registered.NodeID,
		"priority":    50,
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
			"batch_size":   32,
		},
		"resource_request": map[string]any{
			"device_type": "gpu",
			"gpu_count":   1,
		},
	}

	var preview map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks/validate", adminToken, payload, http.StatusOK, &preview)
	if preview["feasible"] != true {
		t.Fatalf("expected scheduling preview to be feasible, got %+v", preview)
	}
	if selected, ok := preview["selected_node"].(map[string]any); !ok || selected["id"] != registered.NodeID {
		t.Fatalf("expected preview to select requested node, got %+v", preview["selected_node"])
	}

	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", adminToken, payload, http.StatusCreated, &created)
	taskID, _ := created["id"].(string)
	if taskID == "" || created["status"] != "queued" || created["node_id"] != registered.NodeID {
		t.Fatalf("expected queued fake-runner task on requested node, got %+v", created)
	}
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued task: %v", err)
	}
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &created)
	if created["status"] != "succeeded" {
		t.Fatalf("expected scheduled fake-runner task to complete, got %+v", created)
	}

	var tasks []map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks", adminToken, &tasks)
	if len(tasks) != 1 || tasks[0]["id"] != taskID {
		t.Fatalf("expected task in list, got %+v", tasks)
	}

	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &detail)
	if detail["template_name"] == "" || detail["runner_type"] != "fake" {
		t.Fatalf("expected enriched task detail, got %+v", detail)
	}
	events, _ := detail["events"].([]any)
	if len(events) == 0 {
		t.Fatalf("expected task events in detail, got %+v", detail)
	}

	var logs map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID+"/logs?tail=20", adminToken, &logs)
	lines, _ := logs["lines"].([]any)
	if len(lines) == 0 {
		t.Fatalf("expected fake runner logs, got %+v", logs)
	}

	var deleted map[string]any
	deleteJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, http.StatusOK, &deleted)
	if deleted["ok"] != true {
		t.Fatalf("expected delete ok, got %+v", deleted)
	}
	getJSON(t, handler, "/api/v1/compute-tasks", adminToken, &tasks)
	if len(tasks) != 0 {
		t.Fatalf("expected deleted task hidden from list, got %+v", tasks)
	}
}

func TestComputeTaskValidationIncludesResourcePreview(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)

	var preview map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks/validate", adminToken, map[string]any{
		"template_id": "ctpl_embedding_batch",
		"node_id":     registered.NodeID,
		"resource_request": map[string]any{
			"device_type": "gpu",
			"gpu_count":   1,
			"cpu_cores":   2,
			"memory_gb":   8,
		},
		"parameters": map[string]any{
			"model_name":   "Xorbits/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output",
		},
	}, http.StatusOK, &preview)
	candidate := preview["candidates"].([]any)[0].(map[string]any)
	if candidate["resource_request"] == nil || candidate["reserved"] == nil || candidate["available_after"] == nil {
		t.Fatalf("expected resource preview fields, got %+v", candidate)
	}
}

func TestComputeTaskPreviewExposesNodeStateAndRejectsControlPlane(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	payload := map[string]any{
		"name":        "cpu-batch-on-control-plane",
		"template_id": "ctpl_llm_batch",
		"node_id":     "node_control_plane",
		"parameters": map[string]any{
			"model_name":  "llama3.1:8b",
			"prompt_file": "/data/input/prompts.jsonl",
			"output_dir":  "/data/output/llm",
			"batch_size":  1,
			"max_tokens":  128,
			"temperature": 0.2,
		},
		"resource_request": map[string]any{"device_type": "cpu"},
	}

	var preview map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks/validate", adminToken, payload, http.StatusOK, &preview)
	if preview["feasible"] == true || !contains(mustJSON(preview), "control-plane node cannot run compute tasks") {
		t.Fatalf("expected control-plane node to be infeasible, got %+v", preview)
	}
	candidates, _ := preview["candidates"].([]any)
	if len(candidates) == 0 {
		t.Fatalf("expected scheduler candidates, got %+v", preview)
	}
	candidate := candidates[0].(map[string]any)
	for _, key := range []string{"status", "scheduling_state", "scheduler_status"} {
		if _, ok := candidate[key]; !ok {
			t.Fatalf("expected candidate to expose %s, got %+v", key, candidate)
		}
	}
}

func TestComputeTaskPoolAdmissionBlocksValidationAndCreate(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNodeWithIdentity(t, handler, adminToken, map[string]any{
		"hostname":  "pool-blocked-worker",
		"node_type": "cpu",
	})

	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name":        "关闭调度池",
		"pool_type":   "cpu",
		"status":      "active",
		"schedulable": false,
	}, http.StatusCreated, &pool)
	poolID := pool["id"].(string)
	res := request(t, handler, "/api/v1/compute-pools/"+poolID+"/nodes/"+registered.NodeID, http.MethodPost, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected node added to pool, got %d body=%s", res.Code, res.Body.String())
	}

	payload := map[string]any{
		"template_id":     "ctpl_embedding_batch",
		"scheduling_mode": "pool",
		"pool_id":         poolID,
		"parameters": map[string]any{
			"model_name": "BAAI/bge-m3", "input_source": "/data/input/docs.jsonl", "output_dir": "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "cpu", "gpu_count": 0, "npu_count": 0},
	}
	var preview map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks/validate", adminToken, payload, http.StatusOK, &preview)
	if preview["feasible"] == true || !contains(mustJSON(preview["pool_admission"]), "POOL_NOT_SCHEDULABLE") {
		t.Fatalf("expected pool admission to block validation, got %+v", preview)
	}

	res = request(t, handler, "/api/v1/compute-tasks", http.MethodPost, adminToken, mustJSONBytes(payload))
	if res.Code != http.StatusConflict || !contains(res.Body.String(), "POOL_NOT_SCHEDULABLE") {
		t.Fatalf("expected pool admission to block create, got %d body=%s", res.Code, res.Body.String())
	}
}

func TestComputeTaskRetryAndPermissions(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)

	createManagedUserForTest(t, app, "viewer", "Viewer123!", "viewer")
	viewerToken := loginAccessToken(t, handler, "viewer", "Viewer123!")

	payload := map[string]any{
		"name":        "rerank-fail-then-retry",
		"template_id": "ctpl_rerank_batch",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"model_name":       "BAAI/bge-reranker-v2-m3",
			"input_source":     "/data/input/pairs.jsonl",
			"output_dir":       "/data/output/rerank",
			"simulate_failure": true,
		},
		"resource_request": map[string]any{"device_type": "gpu", "gpu_count": 1},
	}

	res := request(t, handler, "/api/v1/compute-tasks", http.MethodPost, viewerToken, mustJSONBytes(payload))
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer create to be forbidden, got %d body=%s", res.Code, res.Body.String())
	}

	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", adminToken, payload, http.StatusCreated, &created)
	if created["status"] != "queued" {
		t.Fatalf("expected simulated task to start queued, got %+v", created)
	}
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued failure task: %v", err)
	}
	getJSON(t, handler, "/api/v1/compute-tasks/"+created["id"].(string), adminToken, &created)
	if created["status"] != "failed" || created["error_code"] == "" {
		t.Fatalf("expected simulated failed task, got %+v", created)
	}

	taskID := created["id"].(string)
	var viewed map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, viewerToken, &viewed)
	if viewed["id"] != taskID {
		t.Fatalf("expected viewer to read compute task detail, got %+v", viewed)
	}

	var retried map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks/"+taskID+"/retry", adminToken, map[string]any{"parameters": map[string]any{"simulate_failure": false}}, http.StatusOK, &retried)
	if retried["status"] != "queued" {
		t.Fatalf("expected retry to return to queue, got %+v", retried)
	}
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule retried task: %v", err)
	}
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &retried)
	if retried["status"] != "succeeded" {
		t.Fatalf("expected retry to rerun and succeed, got %+v", retried)
	}
}

type asyncComputeRunnerProbe struct {
	submitCalled    chan struct{}
	releaseRun      chan struct{}
	once            sync.Once
	refreshResult   computeRunResult
	submitCount     int
	refreshCount    int
	cancelCount     int
	lastCanceledJob string
}

func (r *asyncComputeRunnerProbe) RunnerType() string {
	return "k3s_job"
}

func (r *asyncComputeRunnerProbe) Submit(ctx context.Context, spec computeRunSpec) computeRunResult {
	if ctx.Err() != nil {
		return computeRunResult{OK: false, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	r.markSubmitted()
	r.submitCount++
	return computeRunResult{OK: true, ExternalJobID: "probe-job-ctask", Result: map[string]any{"task_id": spec.TaskID}, Logs: []string{"probe job submitted"}}
}

func (r *asyncComputeRunnerProbe) Refresh(ctx context.Context, externalJobID string) computeRunResult {
	if ctx.Err() != nil {
		return computeRunResult{OK: false, ExternalJobID: externalJobID, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	r.refreshCount++
	if r.refreshResult.ExternalJobID == "" {
		r.refreshResult.ExternalJobID = externalJobID
	}
	if r.refreshResult.Status == "" {
		r.refreshResult.Status = "running"
	}
	return r.refreshResult
}

func (r *asyncComputeRunnerProbe) Run(ctx context.Context, spec computeRunSpec) computeRunResult {
	r.markSubmitted()
	select {
	case <-r.releaseRun:
		return computeRunResult{OK: true, ExternalJobID: "probe-job-ctask", Result: map[string]any{"task_id": spec.TaskID}, Logs: []string{"probe job completed"}}
	case <-ctx.Done():
		return computeRunResult{OK: false, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
}

func (r *asyncComputeRunnerProbe) Cancel(ctx context.Context, externalJobID string) computeRunResult {
	if ctx.Err() != nil {
		return computeRunResult{OK: false, ExternalJobID: externalJobID, ErrorCode: "CONTEXT_CANCELED", ErrorMessage: ctx.Err().Error()}
	}
	r.cancelCount++
	r.lastCanceledJob = externalJobID
	return computeRunResult{OK: true, ExternalJobID: externalJobID, Result: map[string]any{"canceled": true}}
}

func (r *asyncComputeRunnerProbe) markSubmitted() {
	r.once.Do(func() { close(r.submitCalled) })
}

func seedComputeTestGPU(t *testing.T, handler http.Handler, registered agentRegisterResponse) {
	t.Helper()
	postJSON(t, handler, "/api/agent/v1/accelerators", registered.AgentToken, map[string]any{
		"node_id": registered.NodeID,
		"accelerators": []map[string]any{{
			"type": "nvidia_gpu", "vendor": "NVIDIA", "model": "RTX 4090", "device_index": 0,
			"uuid": "GPU-compute-test", "memory_total_bytes": 24 * 1024 * 1024 * 1024,
		}},
	}, http.StatusOK, nil)
}

func createQueuedEmbeddingTask(t *testing.T, handler http.Handler, adminToken, nodeID, name string) string {
	t.Helper()
	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", adminToken, map[string]any{
		"name":        name,
		"template_id": "ctpl_embedding_batch",
		"node_id":     nodeID,
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "gpu", "gpu_count": 1},
	}, http.StatusCreated, &created)
	if created["status"] != "queued" {
		t.Fatalf("expected created task to be queued, got %+v", created)
	}
	return created["id"].(string)
}

func createQueuedCPUTask(t *testing.T, handler http.Handler, adminToken, nodeID, name string) string {
	t.Helper()
	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", adminToken, map[string]any{
		"name":        name,
		"template_id": "ctpl_embedding_batch",
		"node_id":     nodeID,
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "cpu", "gpu_count": 0, "npu_count": 0},
	}, http.StatusCreated, &created)
	if created["status"] != "queued" {
		t.Fatalf("expected created CPU task to be queued, got %+v", created)
	}
	return created["id"].(string)
}

func deleteJSON(t *testing.T, handler http.Handler, path, token string, wantStatus int, out any) {
	t.Helper()
	res := request(t, handler, path, http.MethodDelete, token, nil)
	if res.Code != wantStatus {
		t.Fatalf("DELETE %s status %d body %s", path, res.Code, res.Body.String())
	}
	if out != nil {
		decodeEnvelope(t, res.Body.Bytes(), out)
	}
}

func mustJSONBytes(value any) []byte {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return raw
}

func writeFakeComputeKubectl(t *testing.T, binDir, logPath string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		path := filepath.Join(binDir, "kubectl.bat")
		content := "@echo off\r\n" +
			"echo %*>>\"%KUBECTL_LOG%\"\r\n" +
			"if \"%1\"==\"apply\" echo job.batch/wscfn-task-abc123-1 created & exit /b 0\r\n" +
			"if \"%1\"==\"get\" if \"%2\"==\"job\" echo {\"status\":{\"conditions\":[{\"type\":\"Complete\",\"status\":\"True\"}],\"succeeded\":1}} & exit /b 0\r\n" +
			"if \"%1\"==\"get\" if \"%2\"==\"pods\" echo {\"items\":[{\"metadata\":{\"name\":\"wscfn-task-abc123-1-pod\"},\"status\":{\"phase\":\"Succeeded\",\"containerStatuses\":[{\"ready\":false,\"restartCount\":0}]}}]} & exit /b 0\r\n" +
			"if \"%1\"==\"logs\" echo batch complete & exit /b 0\r\n" +
			"exit /b 0\r\n"
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatalf("write fake compute kubectl: %v", err)
		}
		return
	}
	path := filepath.Join(binDir, "kubectl")
	content := "#!/usr/bin/env bash\n" +
		"echo \"$*\" >>\"$KUBECTL_LOG\"\n" +
		"if [[ \"$1\" == \"apply\" ]]; then echo job.batch/wscfn-task-abc123-1 created; exit 0; fi\n" +
		"if [[ \"$1\" == \"get\" && \"$2\" == \"job\" ]]; then echo '{\"status\":{\"conditions\":[{\"type\":\"Complete\",\"status\":\"True\"}],\"succeeded\":1}}'; exit 0; fi\n" +
		"if [[ \"$1\" == \"get\" && \"$2\" == \"pods\" ]]; then echo '{\"items\":[{\"metadata\":{\"name\":\"wscfn-task-abc123-1-pod\"},\"status\":{\"phase\":\"Succeeded\",\"containerStatuses\":[{\"ready\":false,\"restartCount\":0}]}}]}'; exit 0; fi\n" +
		"if [[ \"$1\" == \"logs\" ]]; then echo batch complete; exit 0; fi\n" +
		"exit 0\n"
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake compute kubectl: %v", err)
	}
}
