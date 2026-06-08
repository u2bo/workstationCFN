package compute

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestNewTaskSubmissionUsesDefaultNormalizeAndPrepareRequestPipelines(t *testing.T) {
	sqlDB := newTaskSubmissionPipelineTestDB(t)
	seedTaskRequestQueue(t, sqlDB, "queue_default", "Default", "active", "pool_1", true)
	seedTaskRequestPool(t, sqlDB, "pool_1", "active")
	seedTaskRequestTemplate(t, sqlDB, "tmpl_1", `{"batch_size":32,"model_name":"default-model"}`, `{"device_type":"gpu","gpu_count":1}`)

	submission := NewTaskSubmission(TaskSubmissionConfig{
		DB: sqlDB,
		RunnerType: func() string {
			return "k3s_job"
		},
		Now: func(context.Context) int64 { return 6000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
		PreviewSchedule: func(_ context.Context, req TaskRequest, template ComputeTaskTemplateRecord, params, resourceRequest map[string]any) (SchedulePreview, error) {
			if req.QueueID != "queue_default" || req.PoolID != "pool_1" || req.SchedulingMode != "pool" {
				t.Fatalf("expected normalized request to use default queue/pool, got %+v", req)
			}
			if template.ID != "tmpl_1" || template.Type != "embedding_batch" {
				t.Fatalf("unexpected prepared template: %+v", template)
			}
			if params["batch_size"] != 64 || params["model_name"] != "default-model" {
				t.Fatalf("unexpected merged params: %+v", params)
			}
			if resourceRequest["device_type"] != "gpu" || resourceRequest["gpu_count"] != float64(1) {
				t.Fatalf("unexpected merged resource request: %+v", resourceRequest)
			}
			return SchedulePreview{
				Feasible: true,
				SelectedNode: map[string]any{
					"id": "node_1",
				},
			}, nil
		},
		DefaultCommand: func(templateType string, params map[string]any) []string {
			return []string{"python", "main.py", templateType}
		},
		Detail: func(_ context.Context, taskID string) (map[string]any, error) {
			task, err := GetComputeTask(sqlDB, taskID)
			if err != nil {
				return nil, err
			}
			return map[string]any{"id": task.ID, "queue_id": task.QueueID, "pool_id": task.PoolID}, nil
		},
	})

	task, err := submission.CreateTask(context.Background(), TaskRequest{
		TemplateID:      "tmpl_1",
		Parameters:      map[string]any{"batch_size": 64},
		ResourceRequest: map[string]any{},
	}, "usr_admin")
	if err != nil {
		t.Fatalf("create task with default normalize/prepare pipeline: %v", err)
	}
	if task["queue_id"] != "queue_default" || task["pool_id"] != "pool_1" {
		t.Fatalf("unexpected created task detail: %+v", task)
	}
}

func newTaskSubmissionPipelineTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := newTaskRequestTestDB(t)
	stmts := []string{
		`CREATE TABLE compute_tasks (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			template_id TEXT NOT NULL,
			task_type TEXT NOT NULL,
			node_id TEXT,
			status TEXT NOT NULL,
			priority INTEGER NOT NULL,
			image TEXT NOT NULL,
			command_json TEXT NOT NULL,
			env_json TEXT NOT NULL,
			parameters_json TEXT NOT NULL,
			resource_request_json TEXT NOT NULL,
			schedule_result_json TEXT NOT NULL,
			runner_type TEXT NOT NULL,
			external_job_id TEXT,
			progress_percent INTEGER NOT NULL DEFAULT 0,
			current_step TEXT,
			error_code TEXT,
			error_message TEXT,
			created_by TEXT,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL,
			queued_at INTEGER,
			scheduled_at INTEGER,
			started_at INTEGER,
			finished_at INTEGER,
			deleted_at INTEGER,
			pool_id TEXT,
			scheduling_mode TEXT NOT NULL DEFAULT 'node',
			queue_id TEXT
		)`,
		`CREATE TABLE compute_task_events (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			run_id TEXT,
			severity TEXT NOT NULL,
			reason TEXT NOT NULL,
			message TEXT NOT NULL,
			payload_json TEXT NOT NULL DEFAULT '{}',
			created_at INTEGER NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create task submission pipeline table: %v", err)
		}
	}
	return sqlDB
}

func TestTaskSubmissionCreateTaskPersistsQueuedTaskDefaultsAndWritesEvent(t *testing.T) {
	sqlDB := newComputeTaskMutationTestDB(t)
	submission := TaskSubmission{
		DB: sqlDB,
		RunnerType: func() string {
			return "k3s_job"
		},
		Now: func(context.Context) int64 { return 6000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
		NormalizeRequest: func(context.Context, TaskRequest) (TaskRequest, error) {
			return TaskRequest{
				TemplateID:      "tmpl_embedding",
				QueueID:         "queue_default",
				NodeID:          "node_1",
				SchedulingMode:  "node",
				Parameters:      map[string]any{"batch_size": int64(16)},
				ResourceRequest: map[string]any{"device_type": "gpu", "gpu_count": int64(1)},
			}, nil
		},
		PrepareRequest: func(context.Context, TaskRequest) (ComputeTaskTemplateRecord, map[string]any, map[string]any, error) {
			return ComputeTaskTemplateRecord{
					ID:           "tmpl_embedding",
					Name:         "Embedding Batch",
					Type:         "embedding_batch",
					DefaultImage: "registry.local/embedding:latest",
				}, map[string]any{
					"batch_size": int64(16),
					"name":       "embedding-nightly",
				}, map[string]any{
					"device_type": "gpu",
					"gpu_count":   int64(1),
				}, nil
		},
		PreviewSchedule: func(context.Context, TaskRequest, ComputeTaskTemplateRecord, map[string]any, map[string]any) (SchedulePreview, error) {
			return SchedulePreview{
				Feasible: true,
				Reason:   "matched selected node",
				SelectedNode: map[string]any{
					"id": "node_1",
				},
			}, nil
		},
		DefaultCommand: func(templateType string, params map[string]any) []string {
			return []string{"python", "main.py", templateType}
		},
		Detail: func(_ context.Context, taskID string) (map[string]any, error) {
			task, err := GetComputeTask(sqlDB, taskID)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"id":          task.ID,
				"status":      task.Status,
				"name":        task.Name,
				"node_id":     task.NodeID,
				"runner_type": task.RunnerType,
			}, nil
		},
	}

	task, err := submission.CreateTask(context.Background(), TaskRequest{
		TemplateID:     "tmpl_embedding",
		SchedulingMode: "node",
		Priority:       0,
	}, "usr_admin")
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if task["status"] != "queued" || task["name"] != "embedding-nightly" || task["node_id"] != "node_1" {
		t.Fatalf("unexpected created task response: %+v", task)
	}

	stored, err := GetComputeTask(sqlDB, "ctask_1")
	if err != nil {
		t.Fatalf("get created task: %v", err)
	}
	if stored.Status != "queued" || stored.Priority != 50 || stored.RunnerType != "k3s_job" || stored.Image != "registry.local/embedding:latest" {
		t.Fatalf("unexpected stored task: %+v", stored)
	}
	if stored.CommandJSON != `["python","main.py","embedding_batch"]` {
		t.Fatalf("unexpected stored command json: %s", stored.CommandJSON)
	}
	events, err := ListComputeTaskEvents(sqlDB, "ctask_1")
	if err != nil {
		t.Fatalf("list create events: %v", err)
	}
	if len(events) != 1 || events[0].Reason != "queued" {
		t.Fatalf("unexpected create events: %+v", events)
	}
}

func TestTaskSubmissionCreateTaskRejectsNoFeasibleNode(t *testing.T) {
	sqlDB := newComputeTaskMutationTestDB(t)
	submission := TaskSubmission{
		DB: sqlDB,
		NormalizeRequest: func(context.Context, TaskRequest) (TaskRequest, error) {
			return TaskRequest{TemplateID: "tmpl", SchedulingMode: "node"}, nil
		},
		PrepareRequest: func(context.Context, TaskRequest) (ComputeTaskTemplateRecord, map[string]any, map[string]any, error) {
			return ComputeTaskTemplateRecord{ID: "tmpl", Name: "LLM", Type: "llm_batch"}, map[string]any{}, map[string]any{}, nil
		},
		PreviewSchedule: func(context.Context, TaskRequest, ComputeTaskTemplateRecord, map[string]any, map[string]any) (SchedulePreview, error) {
			return SchedulePreview{Feasible: false, Reason: "no feasible node"}, nil
		},
	}

	errTask, err := submission.CreateTask(context.Background(), TaskRequest{TemplateID: "tmpl"}, "usr_admin")
	if err == nil {
		t.Fatalf("expected create task to fail, got %+v", errTask)
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) || validationErr.Code != "NO_FEASIBLE_NODE" {
		t.Fatalf("expected NO_FEASIBLE_NODE error, got %v", err)
	}
}

func TestTaskSubmissionCreateTaskRejectsPoolAdmissionFailure(t *testing.T) {
	sqlDB := newComputeTaskMutationTestDB(t)
	admission := PoolAdmissionResult{Allowed: false, ReasonCode: PoolAdmissionNotSchedulable, Message: "算力池已关闭调度"}
	submission := TaskSubmission{
		DB: sqlDB,
		NormalizeRequest: func(context.Context, TaskRequest) (TaskRequest, error) {
			return TaskRequest{TemplateID: "tmpl", SchedulingMode: "pool", PoolID: "pool_1"}, nil
		},
		PrepareRequest: func(context.Context, TaskRequest) (ComputeTaskTemplateRecord, map[string]any, map[string]any, error) {
			return ComputeTaskTemplateRecord{ID: "tmpl", Name: "LLM", Type: "llm_batch"}, map[string]any{}, map[string]any{}, nil
		},
		PreviewSchedule: func(context.Context, TaskRequest, ComputeTaskTemplateRecord, map[string]any, map[string]any) (SchedulePreview, error) {
			return SchedulePreview{Feasible: false, Reason: PoolAdmissionNotSchedulable, PoolAdmission: &admission}, nil
		},
	}

	created, err := submission.CreateTask(context.Background(), TaskRequest{TemplateID: "tmpl"}, "usr_admin")
	if err == nil {
		t.Fatalf("expected create task to fail, got %+v", created)
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) || validationErr.Code != PoolAdmissionNotSchedulable {
		t.Fatalf("expected POOL_NOT_SCHEDULABLE error, got %v", err)
	}
}

func TestTaskSubmissionUpdateTaskPriorityUpdatesQueuedTaskAndWritesEvent(t *testing.T) {
	sqlDB := newComputeTaskMutationTestDB(t)
	seedTaskMutationTask(t, sqlDB, mutationTaskSeed{
		ID:             "task_priority",
		Status:         "queued",
		ParametersJSON: `{"name":"priority"}`,
	})
	submission := TaskSubmission{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 7000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
		Detail: func(_ context.Context, taskID string) (map[string]any, error) {
			task, err := GetComputeTask(sqlDB, taskID)
			if err != nil {
				return nil, err
			}
			return map[string]any{"id": task.ID, "priority": task.Priority, "status": task.Status}, nil
		},
	}

	task, err := submission.UpdateTaskPriority(context.Background(), "task_priority", TaskPriorityRequest{Priority: 80})
	if err != nil {
		t.Fatalf("update priority: %v", err)
	}
	if task["priority"] != int64(80) && task["priority"] != 80 {
		t.Fatalf("unexpected task priority response: %+v", task)
	}
	stored, err := GetComputeTask(sqlDB, "task_priority")
	if err != nil {
		t.Fatalf("get reprioritized task: %v", err)
	}
	if stored.Priority != 80 {
		t.Fatalf("unexpected stored priority: %+v", stored)
	}
	events, err := ListComputeTaskEvents(sqlDB, "task_priority")
	if err != nil {
		t.Fatalf("list priority events: %v", err)
	}
	if len(events) != 1 || events[0].Reason != "priority_updated" {
		t.Fatalf("unexpected priority events: %+v", events)
	}
}

func TestTaskSubmissionUpdateTaskPriorityRejectsNonQueuedTask(t *testing.T) {
	sqlDB := newComputeTaskMutationTestDB(t)
	seedTaskMutationTask(t, sqlDB, mutationTaskSeed{
		ID:             "task_running",
		Status:         "running",
		ParametersJSON: `{}`,
	})
	submission := TaskSubmission{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 7000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
	}

	_, err := submission.UpdateTaskPriority(context.Background(), "task_running", TaskPriorityRequest{Priority: 80})
	if err == nil {
		t.Fatalf("expected reprioritize running task to fail")
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) || validationErr.Code != "TASK_NOT_QUEUED" {
		t.Fatalf("expected TASK_NOT_QUEUED error, got %v", err)
	}
}
