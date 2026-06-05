package services

import (
	"strings"
	"testing"
)

func TestListServiceEventsReturnsRecentEvents(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	stmts := []string{
		`INSERT INTO service_events (id, service_id, node_id, severity, reason, message, source, occurred_at, created_at) VALUES ('evt_old', 'svc_1', 'node_1', 'warning', 'OLD', 'old event', 'health', 1000, 1000)`,
		`INSERT INTO service_events (id, service_id, node_id, severity, reason, message, source, occurred_at, created_at) VALUES ('evt_new', 'svc_1', NULL, 'error', 'NEW', 'new event', 'runtime', 2000, 2000)`,
		`INSERT INTO service_events (id, service_id, node_id, severity, reason, message, source, occurred_at, created_at) VALUES ('evt_other', 'svc_2', 'node_2', 'error', 'OTHER', 'other event', 'health', 3000, 3000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed event: %v", err)
		}
	}

	got, err := ListServiceEvents(sqlDB, "svc_1", 10)
	if err != nil {
		t.Fatalf("list service events: %v", err)
	}

	if len(got) != 2 || got[0].ID != "evt_new" || got[1].ID != "evt_old" {
		t.Fatalf("unexpected service events: %+v", got)
	}
	if got[0].NodeID != "" || got[0].Severity != "error" || got[0].Reason != "NEW" || got[0].Message != "new event" || got[0].Source != "runtime" || got[0].OccurredAt != 2000 {
		t.Fatalf("unexpected latest event fields: %+v", got[0])
	}
}

func TestListServiceLogsReturnsTailInChronologicalOrder(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	stmts := []string{
		`INSERT INTO service_logs (id, service_id, source, message, created_at) VALUES ('log_1', 'svc_1', 'task', 'created', 1000)`,
		`INSERT INTO service_logs (id, service_id, source, message, created_at) VALUES ('log_2', 'svc_1', 'runtime', 'pulling', 2000)`,
		`INSERT INTO service_logs (id, service_id, source, message, created_at) VALUES ('log_3', 'svc_1', 'health', 'passing', 3000)`,
		`INSERT INTO service_logs (id, service_id, source, message, created_at) VALUES ('log_other', 'svc_2', 'task', 'other', 4000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed log: %v", err)
		}
	}

	got, err := ListServiceLogs(sqlDB, "svc_1", 2)
	if err != nil {
		t.Fatalf("list service logs: %v", err)
	}

	if len(got) != 2 || got[0].Message != "pulling" || got[1].Message != "passing" {
		t.Fatalf("unexpected service logs: %+v", got)
	}
	if got[0].Source != "runtime" || got[0].CreatedAt != 2000 || got[1].Source != "health" || got[1].CreatedAt != 3000 {
		t.Fatalf("unexpected service log fields: %+v", got)
	}
}

func TestLatestServiceRuntimeSnapshotParsesOptionalMetricsAndRuntimeJSON(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	stmts := []string{
		`INSERT INTO service_runtime_status (id, service_id, pod_name, phase, ready, restart_count, cpu_usage_percent, memory_used_bytes, accelerator_usage_json, checked_at, created_at) VALUES ('rt_old', 'svc_1', 'old-pod', 'Pending', 0, 1, NULL, NULL, '{}', 1000, 1000)`,
		`INSERT INTO service_runtime_status (id, service_id, pod_name, phase, ready, restart_count, cpu_usage_percent, memory_used_bytes, accelerator_usage_json, checked_at, created_at) VALUES ('rt_new', 'svc_1', 'new-pod', 'Running', 1, 2, 12.5, 2048, '{"accelerator_usage_percent":66,"reason":"Ready","message":"serving"}', 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed runtime: %v", err)
		}
	}

	got, ok, err := LatestServiceRuntimeSnapshot(sqlDB, "svc_1")
	if err != nil {
		t.Fatalf("latest service runtime snapshot: %v", err)
	}
	if !ok {
		t.Fatal("expected latest runtime snapshot")
	}

	if got.PodName != "new-pod" || got.Phase != "Running" || !got.Ready || got.RestartCount != 2 || got.CheckedAt != 2000 {
		t.Fatalf("unexpected runtime identity: %+v", got)
	}
	if got.CPUUsagePercent == nil || *got.CPUUsagePercent != 12.5 || got.MemoryUsedBytes == nil || *got.MemoryUsedBytes != 2048 {
		t.Fatalf("unexpected runtime metrics: %+v", got)
	}
	if got.AcceleratorUsage["reason"] != "Ready" || got.AcceleratorUsage["message"] != "serving" {
		t.Fatalf("unexpected runtime json: %+v", got.AcceleratorUsage)
	}
}

func TestServiceServerListsReturnTemplatesInstancesAndDeployTasks(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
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
	stmts := []string{
		`INSERT INTO service_templates (id, name, type, version, description, default_image, device_requirements_json, parameters_schema_json, default_values_json, healthcheck_json, enabled, created_at, updated_at) VALUES ('tmpl_1', 'Ollama', 'ollama', '1.0', 'llm', 'ollama:latest', '{}', '[]', '{"port":11434}', '{"path":"/"}', 1, 1000, 1000)`,
		`INSERT INTO service_templates (id, name, type, version, description, default_image, device_requirements_json, parameters_schema_json, default_values_json, healthcheck_json, enabled, created_at, updated_at) VALUES ('tmpl_disabled', 'Disabled', 'disabled', '1.0', NULL, 'disabled:latest', '{}', '[]', '{}', NULL, 0, 1000, 1000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, version, ports_json, volumes_json, env_json, parameters_json, access_url, namespace, workload_kind, workload_name, service_name, health_status, last_error, created_by, created_at, updated_at) VALUES ('svc_1', 'svc', 'tmpl_1', 'ollama', 'node_1', 'node', 'running', 'running', 'image', 'v1', '[]', '[]', '{}', '{}', 'http://svc', 'ns', 'Deployment', 'svc', 'svc', 'passing', NULL, 'usr_1', 1000, 1000)`,
		`INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, request_json, result_json, error_code, error_message, created_by, created_at, started_at, finished_at) VALUES ('task_1', 'deploy', 'service', 'svc_1', 'failed', 90, 'health', '{}', '{}', 'ERR', 'failed', 'usr_1', 1000, 1100, 1200)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed server list source: %v", err)
		}
	}

	templates, err := ListServiceTemplates(sqlDB)
	if err != nil {
		t.Fatalf("list service templates: %v", err)
	}
	if len(templates) != 1 || templates[0].ID != "tmpl_1" || !templates[0].Enabled || templates[0].HealthcheckJSON == "" {
		t.Fatalf("unexpected templates: %+v", templates)
	}

	services, err := ListServiceInstances(sqlDB)
	if err != nil {
		t.Fatalf("list service instances: %v", err)
	}
	if len(services) != 1 || services[0].ID != "svc_1" || services[0].NodeID != "node_1" || services[0].AccessURL != "http://svc" {
		t.Fatalf("unexpected services: %+v", services)
	}

	tasks, err := ListDeployTasks(sqlDB, 10)
	if err != nil {
		t.Fatalf("list deploy tasks: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != "task_1" || tasks[0].StartedAt == nil || *tasks[0].StartedAt != 1100 || tasks[0].ErrorMessage != "failed" {
		t.Fatalf("unexpected deploy tasks: %+v", tasks)
	}
}

func TestListServiceIDsForNodeReturnsActiveServicesByCreatedAt(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	stmts := []string{
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_old', 'old', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'old', 'passing', 1000, 1000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_new', 'new', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'new', 'passing', 2000, 2000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_other', 'other', 'tmpl', 'ollama', 'node_2', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'other', 'passing', 3000, 3000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at, deleted_at) VALUES ('svc_deleted', 'deleted', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'deleted', 'passing', 4000, 4000, 5000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed service: %v", err)
		}
	}

	got, err := ListServiceIDsForNode(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("list service ids for node: %v", err)
	}
	if strings.Join(got, ",") != "svc_new,svc_old" {
		t.Fatalf("unexpected node service ids: %v", got)
	}
}

func TestListServiceIDsReturnsActiveServicesByCreatedAt(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	stmts := []string{
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_old', 'old', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'old', 'passing', 1000, 1000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_new', 'new', 'tmpl', 'embedding', 'node_2', 'node', 'abnormal', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'new', 'failing', 2000, 2000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at, deleted_at) VALUES ('svc_deleted', 'deleted', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'deleted', 'passing', 3000, 3000, 4000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed service: %v", err)
		}
	}

	got, err := ListServiceIDs(sqlDB)
	if err != nil {
		t.Fatalf("list service ids: %v", err)
	}
	if strings.Join(got, ",") != "svc_new,svc_old" {
		t.Fatalf("unexpected service ids: %v", got)
	}
}

func TestListServiceIDsForTemplateReturnsActiveServicesByCreatedAt(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	stmts := []string{
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_embedding_old', 'old', 'tmpl', 'embedding', 'node_1', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'old', 'passing', 1000, 1000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_embedding_new', 'new', 'tmpl', 'embedding', 'node_2', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'new', 'passing', 2000, 2000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_ollama', 'ollama', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'ollama', 'passing', 3000, 3000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed service: %v", err)
		}
	}

	got, err := ListServiceIDsForTemplate(sqlDB, "embedding")
	if err != nil {
		t.Fatalf("list service ids for template: %v", err)
	}
	if strings.Join(got, ",") != "svc_embedding_new,svc_embedding_old" {
		t.Fatalf("unexpected template service ids: %v", got)
	}
}

func TestCountActiveServicesForNodeIgnoresDeletedServices(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	stmts := []string{
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_active', 'active', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'active', 'passing', 1000, 1000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at, deleted_at) VALUES ('svc_deleted', 'deleted', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'deleted', 'passing', 2000, 2000, 3000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_other', 'other', 'tmpl', 'ollama', 'node_2', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'other', 'passing', 4000, 4000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed service: %v", err)
		}
	}

	got, err := CountActiveServicesForNode(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("count active services: %v", err)
	}
	if got != 1 {
		t.Fatalf("unexpected active service count: %d", got)
	}
}

func TestServiceStatusByIDReturnsCurrentStatus(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	if _, err := sqlDB.Exec(`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_1', 'svc', 'tmpl', 'ollama', 'node_1', 'node', 'deploying', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'svc', 'checking', 1000, 1000)`); err != nil {
		t.Fatalf("seed service: %v", err)
	}

	got, ok, err := ServiceStatusByID(sqlDB, "svc_1")
	if err != nil {
		t.Fatalf("service status by id: %v", err)
	}
	if !ok || got != "deploying" {
		t.Fatalf("unexpected service status ok=%v status=%q", ok, got)
	}
}

func TestHostPortInUseParsesPortsJSONAndIgnoresDeletedServices(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	stmts := []string{
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_active', 'active', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[{ "container": 11434, "host": 30080 }]', '[]', '{}', '{}', 'ns', 'Deployment', 'active', 'passing', 1000, 1000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at, deleted_at) VALUES ('svc_deleted', 'deleted', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[{"container":11434,"host":30081}]', '[]', '{}', '{}', 'ns', 'Deployment', 'deleted', 'passing', 2000, 2000, 3000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed service: %v", err)
		}
	}

	inUse, err := HostPortInUse(sqlDB, 30080)
	if err != nil {
		t.Fatalf("host port in use: %v", err)
	}
	if !inUse {
		t.Fatal("expected active service host port to be in use")
	}
	deletedOnly, err := HostPortInUse(sqlDB, 30081)
	if err != nil {
		t.Fatalf("deleted host port in use: %v", err)
	}
	if deletedOnly {
		t.Fatal("deleted service host port should not be in use")
	}
}
