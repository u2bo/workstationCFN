package nodes

import (
	"database/sql"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

func (h Handlers) HandleNodeRoute(w http.ResponseWriter, r *http.Request, actorID string) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/nodes/")
	if strings.HasSuffix(rest, "/install-reports") && r.Method == http.MethodGet {
		h.HandleNodeInstallReports(w, r, strings.TrimSuffix(rest, "/install-reports"))
		return
	}
	if r.Method == http.MethodDelete {
		if h.DeleteNode == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "node delete handler is not configured"})
			return
		}
		if err := h.DeleteNode(rest); err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, shared.AuditEvent{
			Module:     "nodes",
			Action:     "delete",
			ObjectType: "node",
			ObjectID:   strings.Trim(rest, "/"),
			Result:     shared.AuditResultSuccess,
			Metadata:   map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	if strings.HasSuffix(rest, "/labels") && r.Method == http.MethodPatch {
		if h.UpdateNodeLabels == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "node label updater is not configured"})
			return
		}
		var req struct {
			Labels map[string]any `json:"labels"`
		}
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		node, err := h.UpdateNodeLabels(r.Context(), strings.TrimSuffix(rest, "/labels"), req.Labels)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		nodeID := strings.TrimSuffix(rest, "/labels")
		if auditErr := h.recordAudit(r, shared.AuditEvent{
			Module:     "nodes",
			Action:     "update",
			ObjectType: "node",
			ObjectID:   nodeID,
			ObjectName: auditObjectName(node),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"labels": req.Labels,
			},
			Metadata: map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, node)
		return
	}
	if strings.HasSuffix(rest, "/isolate") && r.Method == http.MethodPost {
		if h.SetNodeSchedulingState == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "node scheduling state handler is not configured"})
			return
		}
		var req struct {
			Reason string `json:"reason"`
		}
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		node, err := h.SetNodeSchedulingState(strings.TrimSuffix(rest, "/isolate"), true, req.Reason, actorID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		nodeID := strings.TrimSuffix(rest, "/isolate")
		if auditErr := h.recordAudit(r, shared.AuditEvent{
			Module:     "nodes",
			Action:     "isolate",
			ObjectType: "node",
			ObjectID:   nodeID,
			ObjectName: auditObjectName(node),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"scheduling_state": "isolated",
				"reason":           req.Reason,
			},
			Metadata: map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, node)
		return
	}
	if strings.HasSuffix(rest, "/restore") && r.Method == http.MethodPost {
		if h.SetNodeSchedulingState == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "node scheduling state handler is not configured"})
			return
		}
		var req map[string]any
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		node, err := h.SetNodeSchedulingState(strings.TrimSuffix(rest, "/restore"), false, "", actorID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		nodeID := strings.TrimSuffix(rest, "/restore")
		if auditErr := h.recordAudit(r, shared.AuditEvent{
			Module:     "nodes",
			Action:     "restore",
			ObjectType: "node",
			ObjectID:   nodeID,
			ObjectName: auditObjectName(node),
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"scheduling_state": "active",
			},
			Metadata: map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, node)
		return
	}
	if h.NodeDetail == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "node detail handler is not configured"})
		return
	}
	node, err := h.NodeDetail(rest)
	if err != nil {
		if err == sql.ErrNoRows {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "node not found"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, node)
}
