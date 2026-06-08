package observability

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"workstation-cfn/internal/server/iam"

	_ "modernc.org/sqlite"
)

func TestHandleDashboardOverviewBuildsOperationalSummary(t *testing.T) {
	sqlDB := newDashboardOverviewTestDB(t)
	stmts := []string{
		`INSERT INTO nodes (id, name, status, last_heartbeat_at, created_at) VALUES ('node_1', 'worker-1', 'online', 2000, 1000)`,
		`INSERT INTO nodes (id, name, status, last_heartbeat_at, created_at) VALUES ('node_2', 'worker-2', 'high_load', 3000, 1100)`,
		`INSERT INTO service_instances (id, name, status, health_status, last_error, deleted_at, created_at) VALUES ('svc_1', 'ollama', 'running', 'passing', NULL, NULL, 1000)`,
		`INSERT INTO service_instances (id, name, status, health_status, last_error, deleted_at, created_at) VALUES ('svc_2', 'embed', 'abnormal', 'failing', 'probe failed', NULL, 1100)`,
		`INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, error_code, error_message, created_at, started_at, finished_at) VALUES ('task_ok', 'deploy', 'service', 'svc_1', 'succeeded', 100, 'done', NULL, NULL, 1500, 1500, 1600)`,
		`INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, error_code, error_message, created_at, started_at, finished_at) VALUES ('task_failed', 'restart', 'service', 'svc_2', 'failed', 40, 'restarting', 'ERR_RESTART', 'restart failed', 2000, 2000, 2100)`,
		`INSERT INTO node_metrics (id, node_id, cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, collected_at, created_at) VALUES ('m1', 'node_1', 40, 1000, 500, 2000, 1500, 2000, 2000)`,
		`INSERT INTO node_metrics (id, node_id, cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, collected_at, created_at) VALUES ('m2', 'node_2', 80, 2000, 500, 1000, 500, 3000, 3000)`,
		`INSERT INTO accelerators (id, node_id, type, vendor, model, device_index, uuid, memory_total_bytes, driver_version, runtime_version, created_at, updated_at) VALUES ('gpu_1', 'node_1', 'nvidia_gpu', 'NVIDIA', 'RTX 4090', 0, 'GPU-1', 8192, '555.42', 'cuda-12.4', 1000, 1000)`,
		`INSERT INTO accelerators (id, node_id, type, vendor, model, device_index, uuid, memory_total_bytes, driver_version, runtime_version, created_at, updated_at) VALUES ('npu_1', 'node_2', 'ascend_npu', 'Huawei', 'Ascend', 0, 'NPU-1', 16384, '1.0', 'cann-8', 1000, 1000)`,
		`INSERT INTO accelerator_metrics (id, accelerator_id, node_id, utilization_percent, memory_used_bytes, temperature_celsius, power_watts, power_limit_watts, collected_at, created_at) VALUES ('gpu_1_metric', 'gpu_1', 'node_1', 68, 4096, 89, 410, 450, 2000, 2000)`,
		`INSERT INTO accelerator_metrics (id, accelerator_id, node_id, utilization_percent, memory_used_bytes, temperature_celsius, power_watts, power_limit_watts, collected_at, created_at) VALUES ('npu_1_metric', 'npu_1', 'node_2', 55, 2048, 65, 180, 250, 2000, 2000)`,
		`INSERT INTO node_hardware_topology_snapshots (id, node_id, status, summary_json, raw_json, collector_version, collected_at, created_at) VALUES ('topo_1', 'node_2', 'failed', '{"warnings":["lspci failed"]}', '{}', '0.1.0', 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed dashboard source: %v", err)
		}
	}

	handler := Handlers{
		DB: sqlDB,
		K3sStatus: func(r *http.Request) map[string]any {
			return map[string]any{"status": "ready"}
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/overview", nil)
	res := httptest.NewRecorder()
	handler.HandleDashboardOverview(res, req, iam.AuthUser{})

	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}

	var envelope struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	controlPlane := envelope.Data["control_plane"].(map[string]any)
	if controlPlane["status"] != "healthy" || controlPlane["k3s_status"] != "ready" || strings.TrimSpace(controlPlane["last_refreshed_at"].(string)) == "" {
		t.Fatalf("unexpected control plane payload: %+v", controlPlane)
	}

	nodeHealth := envelope.Data["node_health"].(map[string]any)
	if nodeHealth["total"].(float64) != 2 || nodeHealth["online"].(float64) != 1 || nodeHealth["high_load"].(float64) != 1 {
		t.Fatalf("unexpected node health: %+v", nodeHealth)
	}

	serviceHealth := envelope.Data["service_health"].(map[string]any)
	if serviceHealth["total"].(float64) != 2 || serviceHealth["running"].(float64) != 1 || serviceHealth["abnormal"].(float64) != 1 {
		t.Fatalf("unexpected service health: %+v", serviceHealth)
	}

	resourceSummary := envelope.Data["resource_summary"].(map[string]any)
	if resourceSummary["avg_cpu_usage"].(float64) != 60 || resourceSummary["avg_memory_usage"].(float64) != 37.5 || resourceSummary["avg_disk_usage"].(float64) != 62.5 {
		t.Fatalf("unexpected resource summary: %+v", resourceSummary)
	}

	acceleratorSummary := envelope.Data["accelerator_summary"].(map[string]any)
	if acceleratorSummary["gpu_total"].(float64) != 1 || acceleratorSummary["gpu_available"].(float64) != 1 || acceleratorSummary["npu_total"].(float64) != 1 {
		t.Fatalf("unexpected accelerator totals: %+v", acceleratorSummary)
	}
	if acceleratorSummary["avg_gpu_utilization"].(float64) != 68 || acceleratorSummary["avg_gpu_memory_utilization"].(float64) != 50 || acceleratorSummary["max_temperature_celsius"].(float64) != 89 {
		t.Fatalf("unexpected accelerator utilization summary: %+v", acceleratorSummary)
	}
	if acceleratorSummary["thermal_status"] != "critical" || acceleratorSummary["power_status"] != "warning" || acceleratorSummary["hardware_topology_status"] != "failed" {
		t.Fatalf("expected hardware warning summary, got %+v", acceleratorSummary)
	}
	if acceleratorSummary["warning_count"].(float64) < 3 {
		t.Fatalf("expected warning count in accelerator summary: %+v", acceleratorSummary)
	}

	recentTasks := envelope.Data["recent_tasks"].([]any)
	if len(recentTasks) != 2 {
		t.Fatalf("unexpected recent tasks: %+v", recentTasks)
	}
	firstTask := recentTasks[0].(map[string]any)
	if firstTask["id"] != "task_failed" || firstTask["type"] != "restart" || firstTask["action"] != "restart" {
		t.Fatalf("unexpected recent task payload: %+v", firstTask)
	}
	if _, ok := firstTask["target_id"].(string); !ok {
		t.Fatalf("expected target_id string, got %+v", firstTask["target_id"])
	}

	incidents := envelope.Data["incidents"].([]any)
	if len(incidents) == 0 {
		t.Fatalf("expected incidents in dashboard payload: %+v", envelope.Data)
	}
	encodedIncidents, err := json.Marshal(incidents)
	if err != nil {
		t.Fatalf("encode incidents: %v", err)
	}
	if !strings.Contains(string(encodedIncidents), "硬件资源风险") {
		t.Fatalf("expected hardware warning incident, got %+v", incidents)
	}
}

func newDashboardOverviewTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE nodes (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  status TEXT NOT NULL,
  last_heartbeat_at INTEGER,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE service_instances (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  status TEXT NOT NULL,
  health_status TEXT NOT NULL,
  last_error TEXT,
  deleted_at INTEGER,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE deploy_tasks (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  target_type TEXT NOT NULL,
  target_id TEXT,
  status TEXT NOT NULL,
  progress_percent INTEGER NOT NULL,
  current_step TEXT,
  error_code TEXT,
  error_message TEXT,
  created_at INTEGER NOT NULL,
  started_at INTEGER,
  finished_at INTEGER
)`,
		`CREATE TABLE node_metrics (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  cpu_usage_percent REAL,
  memory_total_bytes REAL,
  memory_used_bytes REAL,
  disk_total_bytes REAL,
  disk_used_bytes REAL,
  collected_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE accelerators (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  type TEXT NOT NULL,
  vendor TEXT,
  model TEXT,
  device_index INTEGER,
  uuid TEXT,
  memory_total_bytes INTEGER,
  pci_bus_id TEXT,
  numa_node INTEGER,
  vbios_version TEXT,
  compute_mode TEXT,
  mig_mode TEXT,
  topology_json TEXT NOT NULL DEFAULT '{}',
  driver_version TEXT,
  runtime_version TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`,
		`CREATE TABLE accelerator_metrics (
  id TEXT PRIMARY KEY,
  accelerator_id TEXT NOT NULL,
  node_id TEXT NOT NULL,
  utilization_percent REAL,
  memory_used_bytes INTEGER,
  temperature_celsius REAL,
  power_watts REAL,
  fan_speed_percent REAL,
  power_limit_watts REAL,
  energy_joules REAL,
  collected_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE node_hardware_topology_snapshots (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL,
  summary_json TEXT NOT NULL DEFAULT '{}',
  raw_json TEXT NOT NULL DEFAULT '{}',
  collector_version TEXT,
  collected_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create dashboard table: %v", err)
		}
	}
	return sqlDB
}
