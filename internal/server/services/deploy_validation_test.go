package services

import "testing"

func TestRequiredParameterChecksBuildPassAndFailMessages(t *testing.T) {
	checks := RequiredParameterChecks([]any{
		map[string]any{"key": "name", "label": "Name", "required": true},
		map[string]any{"key": "port", "label": "Port", "required": true},
		map[string]any{"key": "optional", "required": false},
	}, map[string]any{
		"name": "ollama-01",
	}, "provided")

	if len(checks) != 2 {
		t.Fatalf("expected 2 checks, got %d", len(checks))
	}
	if checks[0]["status"] != "passing" || checks[0]["message"] != "Name provided" {
		t.Fatalf("unexpected first check: %+v", checks[0])
	}
	if checks[1]["status"] != "failing" || checks[1]["message"] != "Port is required" {
		t.Fatalf("unexpected second check: %+v", checks[1])
	}
}

func TestBuildNodeDeployValidationIncludesBlockingErrors(t *testing.T) {
	result := BuildNodeDeployValidation(NodeDeployValidationInput{
		NodeExists:       true,
		NodeRoleAllowed:  false,
		NodeOnline:       false,
		AgentOnline:      true,
		SchedulingActive: true,
		SchedulerReady:   false,
		PortAvailable:    false,
		Port:             28000,
		MinPort:          30000,
		MaxPort:          32767,
		K3sOK:            false,
		K3sMessage:       "dial tcp timeout",
		RequiredChecks:   []map[string]any{CheckMap("param.name", true, "Name provided", "Name is required")},
		AdditionalChecks: []map[string]any{CheckMap("internal.ollama", false, "internal Ollama is available", "no running internal Ollama service")},
	})

	if result["valid"] != false {
		t.Fatalf("expected invalid result: %+v", result)
	}
	blocking, ok := result["blocking_errors"].([]map[string]any)
	if !ok {
		t.Fatalf("blocking_errors type=%T value=%+v", result["blocking_errors"], result["blocking_errors"])
	}
	if len(blocking) == 0 {
		t.Fatalf("expected blocking errors: %+v", result)
	}
}

func TestBuildPoolDeployValidationCarriesPoolContextAndSelectedNode(t *testing.T) {
	result := BuildPoolDeployValidation(PoolDeployValidationInput{
		SchedulingMode: "pool",
		PoolActive:     true,
		SelectedNode:   map[string]any{"id": "node_1", "name": "worker-01"},
		Pool:           map[string]any{"id": "pool_1", "status": "active"},
		Candidates:     []map[string]any{{"id": "node_1"}},
		PortAvailable:  true,
		Port:           30080,
		MinPort:        30000,
		MaxPort:        32767,
		K3sOK:          true,
		RequiredChecks: []map[string]any{CheckMap("param.name", true, "Name is filled", "Name is required")},
	})

	if result["valid"] != true {
		t.Fatalf("expected valid result: %+v", result)
	}
	if result["scheduling_mode"] != "pool" {
		t.Fatalf("expected scheduling mode pool: %+v", result)
	}
	selected, ok := result["selected_node"].(map[string]any)
	if !ok || selected["id"] != "node_1" {
		t.Fatalf("selected_node=%+v", result["selected_node"])
	}
}
