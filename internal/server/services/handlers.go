package services

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

type Handlers struct {
	DB             *sql.DB
	BuildService   func(ServiceInstanceRecord) (any, error)
	CreateService  func(context.Context, DeployRequestInput, string) (any, error)
	ValidateDeploy func(context.Context, DeployRequestInput) (any, error)
	ServiceDetail  func(string) (any, error)
	ServiceLogs    func(string, int) (any, error)
	ServiceEvents  func(string, int) (any, error)
	ServiceAction  func(string, string, string) (any, error)
	AuditRecorder  shared.AuditRecorder
}

func (h Handlers) HandleServices(w http.ResponseWriter, r *http.Request, actorID string) {
	switch r.Method {
	case http.MethodGet:
		if h.DB == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service store is not configured"})
			return
		}
		if h.BuildService == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service response builder is not configured"})
			return
		}
		rows, err := ListServiceInstances(h.DB)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		items := make([]any, 0, len(rows))
		for _, row := range rows {
			service, err := h.BuildService(row)
			if err != nil {
				httpapi.WriteError(w, err)
				return
			}
			items = append(items, service)
		}
		httpapi.WriteJSON(w, http.StatusOK, items)
	case http.MethodPost:
		if h.CreateService == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service creator is not configured"})
			return
		}
		var req DeployRequestInput
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		result, err := h.CreateService(r.Context(), req, actorID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		serviceName := firstNonEmptyString(serviceResultName(result), deployRequestServiceName(req))
		if auditErr := h.recordAudit(r, shared.AuditEvent{
			Module:     "services",
			Action:     "deploy",
			ObjectType: "service",
			ObjectID:   serviceResultID(result),
			ObjectName: serviceName,
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"template_id":     req.TemplateID,
				"node_id":         req.NodeID,
				"pool_id":         req.PoolID,
				"scheduling_mode": req.SchedulingMode,
				"name":            serviceName,
			},
			Metadata: map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, result)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h Handlers) HandleDeployValidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.ValidateDeploy == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service deploy validator is not configured"})
		return
	}
	var req DeployRequestInput
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	result, err := h.ValidateDeploy(r.Context(), req)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}

func (h Handlers) HandleServiceRoute(w http.ResponseWriter, r *http.Request, actorID string) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/services/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "service not found"})
		return
	}
	serviceID := parts[0]

	if len(parts) == 2 && parts[1] == "logs" && r.Method == http.MethodGet {
		if h.ServiceLogs == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service logs reader is not configured"})
			return
		}
		tail := 200
		if raw := strings.TrimSpace(r.URL.Query().Get("tail")); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				tail = parsed
			}
		}
		lines, err := h.ServiceLogs(serviceID, tail)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]any{"lines": lines})
		return
	}

	if len(parts) == 2 && parts[1] == "events" && r.Method == http.MethodGet {
		if h.ServiceEvents == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service events reader is not configured"})
			return
		}
		events, err := h.ServiceEvents(serviceID, 50)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, events)
		return
	}

	if len(parts) == 2 && (parts[1] == "start" || parts[1] == "stop" || parts[1] == "restart") && r.Method == http.MethodPost {
		if h.ServiceAction == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service action handler is not configured"})
			return
		}
		result, err := h.ServiceAction(serviceID, parts[1], actorID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, shared.AuditEvent{
			Module:     "services",
			Action:     parts[1],
			ObjectType: "service",
			ObjectID:   serviceID,
			ObjectName: serviceResultName(result),
			Result:     shared.AuditResultSuccess,
			Metadata:   map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, result)
		return
	}

	if len(parts) == 1 && r.Method == http.MethodDelete {
		if h.ServiceAction == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service action handler is not configured"})
			return
		}
		result, err := h.ServiceAction(serviceID, "delete", actorID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, shared.AuditEvent{
			Module:     "services",
			Action:     "delete",
			ObjectType: "service",
			ObjectID:   serviceID,
			ObjectName: serviceResultName(result),
			Result:     shared.AuditResultSuccess,
			Metadata:   map[string]any{"actor_id": actorID},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, result)
		return
	}

	if len(parts) == 1 && r.Method == http.MethodGet {
		if h.ServiceDetail == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service detail reader is not configured"})
			return
		}
		service, err := h.ServiceDetail(serviceID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, service)
		return
	}

	httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "service route not found"})
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
