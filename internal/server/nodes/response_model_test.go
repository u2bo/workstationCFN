package nodes

import "testing"

func TestNodeResponseFromView(t *testing.T) {
	view := NodeView{
		ID:                      "node_1",
		Name:                    "worker-1",
		Hostname:                "worker-1.local",
		IP:                      "10.0.0.10",
		OS:                      "linux",
		OSVersion:               "ubuntu 24.04",
		Arch:                    "amd64",
		NodeType:                "gpu",
		NodeRole:                "worker",
		PoolID:                  "pool_1",
		PoolName:                "GPU Pool",
		Status:                  "online",
		SchedulingState:         "active",
		IsolationReason:         "",
		IsolatedAt:              nil,
		IsolatedBy:              "",
		Labels:                  map[string]any{"rack": "a1"},
		K8sNodeName:             "k3s-worker-1",
		K8sReady:                true,
		SchedulerStatus:         map[string]any{"status": "ready"},
		Onboarding:              map[string]any{"stage": "ready"},
		AgentVersion:            "1.0.0",
		AgentOnline:             true,
		AcceleratorSummary:      map[string]any{"type": "nvidia_gpu"},
		ResourceSummary:         map[string]any{"cpu_usage_percent": 42.5},
		DockerStatus:            "passing",
		RuntimeInfo:             "runtime ok",
		ServiceCount:            2,
		LastHeartbeatAt:         stringPtrNodeResp("2026-01-01T00:00:00Z"),
		CreatedAt:               "2026-01-01T00:00:00Z",
		UpdatedAt:               "2026-01-01T00:01:00Z",
		Accelerators:            []map[string]any{{"id": "acc_1"}},
		Diagnostics:             []map[string]any{{"key": "runtime.docker"}},
		Services:                []map[string]any{{"id": "svc_1"}},
		Events:                  []any{"evt_1"},
		HardwareTopologySummary: map[string]any{"status": "ok"},
		NetworkInterfaces:       []map[string]any{{"name": "eth0"}},
		DeviceLinks:             []map[string]any{{"relation_type": "same_numa_node"}},
	}

	got := NodeResponseFromView(view)
	if got.ID != "node_1" || got.NodeRole != "worker" || got.PoolName != "GPU Pool" {
		t.Fatalf("NodeResponseFromView() basic fields = %+v", got)
	}
	if got.SchedulerStatus["status"] != "ready" || got.ResourceSummary["cpu_usage_percent"] != 42.5 {
		t.Fatalf("NodeResponseFromView() summaries = %+v", got)
	}
	if len(got.Accelerators) != 1 || len(got.Diagnostics) != 1 {
		t.Fatalf("NodeResponseFromView() detail fields = %+v", got)
	}
	if got.HardwareTopologySummary["status"] != "ok" || len(got.NetworkInterfaces) != 1 || len(got.DeviceLinks) != 1 {
		t.Fatalf("NodeResponseFromView() topology fields = %+v", got)
	}
	if services, ok := got.Services.([]map[string]any); !ok || len(services) != 1 || services[0]["id"] != "svc_1" {
		t.Fatalf("NodeResponseFromView() services = %#v", got.Services)
	}
}

func stringPtrNodeResp(value string) *string {
	return &value
}
