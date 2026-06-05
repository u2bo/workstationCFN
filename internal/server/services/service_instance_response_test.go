package services

import "testing"

func TestServiceInstanceResponseFromRecord(t *testing.T) {
	row := ServiceInstanceRecord{
		ID:             "svc_1",
		Name:           "ollama-01",
		TemplateID:     "tmpl_1",
		TemplateType:   "ollama",
		NodeID:         "node_1",
		PoolID:         "pool_1",
		SchedulingMode: "",
		Status:         "running",
		DesiredStatus:  "running",
		Image:          "ollama/ollama:latest",
		Version:        "1.0.0",
		PortsJSON:      `[{"name":"http","port":11434}]`,
		VolumesJSON:    `[{"source":"/data","target":"/root/.ollama"}]`,
		EnvJSON:        `{"OLLAMA_HOST":"0.0.0.0"}`,
		ParametersJSON: `{"model":"qwen2:1.5b"}`,
		AccessURL:      "http://10.0.0.10:11434",
		Namespace:      "workstation-cfn",
		WorkloadKind:   "deployment",
		WorkloadName:   "ollama-01",
		ServiceName:    "ollama-01",
		HealthStatus:   "healthy",
		LastError:      "",
		CreatedAt:      1000,
		UpdatedAt:      2000,
	}

	got := ServiceInstanceResponseFromRecord(ServiceInstanceResponseInput{
		Record: row,
		NodeSummary: func(nodeID string) (ServiceNodeSummary, bool, error) {
			if nodeID != "node_1" {
				t.Fatalf("unexpected node lookup %q", nodeID)
			}
			return ServiceNodeSummary{ID: "node_1", Name: "worker-1", Status: "online", IP: "10.0.0.10"}, true, nil
		},
		PoolSummary: func(poolID string) (map[string]any, string, bool, error) {
			if poolID != "pool_1" {
				t.Fatalf("unexpected pool lookup %q", poolID)
			}
			return map[string]any{"id": "pool_1", "name": "GPU Pool"}, "GPU Pool", true, nil
		},
		ResourceSummary: func(serviceID, nodeID string) map[string]any {
			if serviceID != "svc_1" || nodeID != "node_1" {
				t.Fatalf("unexpected resource summary lookup %q %q", serviceID, nodeID)
			}
			return map[string]any{"estimated": false, "cpu_usage_percent": 12.5}
		},
	})

	if got.ID != "svc_1" || got.SchedulingMode != "node" {
		t.Fatalf("ServiceInstanceResponseFromRecord() basic fields = %+v", got)
	}
	if len(got.Ports) != 1 || got.Env["OLLAMA_HOST"] != "0.0.0.0" || got.Parameters["model"] != "qwen2:1.5b" {
		t.Fatalf("ServiceInstanceResponseFromRecord() payload decode = %+v", got)
	}
	if got.Node["name"] != "worker-1" || got.PoolName != "GPU Pool" {
		t.Fatalf("ServiceInstanceResponseFromRecord() related summaries = %+v", got)
	}
	if got.ResourceSummary["cpu_usage_percent"] != 12.5 {
		t.Fatalf("ServiceInstanceResponseFromRecord() resource summary = %#v", got.ResourceSummary)
	}
	if got.CreatedAt == "" || got.UpdatedAt == "" {
		t.Fatalf("ServiceInstanceResponseFromRecord() timestamps = %+v", got)
	}
}
