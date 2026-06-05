package services

import "testing"

func TestBuildNodeDeployValidationResultBuildsRequiredAndDependencyChecks(t *testing.T) {
	result := BuildNodeDeployValidationResult(NodeDeployValidationResultInput{
		NodeExists:                true,
		NodeRoleAllowed:           true,
		NodeOnline:                true,
		AgentOnline:               true,
		SchedulingActive:          true,
		SchedulerReady:            true,
		PortAvailable:             false,
		Port:                      28000,
		MinPort:                   30000,
		MaxPort:                   32767,
		K3sOK:                     true,
		K3sMessage:                "",
		ParametersSchema:          []any{map[string]any{"key": "name", "label": "Name", "required": true}},
		Params:                    map[string]any{"name": "openwebui-01", "model_service_source": "internal_ollama"},
		TemplateType:              "openwebui",
		ExternalModelReachable:    true,
		InternalOllamaAvailable:   false,
		RequiredSuccessSuffix:     "provided",
		ExternalPassMessage:       "external model URL is reachable",
		ExternalFailMessage:       "external model URL is unreachable",
		InternalOllamaPassMessage: "internal Ollama is available",
		InternalOllamaFailMessage: "no running internal Ollama service",
	})

	if result["valid"] != false {
		t.Fatalf("expected invalid result: %+v", result)
	}
	checks, ok := result["checks"].([]map[string]any)
	if !ok {
		t.Fatalf("checks type=%T value=%+v", result["checks"], result["checks"])
	}
	foundName := false
	foundInternal := false
	foundPort := false
	for _, check := range checks {
		switch check["key"] {
		case "param.name":
			foundName = true
			if check["status"] != "passing" || check["message"] != "Name provided" {
				t.Fatalf("unexpected required check: %+v", check)
			}
		case "internal.ollama":
			foundInternal = true
			if check["status"] != "failing" {
				t.Fatalf("unexpected internal ollama check: %+v", check)
			}
		case "port.node_port_range":
			foundPort = true
			if check["status"] != "failing" {
				t.Fatalf("unexpected port range check: %+v", check)
			}
		}
	}
	if !foundName || !foundInternal || !foundPort {
		t.Fatalf("expected required/internal/port checks, got %+v", checks)
	}
}
