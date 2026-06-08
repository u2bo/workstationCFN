package services

import (
	"testing"

	servercompute "workstation-cfn/internal/server/compute"
)

func TestBuildPoolDeployValidationResultBuildsSelectedNodeAndDependencyChecks(t *testing.T) {
	result := BuildPoolDeployValidationResult(PoolDeployValidationResultInput{
		SchedulingMode: "pool",
		Pool:           map[string]any{"id": "pool_1", "status": "active"},
		Candidates:     []map[string]any{{"id": "node_1"}},
		SelectedNode: &ServiceDeployNodeSummaryInput{
			ID:              "node_1",
			Name:            "worker-01",
			IP:              "10.0.0.10",
			NodeType:        "cpu",
			NodeRole:        "worker",
			Status:          "online",
			SchedulingState: "active",
			K8sReady:        true,
			SchedulerStatus: map[string]any{"status": "ready"},
		},
		PortAvailable:             true,
		Port:                      30080,
		MinPort:                   30000,
		MaxPort:                   32767,
		K3sOK:                     true,
		K3sMessage:                "",
		ParametersSchema:          []any{map[string]any{"key": "name", "label": "Name", "required": true}},
		Params:                    map[string]any{"name": "openwebui-01", "model_service_source": "external"},
		TemplateType:              "openwebui",
		ExternalModelReachable:    false,
		InternalOllamaAvailable:   true,
		RequiredSuccessSuffix:     "is filled",
		ExternalPassMessage:       "external model service is reachable",
		ExternalFailMessage:       "external model service URL is unreachable",
		InternalOllamaPassMessage: "internal Ollama is available",
		InternalOllamaFailMessage: "no running internal Ollama service",
	})

	if result["valid"] != false {
		t.Fatalf("expected invalid result: %+v", result)
	}
	selected, ok := result["selected_node"].(map[string]any)
	if !ok || selected["id"] != "node_1" || selected["scheduler_status"] == nil {
		t.Fatalf("unexpected selected node: %+v", result["selected_node"])
	}
	checks, ok := result["checks"].([]map[string]any)
	if !ok {
		t.Fatalf("checks type=%T value=%+v", result["checks"], result["checks"])
	}
	foundParam := false
	foundExternal := false
	for _, check := range checks {
		switch check["key"] {
		case "param.name":
			foundParam = true
			if check["status"] != "passing" {
				t.Fatalf("unexpected required param check: %+v", check)
			}
		case "external.url":
			foundExternal = true
			if check["status"] != "failing" {
				t.Fatalf("unexpected external reachability check: %+v", check)
			}
		}
	}
	if !foundParam || !foundExternal {
		t.Fatalf("expected required and external checks, got %+v", checks)
	}
}

func TestBuildPoolDeployValidationResultIncludesPoolAdmissionFailure(t *testing.T) {
	admission := servercompute.PoolAdmissionResult{Allowed: false, ReasonCode: servercompute.PoolAdmissionNotSchedulable, Message: "算力池已关闭调度"}
	result := BuildPoolDeployValidationResult(PoolDeployValidationResultInput{
		SchedulingMode: "pool",
		Pool:           map[string]any{"id": "pool_1", "status": "active"},
		PoolAdmission:  &admission,
		PortAvailable:  true,
		Port:           30080,
		MinPort:        30000,
		MaxPort:        32767,
		K3sOK:          true,
	})

	if result["valid"] != false || result["reason"] != servercompute.PoolAdmissionNotSchedulable {
		t.Fatalf("expected pool admission failure result, got %+v", result)
	}
	if result["pool_admission"] == nil {
		t.Fatalf("expected pool_admission in result, got %+v", result)
	}
	checks := result["checks"].([]map[string]any)
	foundAdmissionCheck := false
	for _, check := range checks {
		if check["key"] == "pool.admission" && check["status"] == "failing" {
			foundAdmissionCheck = true
		}
	}
	if !foundAdmissionCheck {
		t.Fatalf("expected failing pool admission check, got %+v", checks)
	}
}
