package services

import (
	"database/sql"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestCreateServiceDeploymentCreatesServiceTaskAndLog(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)

	err := CreateServiceDeployment(sqlDB, CreateServiceDeploymentRequest{
		ServiceID:      "svc_1",
		TaskID:         "task_1",
		LogID:          "log_1",
		Name:           "ollama-01",
		TemplateID:     "tmpl_ollama",
		TemplateType:   "ollama",
		NodeID:         "node_1",
		PoolID:         "cpool_default",
		SchedulingMode: "pool",
		Image:          "swr.example/ollama:0.1.0",
		Version:        "0.1.0",
		Ports:          []map[string]any{{"container": float64(11434), "host": float64(31134)}},
		Volumes:        []map[string]any{{"name": "models", "mount_path": "/models"}},
		Env:            map[string]any{"OLLAMA_HOST": "0.0.0.0"},
		Parameters:     map[string]any{"name": "ollama-01"},
		AccessURL:      "http://10.1.1.20:31134",
		Namespace:      "workstation-system",
		WorkloadKind:   "Deployment",
		WorkloadName:   "ollama-01-abc123",
		ServiceName:    "ollama-01-abc123-svc",
		CreatedBy:      "usr_admin",
		RequestJSON:    `{"template_id":"tmpl_ollama"}`,
		NowMillis:      3000,
	})
	if err != nil {
		t.Fatalf("create service deployment: %v", err)
	}

	var service struct {
		ID             string
		Status         string
		DesiredStatus  string
		HealthStatus   string
		PoolID         sql.NullString
		SchedulingMode string
		PortsJSON      string
		EnvJSON        string
		CreatedAt      int64
		UpdatedAt      int64
	}
	if err := sqlDB.QueryRow(`
SELECT id, status, desired_status, health_status, pool_id, scheduling_mode, ports_json, env_json, created_at, updated_at
FROM service_instances WHERE id='svc_1'`).Scan(
		&service.ID,
		&service.Status,
		&service.DesiredStatus,
		&service.HealthStatus,
		&service.PoolID,
		&service.SchedulingMode,
		&service.PortsJSON,
		&service.EnvJSON,
		&service.CreatedAt,
		&service.UpdatedAt,
	); err != nil {
		t.Fatalf("query service: %v", err)
	}
	if service.ID != "svc_1" || service.Status != "deploying" || service.DesiredStatus != "running" || service.HealthStatus != "checking" {
		t.Fatalf("unexpected service status fields: %+v", service)
	}
	if !service.PoolID.Valid || service.PoolID.String != "cpool_default" || service.SchedulingMode != "pool" {
		t.Fatalf("unexpected service scheduling fields: %+v", service)
	}
	if service.PortsJSON == "" || service.EnvJSON == "" || service.CreatedAt != 3000 || service.UpdatedAt != 3000 {
		t.Fatalf("unexpected service payload/timestamps: %+v", service)
	}

	var task struct {
		Type            string
		TargetType      string
		TargetID        string
		Status          string
		ProgressPercent int
		CurrentStep     string
		RequestJSON     string
		CreatedBy       string
		CreatedAt       int64
		StartedAt       int64
	}
	if err := sqlDB.QueryRow(`
SELECT type, target_type, target_id, status, progress_percent, current_step, request_json, created_by, created_at, started_at
FROM deploy_tasks WHERE id='task_1'`).Scan(
		&task.Type,
		&task.TargetType,
		&task.TargetID,
		&task.Status,
		&task.ProgressPercent,
		&task.CurrentStep,
		&task.RequestJSON,
		&task.CreatedBy,
		&task.CreatedAt,
		&task.StartedAt,
	); err != nil {
		t.Fatalf("query deploy task: %v", err)
	}
	if task.Type != "deploy" || task.TargetType != "service" || task.TargetID != "svc_1" || task.Status != "running" || task.ProgressPercent != 40 {
		t.Fatalf("unexpected task state: %+v", task)
	}
	if task.CurrentStep != "submitting to k3s" || task.RequestJSON != `{"template_id":"tmpl_ollama"}` || task.CreatedBy != "usr_admin" || task.CreatedAt != 3000 || task.StartedAt != 3000 {
		t.Fatalf("unexpected task details: %+v", task)
	}

	var log struct {
		ServiceID string
		Source    string
		Message   string
		CreatedAt int64
	}
	if err := sqlDB.QueryRow(`SELECT service_id, source, message, created_at FROM service_logs WHERE id='log_1'`).Scan(
		&log.ServiceID,
		&log.Source,
		&log.Message,
		&log.CreatedAt,
	); err != nil {
		t.Fatalf("query service log: %v", err)
	}
	if log.ServiceID != "svc_1" || log.Source != "task" || log.Message != "deployment task created" || log.CreatedAt != 3000 {
		t.Fatalf("unexpected log: %+v", log)
	}
}

func TestCreateServiceDeploymentRejectsRequiredFields(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	required := CreateServiceDeploymentRequest{
		ServiceID:      "svc_1",
		TaskID:         "task_1",
		LogID:          "log_1",
		Name:           "svc",
		TemplateID:     "tmpl",
		TemplateType:   "ollama",
		NodeID:         "node_1",
		SchedulingMode: "node",
		Image:          "image",
		Namespace:      "workstation-system",
		WorkloadKind:   "Deployment",
		WorkloadName:   "workload",
		ServiceName:    "workload-svc",
		CreatedBy:      "usr_admin",
		RequestJSON:    `{}`,
		NowMillis:      3000,
	}
	for name, req := range map[string]CreateServiceDeploymentRequest{
		"service id": {TaskID: required.TaskID, LogID: required.LogID, Name: required.Name, TemplateID: required.TemplateID, TemplateType: required.TemplateType, NodeID: required.NodeID, SchedulingMode: required.SchedulingMode, Image: required.Image, Namespace: required.Namespace, WorkloadKind: required.WorkloadKind, WorkloadName: required.WorkloadName, ServiceName: required.ServiceName, CreatedBy: required.CreatedBy, RequestJSON: required.RequestJSON, NowMillis: required.NowMillis},
		"task id":    {ServiceID: required.ServiceID, LogID: required.LogID, Name: required.Name, TemplateID: required.TemplateID, TemplateType: required.TemplateType, NodeID: required.NodeID, SchedulingMode: required.SchedulingMode, Image: required.Image, Namespace: required.Namespace, WorkloadKind: required.WorkloadKind, WorkloadName: required.WorkloadName, ServiceName: required.ServiceName, CreatedBy: required.CreatedBy, RequestJSON: required.RequestJSON, NowMillis: required.NowMillis},
		"now":        {ServiceID: required.ServiceID, TaskID: required.TaskID, LogID: required.LogID, Name: required.Name, TemplateID: required.TemplateID, TemplateType: required.TemplateType, NodeID: required.NodeID, SchedulingMode: required.SchedulingMode, Image: required.Image, Namespace: required.Namespace, WorkloadKind: required.WorkloadKind, WorkloadName: required.WorkloadName, ServiceName: required.ServiceName, CreatedBy: required.CreatedBy, RequestJSON: required.RequestJSON},
	} {
		if err := CreateServiceDeployment(sqlDB, req); err == nil {
			t.Fatalf("expected %s to be required", name)
		}
	}
}

func TestFinishServiceDeploymentSucceededUpdatesServiceTaskAndLog(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := FinishServiceDeploymentSucceeded(sqlDB, FinishServiceDeploymentRequest{
		ServiceID:  "svc_1",
		TaskID:     "task_1",
		LogID:      "log_success",
		ResultJSON: `{"ok":true}`,
		NowMillis:  4000,
	})
	if err != nil {
		t.Fatalf("finish deployment succeeded: %v", err)
	}

	assertServiceDeploymentState(t, sqlDB, "running", "passing", "", 4000)
	assertDeployTaskState(t, sqlDB, "succeeded", 100, "deployment complete", `{"ok":true}`, "", "", 4000)
	assertServiceLog(t, sqlDB, "log_success", "deployment complete", 4000)
}

func TestFinishServiceDeploymentProgressingKeepsServiceDeploying(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := FinishServiceDeploymentProgressing(sqlDB, FinishServiceDeploymentRequest{
		ServiceID:  "svc_1",
		TaskID:     "task_1",
		LogID:      "log_progress",
		Message:    "image pull in progress",
		ResultJSON: `{"ok":false}`,
		NowMillis:  5000,
	})
	if err != nil {
		t.Fatalf("finish deployment progressing: %v", err)
	}

	assertServiceDeploymentState(t, sqlDB, "deploying", "checking", "", 5000)
	assertDeployTaskState(t, sqlDB, "running", 70, "image pull in progress", `{"ok":false}`, "", "", 0)
	assertServiceLog(t, sqlDB, "log_progress", "deployment still in progress: image pull in progress", 5000)
}

func TestFinishServiceDeploymentFailedMarksServiceAbnormal(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := FinishServiceDeploymentFailed(sqlDB, FinishServiceDeploymentRequest{
		ServiceID:  "svc_1",
		TaskID:     "task_1",
		LogID:      "log_failed",
		Code:       "KUBE_APPLY_FAILED",
		Message:    "apply failed",
		ResultJSON: `{"ok":false}`,
		NowMillis:  6000,
	})
	if err != nil {
		t.Fatalf("finish deployment failed: %v", err)
	}

	assertServiceDeploymentState(t, sqlDB, "abnormal", "failing", "apply failed", 6000)
	assertDeployTaskState(t, sqlDB, "failed", 100, "deployment failed", `{"ok":false}`, "KUBE_APPLY_FAILED", "apply failed", 6000)
	assertServiceLog(t, sqlDB, "log_failed", "deployment failed: apply failed", 6000)
}

func TestCreateServiceActionTaskRecordsRunningTask(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := CreateServiceActionTask(sqlDB, ServiceActionTaskRequest{
		TaskID:    "task_restart",
		ServiceID: "svc_1",
		Action:    "restart",
		CreatedBy: "usr_admin",
		NowMillis: 7000,
	})
	if err != nil {
		t.Fatalf("create service action task: %v", err)
	}

	assertDeployTaskByID(t, sqlDB, "task_restart", "restart", "running", 40, "running restart", "", "", "", 0)
}

func TestFinishServiceActionDeleteRecordsDeletedEvenWhenCleanupWarns(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := CreateServiceActionTask(sqlDB, ServiceActionTaskRequest{
		TaskID:    "task_delete",
		ServiceID: "svc_1",
		Action:    "delete",
		CreatedBy: "usr_admin",
		NowMillis: 7000,
	})
	if err != nil {
		t.Fatalf("create delete task: %v", err)
	}
	err = FinishServiceActionDelete(sqlDB, FinishServiceActionRequest{
		ServiceID:  "svc_1",
		TaskID:     "task_delete",
		LogID:      "log_delete",
		ResultJSON: `{"ok":false}`,
		Message:    "cleanup timeout",
		NowMillis:  8000,
	})
	if err != nil {
		t.Fatalf("finish delete action: %v", err)
	}

	assertServiceActionState(t, sqlDB, "deleted", "deleted", "not_configured", "cleanup timeout", 8000, 8000)
	assertDeployTaskByID(t, sqlDB, "task_delete", "delete", "succeeded", 100, "delete recorded after cleanup warning", `{"ok":false}`, "", "", 8000)
	assertServiceLog(t, sqlDB, "log_delete", "delete recorded; cleanup warning: cleanup timeout", 8000)
}

func TestFinishServiceActionSuccessUpdatesStartAndStopStates(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := CreateServiceActionTask(sqlDB, ServiceActionTaskRequest{
		TaskID:    "task_stop",
		ServiceID: "svc_1",
		Action:    "stop",
		CreatedBy: "usr_admin",
		NowMillis: 7000,
	})
	if err != nil {
		t.Fatalf("create stop task: %v", err)
	}
	err = FinishServiceActionSuccess(sqlDB, FinishServiceActionRequest{
		ServiceID:  "svc_1",
		TaskID:     "task_stop",
		LogID:      "log_stop",
		Action:     "stop",
		ResultJSON: `{"ok":true}`,
		NowMillis:  8000,
	})
	if err != nil {
		t.Fatalf("finish stop action: %v", err)
	}
	assertServiceActionState(t, sqlDB, "stopped", "stopped", "not_configured", "", 0, 8000)
	assertDeployTaskByID(t, sqlDB, "task_stop", "stop", "succeeded", 100, "stop complete", `{"ok":true}`, "", "", 8000)
	assertServiceLog(t, sqlDB, "log_stop", "stop complete", 8000)

	err = CreateServiceActionTask(sqlDB, ServiceActionTaskRequest{
		TaskID:    "task_start",
		ServiceID: "svc_1",
		Action:    "start",
		CreatedBy: "usr_admin",
		NowMillis: 9000,
	})
	if err != nil {
		t.Fatalf("create start task: %v", err)
	}
	err = FinishServiceActionSuccess(sqlDB, FinishServiceActionRequest{
		ServiceID:  "svc_1",
		TaskID:     "task_start",
		LogID:      "log_start",
		Action:     "start",
		ResultJSON: `{"ok":true}`,
		NowMillis:  10000,
	})
	if err != nil {
		t.Fatalf("finish start action: %v", err)
	}
	assertServiceActionState(t, sqlDB, "running", "running", "passing", "", 0, 10000)
	assertDeployTaskByID(t, sqlDB, "task_start", "start", "succeeded", 100, "start complete", `{"ok":true}`, "", "", 10000)
	assertServiceLog(t, sqlDB, "log_start", "start complete", 10000)
}

func TestFinishServiceActionFailedMarksServiceAbnormal(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := CreateServiceActionTask(sqlDB, ServiceActionTaskRequest{
		TaskID:    "task_restart",
		ServiceID: "svc_1",
		Action:    "restart",
		CreatedBy: "usr_admin",
		NowMillis: 7000,
	})
	if err != nil {
		t.Fatalf("create restart task: %v", err)
	}
	err = FinishServiceActionFailed(sqlDB, FinishServiceActionRequest{
		ServiceID: "svc_1",
		TaskID:    "task_restart",
		Action:    "restart",
		Code:      "ACTION_FAILED",
		Message:   "restart failed",
		NowMillis: 8000,
	})
	if err != nil {
		t.Fatalf("finish failed action: %v", err)
	}

	assertServiceActionState(t, sqlDB, "abnormal", "running", "failing", "restart failed", 0, 8000)
	assertDeployTaskByID(t, sqlDB, "task_restart", "restart", "failed", 100, "restart failed", "", "ACTION_FAILED", "restart failed", 8000)
}

func TestRecordServiceRuntimeStatusCreatesSnapshot(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)

	err := RecordServiceRuntimeStatus(sqlDB, ServiceRuntimeStatusRecord{
		RuntimeID:               "rt_1",
		ServiceID:               "svc_1",
		PodName:                 "ollama-pod",
		Phase:                   "Running",
		Ready:                   true,
		RestartCount:            2,
		CPUUsagePercent:         9.5,
		MemoryUsedBytes:         536870912,
		AcceleratorUsagePercent: 55,
		Reason:                  "Ready",
		Message:                 "serving",
		CheckedAt:               9000,
	})
	if err != nil {
		t.Fatalf("record service runtime: %v", err)
	}

	var row struct {
		ServiceID            string
		PodName              string
		Phase                string
		Ready                int64
		RestartCount         int64
		CPUUsagePercent      float64
		MemoryUsedBytes      int64
		AcceleratorUsageJSON string
		CheckedAt            int64
		CreatedAt            int64
	}
	if err := sqlDB.QueryRow(`
SELECT service_id, pod_name, phase, ready, restart_count, cpu_usage_percent, memory_used_bytes, accelerator_usage_json, checked_at, created_at
FROM service_runtime_status WHERE id='rt_1'`).Scan(
		&row.ServiceID,
		&row.PodName,
		&row.Phase,
		&row.Ready,
		&row.RestartCount,
		&row.CPUUsagePercent,
		&row.MemoryUsedBytes,
		&row.AcceleratorUsageJSON,
		&row.CheckedAt,
		&row.CreatedAt,
	); err != nil {
		t.Fatalf("query runtime status: %v", err)
	}
	if row.ServiceID != "svc_1" || row.PodName != "ollama-pod" || row.Phase != "Running" || row.Ready != 1 || row.RestartCount != 2 {
		t.Fatalf("unexpected runtime identity: %+v", row)
	}
	if row.CPUUsagePercent != 9.5 || row.MemoryUsedBytes != 536870912 || row.CheckedAt != 9000 || row.CreatedAt != 9000 {
		t.Fatalf("unexpected runtime metrics: %+v", row)
	}
	if row.AcceleratorUsageJSON == "" || !strings.Contains(row.AcceleratorUsageJSON, "accelerator_usage_percent") || !strings.Contains(row.AcceleratorUsageJSON, "Ready") || !strings.Contains(row.AcceleratorUsageJSON, "serving") {
		t.Fatalf("unexpected runtime json: %s", row.AcceleratorUsageJSON)
	}
}

func TestMarkServiceRuntimeDeployProgressingUpdatesRunningDeployTaskByService(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := MarkServiceRuntimeDeployProgressing(sqlDB, ServiceRuntimeTransitionRequest{
		ServiceID: "svc_1",
		Message:   "container image is pulling",
		NowMillis: 9500,
	})
	if err != nil {
		t.Fatalf("mark runtime progressing: %v", err)
	}

	assertServiceDeploymentState(t, sqlDB, "deploying", "checking", "", 9500)
	assertDeployTaskState(t, sqlDB, "running", 70, "container image is pulling", "", "", "", 0)
}

func TestMarkServiceRuntimeDeployFailedMarksServiceTaskAndRuntimeLog(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := MarkServiceRuntimeDeployFailed(sqlDB, ServiceRuntimeTransitionRequest{
		ServiceID: "svc_1",
		LogID:     "log_runtime_failed",
		Code:      "KUBE_RUNTIME_FAILED",
		Message:   "pod runtime failed",
		NowMillis: 9600,
	})
	if err != nil {
		t.Fatalf("mark runtime failed: %v", err)
	}

	assertServiceDeploymentState(t, sqlDB, "abnormal", "failing", "pod runtime failed", 9600)
	assertDeployTaskState(t, sqlDB, "failed", 100, "deployment failed", "", "KUBE_RUNTIME_FAILED", "pod runtime failed", 9600)
	assertServiceLogSource(t, sqlDB, "log_runtime_failed", "runtime", "runtime failed: pod runtime failed", 9600)
}

func TestMarkServiceHealthPassingCompletesRunningDeployTaskAndHealthLog(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := MarkServiceHealthPassing(sqlDB, ServiceHealthTransitionRequest{
		ServiceID: "svc_1",
		LogID:     "log_health_passed",
		Message:   "health check passed",
		NowMillis: 9700,
	})
	if err != nil {
		t.Fatalf("mark health passing: %v", err)
	}

	assertServiceDeploymentState(t, sqlDB, "running", "passing", "", 9700)
	assertDeployTaskState(t, sqlDB, "succeeded", 100, "deployment complete", "", "", "", 9700)
	assertServiceLogSource(t, sqlDB, "log_health_passed", "health", "health check passed", 9700)
}

func TestMarkServiceHealthFailedRecordsHealthLogAndEvent(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)

	err := MarkServiceHealthFailed(sqlDB, ServiceHealthTransitionRequest{
		ServiceID: "svc_1",
		NodeID:    "node_1",
		LogID:     "log_health_failed",
		EventID:   "evt_health_failed",
		Message:   "connection refused",
		NowMillis: 9800,
	})
	if err != nil {
		t.Fatalf("mark health failed: %v", err)
	}

	assertServiceDeploymentState(t, sqlDB, "abnormal", "failing", "connection refused", 9800)
	assertServiceLogSource(t, sqlDB, "log_health_failed", "health", "health check failed: connection refused", 9800)
	assertServiceEvent(t, sqlDB, "evt_health_failed", "node_1", "error", "SERVICE_HEALTHCHECK_FAILED", "connection refused", "health", 9800)
}

func TestListRunnableServiceIDsFiltersHealthAndRuntimeRefreshCandidates(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	seedDeploymentStoreServiceAndTask(t, sqlDB)
	stmts := []string{
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_abnormal', 'abnormal', 'tmpl', 'ollama', 'node_1', 'node', 'abnormal', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'abnormal', 'failing', 1, 1)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at) VALUES ('svc_stopped', 'stopped', 'tmpl', 'ollama', 'node_1', 'node', 'stopped', 'stopped', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'stopped', 'not_configured', 1, 1)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, ports_json, volumes_json, env_json, parameters_json, namespace, workload_kind, workload_name, health_status, created_at, updated_at, deleted_at) VALUES ('svc_deleted', 'deleted', 'tmpl', 'ollama', 'node_1', 'node', 'running', 'running', 'image', '[]', '[]', '{}', '{}', 'ns', 'Deployment', 'deleted', 'passing', 1, 1, 2)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed service: %v", err)
		}
	}

	got, err := ListRunnableServiceIDs(sqlDB)
	if err != nil {
		t.Fatalf("list runnable services: %v", err)
	}

	if strings.Join(got, ",") != "svc_1,svc_abnormal" {
		t.Fatalf("unexpected runnable service ids: %v", got)
	}
}

func newDeploymentStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE service_instances (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  template_id TEXT NOT NULL,
  template_type TEXT NOT NULL,
  node_id TEXT NOT NULL,
  pool_id TEXT,
  scheduling_mode TEXT NOT NULL,
  status TEXT NOT NULL,
  desired_status TEXT NOT NULL,
  image TEXT NOT NULL,
  version TEXT,
  ports_json TEXT NOT NULL,
  volumes_json TEXT NOT NULL,
  env_json TEXT NOT NULL,
  parameters_json TEXT NOT NULL,
  access_url TEXT,
  namespace TEXT NOT NULL,
  workload_kind TEXT NOT NULL,
  workload_name TEXT NOT NULL,
  service_name TEXT,
  health_status TEXT NOT NULL,
  last_error TEXT,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  deleted_at INTEGER
)`,
		`CREATE TABLE deploy_tasks (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  target_type TEXT NOT NULL,
  target_id TEXT,
  status TEXT NOT NULL,
  progress_percent INTEGER NOT NULL DEFAULT 0,
  current_step TEXT,
  request_json TEXT,
  result_json TEXT,
  error_code TEXT,
  error_message TEXT,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  started_at INTEGER,
  finished_at INTEGER
)`,
		`CREATE TABLE service_logs (
  id TEXT PRIMARY KEY,
  service_id TEXT NOT NULL,
  source TEXT NOT NULL,
  message TEXT NOT NULL,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE service_runtime_status (
  id TEXT PRIMARY KEY,
  service_id TEXT NOT NULL,
  pod_name TEXT,
  phase TEXT,
  ready INTEGER NOT NULL DEFAULT 0,
  restart_count INTEGER NOT NULL DEFAULT 0,
  cpu_usage_percent REAL,
  memory_used_bytes INTEGER,
  accelerator_usage_json TEXT,
  checked_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE service_events (
  id TEXT PRIMARY KEY,
  service_id TEXT NOT NULL,
  node_id TEXT,
  severity TEXT NOT NULL,
  reason TEXT NOT NULL,
  message TEXT NOT NULL,
  source TEXT NOT NULL,
  occurred_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create test table: %v", err)
		}
	}
	return sqlDB
}

func seedDeploymentStoreServiceAndTask(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	if err := CreateServiceDeployment(sqlDB, CreateServiceDeploymentRequest{
		ServiceID:      "svc_1",
		TaskID:         "task_1",
		LogID:          "log_initial",
		Name:           "ollama-01",
		TemplateID:     "tmpl_ollama",
		TemplateType:   "ollama",
		NodeID:         "node_1",
		SchedulingMode: "node",
		Image:          "ollama:latest",
		Version:        "latest",
		Namespace:      "workstation-system",
		WorkloadKind:   "Deployment",
		WorkloadName:   "ollama-01",
		ServiceName:    "ollama-01-svc",
		CreatedBy:      "usr_admin",
		RequestJSON:    `{}`,
		NowMillis:      3000,
	}); err != nil {
		t.Fatalf("seed service deployment: %v", err)
	}
}

func assertServiceDeploymentState(t *testing.T, sqlDB *sql.DB, status, health, lastError string, updatedAt int64) {
	t.Helper()
	var row struct {
		Status       string
		HealthStatus string
		LastError    sql.NullString
		UpdatedAt    int64
	}
	if err := sqlDB.QueryRow(`SELECT status, health_status, last_error, updated_at FROM service_instances WHERE id='svc_1'`).Scan(
		&row.Status,
		&row.HealthStatus,
		&row.LastError,
		&row.UpdatedAt,
	); err != nil {
		t.Fatalf("query service state: %v", err)
	}
	if row.Status != status || row.HealthStatus != health || row.LastError.String != lastError || row.LastError.Valid != (lastError != "") || row.UpdatedAt != updatedAt {
		t.Fatalf("unexpected service state: %+v", row)
	}
}

func assertDeployTaskState(t *testing.T, sqlDB *sql.DB, status string, progress int, currentStep, resultJSON, errorCode, errorMessage string, finishedAt int64) {
	t.Helper()
	assertDeployTaskByID(t, sqlDB, "task_1", "", status, progress, currentStep, resultJSON, errorCode, errorMessage, finishedAt)
}

func assertDeployTaskByID(t *testing.T, sqlDB *sql.DB, id, action, status string, progress int, currentStep, resultJSON, errorCode, errorMessage string, finishedAt int64) {
	t.Helper()
	var row struct {
		Type            string
		Status          string
		ProgressPercent int
		CurrentStep     string
		ResultJSON      sql.NullString
		ErrorCode       sql.NullString
		ErrorMessage    sql.NullString
		FinishedAt      sql.NullInt64
	}
	if err := sqlDB.QueryRow(`SELECT type, status, progress_percent, current_step, result_json, error_code, error_message, finished_at FROM deploy_tasks WHERE id=?`, id).Scan(
		&row.Type,
		&row.Status,
		&row.ProgressPercent,
		&row.CurrentStep,
		&row.ResultJSON,
		&row.ErrorCode,
		&row.ErrorMessage,
		&row.FinishedAt,
	); err != nil {
		t.Fatalf("query task state: %v", err)
	}
	if action != "" && row.Type != action {
		t.Fatalf("unexpected task action: %+v", row)
	}
	if row.Status != status || row.ProgressPercent != progress || row.CurrentStep != currentStep || row.ResultJSON.String != resultJSON || row.ResultJSON.Valid != (resultJSON != "") {
		t.Fatalf("unexpected task state: %+v", row)
	}
	if row.ErrorCode.String != errorCode || row.ErrorCode.Valid != (errorCode != "") || row.ErrorMessage.String != errorMessage || row.ErrorMessage.Valid != (errorMessage != "") {
		t.Fatalf("unexpected task error fields: %+v", row)
	}
	if row.FinishedAt.Int64 != finishedAt || row.FinishedAt.Valid != (finishedAt > 0) {
		t.Fatalf("unexpected task finished_at: %+v", row)
	}
}

func assertServiceActionState(t *testing.T, sqlDB *sql.DB, status, desired, health, lastError string, deletedAt, updatedAt int64) {
	t.Helper()
	var row struct {
		Status        string
		DesiredStatus string
		HealthStatus  string
		LastError     sql.NullString
		DeletedAt     sql.NullInt64
		UpdatedAt     int64
	}
	if err := sqlDB.QueryRow(`SELECT status, desired_status, health_status, last_error, deleted_at, updated_at FROM service_instances WHERE id='svc_1'`).Scan(
		&row.Status,
		&row.DesiredStatus,
		&row.HealthStatus,
		&row.LastError,
		&row.DeletedAt,
		&row.UpdatedAt,
	); err != nil {
		t.Fatalf("query service action state: %v", err)
	}
	if row.Status != status || row.DesiredStatus != desired || row.HealthStatus != health {
		t.Fatalf("unexpected service status fields: %+v", row)
	}
	if row.LastError.String != lastError || row.LastError.Valid != (lastError != "") {
		t.Fatalf("unexpected service last_error: %+v", row)
	}
	if row.DeletedAt.Int64 != deletedAt || row.DeletedAt.Valid != (deletedAt > 0) || row.UpdatedAt != updatedAt {
		t.Fatalf("unexpected service timestamps: %+v", row)
	}
}

func assertServiceLog(t *testing.T, sqlDB *sql.DB, id, message string, createdAt int64) {
	t.Helper()
	assertServiceLogSource(t, sqlDB, id, "task", message, createdAt)
}

func assertServiceLogSource(t *testing.T, sqlDB *sql.DB, id, source, message string, createdAt int64) {
	t.Helper()
	var row struct {
		ServiceID string
		Source    string
		Message   string
		CreatedAt int64
	}
	if err := sqlDB.QueryRow(`SELECT service_id, source, message, created_at FROM service_logs WHERE id=?`, id).Scan(
		&row.ServiceID,
		&row.Source,
		&row.Message,
		&row.CreatedAt,
	); err != nil {
		t.Fatalf("query service log %s: %v", id, err)
	}
	if row.ServiceID != "svc_1" || row.Source != source || row.Message != message || row.CreatedAt != createdAt {
		t.Fatalf("unexpected service log: %+v", row)
	}
}

func assertServiceEvent(t *testing.T, sqlDB *sql.DB, id, nodeID, severity, reason, message, source string, occurredAt int64) {
	t.Helper()
	var row struct {
		ServiceID  string
		NodeID     sql.NullString
		Severity   string
		Reason     string
		Message    string
		Source     string
		OccurredAt int64
		CreatedAt  int64
	}
	if err := sqlDB.QueryRow(`SELECT service_id, node_id, severity, reason, message, source, occurred_at, created_at FROM service_events WHERE id=?`, id).Scan(
		&row.ServiceID,
		&row.NodeID,
		&row.Severity,
		&row.Reason,
		&row.Message,
		&row.Source,
		&row.OccurredAt,
		&row.CreatedAt,
	); err != nil {
		t.Fatalf("query service event %s: %v", id, err)
	}
	if row.ServiceID != "svc_1" || row.NodeID.String != nodeID || row.NodeID.Valid != (nodeID != "") {
		t.Fatalf("unexpected service event identity: %+v", row)
	}
	if row.Severity != severity || row.Reason != reason || row.Message != message || row.Source != source || row.OccurredAt != occurredAt || row.CreatedAt != occurredAt {
		t.Fatalf("unexpected service event detail: %+v", row)
	}
}
