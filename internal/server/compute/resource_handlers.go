package compute

import (
	"context"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

type QueueHandlers struct {
	ListQueues     func(context.Context) (map[string]any, error)
	CreateQueue    func(context.Context, QueueRequest) (map[string]any, error)
	GetQueue       func(context.Context, string) (map[string]any, error)
	UpdateQueue    func(context.Context, string, QueueRequest) (map[string]any, error)
	SetQueueStatus func(context.Context, string, string) (map[string]any, error)
	DeleteQueue    func(context.Context, string) error
	AuditRecorder  shared.AuditRecorder
}

type ReservationHandlers struct {
	ListReservations     func() ([]ReservationRecord, error)
	ListNodeReservations func(string) ([]ReservationRecord, error)
}

type PoolHandlers struct {
	ListPools        func(context.Context) (map[string]any, error)
	CreatePool       func(context.Context, string, PoolRequest) (map[string]any, error)
	GetPool          func(context.Context, string) (map[string]any, error)
	UpdatePool       func(context.Context, string, PoolRequest) (map[string]any, error)
	DeletePool       func(context.Context, string) error
	ListPoolNodes    func(context.Context, string) ([]any, error)
	ReplacePoolNodes func(context.Context, string, []string) (map[string]any, error)
	AddNode          func(context.Context, string, string) (map[string]any, error)
	RemoveNode       func(context.Context, string, string) (map[string]any, error)
	AuditRecorder    shared.AuditRecorder
}

type QuotaHandlers struct {
	ListQuotas    func(context.Context) (map[string]any, error)
	CreateQuota   func(context.Context, string, QuotaRequest) (map[string]any, error)
	GetQuota      func(context.Context, string) (map[string]any, error)
	UpdateQuota   func(context.Context, string, QuotaRequest) (map[string]any, error)
	DeleteQuota   func(context.Context, string) error
	AuditRecorder shared.AuditRecorder
}

func (h QueueHandlers) HandleQueues(w http.ResponseWriter, r *http.Request, viewAllowed, createAllowed bool) {
	switch r.Method {
	case http.MethodGet:
		if !viewAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.ListQueues == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute queue list is not configured"})
			return
		}
		items, err := h.ListQueues(r.Context())
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, items)
	case http.MethodPost:
		if !createAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.CreateQueue == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute queue create is not configured"})
			return
		}
		var req QueueRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		item, err := h.CreateQueue(r.Context(), req)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_queues",
			Action:     "create",
			ObjectType: "compute_queue",
			ObjectID:   auditMapID(item, ""),
			ObjectName: auditFirstNonEmpty(auditMapName(item), req.Name),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"name":             req.Name,
				"status":           req.Status,
				"priority":         req.Priority,
				"max_active_tasks": req.MaxActiveTasks,
				"compute_pool_id":  req.ComputePoolID,
			},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, item)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h QueueHandlers) HandleQueueRoute(w http.ResponseWriter, r *http.Request, viewAllowed, updateAllowed, deleteAllowed, pauseAllowed bool) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/compute-queues/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) == 0 || parts[0] == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute queue not found"})
		return
	}
	queueID := parts[0]
	if len(parts) == 2 && parts[1] == "pause" && r.Method == http.MethodPost {
		if !pauseAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.SetQueueStatus == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute queue status update is not configured"})
			return
		}
		item, err := h.SetQueueStatus(r.Context(), queueID, "paused")
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_queues",
			Action:     "pause",
			ObjectType: "compute_queue",
			ObjectID:   queueID,
			ObjectName: auditMapName(item),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"status": "paused",
			},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, item)
		return
	}
	if len(parts) == 2 && parts[1] == "resume" && r.Method == http.MethodPost {
		if !pauseAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.SetQueueStatus == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute queue status update is not configured"})
			return
		}
		item, err := h.SetQueueStatus(r.Context(), queueID, "active")
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_queues",
			Action:     "resume",
			ObjectType: "compute_queue",
			ObjectID:   queueID,
			ObjectName: auditMapName(item),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"status": "active",
			},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, item)
		return
	}
	if len(parts) != 1 {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute queue route not found"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !viewAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.GetQueue == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute queue detail is not configured"})
			return
		}
		item, err := h.GetQueue(r.Context(), queueID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, item)
	case http.MethodPatch:
		if !updateAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.UpdateQueue == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute queue update is not configured"})
			return
		}
		var req QueueRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		item, err := h.UpdateQueue(r.Context(), queueID, req)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_queues",
			Action:     "update",
			ObjectType: "compute_queue",
			ObjectID:   queueID,
			ObjectName: auditFirstNonEmpty(auditMapName(item), req.Name),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"name":             req.Name,
				"status":           req.Status,
				"priority":         req.Priority,
				"max_active_tasks": req.MaxActiveTasks,
				"compute_pool_id":  req.ComputePoolID,
			},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, item)
	case http.MethodDelete:
		if !deleteAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.DeleteQueue == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute queue delete is not configured"})
			return
		}
		if err := h.DeleteQueue(r.Context(), queueID); err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_queues",
			Action:     "delete",
			ObjectType: "compute_queue",
			ObjectID:   queueID,
			Result:     shared.AuditResultSuccess,
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h ReservationHandlers) HandleReservations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.ListReservations == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute reservations are not configured"})
		return
	}
	items, err := h.ListReservations()
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, reservationCollection(items))
}

func (h ReservationHandlers) HandleNodeReservations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.ListNodeReservations == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "node compute reservations are not configured"})
		return
	}
	nodeID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/nodes/"), "/compute-reservations")
	nodeID = strings.TrimSpace(strings.Trim(nodeID, "/"))
	if nodeID == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "node not found"})
		return
	}
	items, err := h.ListNodeReservations(nodeID)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, reservationCollection(items))
}

func (h PoolHandlers) HandlePools(w http.ResponseWriter, r *http.Request, viewAllowed, createAllowed bool, actorID string) {
	switch r.Method {
	case http.MethodGet:
		if !viewAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.ListPools == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute pool list is not configured"})
			return
		}
		items, err := h.ListPools(r.Context())
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, items)
	case http.MethodPost:
		if !createAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.CreatePool == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute pool create is not configured"})
			return
		}
		var req PoolRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		item, err := h.CreatePool(r.Context(), actorID, req)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_pools",
			Action:     "create",
			ObjectType: "compute_pool",
			ObjectID:   auditMapID(item, ""),
			ObjectName: auditFirstNonEmpty(auditMapName(item), req.Name),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"name":                req.Name,
				"pool_type":           req.PoolType,
				"status":              req.Status,
				"max_active_tasks":    req.MaxActiveTasks,
				"schedulable":         req.Schedulable,
				"maintenance_enabled": req.MaintenanceEnabled,
				"default_queue_id":    req.DefaultQueueID,
			},
			Metadata: map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, item)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h PoolHandlers) HandlePoolRoute(w http.ResponseWriter, r *http.Request, viewAllowed, updateAllowed, deleteAllowed, nodesUpdateAllowed bool) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/compute-pools/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) == 0 || parts[0] == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute pool not found"})
		return
	}
	poolID := parts[0]
	if len(parts) >= 2 && parts[1] == "nodes" {
		h.handlePoolNodes(w, r, poolID, parts[1:], viewAllowed, nodesUpdateAllowed)
		return
	}
	if len(parts) != 1 {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute pool route not found"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		if !viewAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.GetPool == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute pool detail is not configured"})
			return
		}
		item, err := h.GetPool(r.Context(), poolID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, item)
	case http.MethodPatch:
		if !updateAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.UpdatePool == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute pool update is not configured"})
			return
		}
		var req PoolRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		item, err := h.UpdatePool(r.Context(), poolID, req)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_pools",
			Action:     "update",
			ObjectType: "compute_pool",
			ObjectID:   poolID,
			ObjectName: auditFirstNonEmpty(auditMapName(item), req.Name),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"name":                req.Name,
				"pool_type":           req.PoolType,
				"status":              req.Status,
				"max_active_tasks":    req.MaxActiveTasks,
				"schedulable":         req.Schedulable,
				"maintenance_enabled": req.MaintenanceEnabled,
				"default_queue_id":    req.DefaultQueueID,
			},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, item)
	case http.MethodDelete:
		if !deleteAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.DeletePool == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute pool delete is not configured"})
			return
		}
		if err := h.DeletePool(r.Context(), poolID); err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_pools",
			Action:     "delete",
			ObjectType: "compute_pool",
			ObjectID:   poolID,
			Result:     shared.AuditResultSuccess,
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h PoolHandlers) handlePoolNodes(w http.ResponseWriter, r *http.Request, poolID string, parts []string, viewAllowed, nodesUpdateAllowed bool) {
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			if !viewAllowed {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
				return
			}
			if h.ListPoolNodes == nil {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute pool nodes are not configured"})
				return
			}
			nodes, err := h.ListPoolNodes(r.Context(), poolID)
			if err != nil {
				httpapi.WriteError(w, err)
				return
			}
			httpapi.WriteJSON(w, http.StatusOK, map[string]any{"items": nodes})
		case http.MethodPut:
			if !nodesUpdateAllowed {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
				return
			}
			if h.ReplacePoolNodes == nil {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute pool node replacement is not configured"})
				return
			}
			var req struct {
				NodeIDs []string `json:"node_ids"`
			}
			if !httpapi.DecodeJSON(w, r, &req) {
				return
			}
			item, err := h.ReplacePoolNodes(r.Context(), poolID, req.NodeIDs)
			if err != nil {
				httpapi.WriteError(w, err)
				return
			}
			if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
				Module:     "compute_pools",
				Action:     "update_nodes",
				ObjectType: "compute_pool",
				ObjectID:   poolID,
				ObjectName: auditMapName(item),
				Result:     shared.AuditResultSuccess,
				ChangeSummary: map[string]any{
					"node_ids": req.NodeIDs,
				},
			}); auditErr != nil {
				httpapi.WriteError(w, auditErr)
				return
			}
			httpapi.WriteJSON(w, http.StatusOK, item)
		default:
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		}
		return
	}
	if len(parts) == 2 {
		nodeID := strings.TrimSpace(parts[1])
		switch r.Method {
		case http.MethodPost:
			if !nodesUpdateAllowed {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
				return
			}
			if h.AddNode == nil {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute pool node add is not configured"})
				return
			}
			item, err := h.AddNode(r.Context(), poolID, nodeID)
			if err != nil {
				httpapi.WriteError(w, err)
				return
			}
			if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
				Module:     "compute_pools",
				Action:     "add_node",
				ObjectType: "compute_pool",
				ObjectID:   poolID,
				ObjectName: auditMapName(item),
				Result:     shared.AuditResultSuccess,
				ChangeSummary: map[string]any{
					"node_id": nodeID,
				},
			}); auditErr != nil {
				httpapi.WriteError(w, auditErr)
				return
			}
			httpapi.WriteJSON(w, http.StatusOK, item)
		case http.MethodDelete:
			if !nodesUpdateAllowed {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
				return
			}
			if h.RemoveNode == nil {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute pool node remove is not configured"})
				return
			}
			item, err := h.RemoveNode(r.Context(), poolID, nodeID)
			if err != nil {
				httpapi.WriteError(w, err)
				return
			}
			if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
				Module:     "compute_pools",
				Action:     "remove_node",
				ObjectType: "compute_pool",
				ObjectID:   poolID,
				ObjectName: auditMapName(item),
				Result:     shared.AuditResultSuccess,
				ChangeSummary: map[string]any{
					"node_id": nodeID,
				},
			}); auditErr != nil {
				httpapi.WriteError(w, auditErr)
				return
			}
			httpapi.WriteJSON(w, http.StatusOK, item)
		default:
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		}
		return
	}
	httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute pool nodes route not found"})
}

func (h QuotaHandlers) HandleQuotas(w http.ResponseWriter, r *http.Request, viewAllowed, createAllowed bool, actorID string) {
	switch r.Method {
	case http.MethodGet:
		if !viewAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.ListQuotas == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute quota list is not configured"})
			return
		}
		items, err := h.ListQuotas(r.Context())
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, items)
	case http.MethodPost:
		if !createAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.CreateQuota == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute quota create is not configured"})
			return
		}
		var req QuotaRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		item, err := h.CreateQuota(r.Context(), actorID, req)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_quotas",
			Action:     "create",
			ObjectType: "compute_quota",
			ObjectID:   auditMapID(item, ""),
			ObjectName: auditFirstNonEmpty(auditMapName(item), req.Name),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"name":         req.Name,
				"subject_type": req.SubjectType,
				"subject_id":   req.SubjectID,
				"scope_type":   req.ScopeType,
				"queue_id":     req.QueueID,
				"pool_id":      req.PoolID,
				"status":       req.Status,
			},
			Metadata: map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, item)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h QuotaHandlers) HandleQuotaRoute(w http.ResponseWriter, r *http.Request, viewAllowed, updateAllowed, deleteAllowed bool) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/compute-quotas/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) != 1 || parts[0] == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "QUOTA_POLICY_NOT_FOUND", Message: "compute quota policy not found"})
		return
	}
	quotaID := parts[0]
	switch r.Method {
	case http.MethodGet:
		if !viewAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.GetQuota == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute quota detail is not configured"})
			return
		}
		item, err := h.GetQuota(r.Context(), quotaID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, item)
	case http.MethodPatch:
		if !updateAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.UpdateQuota == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute quota update is not configured"})
			return
		}
		var req QuotaRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		item, err := h.UpdateQuota(r.Context(), quotaID, req)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_quotas",
			Action:     "update",
			ObjectType: "compute_quota",
			ObjectID:   quotaID,
			ObjectName: auditFirstNonEmpty(auditMapName(item), req.Name),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"name":         req.Name,
				"subject_type": req.SubjectType,
				"subject_id":   req.SubjectID,
				"scope_type":   req.ScopeType,
				"queue_id":     req.QueueID,
				"pool_id":      req.PoolID,
				"status":       req.Status,
			},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, item)
	case http.MethodDelete:
		if !deleteAllowed {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		if h.DeleteQuota == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "compute quota delete is not configured"})
			return
		}
		if err := h.DeleteQuota(r.Context(), quotaID); err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := recordComputeAudit(r, h.AuditRecorder, shared.AuditEvent{
			Module:     "compute_quotas",
			Action:     "delete",
			ObjectType: "compute_quota",
			ObjectID:   quotaID,
			Result:     shared.AuditResultSuccess,
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}
