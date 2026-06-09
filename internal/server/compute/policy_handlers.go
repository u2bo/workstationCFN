package compute

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

type SchedulerPolicyHandlers struct {
	LoadPolicy    func(context.Context) (SchedulerPolicy, error)
	SavePolicy    func(context.Context, SchedulerPolicy, string) error
	AuditRecorder shared.AuditRecorder
}

func (h SchedulerPolicyHandlers) HandlePolicy(w http.ResponseWriter, r *http.Request, viewAllowed, updateAllowed bool, actorID string) {
	switch r.Method {
	case http.MethodGet:
		if !viewAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		h.writePolicy(w, r)
	case http.MethodPut:
		if !updateAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.SavePolicy == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute scheduler policy update is not configured"})
			return
		}
		req, ok := decodeSchedulerPolicyRequest(w, r)
		if !ok {
			return
		}
		if err := h.SavePolicy(r.Context(), req, actorID); err != nil {
			var validationErr PolicyValidationError
			if errors.As(err, &validationErr) {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: validationErr.Error()})
				return
			}
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "scheduler_policy",
			Action:     "update",
			ObjectType: "scheduler_policy",
			ObjectID:   "default",
			ObjectName: "default",
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"max_active_tasks":                 req.MaxActiveTasks,
				"max_active_tasks_per_node":        req.MaxActiveTasksPerNode,
				"queued_timeout_seconds":           req.QueuedTimeoutSeconds,
				"scheduling_timeout_seconds":       req.SchedulingTimeoutSeconds,
				"running_timeout_seconds":          req.RunningTimeoutSeconds,
				"orphan_reservation_grace_seconds": req.OrphanReservationGraceSeconds,
				"manual_node_selection_enabled":    req.ManualNodeSelectionEnabled,
				"manual_node_unavailable_policy":   req.ManualNodeUnavailablePolicy,
			},
			Metadata: map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		h.writePolicy(w, r)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h SchedulerPolicyHandlers) writePolicy(w http.ResponseWriter, r *http.Request) {
	if h.LoadPolicy == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute scheduler policy is not configured"})
		return
	}
	policy, err := h.LoadPolicy(r.Context())
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"policy":           policy,
		"defaults":         DefaultSchedulerPolicy(),
		"effective_policy": policy,
	})
}

func decodeSchedulerPolicyRequest(w http.ResponseWriter, r *http.Request) (SchedulerPolicy, bool) {
	var req struct {
		MaxActiveTasks                *int64  `json:"max_active_tasks"`
		MaxActiveTasksPerNode         *int64  `json:"max_active_tasks_per_node"`
		QueuedTimeoutSeconds          *int64  `json:"queued_timeout_seconds"`
		SchedulingTimeoutSeconds      *int64  `json:"scheduling_timeout_seconds"`
		RunningTimeoutSeconds         *int64  `json:"running_timeout_seconds"`
		OrphanReservationGraceSeconds *int64  `json:"orphan_reservation_grace_seconds"`
		ManualNodeSelectionEnabled    *bool   `json:"manual_node_selection_enabled"`
		ManualNodeUnavailablePolicy   *string `json:"manual_node_unavailable_policy"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "invalid scheduler policy payload"})
		return SchedulerPolicy{}, false
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "scheduler policy payload must contain a single json object"})
		return SchedulerPolicy{}, false
	}
	if req.MaxActiveTasks == nil ||
		req.MaxActiveTasksPerNode == nil ||
		req.QueuedTimeoutSeconds == nil ||
		req.SchedulingTimeoutSeconds == nil ||
		req.RunningTimeoutSeconds == nil ||
		req.OrphanReservationGraceSeconds == nil ||
		req.ManualNodeSelectionEnabled == nil ||
		req.ManualNodeUnavailablePolicy == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "scheduler policy payload is incomplete"})
		return SchedulerPolicy{}, false
	}
	return SchedulerPolicy{
		MaxActiveTasks:                *req.MaxActiveTasks,
		MaxActiveTasksPerNode:         *req.MaxActiveTasksPerNode,
		QueuedTimeoutSeconds:          *req.QueuedTimeoutSeconds,
		SchedulingTimeoutSeconds:      *req.SchedulingTimeoutSeconds,
		RunningTimeoutSeconds:         *req.RunningTimeoutSeconds,
		OrphanReservationGraceSeconds: *req.OrphanReservationGraceSeconds,
		ManualNodeSelectionEnabled:    *req.ManualNodeSelectionEnabled,
		ManualNodeUnavailablePolicy:   *req.ManualNodeUnavailablePolicy,
	}, true
}
