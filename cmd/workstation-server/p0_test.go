package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	serverservices "workstation-cfn/internal/server/services"
)

func TestP0HealthzReportsK3sStatusAndJoinCommandsUsePlatformManagedWorkerJoin(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var health map[string]any
	getJSON(t, handler, "/healthz", "", &health)
	k3sStatus, ok := health["k3s_status"].(map[string]any)
	if !ok || k3sStatus["status"] == "" || k3sStatus["server_url"] == "" {
		t.Fatalf("expected healthz to expose k3s status and server url, got %+v", health)
	}

	var tokenResult struct {
		JoinCommand string `json:"join_command"`
	}
	postJSON(t, handler, "/api/v1/nodes/join-token", adminToken, map[string]any{
		"name": "linux-gpu", "os_type": "linux", "node_type": "gpu", "expires_in_minutes": 60,
	}, http.StatusCreated, &tokenResult)
	if !contains(tokenResult.JoinCommand, "install-agent.sh") || contains(tokenResult.JoinCommand, "--k3s-server") || contains(tokenResult.JoinCommand, "--k3s-token") {
		t.Fatalf("expected join command to use platform-managed k3s worker join without exposing k3s options, got %s", tokenResult.JoinCommand)
	}
}

func TestP0ManifestIncludesVolumesDeviceResourcesAndOpenWebUIModelEndpoint(t *testing.T) {
	node := apiNode{Name: "gpu-node-01", K8sNodeName: "gpu-node-01"}
	service := apiService{
		Name:         "openwebui-01",
		TemplateType: "openwebui",
		Image:        "ghcr.io/open-webui/open-webui:main",
		Namespace:    "workstation-system",
		WorkloadName: "openwebui-01",
		ServiceName:  "openwebui-01-svc",
		Ports:        []map[string]any{{"container": float64(3000), "host": float64(30080)}},
		Parameters: map[string]any{
			"data_dir":             "/data/openwebui",
			"model_service_source": "internal_ollama",
			"ollama_base_url":      "http://10.1.1.21:11434",
		},
	}
	manifest := renderManifest(deployContext{Service: service, Node: node})
	for _, expected := range []string{
		"nodeSelector:",
		"kubernetes.io/hostname: gpu-node-01",
		"name: OPENWEBUI_DATA_DIR",
		"value: \"/data/openwebui\"",
		"name: OLLAMA_BASE_URL",
		"value: \"http://10.1.1.21:11434\"",
		"nodePort: 30080",
	} {
		if !contains(manifest, expected) {
			t.Fatalf("expected manifest to contain %q:\n%s", expected, manifest)
		}
	}

	gpuService := apiService{
		Name:         "ollama-01",
		TemplateType: "ollama",
		Image:        "ollama/ollama:latest",
		Namespace:    "workstation-system",
		WorkloadName: "ollama-01",
		ServiceName:  "ollama-01-svc",
		Ports:        []map[string]any{{"container": float64(11434), "host": float64(31434)}},
		Parameters:   map[string]any{"device_type": "gpu", "gpu_count": float64(1), "data_dir": "/data/ollama"},
	}
	gpuManifest := renderManifest(deployContext{Service: gpuService, Node: node})
	for _, expected := range []string{"nvidia.com/gpu: 1", "name: OLLAMA_DATA_DIR", "value: \"/data/ollama\""} {
		if !contains(gpuManifest, expected) {
			t.Fatalf("expected GPU manifest to contain %q:\n%s", expected, gpuManifest)
		}
	}
}

func TestManifestUsesLiveSchedulerNodeNameAndSeparateNodePortTargetPort(t *testing.T) {
	node := apiNode{
		Name:        "WIN-JSCHHH7IGCC",
		Hostname:    "WIN-JSCHHH7IGCC",
		K8sNodeName: "WIN-JSCHHH7IGCC",
		SchedulerStatus: map[string]any{
			"status":    "ready",
			"node_name": "win-jschhh7igcc",
		},
	}
	service := apiService{
		Name:         "ollama-01",
		TemplateType: "ollama",
		Image:        "ollama/ollama:latest",
		Namespace:    "workstation-system",
		WorkloadName: "ollama-01",
		ServiceName:  "ollama-01-svc",
		Ports:        []map[string]any{{"container": float64(11434), "host": float64(30011)}},
		Parameters:   map[string]any{"device_type": "cpu", "data_dir": "/data/ollama"},
	}

	manifest := renderManifest(deployContext{Service: service, Node: node})

	for _, expected := range []string{
		"kubernetes.io/hostname: win-jschhh7igcc",
		"containerPort: 11434",
		"port: 11434",
		"targetPort: 11434",
		"nodePort: 30011",
	} {
		if !contains(manifest, expected) {
			t.Fatalf("expected manifest to contain %q:\n%s", expected, manifest)
		}
	}
	if contains(manifest, "kubernetes.io/hostname: WIN-JSCHHH7IGCC") {
		t.Fatalf("manifest should not use the stale uppercase node selector:\n%s", manifest)
	}
}

func TestP0DashboardIncidentsSummarizeNodeServiceAndTaskFailures(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), Deployer: failingDeployer{}, K3sChecker: okK3sChecker})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var created struct {
		ServiceID string `json:"service_id"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-fail", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusCreated, &created)

	var dashboard map[string]any
	getJSON(t, handler, "/api/v1/dashboard/overview", adminToken, &dashboard)
	incidents, ok := dashboard["incidents"].([]any)
	if !ok || len(incidents) == 0 {
		t.Fatalf("expected dashboard incidents, got %+v", dashboard)
	}
	if !contains(mustJSON(incidents), "ollama-fail") || !contains(mustJSON(incidents), "KUBE_API_UNAVAILABLE") {
		t.Fatalf("expected service/task failure incident in dashboard, got %+v", incidents)
	}
}

func TestP0ServiceHealthRefreshAndRuntimeResourceSummary(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var created struct {
		ServiceID string `json:"service_id"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-health", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusCreated, &created)

	healthServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"models":[]}`))
	}))
	t.Cleanup(healthServer.Close)

	if _, err := app.sqlDB.Exec(`UPDATE service_instances SET access_url=?, health_status='checking' WHERE id=?`, healthServer.URL, created.ServiceID); err != nil {
		t.Fatalf("update service url: %v", err)
	}
	if _, err := app.sqlDB.Exec(`INSERT INTO service_runtime_status (id, service_id, pod_name, phase, ready, restart_count, cpu_usage_percent, memory_used_bytes, accelerator_usage_json, checked_at, created_at) VALUES (?, ?, 'ollama-health-pod', 'Running', 1, 2, 17.5, 268435456, '{"gpu_utilization_percent":44}', 1000, 1000)`, mustID("rt"), created.ServiceID); err != nil {
		t.Fatalf("insert runtime status: %v", err)
	}
	if err := app.runHealthChecksOnce(); err != nil {
		t.Fatalf("run health checks: %v", err)
	}

	var service map[string]any
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID, adminToken, &service)
	if service["health_status"] != "passing" {
		t.Fatalf("expected passing health status, got %+v", service)
	}
	resource := service["resource_summary"].(map[string]any)
	if resource["cpu_usage_percent"].(float64) != 17.5 || resource["memory_used_bytes"].(float64) != 268435456 || resource["accelerator_usage_percent"].(float64) != 44 {
		t.Fatalf("expected runtime resource summary, got %+v", resource)
	}
}

func TestP0ServiceResourceSummaryFallsBackToNodeMetrics(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	postJSON(t, handler, "/api/agent/v1/metrics", registered.AgentToken, map[string]any{
		"node_id": registered.NodeID,
		"cpu":     map[string]any{"usage_percent": 42},
		"memory":  map[string]any{"total_bytes": 1000, "used_bytes": 610},
		"disk":    map[string]any{"total_bytes": 2000, "used_bytes": 880},
	}, http.StatusOK, nil)
	postJSON(t, handler, "/api/agent/v1/accelerators", registered.AgentToken, map[string]any{
		"node_id": registered.NodeID,
		"accelerators": []map[string]any{{
			"type": "nvidia_gpu", "vendor": "NVIDIA", "model": "RTX 4090", "device_index": 0,
			"uuid": "GPU-test", "memory_total_bytes": 24000, "memory_used_bytes": 12000,
			"utilization_percent": 68, "temperature_celsius": 72,
		}},
	}, http.StatusOK, nil)

	var created struct {
		ServiceID string `json:"service_id"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-estimated", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusCreated, &created)

	var service map[string]any
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID, adminToken, &service)
	resource := service["resource_summary"].(map[string]any)
	if resource["estimated"] != true || resource["cpu_usage_percent"].(float64) != 42 || resource["memory_used_bytes"].(float64) != 610 || resource["accelerator_usage_percent"].(float64) != 68 {
		t.Fatalf("expected estimated service resource from node metrics, got %+v", resource)
	}
}

func TestP0ServiceEventsExposeHealthFailures(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var created struct {
		ServiceID string `json:"service_id"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-events", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusCreated, &created)
	if _, err := app.sqlDB.Exec(`UPDATE service_instances SET access_url='http://127.0.0.1:1', health_status='checking' WHERE id=?`, created.ServiceID); err != nil {
		t.Fatalf("update service url: %v", err)
	}
	if err := app.runHealthChecksOnce(); err != nil {
		t.Fatalf("run health checks: %v", err)
	}

	var events []map[string]any
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID+"/events", adminToken, &events)
	if len(events) == 0 || events[0]["reason"] != "SERVICE_HEALTHCHECK_FAILED" {
		t.Fatalf("expected health failure service event, got %+v", events)
	}
}

func TestP0HealthCheckUsesFreshKubernetesReadinessWhenNodePortIsUnreachable(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var created struct {
		ServiceID string `json:"service_id"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_embedding",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "embedding-nodeport-unreachable", "image": serverservices.DomesticPythonRuntime, "port": 30081,
			"model_name": serverservices.ModelScopeEmbedding, "model_source": "modelscope", "pypi_index_url": serverservices.DomesticPyPIIndex,
			"data_dir": "/models", "device_type": "cpu",
		},
	}, http.StatusCreated, &created)

	now := int64(2000000000000)
	if _, err := app.sqlDB.Exec(`UPDATE service_instances SET access_url='http://127.0.0.1:1', health_status='checking', updated_at=? WHERE id=?`, now, created.ServiceID); err != nil {
		t.Fatalf("update service url: %v", err)
	}
	if _, err := app.sqlDB.Exec(`INSERT INTO service_runtime_status (id, service_id, pod_name, phase, ready, restart_count, cpu_usage_percent, memory_used_bytes, accelerator_usage_json, checked_at, created_at) VALUES (?, ?, 'embedding-ready-pod', 'Running', 1, 0, 0, 0, '{}', ?, ?)`, mustID("rt"), created.ServiceID, now, now); err != nil {
		t.Fatalf("insert runtime status: %v", err)
	}
	if err := app.runHealthChecksOnce(); err != nil {
		t.Fatalf("run health checks: %v", err)
	}

	var service map[string]any
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID, adminToken, &service)
	if service["status"] != "running" || service["health_status"] != "passing" {
		t.Fatalf("expected fresh Kubernetes readiness to keep service passing, got %+v", service)
	}
	if stringValue(service["last_error"]) != "" {
		t.Fatalf("expected readiness fallback to clear last_error, got %+v", service["last_error"])
	}
}

func TestP0DeployValidateBlocksWhenK3sIsUnavailable(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:    dbPath,
		PublicDir: filepath.Join("..", "..", "frontend"),
		K3sChecker: func() k3sCheckResult {
			return k3sCheckResult{OK: false, Status: "unavailable", Message: "kubectl cannot reach apiserver"}
		},
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var validate map[string]any
	postJSON(t, handler, "/api/v1/services/deploy/validate", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-k3s-blocked", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusOK, &validate)
	if validate["valid"] == true || !contains(mustJSON(validate["blocking_errors"]), "k3s.api") {
		t.Fatalf("expected k3s.api blocking error, got %+v", validate)
	}
}

func TestP0RuntimeCollectorWritesServiceRuntimeStatus(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:     dbPath,
		PublicDir:  filepath.Join("..", "..", "frontend"),
		DryRun:     true,
		K3sChecker: okK3sChecker,
		RuntimeCollector: func(service apiService) (runtimeSnapshot, bool) {
			return runtimeSnapshot{
				PodName:                 "ollama-runtime-pod",
				Phase:                   "Running",
				Ready:                   true,
				RestartCount:            3,
				CPUUsagePercent:         9.5,
				MemoryUsedBytes:         512 * 1024 * 1024,
				AcceleratorUsagePercent: 55,
			}, true
		},
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var created struct {
		ServiceID string `json:"service_id"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-runtime", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusCreated, &created)

	if err := app.refreshRuntimeStatusOnce(); err != nil {
		t.Fatalf("refresh runtime: %v", err)
	}
	var service map[string]any
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID, adminToken, &service)
	resource := service["resource_summary"].(map[string]any)
	if resource["pod_name"] != "ollama-runtime-pod" || resource["phase"] != "Running" || resource["ready"] != true || resource["restart_count"].(float64) != 3 {
		t.Fatalf("expected runtime pod status, got %+v", resource)
	}
	if resource["cpu_usage_percent"].(float64) != 9.5 || resource["memory_used_bytes"].(float64) != 512*1024*1024 || resource["accelerator_usage_percent"].(float64) != 55 {
		t.Fatalf("expected runtime resource metrics, got %+v", resource)
	}
}

func TestP0OpenWebUIUsesClusterServiceDNSForInternalOllama(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, K3sChecker: okK3sChecker})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var ollamaCreated struct {
		ServiceID string `json:"service_id"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-internal", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusCreated, &ollamaCreated)
	ollamaService, err := app.serviceDetail(ollamaCreated.ServiceID)
	if err != nil {
		t.Fatalf("ollama detail: %v", err)
	}

	var openWebUICreated struct {
		ServiceID string `json:"service_id"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_openwebui",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "openwebui-internal", "image": "ghcr.io/open-webui/open-webui:main", "port": 30080, "data_dir": "/data/openwebui",
			"model_service_source": "internal_ollama", "ollama_service_id": ollamaCreated.ServiceID,
		},
	}, http.StatusCreated, &openWebUICreated)

	var service map[string]any
	getJSON(t, handler, "/api/v1/services/"+openWebUICreated.ServiceID, adminToken, &service)
	env := service["env"].(map[string]any)
	expected := fmt.Sprintf("http://%s.%s.svc.cluster.local:11434", ollamaService.ServiceName, ollamaService.Namespace)
	if env["OLLAMA_BASE_URL"] != expected {
		t.Fatalf("expected OpenWebUI to use cluster DNS %s, got %+v", expected, env)
	}
}

func TestP0KubectlDeployWaitsForRolloutStatus(t *testing.T) {
	binDir := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "kubectl.log")
	writeFakeKubectl(t, binDir, logPath)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("KUBECTL_LOG", logPath)
	t.Setenv("WORKSTATION_DRY_RUN", "")

	deployer := kubectlDeployer{}
	result := deployer.Deploy(deployContext{
		Node: apiNode{Name: "gpu-node-01", K8sNodeName: "gpu-node-01"},
		Service: apiService{
			Name:         "ollama-01",
			TemplateType: "ollama",
			Image:        "ollama/ollama:latest",
			Namespace:    "workstation-system",
			WorkloadName: "ollama-01",
			ServiceName:  "ollama-01-svc",
			Ports:        []map[string]any{{"container": float64(11434), "host": float64(31434)}},
			Parameters:   map[string]any{"device_type": "gpu", "gpu_count": float64(1), "data_dir": "/data/ollama"},
		},
	})
	if result.OK || result.Code != "KUBE_ROLLOUT_FAILED" {
		t.Fatalf("expected rollout failure after successful apply, got %+v", result)
	}
	rawLog, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read kubectl log: %v", err)
	}
	if !contains(string(rawLog), "apply") || !contains(string(rawLog), "rollout status deployment/ollama-01 -n workstation-system") {
		t.Fatalf("expected apply and rollout status commands, got %s", string(rawLog))
	}
}

func writeFakeKubectl(t *testing.T, binDir, logPath string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		path := filepath.Join(binDir, "kubectl.bat")
		content := "@echo off\r\n" +
			"echo %*>>\"%KUBECTL_LOG%\"\r\n" +
			"if \"%1\"==\"apply\" echo deployment.apps/ollama-01 configured & exit /b 0\r\n" +
			"if \"%1\"==\"rollout\" echo deployment \"ollama-01\" exceeded its progress deadline 1>&2 & exit /b 1\r\n" +
			"exit /b 0\r\n"
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatalf("write fake kubectl: %v", err)
		}
		return
	}
	path := filepath.Join(binDir, "kubectl")
	content := "#!/usr/bin/env bash\n" +
		"echo \"$*\" >>\"$KUBECTL_LOG\"\n" +
		"if [[ \"$1\" == \"apply\" ]]; then echo deployment.apps/ollama-01 configured; exit 0; fi\n" +
		"if [[ \"$1\" == \"rollout\" ]]; then echo 'deployment \"ollama-01\" exceeded its progress deadline' >&2; exit 1; fi\n" +
		"exit 0\n"
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake kubectl: %v", err)
	}
}

