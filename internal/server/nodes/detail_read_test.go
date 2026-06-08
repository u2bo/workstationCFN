package nodes

import (
	"reflect"
	"testing"
)

func TestNodeReadBuildAssemblesSummaryAndDetail(t *testing.T) {
	read := NodeRead{
		NowMillis: func() int64 { return 120000 },
		ServiceCount: func(nodeID string) (int64, error) {
			if nodeID != "node_1" {
				t.Fatalf("unexpected service count node id: %q", nodeID)
			}
			return 3, nil
		},
		ListInstallReportSummaries: func(nodeID string, limit int) ([]InstallReportSummary, error) {
			if nodeID != "node_1" || limit != 1 {
				t.Fatalf("unexpected install report request node=%q limit=%d", nodeID, limit)
			}
			return []InstallReportSummary{{
				ID:      "report_1",
				Status:  "success",
				Summary: "agent installed",
			}}, nil
		},
		PoolByNode: func(nodeID string) (NodePoolSummary, bool, error) {
			if nodeID != "node_1" {
				t.Fatalf("unexpected pool lookup node id: %q", nodeID)
			}
			return NodePoolSummary{ID: "pool_1", Name: "GPU Pool"}, true, nil
		},
		MetricSummary: func(nodeID string) map[string]any {
			if nodeID != "node_1" {
				t.Fatalf("unexpected metric summary node id: %q", nodeID)
			}
			return map[string]any{
				"cpu":              55.5,
				"mem_total":        int64(1000),
				"mem_used":         int64(500),
				"disk_total":       int64(2000),
				"disk_used":        int64(1000),
				"network_rx_bytes": int64(1234),
				"network_tx_bytes": int64(5678),
			}
		},
		Accelerators: func(nodeID string) []map[string]any {
			if nodeID != "node_1" {
				t.Fatalf("unexpected accelerator node id: %q", nodeID)
			}
			return []map[string]any{{
				"type":                "nvidia_gpu",
				"model":               "RTX 4090",
				"memory_total_bytes":  int64(24576),
				"memory_used_bytes":   int64(8192),
				"utilization_percent": 66.5,
				"temperature_celsius": 70.0,
			}}
		},
		Diagnostics: func(nodeID string) []map[string]any {
			if nodeID != "node_1" {
				t.Fatalf("unexpected diagnostics node id: %q", nodeID)
			}
			return []map[string]any{{
				"key":     "runtime.docker",
				"status":  "passing",
				"message": "runtime ok",
			}}
		},
		Services: func(nodeID string) any {
			if nodeID != "node_1" {
				t.Fatalf("unexpected services node id: %q", nodeID)
			}
			return []map[string]any{{"id": "svc_1"}}
		},
		HardwareTopologySummary: func(nodeID string) map[string]any {
			if nodeID != "node_1" {
				t.Fatalf("unexpected topology summary node id: %q", nodeID)
			}
			return map[string]any{"status": "ok", "numa_node_count": float64(2)}
		},
		NetworkInterfaces: func(nodeID string) []map[string]any {
			if nodeID != "node_1" {
				t.Fatalf("unexpected network interface node id: %q", nodeID)
			}
			return []map[string]any{{"name": "eth0", "speed_mbps": int64(25000)}}
		},
		DeviceLinks: func(nodeID string) []map[string]any {
			if nodeID != "node_1" {
				t.Fatalf("unexpected device link node id: %q", nodeID)
			}
			return []map[string]any{{"relation_type": "same_numa_node"}}
		},
		SchedulerStatus: SchedulerStatusForNode,
	}

	got, err := read.Build(NodeRecord{
		ID:              "node_1",
		Name:            "worker-1",
		Hostname:        "worker-1",
		IP:              "10.0.0.10",
		OS:              "linux",
		OSVersion:       "ubuntu",
		Arch:            "amd64",
		NodeType:        "gpu",
		NodeRole:        "worker",
		Status:          "online",
		LabelsJSON:      `{"rack":"a1"}`,
		K8sNodeName:     "k3s-worker-1",
		K8sReady:        0,
		AgentVersion:    "1.0.0",
		AgentOnline:     1,
		LastHeartbeatAt: int64PtrDetail(1000),
		SchedulingState: "active",
		CreatedAt:       1000,
		UpdatedAt:       2000,
	}, true, SchedulerCheckResult{
		OK: true,
		Nodes: map[string]K3sNodeStatus{
			"k3s-worker-1": {Name: "k3s-worker-1", Ready: true, OS: "linux", Role: "worker"},
		},
	})
	if err != nil {
		t.Fatalf("build node read model: %v", err)
	}

	if got.Status != "offline" {
		t.Fatalf("expected stale heartbeat to mark node offline, got %q", got.Status)
	}
	if got.PoolID != "pool_1" || got.PoolName != "GPU Pool" {
		t.Fatalf("unexpected pool summary: %+v", got)
	}
	if got.ServiceCount != 3 {
		t.Fatalf("unexpected service count: %+v", got)
	}
	if got.SchedulerStatus["status"] != "ready" || got.SchedulerStatus["node_name"] != "k3s-worker-1" {
		t.Fatalf("unexpected scheduler status: %+v", got.SchedulerStatus)
	}
	if got.Onboarding["stage"] != "agent_offline" || got.Onboarding["last_report_status"] != "success" {
		t.Fatalf("unexpected onboarding: %+v", got.Onboarding)
	}
	if got.AcceleratorSummary["type"] != "nvidia_gpu" || got.AcceleratorSummary["utilization_percent"] != 66.5 {
		t.Fatalf("unexpected accelerator summary: %+v", got.AcceleratorSummary)
	}
	if got.ResourceSummary["cpu_usage_percent"] != 55.5 || got.ResourceSummary["memory_usage_percent"] != 50.0 || got.ResourceSummary["disk_usage_percent"] != 50.0 || got.ResourceSummary["network_rx_bytes"] != int64(1234) || got.ResourceSummary["network_tx_bytes"] != int64(5678) {
		t.Fatalf("unexpected resource summary: %+v", got.ResourceSummary)
	}
	if got.DockerStatus != "passing" || got.RuntimeInfo != "runtime ok" {
		t.Fatalf("unexpected runtime summary: docker=%q runtime=%q", got.DockerStatus, got.RuntimeInfo)
	}
	if !reflect.DeepEqual(got.Diagnostics, []map[string]any{{"key": "runtime.docker", "status": "passing", "message": "runtime ok"}}) {
		t.Fatalf("unexpected diagnostics: %+v", got.Diagnostics)
	}
	if !reflect.DeepEqual(got.Services, []map[string]any{{"id": "svc_1"}}) {
		t.Fatalf("unexpected services: %+v", got.Services)
	}
	if got.HardwareTopologySummary["status"] != "ok" || len(got.NetworkInterfaces) != 1 || len(got.DeviceLinks) != 1 {
		t.Fatalf("unexpected topology detail fields: summary=%+v nics=%+v links=%+v", got.HardwareTopologySummary, got.NetworkInterfaces, got.DeviceLinks)
	}
	if !reflect.DeepEqual(got.Events, []any{}) {
		t.Fatalf("unexpected events: %+v", got.Events)
	}
}

func int64PtrDetail(value int64) *int64 {
	return &value
}
