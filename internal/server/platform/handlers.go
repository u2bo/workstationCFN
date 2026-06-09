package platform

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

type Handlers struct {
	IssueJoinToken  func(context.Context, JoinTokenIssueRequest) (JoinTokenIssueResult, error)
	SQLDB           *sql.DB
	Env             RuntimeEnvironment
	Version         string
	StartedAtMillis int64
	Preflight       func(context.Context, RuntimeEnvironment) PreflightReport
	Components      func(context.Context, RuntimeEnvironment) []ComponentStatus
	K3sStatus       func(context.Context, RuntimeEnvironment) map[string]any
	NowMillis       func(context.Context) int64
	NewID           func(prefix string) (string, error)
	AuditRecorder   shared.AuditRecorder
}

func (h Handlers) HandleDeployOptions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, buildDeployOptionsResponse(DeployBaseURL(r.Host, "")))
}

func (h Handlers) HandleDeployPlan(w http.ResponseWriter, r *http.Request, actorID string) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}

	var req DeployPlanRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	targetKind := strings.TrimSpace(req.TargetKind)
	action := strings.TrimSpace(strings.ToLower(req.Action))
	osType := normalizeOSType(req.OSType)
	if targetKind != "control-plane" && targetKind != "agent" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_TARGET_KIND", Message: "target_kind must be control-plane or agent"})
		return
	}
	if action == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_ACTION", Message: "action is required"})
		return
	}
	if !ActionAllowed(targetKind, osType, action) {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "UNSUPPORTED_ACTION", Message: "action is not supported for the selected target"})
		return
	}

	base := DeployBaseURL(r.Host, req.ServerURL)
	if req.Port == 0 {
		req.Port = 63382
	}
	if req.WaitTimeoutSeconds == 0 {
		req.WaitTimeoutSeconds = 180
	}
	if req.ExpiresInMinutes == 0 {
		req.ExpiresInMinutes = 1440
	}

	var (
		plan DeployPlanResponse
		err  error
	)
	switch targetKind {
	case "control-plane":
		plan = buildControlPlanePlan(base, osType, action, req)
	case "agent":
		plan, err = h.buildAgentPlan(r.Context(), actorID, base, osType, action, req)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
	}
	httpapi.WriteJSON(w, http.StatusOK, plan)
}

func normalizeOSType(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), "windows") {
		return "windows"
	}
	return "linux"
}
