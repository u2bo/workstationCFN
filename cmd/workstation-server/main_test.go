package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	servernodes "workstation-cfn/internal/server/nodes"
	serverservices "workstation-cfn/internal/server/services"
)

func TestGoControlPlaneAuthTemplatesAndEmptyState(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	var bootstrap struct {
		Initialized bool `json:"initialized"`
	}
	getJSON(t, handler, "/api/v1/auth/bootstrap", "", &bootstrap)
	if bootstrap.Initialized {
		t.Fatal("expected fresh database to be uninitialized")
	}

	var setup struct {
		User        apiUser `json:"user"`
		AccessToken string  `json:"access_token"`
		ExpiresIn   int64   `json:"expires_in"`
	}
	setupRes := postJSONResponse(t, handler, "/api/v1/auth/bootstrap", "", nil, map[string]string{
		"username": "admin",
		"password": "ChangeMe123!",
	}, http.StatusCreated, &setup)
	if setup.User.Username != "admin" || setup.AccessToken == "" || setup.ExpiresIn <= 0 {
		t.Fatalf("unexpected setup response: %+v", setup)
	}
	refreshCookie := findCookie(t, setupRes.Result().Cookies(), "workstation_refresh_token")
	if refreshCookie.HttpOnly != true || refreshCookie.Value == "" {
		t.Fatalf("expected bootstrap to issue refresh cookie, got %+v", refreshCookie)
	}
	if strings.Count(setup.AccessToken, ".") != 2 {
		t.Fatalf("expected bootstrap access token to be JWT-like, got %q", setup.AccessToken)
	}

	var me apiUser
	getJSON(t, handler, "/api/v1/auth/me", setup.AccessToken, &me)
	if me.Username != "admin" || me.Role != "admin" {
		t.Fatalf("unexpected me response: %+v", me)
	}
	if len(me.Permissions) == 0 || me.RoleID != "role_admin" || me.RoleCode != "admin" {
		t.Fatalf("expected me response to include role and permissions snapshot, got %+v", me)
	}

	var templates []apiTemplate
	getJSON(t, handler, "/api/v1/service-templates", setup.AccessToken, &templates)
	if len(templates) != 4 {
		t.Fatalf("expected 4 templates, got %d", len(templates))
	}
	var ollama *apiTemplate
	var openWebUI *apiTemplate
	var embedding *apiTemplate
	var rerank *apiTemplate
	for index := range templates {
		if templates[index].Type == "ollama" {
			ollama = &templates[index]
		}
		if templates[index].Type == "openwebui" {
			openWebUI = &templates[index]
		}
		if templates[index].Type == "embedding" {
			embedding = &templates[index]
		}
		if templates[index].Type == "rerank" {
			rerank = &templates[index]
		}
	}
	if ollama == nil || ollama.DefaultImage != "m.daocloud.io/docker.io/ollama/ollama:latest" || ollama.DefaultValues["model_name"] != "qwen2.5:1.5b" {
		t.Fatalf("expected Ollama to use domestic mirror and sub-2B default model, got %+v", ollama)
	}
	if openWebUI == nil || openWebUI.DefaultImage != "m.daocloud.io/ghcr.io/open-webui/open-webui:main" {
		t.Fatalf("expected OpenWebUI to use domestic ghcr mirror, got %+v", openWebUI)
	}
	if embedding == nil || rerank == nil {
		t.Fatalf("expected BGE embedding and rerank templates, got %+v", templates)
	}
	for _, tpl := range []*apiTemplate{embedding, rerank} {
		if tpl.DefaultImage != "m.daocloud.io/docker.io/python:3.11-slim" {
			t.Fatalf("expected %s to use public domestic Python runtime image, got %q", tpl.Type, tpl.DefaultImage)
		}
		if strings.HasPrefix(stringValue(tpl.DefaultValues["image"]), "workstation/") {
			t.Fatalf("expected %s default image not to require local workstation image, got %+v", tpl.Type, tpl.DefaultValues)
		}
		if tpl.DefaultValues["model_source"] != "modelscope" || tpl.DefaultValues["pypi_index_url"] != "https://pypi.tuna.tsinghua.edu.cn/simple" {
			t.Fatalf("expected %s to default to ModelScope and domestic PyPI, got %+v", tpl.Type, tpl.DefaultValues)
		}
	}
	if embedding.DefaultValues["model_name"] != "Xorbits/bge-m3" {
		t.Fatalf("expected ModelScope BGE-M3 embedding default, got %+v", embedding.DefaultValues)
	}
	if rerank.DefaultValues["model_name"] != "AI-ModelScope/bge-reranker-v2-m3" {
		t.Fatalf("expected ModelScope BGE reranker default, got %+v", rerank.DefaultValues)
	}

	var dashboard map[string]any
	getJSON(t, handler, "/api/v1/dashboard/overview", setup.AccessToken, &dashboard)
	if dashboard["node_health"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("expected node health to include seeded control-plane node: %+v", dashboard["node_health"])
	}

	var nodes []map[string]any
	getJSON(t, handler, "/api/v1/nodes", setup.AccessToken, &nodes)
	if len(nodes) != 1 || nodes[0]["node_role"] != "control-plane" {
		t.Fatalf("expected seeded control-plane node, got %+v", nodes)
	}

	var services []any
	getJSON(t, handler, "/api/v1/services", setup.AccessToken, &services)
	if len(services) != 0 {
		t.Fatalf("expected empty services, got %d", len(services))
	}

	var tasks []any
	getJSON(t, handler, "/api/v1/tasks", setup.AccessToken, &tasks)
	if len(tasks) != 0 {
		t.Fatalf("expected empty tasks, got %d", len(tasks))
	}

	var login struct {
		User        apiUser `json:"user"`
		AccessToken string  `json:"access_token"`
		ExpiresIn   int64   `json:"expires_in"`
	}
	loginRes := postJSONResponse(t, handler, "/api/v1/auth/login", "", nil, map[string]string{
		"username": "admin",
		"password": "ChangeMe123!",
	}, http.StatusOK, &login)
	if login.AccessToken == "" || login.ExpiresIn <= 0 {
		t.Fatal("expected login access token")
	}
	loginCookie := findCookie(t, loginRes.Result().Cookies(), "workstation_refresh_token")
	if loginCookie.Value == "" {
		t.Fatal("expected login refresh cookie")
	}

	logoutRes := postJSONResponse(t, handler, "/api/v1/auth/logout", login.AccessToken, []*http.Cookie{loginCookie}, map[string]string{}, http.StatusOK, nil)
	clearedCookie := findCookie(t, logoutRes.Result().Cookies(), "workstation_refresh_token")
	if clearedCookie.MaxAge != -1 && clearedCookie.Value != "" {
		t.Fatalf("expected logout to clear refresh cookie, got %+v", clearedCookie)
	}
	res := requestWithCookies(t, handler, "/api/v1/auth/me", http.MethodGet, login.AccessToken, nil, nil)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected revoked token to be unauthorized, got %d", res.Code)
	}
}

func TestBGEServiceTemplatesRenderModelScopeRuntime(t *testing.T) {
	env := envForTemplate("embedding", map[string]any{
		"model_name":     "Xorbits/bge-m3",
		"data_dir":       "/models",
		"model_source":   "modelscope",
		"pypi_index_url": "https://pypi.tuna.tsinghua.edu.cn/simple",
	})
	for key, want := range map[string]string{
		"MODEL_NAME":       "Xorbits/bge-m3",
		"MODEL_DIR":        "/models",
		"MODEL_SOURCE":     "modelscope",
		"MODELSCOPE_CACHE": "/models",
		"PYPI_INDEX_URL":   "https://pypi.tuna.tsinghua.edu.cn/simple",
		"PORT":             "8000",
	} {
		if got := stringValue(env[key]); got != want {
			t.Fatalf("expected env %s=%q, got %q in %+v", key, want, got, env)
		}
	}

	manifest := renderManifest(deployContext{
		Service: apiService{
			ID:           "svc_embedding",
			Name:         "embedding-bge-m3",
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
		Node: apiNode{Name: "worker-01", Hostname: "worker-01"},
	})
	for _, want := range []string{
		"kind: ConfigMap",
		"name: embedding-bge-m3-runtime",
		"modelscope",
		"snapshot_download",
		"ignore_file_pattern",
		"python -m pip install",
		"PYPI_INDEX_URL",
		"uvicorn app:app",
		"mountPath: /tmp/app.py",
		"containerPort: 8000",
		"readinessProbe:",
		"path: /health",
		"name: PORT",
		"value: \"8000\"",
		"dnsPolicy: Default",
	} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("expected BGE manifest to contain %q, got:\n%s", want, manifest)
		}
	}
}

func TestGoControlPlaneRefreshAndLogoutAll(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	var setup struct {
		User        apiUser `json:"user"`
		AccessToken string  `json:"access_token"`
		ExpiresIn   int64   `json:"expires_in"`
	}
	setupRes := postJSONResponse(t, handler, "/api/v1/auth/bootstrap", "", nil, map[string]string{
		"username": "admin",
		"password": "ChangeMe123!",
	}, http.StatusCreated, &setup)
	refreshCookie := findCookie(t, setupRes.Result().Cookies(), "workstation_refresh_token")

	var refresh struct {
		User        apiUser `json:"user"`
		AccessToken string  `json:"access_token"`
		ExpiresIn   int64   `json:"expires_in"`
	}
	refreshRes := postJSONResponse(t, handler, "/api/v1/auth/refresh", "", []*http.Cookie{refreshCookie}, map[string]string{}, http.StatusOK, &refresh)
	if refresh.AccessToken == "" || refresh.ExpiresIn <= 0 {
		t.Fatalf("expected refresh response with access token, got %+v", refresh)
	}
	rotatedCookie := findCookie(t, refreshRes.Result().Cookies(), "workstation_refresh_token")
	if rotatedCookie.Value == "" || rotatedCookie.Value == refreshCookie.Value {
		t.Fatalf("expected refresh token rotation, old=%q new=%q", refreshCookie.Value, rotatedCookie.Value)
	}

	postJSONResponse(t, handler, "/api/v1/auth/logout-all", refresh.AccessToken, []*http.Cookie{rotatedCookie}, map[string]string{}, http.StatusOK, nil)

	meRes := requestWithCookies(t, handler, "/api/v1/auth/me", http.MethodGet, refresh.AccessToken, nil, nil)
	if meRes.Code != http.StatusUnauthorized {
		t.Fatalf("expected logout-all to invalidate current access token, got %d", meRes.Code)
	}

	refreshAgain := requestWithCookies(t, handler, "/api/v1/auth/refresh", http.MethodPost, "", []*http.Cookie{rotatedCookie}, []byte(`{}`))
	if refreshAgain.Code != http.StatusUnauthorized {
		t.Fatalf("expected rotated refresh token to be revoked after logout-all, got %d body=%s", refreshAgain.Code, refreshAgain.Body.String())
	}
}

func TestNewAppSeedsControlPlaneNodeAndWorkersKeepWorkerRole(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var nodes []map[string]any
	getJSON(t, handler, "/api/v1/nodes", adminToken, &nodes)
	if len(nodes) != 1 {
		t.Fatalf("expected seeded control-plane node, got %+v", nodes)
	}
	control := nodes[0]
	if control["node_role"] != "control-plane" || control["node_type"] != "cpu" || control["status"] != "online" {
		t.Fatalf("expected online cpu control-plane node, got %+v", control)
	}
	if control["name"] == "控制台节点" || control["name"] != control["hostname"] || control["name"] == "" {
		t.Fatalf("expected control-plane node name to be the real hostname and role to be separate, got %+v", control)
	}
	if control["agent_online"] != false {
		t.Fatalf("control-plane node should not masquerade as an agent, got %+v", control)
	}

	registered := registerNode(t, handler, adminToken)
	getJSON(t, handler, "/api/v1/nodes", adminToken, &nodes)
	var worker map[string]any
	for _, node := range nodes {
		if node["id"] == registered.NodeID {
			worker = node
			break
		}
	}
	if worker == nil {
		t.Fatalf("expected registered worker node in list, got %+v", nodes)
	}
	if worker["node_role"] != "worker" {
		t.Fatalf("expected registered node to keep worker role, got %+v", worker)
	}

	var dashboard map[string]any
	getJSON(t, handler, "/api/v1/dashboard/overview", adminToken, &dashboard)
	nodeHealth := dashboard["node_health"].(map[string]any)
	if nodeHealth["total"].(float64) != 2 || nodeHealth["online"].(float64) != 2 {
		t.Fatalf("expected dashboard to count control-plane and worker nodes, got %+v", nodeHealth)
	}
}

func TestNodesExposeSchedulerStatusInListAndDetail(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, K3sChecker: okK3sChecker})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var nodes []map[string]any
	getJSON(t, handler, "/api/v1/nodes", adminToken, &nodes)
	var worker map[string]any
	for _, node := range nodes {
		if node["id"] == registered.NodeID {
			worker = node
			break
		}
	}
	if worker == nil {
		t.Fatalf("expected registered worker node in list, got %+v", nodes)
	}
	scheduler, ok := worker["scheduler_status"].(map[string]any)
	if !ok {
		t.Fatalf("expected node list item to include scheduler_status, got %+v", worker)
	}
	if scheduler["status"] != "ready" || scheduler["cluster_status"] != "ready" || scheduler["node_ready"] != true || scheduler["node_name"] != "gpu-node-test" {
		t.Fatalf("expected ready scheduler status in node list, got %+v", scheduler)
	}

	if _, err := app.sqlDB.Exec(`UPDATE nodes SET k8s_ready = 0 WHERE id = ?`, registered.NodeID); err != nil {
		t.Fatalf("mark node not ready: %v", err)
	}
	var detail map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID, adminToken, &detail)
	scheduler, ok = detail["scheduler_status"].(map[string]any)
	if !ok {
		t.Fatalf("expected node detail to include scheduler_status, got %+v", detail)
	}
	if scheduler["status"] != "not_ready" || scheduler["cluster_status"] != "ready" || scheduler["node_ready"] != false || scheduler["message"] == "" {
		t.Fatalf("expected node detail scheduler status to reflect k3s node readiness, got %+v", scheduler)
	}
}

func TestKubectlCommandUsesWorkspaceKubeconfigFallback(t *testing.T) {
	t.Setenv("KUBECONFIG", "")
	t.Setenv("WORKSTATION_KUBECONFIG", "")
	root := t.TempDir()
	t.Chdir(root)
	kubeconfig := filepath.Join(root, ".cache", "k3s-kubeconfig.yaml")
	if err := os.MkdirAll(filepath.Dir(kubeconfig), 0o755); err != nil {
		t.Fatalf("create kubeconfig dir: %v", err)
	}
	if err := os.WriteFile(kubeconfig, []byte("apiVersion: v1\n"), 0o600); err != nil {
		t.Fatalf("write kubeconfig: %v", err)
	}

	cmd := newKubectlCommand("get", "nodes")

	if got := envValue(cmd.Env, "KUBECONFIG"); got != kubeconfig {
		t.Fatalf("expected kubectl command to use workspace kubeconfig %q, got env=%+v", kubeconfig, cmd.Env)
	}
}

func TestDefaultK3sCheckerTimesOutHungKubectl(t *testing.T) {
	binDir := t.TempDir()
	writeHangingKubectl(t, binDir)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("WORKSTATION_DRY_RUN", "")
	t.Setenv("WORKSTATION_KUBECTL_STATUS_TIMEOUT", "100ms")

	started := time.Now()
	result := defaultK3sChecker(false)()
	elapsed := time.Since(started)
	if result.OK || result.Status != "unavailable" || !strings.Contains(result.Message, "timed out") {
		t.Fatalf("expected hung kubectl to time out as unavailable, got %+v", result)
	}
	if elapsed > time.Second {
		t.Fatalf("expected kubectl check to stop quickly, elapsed=%s result=%+v", elapsed, result)
	}
}

func TestSchedulerStatusUsesLiveK3sNodeSnapshot(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:    dbPath,
		PublicDir: filepath.Join("..", "..", "frontend"),
		DryRun:    true,
		K3sChecker: func() k3sCheckResult {
			return k3sCheckResult{
				OK:      true,
				Status:  "ready",
				Message: "test k3s ready",
				Nodes: map[string]servernodes.K3sNodeStatus{
					"win-jschhh7igcc":         {Name: "win-jschhh7igcc", Ready: true, OS: "linux"},
					"workstation-k3s-control": {Name: "workstation-k3s-control", Ready: true, OS: "linux", Role: "control-plane"},
				},
			}
		},
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	linuxNode := registerNodeWithIdentity(t, handler, adminToken, map[string]any{
		"hostname":      "WIN-JSCHHH7IGCC",
		"ip":            "172.19.10.161",
		"os":            "linux",
		"os_version":    "Ubuntu 26.04 LTS",
		"k8s_node_name": "WIN-JSCHHH7IGCC",
	})
	windowsNode := registerNodeWithIdentity(t, handler, adminToken, map[string]any{
		"hostname":      "WIN-JSCHHH7IGCC",
		"ip":            "10.105.9.251",
		"os":            "windows",
		"os_version":    "Windows 10 Pro 10.0.22000.194",
		"k8s_node_name": "WIN-JSCHHH7IGCC",
	})

	var nodes []map[string]any
	getJSON(t, handler, "/api/v1/nodes", adminToken, &nodes)
	linux := findNodeByID(t, nodes, linuxNode.NodeID)
	linuxScheduler := linux["scheduler_status"].(map[string]any)
	if linuxScheduler["status"] != "ready" || linuxScheduler["node_ready"] != true || linuxScheduler["node_name"] != "win-jschhh7igcc" || linux["k8s_ready"] != true {
		t.Fatalf("expected linux node to match live k3s snapshot, got node=%+v scheduler=%+v", linux, linuxScheduler)
	}

	windows := findNodeByID(t, nodes, windowsNode.NodeID)
	windowsScheduler := windows["scheduler_status"].(map[string]any)
	if windowsScheduler["status"] != "not_ready" || windowsScheduler["node_ready"] != false || windows["k8s_ready"] != false {
		t.Fatalf("expected windows node not to borrow linux k3s readiness, got node=%+v scheduler=%+v", windows, windowsScheduler)
	}

	control := findNodeByID(t, nodes, "node_control_plane")
	controlScheduler := control["scheduler_status"].(map[string]any)
	if controlScheduler["status"] != "ready" || controlScheduler["node_ready"] != true || controlScheduler["node_name"] != "workstation-k3s-control" || control["k8s_ready"] != true {
		t.Fatalf("expected control-plane row to match live k3s control-plane role, got node=%+v scheduler=%+v", control, controlScheduler)
	}
}

func TestGoControlPlaneAgentNodeAndServiceLifecycle(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	postJSON(t, handler, "/api/agent/v1/heartbeat", registered.AgentToken, map[string]any{
		"node_id": registered.NodeID, "agent_version": "0.1.0", "status": "ok",
	}, http.StatusOK, nil)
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
			"utilization_percent": 68, "temperature_celsius": 72, "power_watts": 300,
			"driver_version": "550.54", "runtime_version": "12.4",
		}, {
			"type": "npu", "vendor": "Huawei", "model": "Ascend 910B", "device_index": 1,
			"uuid": "NPU-test", "memory_total_bytes": 32000, "memory_used_bytes": 8000,
			"utilization_percent": 36, "temperature_celsius": 61, "power_watts": 210,
			"driver_version": "", "runtime_version": "npu-smi",
		}},
	}, http.StatusOK, nil)
	postJSON(t, handler, "/api/agent/v1/diagnostics", registered.AgentToken, map[string]any{
		"node_id": registered.NodeID,
		"checks":  []map[string]any{{"key": "runtime.docker", "status": "passing", "severity": "info", "message": "runtime ok", "raw": map[string]any{"output": "docker version 27"}}},
	}, http.StatusOK, nil)

	var detail map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID, adminToken, &detail)
	if detail["status"] != "online" {
		t.Fatalf("expected node online, got %+v", detail)
	}
	resource := detail["resource_summary"].(map[string]any)
	if resource["cpu_usage_percent"].(float64) != 42 || resource["memory_usage_percent"].(float64) != 61 {
		t.Fatalf("unexpected resource summary: %+v", resource)
	}
	accelerator := detail["accelerator_summary"].(map[string]any)
	if accelerator["count"].(float64) != 2 || accelerator["gpu_count"].(float64) != 1 || accelerator["npu_count"].(float64) != 1 {
		t.Fatalf("unexpected accelerator summary: %+v", accelerator)
	}
	if accelerator["memory_total_bytes"].(float64) != 56000 || accelerator["memory_used_bytes"].(float64) != 20000 || accelerator["utilization_percent"].(float64) != 52 || accelerator["max_temperature_celsius"].(float64) != 72 {
		t.Fatalf("expected accelerator summary to expose utilization, memory and temperature, got %+v", accelerator)
	}
	accelerators := detail["accelerators"].([]any)
	if len(accelerators) != 2 || !contains(mustJSON(accelerators), "RTX 4090") || !contains(mustJSON(accelerators), "Ascend 910B") {
		t.Fatalf("expected node detail to include accelerator details, got %+v", accelerators)
	}
	diagnostics := detail["diagnostics"].([]any)
	if len(diagnostics) == 0 || !contains(mustJSON(diagnostics), "docker version 27") {
		t.Fatalf("expected node diagnostics to include raw evidence, got %+v", diagnostics)
	}
	if detail["docker_status"] != "passing" || detail["runtime_info"] != "runtime ok" {
		t.Fatalf("expected runtime diagnostics summary, got docker=%v runtime=%v", detail["docker_status"], detail["runtime_info"])
	}

	var validate map[string]any
	postJSON(t, handler, "/api/v1/services/deploy/validate", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-test", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusOK, &validate)
	if validate["valid"] != true {
		t.Fatalf("expected deployment validation to pass: %+v", validate)
	}

	var created struct {
		TaskID    string `json:"task_id"`
		ServiceID string `json:"service_id"`
		Status    string `json:"status"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-test", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusCreated, &created)
	if created.Status != "running" || created.ServiceID == "" || created.TaskID == "" {
		t.Fatalf("unexpected create service response: %+v", created)
	}

	var task map[string]any
	getJSON(t, handler, "/api/v1/tasks/"+created.TaskID, adminToken, &task)
	if task["status"] != "succeeded" {
		t.Fatalf("expected succeeded task, got %+v", task)
	}

	for _, action := range []string{"stop", "start", "restart"} {
		var actionResult map[string]any
		postJSON(t, handler, "/api/v1/services/"+created.ServiceID+"/"+action, adminToken, map[string]any{}, http.StatusOK, &actionResult)
		if actionResult["task_id"] == "" {
			t.Fatalf("expected task id for %s", action)
		}
	}

	var dashboardAfterTasks map[string]any
	getJSON(t, handler, "/api/v1/dashboard/overview", adminToken, &dashboardAfterTasks)
	dashboardResource := dashboardAfterTasks["resource_summary"].(map[string]any)
	if dashboardResource["avg_cpu_usage"].(float64) != 42 || dashboardResource["avg_memory_usage"].(float64) != 61 || dashboardResource["avg_disk_usage"].(float64) != 44 {
		t.Fatalf("expected dashboard to expose real node resource averages, got %+v", dashboardResource)
	}
	dashboardAccelerator := dashboardAfterTasks["accelerator_summary"].(map[string]any)
	if dashboardAccelerator["gpu_total"].(float64) != 1 || dashboardAccelerator["npu_total"].(float64) != 1 || dashboardAccelerator["avg_gpu_utilization"].(float64) != 68 || dashboardAccelerator["avg_gpu_memory_utilization"].(float64) != 50 || dashboardAccelerator["max_temperature_celsius"].(float64) != 72 {
		t.Fatalf("expected dashboard to expose real accelerator summary, got %+v", dashboardAccelerator)
	}
	recentTasks := dashboardAfterTasks["recent_tasks"].([]any)
	if len(recentTasks) == 0 {
		t.Fatal("expected dashboard recent tasks")
	}
	recentTask := recentTasks[0].(map[string]any)
	if recentTask["type"] == "" || recentTask["action"] == "" {
		t.Fatalf("expected dashboard recent task to expose type and action aliases, got %+v", recentTask)
	}
	if _, ok := recentTask["target_id"].(string); !ok {
		t.Fatalf("expected dashboard recent task target_id to be a string, got %+v", recentTask["target_id"])
	}

	var logs struct {
		Lines []map[string]any `json:"lines"`
	}
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID+"/logs?tail=20", adminToken, &logs)
	if len(logs.Lines) == 0 {
		t.Fatal("expected service logs")
	}
}

func TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var linuxToken struct {
		Token       string `json:"token"`
		JoinCommand string `json:"join_command"`
	}
	postJSON(t, handler, "/api/v1/nodes/join-token", adminToken, map[string]any{
		"name": "linux-gpu", "os_type": "linux", "node_type": "gpu", "expires_in_minutes": 60,
	}, http.StatusCreated, &linuxToken)
	if linuxToken.Token == "" || !contains(linuxToken.JoinCommand, "install-agent.sh") || !contains(linuxToken.JoinCommand, "--node-type gpu") || contains(linuxToken.JoinCommand, "node ") || contains(linuxToken.JoinCommand, "workstation-agent.js") {
		t.Fatalf("expected linux command with selected node type, got %+v", linuxToken)
	}

	var windowsToken struct {
		Token       string `json:"token"`
		JoinCommand string `json:"join_command"`
	}
	postJSON(t, handler, "/api/v1/nodes/join-token", adminToken, map[string]any{
		"name": "windows-cpu", "os_type": "windows", "node_type": "cpu", "expires_in_minutes": 60,
	}, http.StatusCreated, &windowsToken)
	if windowsToken.Token == "" ||
		!contains(windowsToken.JoinCommand, "powershell") ||
		!contains(windowsToken.JoinCommand, "install-agent.ps1") ||
		!contains(windowsToken.JoinCommand, "Invoke-WebRequest") ||
		!contains(windowsToken.JoinCommand, "-NodeType") ||
		!contains(windowsToken.JoinCommand, "cpu") ||
		!contains(windowsToken.JoinCommand, "-Token '") ||
		contains(windowsToken.JoinCommand, "-EncodedCommand") ||
		contains(windowsToken.JoinCommand, "Register-ScheduledTask") ||
		contains(windowsToken.JoinCommand, "node ") ||
		contains(windowsToken.JoinCommand, "workstation-agent.js") {
		t.Fatalf("expected windows PowerShell command to download and execute install-agent.ps1 with selected node type, got %+v", windowsToken)
	}

	var registered agentRegisterResponse
	postJSON(t, handler, "/api/agent/v1/register", "", map[string]any{
		"registration_token": windowsToken.Token,
		"hostname":           "win-cpu-01",
		"ip":                 "10.1.1.31",
		"os":                 "Windows_NT",
		"os_version":         "10.0.22631",
		"arch":               "x64",
		"node_type":          "cpu",
		"agent_version":      "0.1.0",
	}, http.StatusCreated, &registered)

	var detail map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID, adminToken, &detail)
	if detail["node_type"] != "cpu" || detail["os"] != "Windows_NT" {
		t.Fatalf("expected selected Windows CPU node type to be persisted, got %+v", detail)
	}
}

func TestJoinRecordsExposeConsoleTableFields(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var tokenResult struct {
		Token string `json:"token"`
	}
	postJSON(t, handler, "/api/v1/nodes/join-token", adminToken, map[string]any{
		"name": "linux-gpu-table", "os_type": "linux", "node_type": "gpu", "expires_in_minutes": 60,
	}, http.StatusCreated, &tokenResult)

	var records []struct {
		ID        string  `json:"id"`
		Name      string  `json:"name"`
		UsedCount int64   `json:"used_count"`
		ExpiresAt string  `json:"expires_at"`
		RevokedAt *string `json:"revoked_at"`
		CreatedAt string  `json:"created_at"`
		Status    string  `json:"status"`
	}
	getJSON(t, handler, "/api/v1/nodes/join-records", adminToken, &records)
	if len(records) != 1 {
		t.Fatalf("expected one join record, got %+v", records)
	}
	record := records[0]
	if record.ID == "" || record.Name != "linux-gpu-table" || record.UsedCount != 0 || record.ExpiresAt == "" || record.CreatedAt == "" || record.RevokedAt != nil || record.Status != "pending" {
		t.Fatalf("expected join record to expose console table fields, got %+v", record)
	}
}

func TestAgentAcceleratorReportDoesNotOverrideSelectedNodeType(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var tokenResult struct {
		Token string `json:"token"`
	}
	postJSON(t, handler, "/api/v1/nodes/join-token", adminToken, map[string]any{
		"name": "windows-cpu", "os_type": "windows", "node_type": "cpu", "expires_in_minutes": 60,
	}, http.StatusCreated, &tokenResult)

	var registered agentRegisterResponse
	postJSON(t, handler, "/api/agent/v1/register", "", map[string]any{
		"registration_token": tokenResult.Token,
		"hostname":           "win-cpu-01",
		"ip":                 "192.168.31.28",
		"os":                 "windows",
		"os_version":         "Microsoft Windows 11 Pro 10.0.22000.2538",
		"arch":               "amd64",
		"node_type":          "cpu",
		"agent_version":      "0.1.0",
	}, http.StatusCreated, &registered)

	postJSON(t, handler, "/api/agent/v1/accelerators", registered.AgentToken, map[string]any{
		"node_id": registered.NodeID,
		"accelerators": []map[string]any{{
			"type": "nvidia_gpu", "vendor": "NVIDIA", "model": "RTX 4090", "device_index": 0,
			"uuid": "GPU-test", "memory_total_bytes": 24000, "memory_used_bytes": 12000,
		}},
	}, http.StatusOK, nil)

	var detail map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID, adminToken, &detail)
	if detail["node_type"] != "cpu" {
		t.Fatalf("expected selected node type to stay cpu after accelerator report, got %+v", detail)
	}
	accelerator := detail["accelerator_summary"].(map[string]any)
	if accelerator["count"].(float64) != 1 {
		t.Fatalf("expected detected accelerator summary to remain visible, got %+v", accelerator)
	}
}

func TestAgentHeartbeatRefreshesNodeIdentityFields(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var tokenResult struct {
		Token string `json:"token"`
	}
	postJSON(t, handler, "/api/v1/nodes/join-token", adminToken, map[string]any{
		"name": "windows-cpu", "os_type": "windows", "node_type": "cpu", "expires_in_minutes": 60,
	}, http.StatusCreated, &tokenResult)

	var registered agentRegisterResponse
	postJSON(t, handler, "/api/agent/v1/register", "", map[string]any{
		"registration_token": tokenResult.Token,
		"hostname":           "win-old",
		"ip":                 "198.18.0.1",
		"os":                 "windows",
		"os_version":         "Microsoft Windows [bad encoding 10.0.22000.2538]",
		"arch":               "amd64",
		"node_type":          "gpu",
		"agent_version":      "0.1.0",
	}, http.StatusCreated, &registered)

	postJSON(t, handler, "/api/agent/v1/heartbeat", registered.AgentToken, map[string]any{
		"node_id":       registered.NodeID,
		"agent_version": "0.1.0",
		"status":        "ok",
		"reported_ip":   "192.168.31.28",
		"hostname":      "win-cpu-01",
		"os":            "windows",
		"os_version":    "Microsoft Windows 11 Pro 10.0.22000.2538",
		"arch":          "amd64",
		"node_type":     "cpu",
	}, http.StatusOK, nil)

	var detail map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID, adminToken, &detail)
	if detail["ip"] != "192.168.31.28" || detail["hostname"] != "win-cpu-01" || detail["os_version"] != "Microsoft Windows 11 Pro 10.0.22000.2538" {
		t.Fatalf("expected heartbeat to refresh node identity fields, got %+v", detail)
	}
	if detail["node_type"] != "cpu" {
		t.Fatalf("expected heartbeat refresh to apply selected node type, got %+v", detail)
	}
}

func TestDeleteNodeRemovesNodeFromListAndDetail(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	res := request(t, handler, "/api/v1/nodes/"+registered.NodeID, http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("DELETE node status %d body %s", res.Code, res.Body.String())
	}

	var nodes []map[string]any
	getJSON(t, handler, "/api/v1/nodes", adminToken, &nodes)
	for _, node := range nodes {
		if node["id"] == registered.NodeID {
			t.Fatalf("deleted node should not appear in list: %+v", nodes)
		}
	}
	res = request(t, handler, "/api/v1/nodes/"+registered.NodeID, http.MethodGet, adminToken, nil)
	if res.Code != http.StatusNotFound {
		t.Fatalf("expected deleted node detail to be 404, got %d body %s", res.Code, res.Body.String())
	}
}

func TestUpdateNodeLabelsReturnsUpdatedDetail(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var detail map[string]any
	patchJSON(t, handler, "/api/v1/nodes/"+registered.NodeID+"/labels", adminToken, map[string]any{
		"labels": map[string]any{"site": "lab-a", "rack": "r01"},
	}, http.StatusOK, &detail)

	labels, ok := detail["labels"].(map[string]any)
	if !ok || labels["site"] != "lab-a" || labels["rack"] != "r01" {
		t.Fatalf("expected updated labels in node detail, got %+v", detail)
	}
}

func TestControlPlaneNodeCannotBeDeletedIsolatedOrSelectedForDeploy(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	res := request(t, handler, "/api/v1/nodes/node_control_plane", http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusConflict || !contains(res.Body.String(), "CONTROL_PLANE_PROTECTED") {
		t.Fatalf("expected control-plane delete to be rejected, got %d body %s", res.Code, res.Body.String())
	}

	isolateBody, err := json.Marshal(map[string]any{"reason": "maintenance"})
	if err != nil {
		t.Fatalf("marshal isolate body: %v", err)
	}
	res = request(t, handler, "/api/v1/nodes/node_control_plane/isolate", http.MethodPost, adminToken, isolateBody)
	if res.Code != http.StatusConflict || !contains(res.Body.String(), "CONTROL_PLANE_PROTECTED") {
		t.Fatalf("expected control-plane isolate to be rejected, got %d body %s", res.Code, res.Body.String())
	}

	var control map[string]any
	getJSON(t, handler, "/api/v1/nodes/node_control_plane", adminToken, &control)
	if control["node_role"] != "control-plane" || control["scheduling_state"] != "active" {
		t.Fatalf("expected control-plane node to remain active and protected, got %+v", control)
	}

	var invalid map[string]any
	postJSON(t, handler, "/api/v1/services/deploy/validate", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     "node_control_plane",
		"parameters": map[string]any{
			"name":       "ollama-on-control-plane",
			"image":      "ollama/ollama:latest",
			"port":       31434,
			"model_name": "llama3.1:8b",
			"data_dir":   "/data/ollama",
		},
	}, http.StatusOK, &invalid)
	if invalid["valid"] == true || !contains(mustJSON(invalid), "node.role") {
		t.Fatalf("expected control-plane node to block deploy validation, got %+v", invalid)
	}
}

func TestOllamaDeployUsesNodePortForAccessAndContainerPortForTarget(t *testing.T) {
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
			"name":        "ollama-nodeport",
			"image":       "ollama/ollama:latest",
			"port":        30011,
			"model_name":  "llama3.1:8b",
			"data_dir":    "/data/ollama",
			"device_type": "cpu",
		},
	}, http.StatusCreated, &created)

	var service map[string]any
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID, adminToken, &service)
	ports := service["ports"].([]any)
	port := ports[0].(map[string]any)
	if port["container"].(float64) != 11434 || port["host"].(float64) != 30011 {
		t.Fatalf("expected Ollama to target container port 11434 through NodePort 30011, got %+v", port)
	}
	if service["access_url"] != "http://10.1.1.21:30011" {
		t.Fatalf("expected access URL to use NodePort, got %+v", service["access_url"])
	}
}

func TestDeployValidateRejectsPortOutsideK3sNodePortRange(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var validation map[string]any
	postJSON(t, handler, "/api/v1/services/deploy/validate", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name":        "ollama-invalid-port",
			"image":       "ollama/ollama:latest",
			"port":        11434,
			"model_name":  "llama3.1:8b",
			"data_dir":    "/data/ollama",
			"device_type": "cpu",
		},
	}, http.StatusOK, &validation)

	if validation["valid"] == true || !contains(mustJSON(validation["blocking_errors"]), "port.node_port_range") {
		t.Fatalf("expected invalid NodePort range to block deployment, got %+v", validation)
	}
}

func TestNodeDiscoveryScanManualInviteAndRegisterFlow(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:    dbPath,
		PublicDir: filepath.Join("..", "..", "frontend"),
		DryRun:    true,
		DiscoveryScanner: func(req discoveryScanRequest) ([]discoveryCandidate, error) {
			if req.Subnet != "192.168.10.0/24" {
				t.Fatalf("unexpected subnet: %+v", req)
			}
			return []discoveryCandidate{
				{
					Hostname:     "edge-gpu-01",
					IP:           "192.168.10.21",
					OSType:       "linux",
					NodeType:     "gpu",
					Reachability: "reachable",
					Notes:        "ssh reachable",
				},
			}, nil
		},
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var scan struct {
		Subnet     string           `json:"subnet"`
		Candidates []map[string]any `json:"candidates"`
	}
	postJSON(t, handler, "/api/v1/nodes/discovery/scan", adminToken, map[string]any{
		"subnet": "192.168.10.0/24",
	}, http.StatusOK, &scan)
	if scan.Subnet != "192.168.10.0/24" || len(scan.Candidates) != 1 || scan.Candidates[0]["ip"] != "192.168.10.21" {
		t.Fatalf("unexpected discovery scan response: %+v", scan)
	}
	if scan.Candidates[0]["status"] != "discovered" {
		t.Fatalf("expected discovered status after scan, got %+v", scan.Candidates[0])
	}

	var manual map[string]any
	postJSON(t, handler, "/api/v1/nodes/discovery/candidates", adminToken, map[string]any{
		"ip":        "10.10.0.50",
		"hostname":  "win-edge-01",
		"os_type":   "windows",
		"node_type": "cpu",
		"notes":     "manual remote workstation",
	}, http.StatusCreated, &manual)
	if manual["status"] != "manual" || manual["os_type"] != "windows" || manual["node_type"] != "cpu" {
		t.Fatalf("unexpected manual candidate response: %+v", manual)
	}
	manualID, _ := manual["id"].(string)
	if manualID == "" {
		t.Fatalf("expected candidate id, got %+v", manual)
	}

	var invite struct {
		Token       string         `json:"token"`
		JoinCommand string         `json:"join_command"`
		Candidate   map[string]any `json:"candidate"`
	}
	postJSON(t, handler, "/api/v1/nodes/discovery/candidates/"+manualID+"/invite", adminToken, map[string]any{
		"expires_in_minutes": 45,
	}, http.StatusOK, &invite)
	if invite.Token == "" || !contains(invite.JoinCommand, "install-agent.ps1") || invite.Candidate["status"] != "invited" {
		t.Fatalf("unexpected invite response: %+v", invite)
	}

	var registered agentRegisterResponse
	postJSON(t, handler, "/api/agent/v1/register", "", map[string]any{
		"registration_token": invite.Token,
		"hostname":           "win-edge-01",
		"ip":                 "10.10.0.50",
		"os":                 "windows",
		"os_version":         "Windows 11",
		"arch":               "amd64",
		"node_type":          "cpu",
		"agent_version":      "0.1.0",
	}, http.StatusCreated, &registered)

	var candidates discoveryCandidateList
	getJSON(t, handler, "/api/v1/nodes/discovery/candidates", adminToken, &candidates)
	var registeredCandidate *discoveryCandidate
	for _, candidate := range candidates.Items {
		if candidate.ID == manualID {
			candidate := candidate
			registeredCandidate = &candidate
			break
		}
	}
	if registeredCandidate == nil {
		t.Fatalf("expected invited candidate to remain queryable, got %+v", candidates)
	}
	if registeredCandidate.Status != "registered" || registeredCandidate.RegisteredNodeID != registered.NodeID {
		t.Fatalf("expected candidate to transition to registered, got %+v", registeredCandidate)
	}
}

func TestNodeIsolationBlocksDeployUntilRestored(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	postJSON(t, handler, "/api/v1/nodes/"+registered.NodeID+"/isolate", adminToken, map[string]any{
		"reason": "maintenance window",
	}, http.StatusOK, nil)

	var isolated map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID, adminToken, &isolated)
	if isolated["scheduling_state"] != "isolated" || isolated["isolation_reason"] != "maintenance window" {
		t.Fatalf("expected isolated node detail, got %+v", isolated)
	}

	var invalid map[string]any
	postJSON(t, handler, "/api/v1/services/deploy/validate", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name":       "ollama-on-isolated",
			"image":      "ollama/ollama:latest",
			"port":       31434,
			"model_name": "llama3.1:8b",
			"data_dir":   "/data/ollama",
		},
	}, http.StatusOK, &invalid)
	if invalid["valid"] == true || !contains(mustJSON(invalid), "node.schedulable") {
		t.Fatalf("expected isolated node to block deploy validation, got %+v", invalid)
	}

	postJSON(t, handler, "/api/v1/nodes/"+registered.NodeID+"/restore", adminToken, map[string]any{}, http.StatusOK, nil)

	var restored map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID, adminToken, &restored)
	if restored["scheduling_state"] != "active" {
		t.Fatalf("expected active node after restore, got %+v", restored)
	}

	var valid map[string]any
	postJSON(t, handler, "/api/v1/services/deploy/validate", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name":       "ollama-restored",
			"image":      "ollama/ollama:latest",
			"port":       31434,
			"model_name": "llama3.1:8b",
			"data_dir":   "/data/ollama",
		},
	}, http.StatusOK, &valid)
	if valid["valid"] != true {
		t.Fatalf("expected restored node to pass deploy validation, got %+v", valid)
	}
}

func TestPlatformDeploymentWizardOptionsAndPlans(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var options map[string]any
	getJSON(t, handler, "/api/v1/platform/deploy/options", adminToken, &options)
	if len(options["targets"].([]any)) < 2 || !contains(mustJSON(options), "control-plane") || !contains(mustJSON(options), "agent") {
		t.Fatalf("expected deployment wizard targets in options, got %+v", options)
	}

	var controlPlanePlan map[string]any
	postJSON(t, handler, "/api/v1/platform/deploy/plan", adminToken, map[string]any{
		"target_kind":          "control-plane",
		"os_type":              "linux",
		"action":               "install",
		"port":                 63382,
		"wait_timeout_seconds": 180,
	}, http.StatusOK, &controlPlanePlan)
	if controlPlanePlan["target_kind"] != "control-plane" || controlPlanePlan["action"] != "install" || !contains(mustJSON(controlPlanePlan), "/install-control-plane.sh") {
		t.Fatalf("expected linux control-plane plan with install command, got %+v", controlPlanePlan)
	}
	if !contains(mustJSON(controlPlanePlan), "/p0-site-preflight.sh") || !contains(mustJSON(controlPlanePlan), "install-report.md") {
		t.Fatalf("expected control-plane plan to include preflight and evidence hints, got %+v", controlPlanePlan)
	}

	var agentPlan map[string]any
	postJSON(t, handler, "/api/v1/platform/deploy/plan", adminToken, map[string]any{
		"target_kind":        "agent",
		"os_type":            "windows",
		"action":             "install",
		"node_type":          "cpu",
		"expires_in_minutes": 30,
		"max_uses":           1,
	}, http.StatusOK, &agentPlan)
	if agentPlan["target_kind"] != "agent" || agentPlan["os_type"] != "windows" || !contains(mustJSON(agentPlan), "/install-agent.ps1") {
		t.Fatalf("expected windows agent plan with install command, got %+v", agentPlan)
	}
	if !contains(mustJSON(agentPlan), "/preflight-agent.ps1") || !contains(mustJSON(agentPlan), "agent-preflight-report.md") {
		t.Fatalf("expected windows agent plan to include preflight and evidence hints, got %+v", agentPlan)
	}
	if !contains(mustJSON(agentPlan), "\"join_token\"") {
		t.Fatalf("expected agent install plan to create join token, got %+v", agentPlan)
	}
}

func TestJoinCommandGeneratesSafeCommandsForAllSupportedNodeTypes(t *testing.T) {
	k3s := k3sJoinInfo{ServerURL: "https://10.1.1.10:6443", Token: "k3s token'with quote"}
	for _, nodeType := range []string{"gpu", "npu", "cpu"} {
		linuxCommand := joinCommand("http://10.1.1.10:63382", "join_test", "linux", nodeType, k3s)
		if !strings.Contains(linuxCommand, "--node-type "+nodeType) || !strings.Contains(linuxCommand, "--server http://10.1.1.10:63382") {
			t.Fatalf("expected linux %s command to include selected node type and platform server, got %s", nodeType, linuxCommand)
		}
		if strings.Contains(linuxCommand, "--k3s-server") || strings.Contains(linuxCommand, "--k3s-token") || strings.Contains(linuxCommand, "k3s token") || strings.Contains(linuxCommand, "'with quote") {
			t.Fatalf("expected linux %s command to hide k3s join options, got %s", nodeType, linuxCommand)
		}

		windowsCommand := joinCommand("http://10.1.1.10:63382", "join_test", "windows", nodeType, k3s)
		if strings.Contains(windowsCommand, "-EncodedCommand") {
			t.Fatalf("expected windows %s command to use install-agent.ps1 entrypoint, got %s", nodeType, windowsCommand)
		}
		for _, expected := range []string{
			"install-agent.ps1",
			"Invoke-WebRequest",
			"-Server",
			"http://10.1.1.10:63382",
			"-Token",
			"join_test",
			"-NodeType",
			nodeType,
		} {
			if !strings.Contains(windowsCommand, expected) {
				t.Fatalf("expected windows %s command to contain %q, got %s", nodeType, expected, windowsCommand)
			}
		}
		if strings.Contains(windowsCommand, "Register-ScheduledTask") || strings.Contains(windowsCommand, "New-ScheduledTaskAction") {
			t.Fatalf("expected windows %s command to use install-agent.ps1 instead of inline scheduled-task provisioning, got %s", nodeType, windowsCommand)
		}
	}
}

func TestAgentK3sJoinConfigIsFetchedViaPlatformJoinToken(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	t.Setenv("WORKSTATION_K3S_SERVER", "https://10.1.1.10:6443")
	t.Setenv("WORKSTATION_K3S_TOKEN", "k3s token'with quote")
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var tokenResult struct {
		Token       string `json:"token"`
		JoinCommand string `json:"join_command"`
		K3sManaged  bool   `json:"k3s_managed"`
	}
	postJSON(t, handler, "/api/v1/nodes/join-token", adminToken, map[string]any{
		"name": "linux-gpu", "os_type": "linux", "node_type": "gpu", "expires_in_minutes": 60,
	}, http.StatusCreated, &tokenResult)
	if tokenResult.Token == "" || !tokenResult.K3sManaged {
		t.Fatalf("expected join token response to expose token and k3s_managed=true, got %+v", tokenResult)
	}
	if strings.Contains(tokenResult.JoinCommand, "--k3s-server") || strings.Contains(tokenResult.JoinCommand, "--k3s-token") || strings.Contains(tokenResult.JoinCommand, "k3s token") {
		t.Fatalf("expected join command to hide k3s connection details, got %s", tokenResult.JoinCommand)
	}

	var config struct {
		Enabled bool   `json:"enabled"`
		Server  string `json:"server"`
		Token   string `json:"token"`
		Version string `json:"version"`
	}
	postJSON(t, handler, "/api/agent/v1/k3s-join-config", "", map[string]any{
		"registration_token": tokenResult.Token,
		"server":             "http://10.2.3.4:63382",
	}, http.StatusOK, &config)
	if !config.Enabled || config.Server != "https://10.2.3.4:6443" || config.Token != "k3s token'with quote" || config.Version == "" {
		t.Fatalf("expected k3s join config through platform endpoint, got %+v", config)
	}

	res := request(t, handler, "/api/agent/v1/k3s-join-config", http.MethodPost, "", []byte(`{"registration_token":"bad"}`))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected invalid join token to be unauthorized, got %d body %s", res.Code, res.Body.String())
	}
}

func TestLifecycleScriptRoutesServeCanonicalAssets(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	for _, tc := range []struct {
		path     string
		contains string
	}{
		{path: "/install-agent.sh", contains: "workstation-cfn-agent.service"},
		{path: "/preflight-agent.sh", contains: "agent-preflight-report"},
		{path: "/upgrade-agent.sh", contains: "agent-upgrade-report"},
		{path: "/uninstall-agent.sh", contains: "agent-uninstall-report"},
		{path: "/install-agent.ps1", contains: "agent-install-report"},
		{path: "/preflight-agent.ps1", contains: "agent-preflight-report"},
		{path: "/upgrade-agent.ps1", contains: "agent-upgrade-report"},
		{path: "/uninstall-agent.ps1", contains: "agent-uninstall-report"},
		{path: "/lib/agent-script-common.sh", contains: "json_quote"},
	} {
		rec := request(t, handler, tc.path, http.MethodGet, "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s expected 200, got %d", tc.path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), tc.contains) {
			t.Fatalf("%s expected body to contain %q, got %s", tc.path, tc.contains, rec.Body.String())
		}
	}
}

func TestGoControlPlaneDeploymentFailureIsRecorded(t *testing.T) {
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
		TaskID    string `json:"task_id"`
		ServiceID string `json:"service_id"`
		Status    string `json:"status"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-fail", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusCreated, &created)
	if created.Status != "abnormal" {
		t.Fatalf("expected abnormal service, got %+v", created)
	}

	var service map[string]any
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID, adminToken, &service)
	if service["last_error"] != "kubectl cannot connect cluster" {
		t.Fatalf("expected stored deployment error, got %+v", service)
	}

	var task map[string]any
	getJSON(t, handler, "/api/v1/tasks/"+created.TaskID, adminToken, &task)
	if task["status"] != "failed" || task["error_code"] != "KUBE_API_UNAVAILABLE" {
		t.Fatalf("expected failed task, got %+v", task)
	}
}

func TestRolloutTimeoutWithRecoverablePodStateKeepsServiceDeploying(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:     dbPath,
		PublicDir:  filepath.Join("..", "..", "frontend"),
		Deployer:   rolloutTimeoutDeployer{},
		K3sChecker: okK3sChecker,
		RuntimeCollector: func(service apiService) (runtimeSnapshot, bool) {
			return runtimeSnapshot{
				PodName: "ollama-pod",
				Phase:   "Pending",
				Reason:  "ContainerCreating",
				Message: "failed to pull image rancher/mirrored-pause:3.6: i/o timeout",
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
		TaskID    string `json:"task_id"`
		ServiceID string `json:"service_id"`
		Status    string `json:"status"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-pulling", "image": "ollama/ollama:latest", "port": 31435, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusCreated, &created)
	if created.Status != "deploying" {
		t.Fatalf("expected create response to remain deploying, got %+v", created)
	}

	var service map[string]any
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID, adminToken, &service)
	if service["status"] != "deploying" || service["health_status"] != "checking" || service["last_error"] != "" {
		t.Fatalf("expected recoverable image pull to remain deploying/checking without last_error, got %+v", service)
	}
	resource := service["resource_summary"].(map[string]any)
	if resource["reason"] != "ContainerCreating" || !contains(mustJSON(resource), "i/o timeout") {
		t.Fatalf("expected runtime reason/message in resource summary, got %+v", resource)
	}

	var task map[string]any
	getJSON(t, handler, "/api/v1/tasks/"+created.TaskID, adminToken, &task)
	if task["status"] != "running" || !contains(stringValue(task["current_step"]), "ContainerCreating") {
		t.Fatalf("expected deployment task to stay running with progress message, got %+v", task)
	}

	if _, err := app.sqlDB.Exec(`UPDATE service_instances SET status='abnormal', health_status='failing', last_error='previous rollout timeout' WHERE id=?`, created.ServiceID); err != nil {
		t.Fatalf("set previous abnormal status: %v", err)
	}
	if err := app.runHealthChecksOnce(); err != nil {
		t.Fatalf("run health checks: %v", err)
	}
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID, adminToken, &service)
	if service["status"] != "deploying" || service["health_status"] != "checking" || service["last_error"] != "" {
		t.Fatalf("expected health loop to recover previous abnormal image pull state back to deploying/checking, got %+v", service)
	}
}

func TestRunningPodWithoutReadinessKeepsServiceDeploying(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:     dbPath,
		PublicDir:  filepath.Join("..", "..", "frontend"),
		Deployer:   rolloutTimeoutDeployer{},
		K3sChecker: okK3sChecker,
		RuntimeCollector: func(service apiService) (runtimeSnapshot, bool) {
			return runtimeSnapshot{
				PodName: "embedding-pod",
				Phase:   "Running",
				Reason:  "ContainersNotReady",
				Message: "containers with unready status: [embedding]",
				Ready:   false,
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
		TaskID    string `json:"task_id"`
		ServiceID string `json:"service_id"`
		Status    string `json:"status"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_embedding",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "embedding-warming", "image": serverservices.DomesticPythonRuntime, "port": 30081,
			"model_name": serverservices.ModelScopeEmbedding, "model_source": "modelscope", "pypi_index_url": serverservices.DomesticPyPIIndex,
			"data_dir": "/models", "device_type": "cpu",
		},
	}, http.StatusCreated, &created)
	if created.Status != "deploying" {
		t.Fatalf("expected create response to remain deploying, got %+v", created)
	}

	var service map[string]any
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID, adminToken, &service)
	if service["status"] != "deploying" || service["health_status"] != "checking" || service["last_error"] != "" {
		t.Fatalf("expected running-but-not-ready pod to remain deploying/checking, got %+v", service)
	}
	resource := service["resource_summary"].(map[string]any)
	if resource["phase"] != "Running" || resource["ready"] != false || resource["reason"] != "ContainersNotReady" {
		t.Fatalf("expected runtime summary to expose not-ready running phase, got %+v", resource)
	}

	var task map[string]any
	getJSON(t, handler, "/api/v1/tasks/"+created.TaskID, adminToken, &task)
	if task["status"] != "running" || !contains(stringValue(task["current_step"]), "ContainersNotReady") {
		t.Fatalf("expected deployment task to stay running while model warms up, got %+v", task)
	}
}

func TestParseKubectlPodJSONCapturesWaitingReasonAndMessage(t *testing.T) {
	snapshot, ok := parseKubectlPodJSON([]byte(`{
		"items": [{
			"metadata": {"name": "ollama-pod"},
			"status": {
				"phase": "Pending",
				"containerStatuses": [{
					"ready": false,
					"restartCount": 0,
					"state": {
						"waiting": {
							"reason": "ContainerCreating",
							"message": "failed to pull image rancher/mirrored-pause:3.6: i/o timeout"
						}
					}
				}]
			}
		}]
	}`))

	if !ok || snapshot.PodName != "ollama-pod" || snapshot.Phase != "Pending" || snapshot.Reason != "ContainerCreating" || !strings.Contains(snapshot.Message, "i/o timeout") {
		t.Fatalf("expected waiting reason and message, got ok=%v snapshot=%+v", ok, snapshot)
	}
}

func TestParseKubectlPodJSONCapturesReadyConditionReasonWhenContainerIsRunning(t *testing.T) {
	snapshot, ok := parseKubectlPodJSON([]byte(`{
		"items": [{
			"metadata": {"name": "embedding-pod"},
			"status": {
				"phase": "Running",
				"conditions": [{
					"type": "Ready",
					"status": "False",
					"reason": "ContainersNotReady",
					"message": "containers with unready status: [embedding]"
				}],
				"containerStatuses": [{
					"ready": false,
					"restartCount": 0,
					"state": {
						"running": {"startedAt": "2026-05-29T11:16:23Z"}
					}
				}]
			}
		}]
	}`))

	if !ok || snapshot.PodName != "embedding-pod" || snapshot.Phase != "Running" || snapshot.Ready || snapshot.Reason != "ContainersNotReady" || !strings.Contains(snapshot.Message, "unready") {
		t.Fatalf("expected ready condition reason and message, got ok=%v snapshot=%+v", ok, snapshot)
	}
}

func TestRuntimeSnapshotClearFailureDoesNotBecomeProgressState(t *testing.T) {
	snapshot := runtimeSnapshot{
		Phase:   "Running",
		Reason:  "CrashLoopBackOff",
		Message: "back-off restarting failed container",
		Ready:   false,
	}
	if serverservices.RuntimeSnapshotInProgress(serverservices.RuntimeSnapshotFromObservation(serviceRuntimeObservation(snapshot))) {
		t.Fatalf("CrashLoopBackOff must not be treated as deployment progress")
	}
	if !serverservices.RuntimeSnapshotFailed(serverservices.RuntimeSnapshotFromObservation(serviceRuntimeObservation(snapshot))) {
		t.Fatalf("CrashLoopBackOff should be a runtime failure")
	}
}

func TestAbnormalServiceDeleteSoftDeletesWhenKubeCleanupFails(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), Deployer: abnormalDeleteFailingDeployer{}, K3sChecker: okK3sChecker})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var created struct {
		ServiceID string `json:"service_id"`
		Status    string `json:"status"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name": "ollama-abnormal-delete", "image": "ollama/ollama:latest", "port": 31434, "model_name": "llama3.1:8b", "data_dir": "/data/ollama",
		},
	}, http.StatusCreated, &created)
	if created.Status != "abnormal" {
		t.Fatalf("expected abnormal service before delete, got %+v", created)
	}

	res := request(t, handler, "/api/v1/services/"+created.ServiceID, http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected abnormal service delete to return ok, got %d body=%s", res.Code, res.Body.String())
	}

	var services []map[string]any
	getJSON(t, handler, "/api/v1/services", adminToken, &services)
	for _, service := range services {
		if service["id"] == created.ServiceID {
			t.Fatalf("deleted abnormal service should not appear in list: %+v", services)
		}
	}
	res = request(t, handler, "/api/v1/services/"+created.ServiceID, http.MethodGet, adminToken, nil)
	if res.Code != http.StatusNotFound {
		t.Fatalf("expected deleted abnormal service detail to be 404, got %d body=%s", res.Code, res.Body.String())
	}
}

func getJSON(t *testing.T, handler http.Handler, path, token string, out any) {
	t.Helper()
	res := request(t, handler, path, http.MethodGet, token, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("GET %s status %d body %s", path, res.Code, res.Body.String())
	}
	decodeEnvelope(t, res.Body.Bytes(), out)
}

func postJSON(t *testing.T, handler http.Handler, path, token string, payload any, wantStatus int, out any) {
	t.Helper()
	postJSONResponse(t, handler, path, token, nil, payload, wantStatus, out)
}

func postJSONResponse(t *testing.T, handler http.Handler, path, token string, cookies []*http.Cookie, payload any, wantStatus int, out any) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	res := requestWithCookies(t, handler, path, http.MethodPost, token, cookies, body)
	if res.Code != wantStatus {
		t.Fatalf("POST %s status %d body %s", path, res.Code, res.Body.String())
	}
	if out != nil {
		decodeEnvelope(t, res.Body.Bytes(), out)
	}
	return res
}

func patchJSON(t *testing.T, handler http.Handler, path, token string, payload any, wantStatus int, out any) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	res := requestWithCookies(t, handler, path, http.MethodPatch, token, nil, body)
	if res.Code != wantStatus {
		t.Fatalf("PATCH %s status %d body %s", path, res.Code, res.Body.String())
	}
	if out != nil {
		decodeEnvelope(t, res.Body.Bytes(), out)
	}
	return res
}

func request(t *testing.T, handler http.Handler, path, method, token string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	return requestWithCookies(t, handler, path, method, token, nil, body)
}

func requestWithCookies(t *testing.T, handler http.Handler, path, method, token string, cookies []*http.Cookie, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req, err := http.NewRequest(method, path, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("content-type", "application/json")
	if token != "" {
		req.Header.Set("authorization", "Bearer "+token)
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func decodeEnvelope(t *testing.T, raw []byte, out any) {
	t.Helper()
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	if err := json.Unmarshal(envelope.Data, out); err != nil {
		t.Fatalf("decode data: %v raw=%s", err, raw)
	}
}

func contains(value, part string) bool {
	return bytes.Contains([]byte(value), []byte(part))
}

func envValue(env []string, key string) string {
	prefix := key + "="
	for _, item := range env {
		if strings.HasPrefix(item, prefix) {
			return strings.TrimPrefix(item, prefix)
		}
	}
	return ""
}

func writeHangingKubectl(t *testing.T, binDir string) {
	t.Helper()
	windowsPath := filepath.Join(binDir, "kubectl.bat")
	windowsScript := "@echo off\r\nping -n 6 127.0.0.1 >nul\r\nexit /b 0\r\n"
	if err := os.WriteFile(windowsPath, []byte(windowsScript), 0o755); err != nil {
		t.Fatalf("write hanging kubectl.bat: %v", err)
	}
	unixPath := filepath.Join(binDir, "kubectl")
	unixScript := "#!/usr/bin/env bash\nsleep 5\nexit 0\n"
	if err := os.WriteFile(unixPath, []byte(unixScript), 0o755); err != nil {
		t.Fatalf("write hanging kubectl: %v", err)
	}
}

func decodePowerShellEncodedCommand(t *testing.T, command string) string {
	t.Helper()
	fields := strings.Fields(command)
	for i, field := range fields {
		if strings.EqualFold(field, "-EncodedCommand") && i+1 < len(fields) {
			raw, err := base64.StdEncoding.DecodeString(fields[i+1])
			if err != nil {
				t.Fatalf("decode encoded command: %v", err)
			}
			if len(raw)%2 != 0 {
				t.Fatalf("encoded PowerShell command should be UTF-16LE, got odd byte length %d", len(raw))
			}
			words := make([]uint16, 0, len(raw)/2)
			for j := 0; j < len(raw); j += 2 {
				words = append(words, uint16(raw[j])|uint16(raw[j+1])<<8)
			}
			return string(utf16.Decode(words))
		}
	}
	t.Fatalf("expected command to contain -EncodedCommand, got %s", command)
	return ""
}

type agentRegisterResponse struct {
	NodeID                   string `json:"node_id"`
	AgentToken               string `json:"agent_token"`
	HeartbeatIntervalSeconds int64  `json:"heartbeat_interval_seconds"`
	MetricsIntervalSeconds   int64  `json:"metrics_interval_seconds"`
}

func bootstrapAdmin(t *testing.T, handler http.Handler) string {
	t.Helper()
	var setup struct {
		User        apiUser `json:"user"`
		AccessToken string  `json:"access_token"`
	}
	postJSON(t, handler, "/api/v1/auth/bootstrap", "", map[string]string{
		"username": "admin",
		"password": "ChangeMe123!",
	}, http.StatusCreated, &setup)
	return setup.AccessToken
}

func findCookie(t *testing.T, cookies []*http.Cookie, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("expected cookie %q in response, got %+v", name, cookies)
	return nil
}

func registerNode(t *testing.T, handler http.Handler, adminToken string) agentRegisterResponse {
	t.Helper()
	var tokenResult struct {
		Token string `json:"token"`
	}
	postJSON(t, handler, "/api/v1/nodes/join-token", adminToken, map[string]any{
		"name": "test-token", "expires_in_minutes": 60, "max_uses": 5,
	}, http.StatusCreated, &tokenResult)
	if tokenResult.Token == "" {
		t.Fatal("expected join token")
	}
	var registered agentRegisterResponse
	postJSON(t, handler, "/api/agent/v1/register", "", map[string]any{
		"registration_token": tokenResult.Token,
		"hostname":           "gpu-node-test",
		"ip":                 "10.1.1.21",
		"os":                 "Ubuntu",
		"os_version":         "22.04",
		"arch":               "amd64",
		"k8s_node_name":      "gpu-node-test",
		"agent_version":      "0.1.0",
	}, http.StatusCreated, &registered)
	if registered.NodeID == "" || registered.AgentToken == "" {
		t.Fatalf("unexpected register response: %+v", registered)
	}
	return registered
}

func registerNodeWithIdentity(t *testing.T, handler http.Handler, adminToken string, identity map[string]any) agentRegisterResponse {
	t.Helper()
	var tokenResult struct {
		Token string `json:"token"`
	}
	postJSON(t, handler, "/api/v1/nodes/join-token", adminToken, map[string]any{
		"name": "test-token", "expires_in_minutes": 60, "max_uses": 1,
	}, http.StatusCreated, &tokenResult)
	payload := map[string]any{
		"registration_token": tokenResult.Token,
		"hostname":           "node-test",
		"ip":                 "10.1.1.21",
		"os":                 "linux",
		"os_version":         "Ubuntu 22.04",
		"arch":               "amd64",
		"k8s_node_name":      "node-test",
		"agent_version":      "0.1.0",
	}
	for key, value := range identity {
		payload[key] = value
	}
	var registered agentRegisterResponse
	postJSON(t, handler, "/api/agent/v1/register", "", payload, http.StatusCreated, &registered)
	if registered.NodeID == "" || registered.AgentToken == "" {
		t.Fatalf("unexpected register response: %+v", registered)
	}
	return registered
}

func findNodeByID(t *testing.T, nodes []map[string]any, id string) map[string]any {
	t.Helper()
	for _, node := range nodes {
		if node["id"] == id {
			return node
		}
	}
	t.Fatalf("expected node %s in %+v", id, nodes)
	return nil
}

type failingDeployer struct{}

func (failingDeployer) Deploy(deployContext) deployResult {
	return deployResult{OK: false, Code: "KUBE_API_UNAVAILABLE", Message: "kubectl cannot connect cluster"}
}

func (failingDeployer) Action(string, apiService) deployResult {
	return deployResult{OK: true}
}

func (failingDeployer) Logs(apiService, int) []apiLogLine {
	return nil
}

type rolloutTimeoutDeployer struct{}

func (rolloutTimeoutDeployer) Deploy(deployContext) deployResult {
	return deployResult{OK: false, Code: "KUBE_ROLLOUT_FAILED", Message: `Waiting for deployment "ollama" rollout to finish: timed out waiting for the condition`}
}

func (rolloutTimeoutDeployer) Action(string, apiService) deployResult {
	return deployResult{OK: true}
}

func (rolloutTimeoutDeployer) Logs(apiService, int) []apiLogLine {
	return nil
}

func okK3sChecker() k3sCheckResult {
	return k3sCheckResult{OK: true, Status: "ready", Message: "test k3s ready"}
}

type abnormalDeleteFailingDeployer struct{}

func (abnormalDeleteFailingDeployer) Deploy(deployContext) deployResult {
	return deployResult{OK: false, Code: "KUBE_API_UNAVAILABLE", Message: "kubectl cannot connect cluster"}
}

func (abnormalDeleteFailingDeployer) Action(action string, service apiService) deployResult {
	if action == "delete" {
		return deployResult{OK: false, Code: "KUBE_ACTION_FAILED", Message: "deployment not found"}
	}
	return deployResult{OK: true}
}

func (abnormalDeleteFailingDeployer) Logs(apiService, int) []apiLogLine {
	return nil
}
