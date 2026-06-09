package compute

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

type TaskHandlers struct {
	DB                 *sql.DB
	ListTemplates      func() ([]map[string]any, error)
	Overview           func(context.Context) (map[string]any, error)
	Validate           func(context.Context, TaskRequest) (any, error)
	ListTasks          func(page, pageSize int) ([]map[string]any, error)
	CreateTask         func(context.Context, string, TaskRequest) (map[string]any, error)
	GetTask            func(context.Context, string) (map[string]any, error)
	DeleteTask         func(context.Context, string) error
	Logs               func(context.Context, string, int) ([]map[string]any, error)
	CancelTask         func(context.Context, string) (map[string]any, error)
	UpdateTaskPriority func(context.Context, string, TaskPriorityRequest) (map[string]any, error)
	RetryTask          func(context.Context, string, TaskRetryRequest) (map[string]any, error)
	AuditRecorder      shared.AuditRecorder
}

func (h TaskHandlers) HandleTemplates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.ListTemplates == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute templates are not configured"})
		return
	}
	items, err := h.ListTemplates()
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, items)
}

func (h TaskHandlers) HandleOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.Overview == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute overview is not configured"})
		return
	}
	result, err := h.Overview(r.Context())
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}

func (h TaskHandlers) HandleValidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.Validate == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute task validation is not configured"})
		return
	}
	var req TaskRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	result, err := h.Validate(r.Context(), req)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}

func (h TaskHandlers) HandleTasks(w http.ResponseWriter, r *http.Request, actorID string) {
	switch r.Method {
	case http.MethodGet:
		if h.ListTasks == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute task list is not configured"})
			return
		}
		page, pageSize := httpapi.PageParams(r, 50)
		items, err := h.ListTasks(int(page), int(pageSize))
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, items)
	case http.MethodPost:
		if h.CreateTask == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute task create is not configured"})
			return
		}
		var req TaskRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		task, err := h.CreateTask(r.Context(), actorID, req)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_tasks",
			Action:     "create",
			ObjectType: "compute_task",
			ObjectID:   auditMapID(task, ""),
			ObjectName: auditFirstNonEmpty(auditMapName(task), req.Name),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"name":            req.Name,
				"template_id":     req.TemplateID,
				"queue_id":        req.QueueID,
				"node_id":         req.NodeID,
				"pool_id":         req.PoolID,
				"scheduling_mode": req.SchedulingMode,
				"priority":        req.Priority,
			},
			Metadata: map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, task)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h TaskHandlers) HandleTaskRoute(w http.ResponseWriter, r *http.Request, queueOperateAllowed bool) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/compute-tasks/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute task not found"})
		return
	}
	taskID := parts[0]
	if len(parts) == 2 && parts[1] == "logs" && r.Method == http.MethodGet {
		if h.Logs == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute task logs are not configured"})
			return
		}
		tail := int(httpapi.ParsePageQuery(r.URL.Query().Get("tail"), 100))
		lines, err := h.Logs(r.Context(), taskID, tail)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]any{"lines": lines})
		return
	}
	if len(parts) == 2 && parts[1] == "cancel" && r.Method == http.MethodPost {
		if h.CancelTask == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute task cancel is not configured"})
			return
		}
		task, err := h.CancelTask(r.Context(), taskID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_tasks",
			Action:     "cancel",
			ObjectType: "compute_task",
			ObjectID:   taskID,
			ObjectName: auditMapName(task),
			Result:     shared.AuditResultSuccess,
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, task)
		return
	}
	if len(parts) == 2 && parts[1] == "priority" && r.Method == http.MethodPost {
		if h.UpdateTaskPriority == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute task priority update is not configured"})
			return
		}
		if !queueOperateAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		var req TaskPriorityRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		task, err := h.UpdateTaskPriority(r.Context(), taskID, req)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_tasks",
			Action:     "update_priority",
			ObjectType: "compute_task",
			ObjectID:   taskID,
			ObjectName: auditMapName(task),
			Result:     shared.AuditResultSuccess,
			Metadata: map[string]any{
				"priority": req.Priority,
			},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, task)
		return
	}
	if len(parts) == 2 && parts[1] == "retry" && r.Method == http.MethodPost {
		if h.RetryTask == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute task retry is not configured"})
			return
		}
		var req TaskRetryRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		task, err := h.RetryTask(r.Context(), taskID, req)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_tasks",
			Action:     "retry",
			ObjectType: "compute_task",
			ObjectID:   auditMapID(task, ""),
			ObjectName: auditMapName(task),
			Result:     shared.AuditResultSuccess,
			Metadata: map[string]any{
				"source_task_id": taskID,
			},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, task)
		return
	}
	if len(parts) == 1 && r.Method == http.MethodDelete {
		if h.DeleteTask == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute task delete is not configured"})
			return
		}
		if err := h.DeleteTask(r.Context(), taskID); err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_tasks",
			Action:     "delete",
			ObjectType: "compute_task",
			ObjectID:   taskID,
			Result:     shared.AuditResultSuccess,
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	if len(parts) == 1 && r.Method == http.MethodGet {
		if h.GetTask == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute task detail is not configured"})
			return
		}
		task, err := h.GetTask(r.Context(), taskID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute task not found"})
				return
			}
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, task)
		return
	}
	httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute task route not found"})
}
