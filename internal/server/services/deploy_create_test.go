package services

import "testing"

func TestBuildCreateServiceDeploymentRequestAssemblesRuntimeFields(t *testing.T) {
	req := BuildCreateServiceDeploymentRequest(CreateServiceDeploymentPlanInput{
		ServiceID:      "svc_123456",
		TaskID:         "task_1",
		LogID:          "log_1",
		TemplateID:     "tpl_openwebui",
		TemplateType:   "openwebui",
		DefaultImage:   DomesticOpenWebUIImage,
		NodeID:         "node_1",
		NodeIP:         "10.0.0.12",
		PoolID:         "pool_1",
		SchedulingMode: "pool",
		Params: map[string]any{
			"name":            "openwebui-main",
			"image":           DomesticOpenWebUIImage,
			"port":            30080,
			"data_dir":        "/data/openwebui",
			"ollama_base_url": "http://ollama:11434",
		},
		CreatedBy:   "usr_admin",
		RequestJSON: `{"template_id":"tpl_openwebui"}`,
		NowMillis:   5000,
	})

	if req.Name != "openwebui-main" || req.Image != DomesticOpenWebUIImage || req.Version != "main" {
		t.Fatalf("unexpected identity fields: %+v", req)
	}
	if req.AccessURL != "http://10.0.0.12:30080" {
		t.Fatalf("unexpected access url: %+v", req.AccessURL)
	}
	if req.WorkloadName == "" || req.ServiceName == "" {
		t.Fatalf("expected workload/service name: %+v", req)
	}
	if req.Namespace != "workstation-system" || req.WorkloadKind != "Deployment" {
		t.Fatalf("unexpected workload defaults: %+v", req)
	}
	if len(req.Ports) != 1 || intValue(req.Ports[0]["container"]) != 8080 || intValue(req.Ports[0]["host"]) != 30080 {
		t.Fatalf("unexpected ports: %+v", req.Ports)
	}
	if req.Env["OLLAMA_BASE_URL"] != "http://ollama:11434" {
		t.Fatalf("unexpected env: %+v", req.Env)
	}
	if len(req.Volumes) != 1 {
		t.Fatalf("unexpected volumes: %+v", req.Volumes)
	}
}
