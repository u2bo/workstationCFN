package main

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestResourceTopologyRequiresTopologyPermission(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)
	createManagedUserForTest(t, app, "topology-no-access", "Viewer123!", "viewer")
	if _, err := app.sqlDB.Exec(`DELETE FROM role_permissions WHERE role_id = 'role_viewer' AND permission_code = 'topology:view'`); err != nil {
		t.Fatalf("strip viewer topology permission: %v", err)
	}
	viewerToken := loginAccessToken(t, handler, "topology-no-access", "Viewer123!")

	res := request(t, handler, "/api/v1/resource-topology", http.MethodGet, viewerToken, nil)
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected forbidden without topology permission, got %d body=%s", res.Code, res.Body.String())
	}

	res = request(t, handler, "/api/v1/resource-topology", http.MethodGet, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected admin topology access, got %d body=%s", res.Code, res.Body.String())
	}
	if !contains(res.Body.String(), `"summary"`) {
		t.Fatalf("expected topology JSON response, got %s", res.Body.String())
	}
}

func TestResourceTopologyAggregatesPoolsNodesServicesTasksQueuesQuotasAndAlerts(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)

	now := contextNow(contextBackground())
	adminID := ""
	if err := app.sqlDB.QueryRow(`SELECT id FROM users WHERE username = 'admin'`).Scan(&adminID); err != nil {
		t.Fatalf("read admin id: %v", err)
	}
	if _, err := app.sqlDB.Exec(`
INSERT INTO node_metrics (
  id, node_id, cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, collected_at, created_at
) VALUES (
  'metric_topology_worker', ?, 42, 32000000000, 12000000000, 1000000000000, 300000000000, ?, ?
)`, registered.NodeID, now, now); err != nil {
		t.Fatalf("seed node metrics: %v", err)
	}
	if _, err := app.sqlDB.Exec(`
INSERT INTO service_instances (
  id, name, template_id, template_type, node_id, pool_id, scheduling_mode,
  status, desired_status, image, ports_json, volumes_json, env_json, parameters_json,
  access_url, namespace, workload_kind, workload_name, service_name, health_status, created_by, created_at, updated_at
) VALUES (
  'svc_topology_demo', 'topology-ollama', 'tpl_ollama', 'ollama', ?, 'cpool_default', 'pool',
  'running', 'running', 'm.daocloud.io/docker.io/ollama/ollama:latest', '[{"host":31434,"container":11434}]', '[]', '{}', '{}',
  'http://10.1.1.21:31434', 'workstation-system', 'Deployment', 'topology-ollama', 'topology-ollama-svc', 'passing', ?, ?, ?
)`, registered.NodeID, adminID, now, now); err != nil {
		t.Fatalf("seed service: %v", err)
	}
	if _, err := app.sqlDB.Exec(`
INSERT INTO compute_tasks (
  id, name, template_id, task_type, node_id, pool_id, scheduling_mode, queue_id,
  status, priority, image, command_json, env_json, parameters_json, resource_request_json,
  schedule_result_json, runner_type, progress_percent, created_by, created_at, updated_at, queued_at, scheduled_at, started_at
) VALUES (
  'ctask_topology_demo', 'topology-embedding', 'ctpl_embedding_batch', 'embedding_batch', ?, 'cpool_default', 'pool', 'cqueue_default',
  'running', 80, 'm.daocloud.io/docker.io/python:3.11-slim', '[]', '{}', '{}', '{"gpu_count":1}',
  '{"selected_node_id":"node"}', 'k3s_job', 50, ?, ?, ?, ?, ?, ?
)`, registered.NodeID, adminID, now, now, now, now, now); err != nil {
		t.Fatalf("seed compute task: %v", err)
	}
	if _, err := app.sqlDB.Exec(`
INSERT INTO compute_task_reservations (
  id, task_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at
) VALUES (
  'reservation_topology_demo', 'ctask_topology_demo', ?, 'active', 2000, 8589934592, 1, 0, 'scheduled', ?, ?, ?
)`, registered.NodeID, now, now, now); err != nil {
		t.Fatalf("seed reservation: %v", err)
	}
	if _, err := app.sqlDB.Exec(`
INSERT INTO compute_quota_policies (
  id, name, description, subject_type, subject_id, scope_type, pool_id,
  max_active_tasks, max_gpu_count, status, created_by, created_at, updated_at
) VALUES (
  'quota_topology_demo', 'topology quota', 'pool quota', 'user', ?, 'pool', 'cpool_default',
  2, 1, 'active', ?, ?, ?
)`, adminID, adminID, now, now); err != nil {
		t.Fatalf("seed quota: %v", err)
	}
	if _, err := app.sqlDB.Exec(`
INSERT INTO alerts (
  id, severity, category, source_type, source_id, source_name, title, message, status, dedupe_key,
  first_seen_at, last_seen_at, occurrence_count, payload_json, created_at, updated_at
) VALUES (
  'alert_topology_demo', 'warning', 'service', 'service', 'svc_topology_demo', 'topology-ollama',
  'Topology warning', 'service needs attention', 'open', 'topology-service-warning',
  ?, ?, 1, '{}', ?, ?
)`, now, now, now, now); err != nil {
		t.Fatalf("seed alert: %v", err)
	}

	var topology map[string]any
	getJSON(t, handler, "/api/v1/resource-topology", adminToken, &topology)
	for _, key := range []string{"summary", "pools", "nodes", "services", "tasks", "queues", "quota_policies", "reservations", "alerts", "edges"} {
		if _, ok := topology[key]; !ok {
			t.Fatalf("expected topology to include %s, got %+v", key, topology)
		}
	}
	if !contains(mustJSON(topology), "pool:cpool_default") ||
		!contains(mustJSON(topology), "node:"+registered.NodeID) ||
		!contains(mustJSON(topology), "service:svc_topology_demo") ||
		!contains(mustJSON(topology), "task:ctask_topology_demo") ||
		!contains(mustJSON(topology), "reservation:reservation_topology_demo") ||
		!contains(mustJSON(topology), "quota:quota_topology_demo") ||
		!contains(mustJSON(topology), "alert:alert_topology_demo") {
		t.Fatalf("expected stable topology object and edge ids, got %+v", topology)
	}
	summary := topology["summary"].(map[string]any)
	if summary["node_count"].(float64) < 2 || summary["service_count"].(float64) != 1 || summary["running_task_count"].(float64) != 1 || summary["reserved_gpu_count"].(float64) != 1 {
		t.Fatalf("unexpected topology summary: %+v", summary)
	}
}

