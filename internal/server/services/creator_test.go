package services

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	servercompute "workstation-cfn/internal/server/compute"
	"workstation-cfn/internal/server/httpapi"
)

func TestServiceCreatorCreateBuildsDeploymentPlanAndPersists(t *testing.T) {
	var captured CreateServiceDeploymentRequest
	creator := NewServiceCreator(ServiceCreatorConfig{
		Normalize: func(_ context.Context, _ DeployRequestInput) (DeployRequestInput, error) {
			return DeployRequestInput{
				TemplateID:     "tpl_ollama",
				NodeID:         "node_1",
				SchedulingMode: "node",
				Parameters:     map[string]any{"image": "image:custom", "port": 31001},
			}, nil
		},
		Validate: func(_ context.Context, _ DeployRequestInput) (map[string]any, error) {
			return map[string]any{"valid": true}, nil
		},
		LoadTemplate: func(_ context.Context, _ string) (ServiceCreateTemplate, error) {
			return ServiceCreateTemplate{
				ID:           "tpl_ollama",
				Type:         "ollama",
				DefaultImage: "image:default",
				DefaultValues: map[string]any{
					"name": "ollama-default",
				},
			}, nil
		},
		LoadNode: func(_ context.Context, nodeID string) (ServiceCreateNode, error) {
			if nodeID != "node_1" {
				t.Fatalf("unexpected loaded node id %q", nodeID)
			}
			return ServiceCreateNode{ID: "node_1", IP: "10.0.0.8"}, nil
		},
		ResolveParameters: func(_ context.Context, _ ServiceCreateTemplate, params map[string]any) (map[string]any, error) {
			params = MergeMaps(params, map[string]any{"resolved": true})
			return params, nil
		},
		CreateDeployment: func(_ context.Context, req CreateServiceDeploymentRequest) error {
			captured = req
			return nil
		},
		Now: func(_ context.Context) int64 { return 1710000000123 },
		NewID: func(prefix string) string {
			switch prefix {
			case "svc":
				return "svc_123456"
			case "task":
				return "task_123456"
			case "log":
				return "log_123456"
			default:
				return prefix + "_123456"
			}
		},
		EncodeRequest: func(req DeployRequestInput) string {
			if req.TemplateID != "tpl_ollama" {
				t.Fatalf("unexpected encoded request template: %q", req.TemplateID)
			}
			return `{"template_id":"tpl_ollama"}`
		},
	})

	plan, err := creator.Create(context.Background(), DeployRequestInput{}, "user_admin")
	if err != nil {
		t.Fatalf("create service plan: %v", err)
	}

	if plan.ServiceID != "svc_123456" || plan.TaskID != "task_123456" {
		t.Fatalf("unexpected ids: %+v", plan)
	}
	if plan.Template.Type != "ollama" {
		t.Fatalf("template type=%q", plan.Template.Type)
	}
	if plan.Node.IP != "10.0.0.8" {
		t.Fatalf("node ip=%q", plan.Node.IP)
	}
	if plan.Params["resolved"] != true {
		t.Fatalf("params not resolved: %+v", plan.Params)
	}
	if captured.ServiceID != "svc_123456" || captured.TaskID != "task_123456" {
		t.Fatalf("unexpected persisted request ids: %+v", captured)
	}
	if captured.Name != "ollama-default" {
		t.Fatalf("persisted service name=%q", captured.Name)
	}
	if captured.Image != "image:custom" {
		t.Fatalf("persisted image=%q", captured.Image)
	}
	if captured.NodeID != "node_1" || captured.AccessURL != "http://10.0.0.8:31001" {
		t.Fatalf("unexpected persisted node/access: %+v", captured)
	}
	if captured.CreatedBy != "user_admin" || captured.RequestJSON != `{"template_id":"tpl_ollama"}` {
		t.Fatalf("unexpected persisted metadata: %+v", captured)
	}
}

func TestServiceCreatorCreateResolvesPoolNodeInsideInternalCreator(t *testing.T) {
	var selectedPool string
	var loadedNodeID string
	creator := NewServiceCreator(ServiceCreatorConfig{
		Normalize: func(_ context.Context, _ DeployRequestInput) (DeployRequestInput, error) {
			return DeployRequestInput{
				TemplateID:     "tpl_embedding",
				PoolID:         "pool_default",
				SchedulingMode: "pool",
				Parameters:     map[string]any{"name": "embedding-01"},
			}, nil
		},
		Validate: func(_ context.Context, _ DeployRequestInput) (map[string]any, error) {
			return map[string]any{"valid": true}, nil
		},
		LoadTemplate: func(_ context.Context, _ string) (ServiceCreateTemplate, error) {
			return ServiceCreateTemplate{
				ID:           "tpl_embedding",
				Type:         "embedding",
				DefaultImage: "python:3.11",
				DefaultValues: map[string]any{
					"port": 30081,
				},
			}, nil
		},
		SelectPoolPlan: func(_ context.Context, poolID string, params map[string]any) (ServicePoolPlan, error) {
			selectedPool = poolID
			if params["name"] != "embedding-01" {
				t.Fatalf("unexpected params: %+v", params)
			}
			return ServicePoolPlan{
				SelectedNodeID: "node_pool_01",
				Pool:           map[string]any{"id": "pool_default"},
			}, nil
		},
		LoadNode: func(_ context.Context, nodeID string) (ServiceCreateNode, error) {
			loadedNodeID = nodeID
			return ServiceCreateNode{ID: nodeID, IP: "10.0.0.31"}, nil
		},
		CreateDeployment: func(_ context.Context, req CreateServiceDeploymentRequest) error {
			if req.NodeID != "node_pool_01" || req.PoolID != "pool_default" {
				t.Fatalf("unexpected deployment request: %+v", req)
			}
			return nil
		},
		Now:   func(_ context.Context) int64 { return 1710000000123 },
		NewID: func(prefix string) string { return prefix + "_123" },
	})

	plan, err := creator.Create(context.Background(), DeployRequestInput{}, "user_admin")
	if err != nil {
		t.Fatalf("create service plan: %v", err)
	}
	if selectedPool != "pool_default" {
		t.Fatalf("pool selector not called correctly, got %q", selectedPool)
	}
	if loadedNodeID != "node_pool_01" {
		t.Fatalf("unexpected loaded node id %q", loadedNodeID)
	}
	if plan.Node.ID != "node_pool_01" {
		t.Fatalf("unexpected plan node: %+v", plan.Node)
	}
}

func TestServiceCreatorAppliesPoolGPUResourceMapping(t *testing.T) {
	sqlDB := newServiceCreatorPoolMappingDB(t)
	seedServiceCreatorPoolMapping(t, sqlDB, "pool_amd", `{"gpu_runtime_resource_name":"amd.com/gpu"}`)
	var captured CreateServiceDeploymentRequest
	creator := NewServiceCreator(ServiceCreatorConfig{
		DB: sqlDB,
		Normalize: func(_ context.Context, _ DeployRequestInput) (DeployRequestInput, error) {
			return DeployRequestInput{
				TemplateID:     "tpl_ollama",
				PoolID:         "pool_amd",
				SchedulingMode: "pool",
				Parameters: map[string]any{
					"device_type": "gpu",
					"gpu_count":   1,
				},
			}, nil
		},
		Validate: func(_ context.Context, _ DeployRequestInput) (map[string]any, error) {
			return map[string]any{"valid": true}, nil
		},
		LoadTemplate: func(_ context.Context, _ string) (ServiceCreateTemplate, error) {
			return ServiceCreateTemplate{
				ID:           "tpl_ollama",
				Type:         "ollama",
				DefaultImage: "ollama:latest",
				DefaultValues: map[string]any{
					"name": "ollama-amd",
				},
			}, nil
		},
		SelectPoolPlan: func(_ context.Context, _ string, params map[string]any) (ServicePoolPlan, error) {
			if params["gpu_runtime_resource_name"] != "amd.com/gpu" {
				t.Fatalf("pool GPU mapping should be visible to pool selection params: %+v", params)
			}
			return ServicePoolPlan{SelectedNodeID: "node_amd"}, nil
		},
		LoadNode: func(_ context.Context, nodeID string) (ServiceCreateNode, error) {
			return ServiceCreateNode{ID: nodeID, IP: "10.0.0.9"}, nil
		},
		CreateDeployment: func(_ context.Context, req CreateServiceDeploymentRequest) error {
			captured = req
			return nil
		},
		Now:   func(_ context.Context) int64 { return 1710000000123 },
		NewID: func(prefix string) string { return prefix + "_amd" },
	})

	_, err := creator.Create(context.Background(), DeployRequestInput{}, "user_admin")
	if err != nil {
		t.Fatalf("create service plan: %v", err)
	}
	if captured.Parameters["gpu_runtime_resource_name"] != "amd.com/gpu" {
		t.Fatalf("deployment parameters missing AMD GPU resource mapping: %+v", captured.Parameters)
	}
}

func TestServiceCreatorCreateReturnsPoolAdmissionReason(t *testing.T) {
	creator := NewServiceCreator(ServiceCreatorConfig{
		Normalize: func(_ context.Context, _ DeployRequestInput) (DeployRequestInput, error) {
			return DeployRequestInput{
				TemplateID:     "tpl_embedding",
				PoolID:         "pool_blocked",
				SchedulingMode: "pool",
				Parameters:     map[string]any{"name": "embedding-01"},
			}, nil
		},
		Validate: func(_ context.Context, _ DeployRequestInput) (map[string]any, error) {
			return map[string]any{
				"valid": false,
				"pool_admission": map[string]any{
					"allowed":     false,
					"reason_code": servercompute.PoolAdmissionInMaintenance,
					"message":     "compute pool is in maintenance",
				},
			}, nil
		},
	})

	_, err := creator.Create(context.Background(), DeployRequestInput{}, "user_admin")
	var apiErr httpapi.HTTPError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected http error, got %v", err)
	}
	if apiErr.Status != 409 || apiErr.Code != servercompute.PoolAdmissionInMaintenance || apiErr.Message != "compute pool is in maintenance" {
		t.Fatalf("unexpected pool admission error: %+v", apiErr)
	}
}

func newServiceCreatorPoolMappingDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE compute_pools (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			pool_type TEXT NOT NULL DEFAULT 'mixed',
			status TEXT NOT NULL DEFAULT 'active',
			max_active_tasks INTEGER,
			labels_json TEXT NOT NULL DEFAULT '{}',
			schedulable INTEGER NOT NULL DEFAULT 1,
			maintenance_enabled INTEGER NOT NULL DEFAULT 0,
			maintenance_starts_at TEXT,
			maintenance_ends_at TEXT,
			allowed_task_types_json TEXT NOT NULL DEFAULT '[]',
			default_queue_id TEXT,
			admission_rules_json TEXT NOT NULL DEFAULT '{}',
			resource_mapping_json TEXT NOT NULL DEFAULT '{}',
			created_by TEXT,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
		`CREATE TABLE compute_pool_nodes (
			pool_id TEXT NOT NULL,
			node_id TEXT NOT NULL UNIQUE,
			created_at INTEGER NOT NULL,
			PRIMARY KEY (pool_id, node_id)
		)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create service creator pool mapping table: %v", err)
		}
	}
	return sqlDB
}

func seedServiceCreatorPoolMapping(t *testing.T, sqlDB *sql.DB, poolID, mappingJSON string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, status, resource_mapping_json, created_at, updated_at) VALUES (?, ?, 'active', ?, 1000, 1000)`, poolID, poolID, mappingJSON); err != nil {
		t.Fatalf("seed service creator pool mapping: %v", err)
	}
}

func TestServiceCreateTemplateFromRecordUsesTemplateResponseMapping(t *testing.T) {
	template := ServiceCreateTemplateFromRecord(ServiceTemplateRecord{
		ID:                   "tpl_openwebui",
		Type:                 "openwebui",
		DefaultImage:         "ghcr.io/open-webui/open-webui:main",
		DefaultValuesJSON:    `{"name":"openwebui-01","port":30080}`,
		ParametersSchemaJSON: `[]`,
		HealthcheckJSON:      `{"type":"http","path":"/health"}`,
		Enabled:              true,
	})

	if template.ID != "tpl_openwebui" || template.Type != "openwebui" {
		t.Fatalf("unexpected template identity: %+v", template)
	}
	if template.DefaultValues["name"] != "openwebui-01" {
		t.Fatalf("unexpected default values: %+v", template.DefaultValues)
	}
	if template.Healthcheck["path"] != "/health" {
		t.Fatalf("unexpected healthcheck: %+v", template.Healthcheck)
	}
}

func TestNewServiceCreatorUsesDefaultDBTemplateLoader(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	createServiceTemplateTable(t, sqlDB)
	if _, err := sqlDB.Exec(`INSERT INTO service_templates (id, name, type, version, description, default_image, device_requirements_json, parameters_schema_json, default_values_json, healthcheck_json, enabled, created_at, updated_at) VALUES ('tpl_db', 'DB Template', 'ollama', '1.0', 'db', 'ollama:latest', '{}', '[]', '{"port":11434}', '{"path":"/health"}', 1, 1000, 1000)`); err != nil {
		t.Fatalf("seed service template: %v", err)
	}

	creator := NewServiceCreator(ServiceCreatorConfig{DB: sqlDB})
	template, err := creator.loadTemplate(context.Background(), "tpl_db")
	if err != nil {
		t.Fatalf("load template from default db: %v", err)
	}
	if template.ID != "tpl_db" || template.Type != "ollama" || template.DefaultImage != "ollama:latest" {
		t.Fatalf("unexpected template: %+v", template)
	}
	if template.Healthcheck["path"] != "/health" {
		t.Fatalf("unexpected healthcheck mapping: %+v", template.Healthcheck)
	}
}

func TestNewServiceCreatorUsesDefaultDBDeploymentWriter(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	creator := NewServiceCreator(ServiceCreatorConfig{DB: sqlDB})

	err := creator.createDeployment(context.Background(), CreateServiceDeploymentRequest{
		ServiceID:      "svc_db",
		TaskID:         "task_db",
		LogID:          "log_db",
		Name:           "ollama-db",
		TemplateID:     "tpl_db",
		TemplateType:   "ollama",
		NodeID:         "node_db",
		SchedulingMode: "node",
		Image:          "ollama:latest",
		Version:        "1.0",
		Ports:          []map[string]any{{"container": float64(11434), "host": float64(31134)}},
		Volumes:        []map[string]any{},
		Env:            map[string]any{},
		Parameters:     map[string]any{"name": "ollama-db"},
		AccessURL:      "http://10.0.0.8:31134",
		Namespace:      "workstation-system",
		WorkloadKind:   "Deployment",
		WorkloadName:   "ollama-db",
		ServiceName:    "ollama-db-svc",
		CreatedBy:      "usr_admin",
		RequestJSON:    `{"template_id":"tpl_db"}`,
		NowMillis:      3000,
	})
	if err != nil {
		t.Fatalf("create deployment via default db writer: %v", err)
	}

	var serviceStatus string
	if err := sqlDB.QueryRow(`SELECT status FROM service_instances WHERE id='svc_db'`).Scan(&serviceStatus); err != nil {
		t.Fatalf("query service instance: %v", err)
	}
	if serviceStatus != "deploying" {
		t.Fatalf("unexpected persisted service status: %q", serviceStatus)
	}

	var taskStatus string
	if err := sqlDB.QueryRow(`SELECT status FROM deploy_tasks WHERE id='task_db'`).Scan(&taskStatus); err != nil {
		t.Fatalf("query deploy task: %v", err)
	}
	if taskStatus != "running" {
		t.Fatalf("unexpected persisted task status: %q", taskStatus)
	}
}

func createServiceTemplateTable(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	if _, err := sqlDB.Exec(`CREATE TABLE service_templates (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  version TEXT NOT NULL,
  description TEXT,
  default_image TEXT NOT NULL,
  device_requirements_json TEXT NOT NULL DEFAULT '{}',
  parameters_schema_json TEXT NOT NULL DEFAULT '[]',
  default_values_json TEXT NOT NULL DEFAULT '{}',
  healthcheck_json TEXT,
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create service templates table: %v", err)
	}
}
