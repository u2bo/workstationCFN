package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleDeployTasksListsRecentTasks(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	stmts := []string{
		`INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, request_json, result_json, error_code, error_message, created_by, created_at, started_at, finished_at) VALUES ('task_old', 'deploy', 'service', 'svc_old', 'running', 40, 'submitting', '{}', '{}', '', '', 'usr_1', 1000, 1100, NULL)`,
		`INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, request_json, result_json, error_code, error_message, created_by, created_at, started_at, finished_at) VALUES ('task_new', 'restart', 'service', 'svc_new', 'failed', 70, 'restarting', '{}', '{}', 'ERR_RESTART', 'restart failed', 'usr_1', 2000, 2100, 2200)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed deploy task: %v", err)
		}
	}

	handler := Handlers{DB: sqlDB}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	res := httptest.NewRecorder()

	handler.HandleDeployTasks(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}

	var envelope struct {
		Data []DeployTaskResponse `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v body=%s", err, res.Body.String())
	}

	if len(envelope.Data) != 2 {
		t.Fatalf("expected 2 tasks, got %+v", envelope.Data)
	}
	first := envelope.Data[0]
	if first.ID != "task_new" || first.Name != "restart svc_new" || first.Action != "restart" {
		t.Fatalf("unexpected first task payload: %+v", first)
	}
	if first.Status != "failed" || first.ErrorCode != "ERR_RESTART" || first.ErrorMessage != "restart failed" {
		t.Fatalf("unexpected first task status payload: %+v", first)
	}
	if first.CreatedAt == "" || first.StartedAt == nil || first.FinishedAt == nil {
		t.Fatalf("expected formatted task timestamps, got %+v", first)
	}
	second := envelope.Data[1]
	if second.ID != "task_old" || second.StartedAt == nil || second.FinishedAt != nil {
		t.Fatalf("unexpected second task payload: %+v", second)
	}
}

func TestHandleDeployTaskDetailReturnsTaskAnd404(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	if _, err := sqlDB.Exec(`INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, request_json, result_json, error_code, error_message, created_by, created_at, started_at, finished_at) VALUES ('task_1', 'deploy', 'service', 'svc_1', 'succeeded', 100, 'done', '{}', '{}', '', '', 'usr_1', 1000, 1100, 1200)`); err != nil {
		t.Fatalf("seed deploy task: %v", err)
	}

	handler := Handlers{DB: sqlDB}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/task_1", nil)
	res := httptest.NewRecorder()
	handler.HandleDeployTaskDetail(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}

	var envelope struct {
		Data DeployTaskResponse `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode detail response: %v body=%s", err, res.Body.String())
	}
	if envelope.Data.ID != "task_1" || envelope.Data.Name != "deploy svc_1" || envelope.Data.Status != "succeeded" {
		t.Fatalf("unexpected task detail payload: %+v", envelope.Data)
	}

	missingReq := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/missing", nil)
	missingRes := httptest.NewRecorder()
	handler.HandleDeployTaskDetail(missingRes, missingReq)
	if missingRes.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing task, got %d body=%s", missingRes.Code, missingRes.Body.String())
	}
}

func TestHandleDeployTaskHandlersRejectInvalidMethod(t *testing.T) {
	handler := Handlers{}

	listReq := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", nil)
	listRes := httptest.NewRecorder()
	handler.HandleDeployTasks(listRes, listReq)
	if listRes.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for task list, got %d body=%s", listRes.Code, listRes.Body.String())
	}

	detailReq := httptest.NewRequest(http.MethodDelete, "/api/v1/tasks/task_1", nil)
	detailRes := httptest.NewRecorder()
	handler.HandleDeployTaskDetail(detailRes, detailReq)
	if detailRes.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for task detail, got %d body=%s", detailRes.Code, detailRes.Body.String())
	}
}
