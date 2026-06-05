package services

import (
	"context"
	"database/sql"
	"testing"
)

func TestDeployValidatorValidateNodeDeploymentBuildsNodeValidationResult(t *testing.T) {
	validator := NewDeployValidator(DeployValidatorConfig{
		Normalize: func(_ context.Context, req DeployRequestInput) (DeployRequestInput, error) {
			req.SchedulingMode = "node"
			return req, nil
		},
		LoadTemplate: func(_ context.Context, templateID string) (DeployValidationTemplate, error) {
			if templateID != "tpl_openwebui" {
				t.Fatalf("unexpected template id %q", templateID)
			}
			return DeployValidationTemplate{
				ID:               templateID,
				Type:             "openwebui",
				DefaultValues:    map[string]any{"port": int64(30080)},
				ParametersSchema: []any{map[string]any{"key": "name", "label": "Name", "required": true}},
			}, nil
		},
		LoadNode: func(_ context.Context, nodeID string) (DeployValidationNode, error) {
			if nodeID != "node_1" {
				t.Fatalf("unexpected node id %q", nodeID)
			}
			return DeployValidationNode{
				ID:              nodeID,
				Name:            "worker-01",
				IP:              "10.0.0.11",
				NodeType:        "gpu",
				NodeRole:        "worker",
				Status:          "online",
				AgentOnline:     true,
				SchedulingState: "active",
				K8sReady:        true,
				SchedulerStatus: map[string]any{"status": "ready"},
				NodeRoleAllowed: true,
				SchedulerReady:  true,
			}, nil
		},
		PortAvailable: func(port int64) bool {
			return port == 30080
		},
		K3sStatus: func(context.Context) DeployValidationK3sStatus {
			return DeployValidationK3sStatus{OK: true, Message: "scheduler ready"}
		},
		ExternalModelReachable: func(context.Context, map[string]any) bool { return true },
		InternalOllamaAvailable: func(context.Context, map[string]any) bool {
			return false
		},
	})

	result, err := validator.Validate(context.Background(), DeployRequestInput{
		TemplateID: "tpl_openwebui",
		NodeID:     "node_1",
		Parameters: map[string]any{
			"name":                 "openwebui-01",
			"model_service_source": "internal_ollama",
		},
	})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if result["valid"] != false {
		t.Fatalf("expected invalid result: %+v", result)
	}
	checks, ok := result["checks"].([]map[string]any)
	if !ok {
		t.Fatalf("checks type=%T value=%+v", result["checks"], result["checks"])
	}
	foundName := false
	foundInternal := false
	for _, check := range checks {
		switch check["key"] {
		case "param.name":
			foundName = true
			if check["status"] != "passing" || check["message"] != "Name provided" {
				t.Fatalf("unexpected name check: %+v", check)
			}
		case "internal.ollama":
			foundInternal = true
			if check["status"] != "failing" {
				t.Fatalf("unexpected internal ollama check: %+v", check)
			}
		}
	}
	if !foundName || !foundInternal {
		t.Fatalf("expected required and internal dependency checks, got %+v", checks)
	}
}

func TestDeployValidatorValidatePoolDeploymentBuildsPoolValidationResult(t *testing.T) {
	validator := NewDeployValidator(DeployValidatorConfig{
		Normalize: func(_ context.Context, req DeployRequestInput) (DeployRequestInput, error) {
			req.SchedulingMode = "pool"
			return req, nil
		},
		LoadTemplate: func(_ context.Context, templateID string) (DeployValidationTemplate, error) {
			return DeployValidationTemplate{
				ID:               templateID,
				Type:             "embedding",
				DefaultValues:    map[string]any{"port": int64(30100)},
				ParametersSchema: []any{map[string]any{"key": "name", "label": "Name", "required": true}},
			}, nil
		},
		LoadNode: func(_ context.Context, nodeID string) (DeployValidationNode, error) {
			if nodeID != "node_pool_1" {
				t.Fatalf("unexpected selected node id %q", nodeID)
			}
			return DeployValidationNode{
				ID:              nodeID,
				Name:            "worker-pool-01",
				IP:              "10.0.0.21",
				NodeType:        "cpu",
				NodeRole:        "worker",
				Status:          "online",
				AgentOnline:     true,
				SchedulingState: "active",
				K8sReady:        true,
				SchedulerStatus: map[string]any{"status": "ready"},
				NodeRoleAllowed: true,
				SchedulerReady:  true,
			}, nil
		},
		SelectPoolPlan: func(_ context.Context, poolID string, params map[string]any) (ServicePoolPlan, error) {
			if poolID != "pool_1" {
				t.Fatalf("unexpected pool id %q", poolID)
			}
			if params["name"] != "bge-01" {
				t.Fatalf("expected merged params to include name, got %+v", params)
			}
			return ServicePoolPlan{
				SelectedNodeID: "node_pool_1",
				Candidates: []map[string]any{
					{"id": "node_pool_1", "name": "worker-pool-01", "feasible": true},
				},
				Pool: map[string]any{"id": "pool_1", "name": "default", "status": "active"},
			}, nil
		},
		PortAvailable: func(port int64) bool {
			return port == 30100
		},
		K3sStatus: func(context.Context) DeployValidationK3sStatus {
			return DeployValidationK3sStatus{OK: true, Message: "scheduler ready"}
		},
	})

	result, err := validator.Validate(context.Background(), DeployRequestInput{
		TemplateID: "tpl_embedding",
		PoolID:     "pool_1",
		Parameters: map[string]any{"name": "bge-01"},
	})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if result["valid"] != true {
		t.Fatalf("expected valid result: %+v", result)
	}
	if result["scheduling_mode"] != "pool" {
		t.Fatalf("unexpected scheduling mode: %+v", result)
	}
	selected, ok := result["selected_node"].(map[string]any)
	if !ok || selected["id"] != "node_pool_1" {
		t.Fatalf("unexpected selected node: %+v", result["selected_node"])
	}
}

func TestNewDeployValidatorUsesDefaultDBTemplateLoader(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	createServiceTemplateTable(t, sqlDB)
	if _, err := sqlDB.Exec(`INSERT INTO service_templates (id, name, type, version, description, default_image, device_requirements_json, parameters_schema_json, default_values_json, healthcheck_json, enabled, created_at, updated_at) VALUES ('tpl_db', 'DB Template', 'embedding', '1.0', 'db', 'bge:latest', '{}', '[]', '{"port":30100}', '{"path":"/health"}', 1, 1000, 1000)`); err != nil {
		t.Fatalf("seed service template: %v", err)
	}

	validator := NewDeployValidator(DeployValidatorConfig{DB: sqlDB})
	template, err := validator.loadTemplate(context.Background(), "tpl_db")
	if err != nil {
		t.Fatalf("load template from default db: %v", err)
	}
	if template.ID != "tpl_db" || template.Type != "embedding" {
		t.Fatalf("unexpected template identity: %+v", template)
	}
	if template.DefaultValues["port"] != float64(30100) && template.DefaultValues["port"] != int64(30100) {
		t.Fatalf("unexpected template defaults: %+v", template.DefaultValues)
	}
}

func createDeployValidatorServiceTemplateTable(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	createServiceTemplateTable(t, sqlDB)
}
