package compute

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

func TestNewTaskProcessorUsesDefaultNormalizeRequestPipeline(t *testing.T) {
	sqlDB := newTaskRequestTestDB(t)
	seedTaskRequestQueue(t, sqlDB, "queue_default", "Default", "active", "pool_1", true)
	seedTaskRequestPool(t, sqlDB, "pool_1", "active")

	processor := NewTaskProcessor(TaskProcessorConfig{DB: sqlDB})

	normalized, err := processor.normalizeRequest(context.Background(), TaskProcessRequest{})
	if err != nil {
		t.Fatalf("normalize process request: %v", err)
	}
	if normalized.QueueID != "queue_default" || normalized.PoolID != "pool_1" || normalized.SchedulingMode != "pool" || normalized.NodeID != "" {
		t.Fatalf("unexpected normalized process request: %+v", normalized)
	}
}

func TestTaskProcessorBlocksTaskWhenSchedulePreviewIsInfeasible(t *testing.T) {
	sqlDB := newComputeTaskProcessorTestDB(t)
	seedComputeTaskProcessorTemplate(t, sqlDB, "tmpl_1")
	if _, err := sqlDB.Exec(computeTaskInsertSQL("task_blocked", "pool_1", "queued", 1000, "queue_1", "", "queued")); err != nil {
		t.Fatalf("seed queued task: %v", err)
	}

	processor := TaskProcessor{
		DB: sqlDB,
		NormalizeRequest: func(_ context.Context, req TaskProcessRequest) (TaskProcessRequest, error) {
			return req, nil
		},
		PreviewSchedule: func(_ context.Context, req TaskProcessRequest, _ ComputeTaskTemplateRecord, _, _ map[string]any) (SchedulePreview, error) {
			if req.TemplateID != "tmpl_1" || req.QueueID != "queue_1" {
				t.Fatalf("unexpected request passed to preview: %+v", req)
			}
			return SchedulePreview{Feasible: false, Reason: "no feasible node"}, nil
		},
		Detail: func(ctx context.Context, taskID string) (map[string]any, error) {
			record, err := GetComputeTask(sqlDB, taskID)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"id":         record.ID,
				"status":     record.Status,
				"error_code": record.ErrorCode,
			}, nil
		},
		Now: func(context.Context) int64 { return 2000 },
		NewID: func(prefix string) string {
			return prefix + "_ignored"
		},
		WriteEvent: func(ctx context.Context, taskID, runID, severity, reason, message string, payload map[string]any) error {
			return InsertComputeTaskEvent(ctx, sqlDB, InsertComputeTaskEventRequest{
				ID:          "evt_1",
				TaskID:      taskID,
				RunID:       runID,
				Severity:    severity,
				Reason:      reason,
				Message:     message,
				PayloadJSON: mustMarshalJSON(payload),
				CreatedAt:   2000,
			})
		},
	}

	detail, err := processor.ProcessTaskNow(context.Background(), "task_blocked")
	if err != nil {
		t.Fatalf("process task: %v", err)
	}
	if detail["status"] != "blocked" || detail["error_code"] != "NO_FEASIBLE_NODE" {
		t.Fatalf("unexpected detail: %+v", detail)
	}

	var reason, message string
	if err := sqlDB.QueryRow(`SELECT reason, message FROM compute_task_events WHERE task_id = 'task_blocked'`).Scan(&reason, &message); err != nil {
		t.Fatalf("query task event: %v", err)
	}
	if reason != "blocked" || message != "no feasible node" {
		t.Fatalf("unexpected task event reason=%q message=%q", reason, message)
	}
	assertComputeTableCount(t, sqlDB, "compute_task_runs", "task_id", "task_blocked", 0)
	assertComputeTableCount(t, sqlDB, "compute_task_reservations", "task_id", "task_blocked", 0)
}

func TestTaskProcessorStartsQueuedTaskRunAndReleasesReservationOnTerminalResult(t *testing.T) {
	sqlDB := newComputeTaskProcessorTestDB(t)
	seedComputeTaskProcessorTemplate(t, sqlDB, "tmpl_1")
	if _, err := sqlDB.Exec(computeTaskInsertSQL("task_run", "pool_1", "queued", 1000, "queue_1", "", "queued")); err != nil {
		t.Fatalf("seed queued task: %v", err)
	}
	if _, err := sqlDB.Exec(`UPDATE compute_tasks SET image = 'image:v1', command_json = '["python","-V"]', env_json = '{"MODE":"test"}', parameters_json = '{"input_source":"/data/in","output_dir":"/data/out"}', resource_request_json = '{"device_type":"gpu","gpu_count":1}' WHERE id = 'task_run'`); err != nil {
		t.Fatalf("update queued task payload: %v", err)
	}

	runner := &taskProcessorTestRunner{
		result: RunnerResult{
			OK:            true,
			Status:        "succeeded",
			Progress:      100,
			CurrentStep:   "completed",
			Terminal:      true,
			ExternalJobID: "job_1",
			Result:        map[string]any{"ok": true},
			Logs:          []string{"runner complete"},
		},
	}
	processor := TaskProcessor{
		DB:     sqlDB,
		Runner: runner,
		NormalizeRequest: func(_ context.Context, req TaskProcessRequest) (TaskProcessRequest, error) {
			return req, nil
		},
		PreviewSchedule: func(_ context.Context, req TaskProcessRequest, _ ComputeTaskTemplateRecord, _, _ map[string]any) (SchedulePreview, error) {
			return SchedulePreview{
				Feasible:     true,
				SelectedNode: map[string]any{"id": "node_1", "pool_id": "pool_1"},
			}, nil
		},
		QueueGovernanceAvailability: func(context.Context, string) (bool, map[string]any, error) {
			return true, map[string]any{"result": "passing"}, nil
		},
		QuotaAvailability: func(context.Context, ComputeTaskRecord, ResourceRequest, string, string) (TaskQuotaCheck, error) {
			return TaskQuotaCheck{Available: true, Details: map[string]any{"result": "passing"}}, nil
		},
		GovernanceAvailability: func(context.Context, string) (bool, map[string]any, error) {
			return true, map[string]any{"result": "passing"}, nil
		},
		PoolGovernanceAvailability: func(context.Context, string) (bool, map[string]any, error) {
			return true, map[string]any{"result": "passing"}, nil
		},
		ReservationAvailability: func(context.Context, string, ResourceRequest) (bool, map[string]any, error) {
			return true, map[string]any{"result": "passing", "reason": "available"}, nil
		},
		Detail: func(ctx context.Context, taskID string) (map[string]any, error) {
			record, err := GetComputeTask(sqlDB, taskID)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"id":            record.ID,
				"status":        record.Status,
				"external_job":  record.ExternalJobID,
				"current_step":  record.CurrentStep,
				"progress":      record.ProgressPercent,
				"schedule_json": record.ScheduleResultJSON,
			}, nil
		},
		NodeSelector: func(nodeID string) string { return "selector-" + nodeID },
		Now:          func(context.Context) int64 { return 2000 },
		NewID: func(prefix string) string {
			if prefix == "crun" {
				return "run_1"
			}
			return "res_1"
		},
		WriteEvent: func(ctx context.Context, taskID, runID, severity, reason, message string, payload map[string]any) error {
			return InsertComputeTaskEvent(ctx, sqlDB, InsertComputeTaskEventRequest{
				ID:          prefixID("evt", reason),
				TaskID:      taskID,
				RunID:       runID,
				Severity:    severity,
				Reason:      reason,
				Message:     message,
				PayloadJSON: mustMarshalJSON(payload),
				CreatedAt:   2000,
			})
		},
		WriteLog: func(ctx context.Context, taskID, runID, source, message string) error {
			return InsertComputeTaskLog(ctx, sqlDB, InsertComputeTaskLogRequest{
				ID:        prefixID("log", message),
				TaskID:    taskID,
				RunID:     runID,
				Source:    source,
				Message:   message,
				CreatedAt: 2000,
			})
		},
	}

	detail, err := processor.ProcessTaskNow(context.Background(), "task_run")
	if err != nil {
		t.Fatalf("process task: %v", err)
	}
	if detail["status"] != "succeeded" || detail["current_step"] != "completed" || detail["progress"] != int64(100) {
		t.Fatalf("unexpected detail: %+v", detail)
	}
	if runner.lastSpec.NodeID != "node_1" || runner.lastSpec.NodeSelector != "selector-node_1" || runner.lastSpec.Image != "image:v1" {
		t.Fatalf("unexpected run spec: %+v", runner.lastSpec)
	}

	var runStatus, externalJobID string
	var finishedAt int64
	if err := sqlDB.QueryRow(`SELECT status, external_job_id, finished_at FROM compute_task_runs WHERE id = 'run_1'`).Scan(&runStatus, &externalJobID, &finishedAt); err != nil {
		t.Fatalf("query run: %v", err)
	}
	if runStatus != "succeeded" || externalJobID != "job_1" || finishedAt != 2000 {
		t.Fatalf("unexpected run state status=%q external_job_id=%q finished_at=%d", runStatus, externalJobID, finishedAt)
	}

	var reservationStatus, reservationReason string
	if err := sqlDB.QueryRow(`SELECT status, reason FROM compute_task_reservations WHERE id = 'res_1'`).Scan(&reservationStatus, &reservationReason); err != nil {
		t.Fatalf("query reservation: %v", err)
	}
	if reservationStatus != "released" || reservationReason != "succeeded" {
		t.Fatalf("unexpected reservation status=%q reason=%q", reservationStatus, reservationReason)
	}

	var eventCount, logCount int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_task_events WHERE task_id = 'task_run'`).Scan(&eventCount); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_task_logs WHERE task_id = 'task_run'`).Scan(&logCount); err != nil {
		t.Fatalf("count logs: %v", err)
	}
	if eventCount != 3 || logCount != 2 {
		t.Fatalf("unexpected event/log counts events=%d logs=%d", eventCount, logCount)
	}
}

func newComputeTaskProcessorTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		`CREATE TABLE compute_task_reservations (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			run_id TEXT,
			node_id TEXT NOT NULL,
			status TEXT NOT NULL,
			cpu_milli INTEGER NOT NULL DEFAULT 0,
			memory_bytes INTEGER NOT NULL DEFAULT 0,
			gpu_count INTEGER NOT NULL DEFAULT 0,
			npu_count INTEGER NOT NULL DEFAULT 0,
			reason TEXT,
			reserved_at INTEGER NOT NULL,
			released_at INTEGER,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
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
			t.Fatalf("create processor test table: %v", err)
		}
	}
	return sqlDB
}

func seedComputeTaskProcessorTemplate(t *testing.T, sqlDB *sql.DB, templateID string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_task_templates (
		id, name, type, version, description, default_image, parameters_schema_json, default_values_json, resource_requirements_json, enabled, created_at, updated_at
	) VALUES (?, 'template', 'embedding_batch', '1.0.0', '', 'image', '[]', '{}', '{}', 1, 1000, 1000)`, templateID); err != nil {
		t.Fatalf("seed processor template: %v", err)
	}
}

type taskProcessorTestRunner struct {
	lastSpec RunSpec
	result   RunnerResult
}

func (r *taskProcessorTestRunner) RunnerType() string { return "fake" }
func (r *taskProcessorTestRunner) Submit(_ context.Context, spec RunSpec) RunnerResult {
	r.lastSpec = spec
	return r.result
}
func (r *taskProcessorTestRunner) Refresh(context.Context, string) RunnerResult {
	return RunnerResult{}
}
func (r *taskProcessorTestRunner) Run(_ context.Context, spec RunSpec) RunnerResult {
	r.lastSpec = spec
	return r.result
}
func (r *taskProcessorTestRunner) Cancel(context.Context, string) RunnerResult { return RunnerResult{} }

func prefixID(prefix, suffix string) string {
	suffix = strings.ReplaceAll(suffix, " ", "_")
	suffix = strings.ReplaceAll(suffix, ":", "_")
	if suffix == "" {
		suffix = "1"
	}
	return prefix + "_" + suffix
}
