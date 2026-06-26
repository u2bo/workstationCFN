package compute

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestNormalizeTaskRequestUsesDefaultQueueAndQueueBoundPool(t *testing.T) {
	sqlDB := newTaskRequestTestDB(t)
	seedTaskRequestQueue(t, sqlDB, "queue_default", "Default", "active", "pool_1", true)
	seedTaskRequestPool(t, sqlDB, "pool_1", "active")

	normalized, err := NormalizeTaskRequest(context.Background(), sqlDB, TaskRequest{})
	if err != nil {
		t.Fatalf("normalize task request: %v", err)
	}
	if normalized.QueueID != "queue_default" || normalized.PoolID != "pool_1" || normalized.SchedulingMode != "pool" || normalized.NodeID != "" {
		t.Fatalf("unexpected normalized request: %+v", normalized)
	}
}

func TestNormalizeTaskRequestRejectsNodeOutsideQueuePool(t *testing.T) {
	sqlDB := newTaskRequestTestDB(t)
	seedTaskRequestQueue(t, sqlDB, "queue_pool_1", "Queue", "active", "pool_1", false)
	seedTaskRequestPool(t, sqlDB, "pool_1", "active")
	seedTaskRequestPool(t, sqlDB, "pool_2", "active")
	seedTaskRequestPoolNode(t, sqlDB, "pool_2", "node_2")

	_, err := NormalizeTaskRequest(context.Background(), sqlDB, TaskRequest{
		QueueID:        "queue_pool_1",
		NodeID:         "node_2",
		SchedulingMode: "node",
	})
	assertTaskRequestValidationError(t, err, "QUEUE_POOL_CONFLICT", "selected node is outside the queue compute pool")
}

func TestNormalizeTaskRequestRejectsInactivePoolScheduling(t *testing.T) {
	sqlDB := newTaskRequestTestDB(t)
	seedTaskRequestQueue(t, sqlDB, "queue_default", "Default", "active", "", true)
	seedTaskRequestPool(t, sqlDB, "pool_disabled", "maintenance")

	_, err := NormalizeTaskRequest(context.Background(), sqlDB, TaskRequest{
		QueueID:        "queue_default",
		PoolID:         "pool_disabled",
		SchedulingMode: "pool",
	})
	assertTaskRequestValidationError(t, err, "POOL_NOT_ACTIVE", "compute pool is not active")
}

func TestPrepareTaskRequestRequiresTemplateIDAndMergesDefaults(t *testing.T) {
	sqlDB := newTaskRequestTestDB(t)
	seedTaskRequestTemplate(t, sqlDB, "tmpl_1", `{"batch_size":32,"model_name":"default-model"}`, `{"device_type":"gpu","gpu_count":1,"memory_gb":8}`)

	if _, _, _, err := PrepareTaskRequest(sqlDB, TaskRequest{}); err == nil {
		t.Fatalf("expected missing template id error")
	} else {
		assertTaskRequestValidationError(t, err, "VALIDATION_ERROR", "template_id is required")
	}

	template, params, resource, err := PrepareTaskRequest(sqlDB, TaskRequest{
		TemplateID:      "tmpl_1",
		Parameters:      map[string]any{"batch_size": 64, "input_source": "/data/input.jsonl"},
		ResourceRequest: map[string]any{"memory_gb": 16},
	})
	if err != nil {
		t.Fatalf("prepare task request: %v", err)
	}
	if template.ID != "tmpl_1" {
		t.Fatalf("unexpected template: %+v", template)
	}
	if params["batch_size"] != 64 || params["model_name"] != "default-model" || params["input_source"] != "/data/input.jsonl" {
		t.Fatalf("unexpected merged params: %+v", params)
	}
	if resource["device_type"] != "gpu" || resource["gpu_count"] != float64(1) || resource["memory_gb"] != 16 {
		t.Fatalf("unexpected merged resources: %+v", resource)
	}
}

func TestPrepareTaskRequestAppliesPoolGPUResourceMapping(t *testing.T) {
	sqlDB := newTaskRequestTestDB(t)
	seedTaskRequestPoolWithMapping(t, sqlDB, "pool_amd", "active", `{"gpu_runtime_resource_name":"amd.com/gpu"}`)
	seedTaskRequestTemplate(t, sqlDB, "tmpl_amd", `{}`, `{"device_type":"gpu","gpu_count":1}`)

	_, _, resource, err := PrepareTaskRequest(sqlDB, TaskRequest{
		TemplateID:      "tmpl_amd",
		PoolID:          "pool_amd",
		SchedulingMode:  "pool",
		ResourceRequest: map[string]any{"memory_gb": 8},
	})
	if err != nil {
		t.Fatalf("prepare task request: %v", err)
	}
	if resource["gpu_runtime_resource_name"] != "amd.com/gpu" {
		t.Fatalf("expected AMD GPU resource mapping, got %+v", resource)
	}
}

func TestPrepareTaskRequestKeepsExplicitGPUResourceNameOverPoolMapping(t *testing.T) {
	sqlDB := newTaskRequestTestDB(t)
	seedTaskRequestPoolWithMapping(t, sqlDB, "pool_amd", "active", `{"gpu_runtime_resource_name":"amd.com/gpu"}`)
	seedTaskRequestTemplate(t, sqlDB, "tmpl_amd", `{}`, `{"device_type":"gpu","gpu_count":1}`)

	_, _, resource, err := PrepareTaskRequest(sqlDB, TaskRequest{
		TemplateID:     "tmpl_amd",
		PoolID:         "pool_amd",
		SchedulingMode: "pool",
		ResourceRequest: map[string]any{
			"gpu_runtime_resource_name": "custom.example/gpu",
		},
	})
	if err != nil {
		t.Fatalf("prepare task request: %v", err)
	}
	if resource["gpu_runtime_resource_name"] != "custom.example/gpu" {
		t.Fatalf("explicit GPU resource should win, got %+v", resource)
	}
}

func assertTaskRequestValidationError(t *testing.T, err error, code, message string) {
	t.Helper()
	var validationErr RequestValidationError
	if err == nil {
		t.Fatalf("expected error code=%q message=%q", code, message)
	}
	if !AsRequestValidationError(err, &validationErr) {
		t.Fatalf("expected RequestValidationError, got %#v", err)
	}
	if validationErr.Code != code || validationErr.Message != message {
		t.Fatalf("unexpected validation error: %+v want code=%q message=%q", validationErr, code, message)
	}
}

func newTaskRequestTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE compute_queues (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			priority INTEGER NOT NULL DEFAULT 50,
			max_active_tasks INTEGER NOT NULL DEFAULT 0,
			compute_pool_id TEXT,
			is_default INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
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
		`CREATE TABLE compute_task_templates (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			version TEXT NOT NULL,
			description TEXT,
			default_image TEXT NOT NULL,
			parameters_schema_json TEXT NOT NULL DEFAULT '[]',
			default_values_json TEXT NOT NULL DEFAULT '{}',
			resource_requirements_json TEXT NOT NULL DEFAULT '{}',
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create task request test table: %v", err)
		}
	}
	return sqlDB
}

func seedTaskRequestQueue(t *testing.T, sqlDB *sql.DB, id, name, status, poolID string, isDefault bool) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_queues (id, name, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES (?, ?, ?, 50, 0, ?, ?, 1000, 1000)`,
		id, name, status, sqlNullableString(poolID), boolToInt(isDefault)); err != nil {
		t.Fatalf("seed task request queue: %v", err)
	}
}

func seedTaskRequestPool(t *testing.T, sqlDB *sql.DB, id, status string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, status, created_at, updated_at) VALUES (?, ?, ?, 1000, 1000)`, id, id, status); err != nil {
		t.Fatalf("seed task request pool: %v", err)
	}
}

func seedTaskRequestPoolWithMapping(t *testing.T, sqlDB *sql.DB, id, status, resourceMappingJSON string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, status, resource_mapping_json, created_at, updated_at) VALUES (?, ?, ?, ?, 1000, 1000)`, id, id, status, resourceMappingJSON); err != nil {
		t.Fatalf("seed task request pool with mapping: %v", err)
	}
}

func seedTaskRequestPoolNode(t *testing.T, sqlDB *sql.DB, poolID, nodeID string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_pool_nodes (pool_id, node_id, created_at) VALUES (?, ?, 1000)`, poolID, nodeID); err != nil {
		t.Fatalf("seed task request pool node: %v", err)
	}
}

func seedTaskRequestTemplate(t *testing.T, sqlDB *sql.DB, id, defaultValuesJSON, resourceRequirementsJSON string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_task_templates (id, name, type, version, default_image, default_values_json, resource_requirements_json, enabled, created_at, updated_at) VALUES (?, 'template', 'embedding_batch', '1.0.0', 'image', ?, ?, 1, 1000, 1000)`,
		id, defaultValuesJSON, resourceRequirementsJSON); err != nil {
		t.Fatalf("seed task request template: %v", err)
	}
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
