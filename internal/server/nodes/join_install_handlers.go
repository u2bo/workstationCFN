package nodes

import (
	"database/sql"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

func (h Handlers) HandleJoinToken(w http.ResponseWriter, r *http.Request, actorID string) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.IssueJoinToken == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "join token issuer is not configured"})
		return
	}
	var req struct {
		Name             string `json:"name"`
		ExpiresInMinutes int64  `json:"expires_in_minutes"`
		MaxUses          *int64 `json:"max_uses"`
		OSType           string `json:"os_type"`
		NodeType         string `json:"node_type"`
	}
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if req.ExpiresInMinutes == 0 {
		req.ExpiresInMinutes = 1440
	}
	result, err := h.IssueJoinToken(r.Context(), JoinTokenIssueRequest{
		Name:             req.Name,
		ExpiresInMinutes: req.ExpiresInMinutes,
		MaxUses:          req.MaxUses,
		OSType:           NormalizeOSType(req.OSType),
		NodeType:         NormalizeNodeType(req.NodeType),
		CreatedBy:        actorID,
		BaseURL:          requestBaseURL(r),
	})
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if auditErr := h.recordAudit(r, shared.AuditEvent{
		Module:     "nodes",
		Action:     "create_join_token",
		ObjectType: "join_token",
		ObjectName: req.Name,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"name":        req.Name,
			"os_type":     result.OSType,
			"node_type":   result.NodeType,
			"k3s_managed": result.K3sManaged,
			"expires_at":  result.ExpiresAt,
		},
		Metadata: map[string]any{
			"actor_id": actorID,
		},
	}); auditErr != nil {
		httpapi.WriteError(w, auditErr)
		return
	}
	httpapi.WriteJSONStatus(w, http.StatusCreated, map[string]any{
		"token":        result.Token,
		"expires_at":   result.ExpiresAt,
		"os_type":      result.OSType,
		"node_type":    result.NodeType,
		"k3s_managed":  result.K3sManaged,
		"join_command": result.JoinCommand,
	})
}

func (h Handlers) HandleJoinRecords(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.DB == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "join token store is not configured"})
		return
	}
	records, err := ListAgentRegistrationTokens(h.DB, 20)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	nowMillis := h.nowMillis(r.Context())
	items := make([]JoinRecordResponse, 0, len(records))
	for _, record := range records {
		status := "pending"
		if record.RevokedAtMillis != nil {
			status = "revoked"
		} else if record.ExpiresAtMillis < nowMillis {
			status = "expired"
		} else if record.UsedCount > 0 {
			status = "used"
		}
		var revokedAt *string
		if record.RevokedAtMillis != nil {
			text := isoMillis(*record.RevokedAtMillis)
			revokedAt = &text
		}
		items = append(items, JoinRecordResponse{
			ID:        record.ID,
			Name:      record.Name,
			UsedCount: record.UsedCount,
			ExpiresAt: isoMillis(record.ExpiresAtMillis),
			RevokedAt: revokedAt,
			CreatedAt: isoMillis(record.CreatedAtMillis),
			Status:    status,
		})
	}
	httpapi.WriteJSON(w, http.StatusOK, items)
}

func (h Handlers) HandleAgentK3sJoinConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.ResolveK3sJoinConfig == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "k3s join config resolver is not configured"})
		return
	}
	var req struct {
		RegistrationToken string `json:"registration_token"`
		Server            string `json:"server"`
	}
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	baseURL := strings.TrimSpace(req.Server)
	if baseURL == "" {
		baseURL = requestBaseURL(r)
	}
	result, err := h.ResolveK3sJoinConfig(r.Context(), K3sJoinConfigRequest{
		RegistrationToken: req.RegistrationToken,
		BaseURL:           baseURL,
	})
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}

func (h Handlers) HandleNodeInstallReports(w http.ResponseWriter, r *http.Request, nodeID string) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.DB == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "install report store is not configured"})
		return
	}
	nodeID = strings.TrimSpace(strings.Trim(nodeID, "/"))
	if nodeID == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "node not found"})
		return
	}
	if _, err := GetNode(h.DB, nodeID); err != nil {
		if err == sql.ErrNoRows {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "node not found"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	records, err := ListAgentInstallReportsByNode(h.DB, nodeID, 20)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"items": InstallReportResponsesFromRecords(records)})
}

func (h Handlers) HandleCandidateInstallReports(w http.ResponseWriter, r *http.Request, candidateID string) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.DB == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "install report store is not configured"})
		return
	}
	candidateID = strings.TrimSpace(strings.Trim(candidateID, "/"))
	if candidateID == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "candidate not found"})
		return
	}
	records, err := ListAgentInstallReportsByCandidate(h.DB, candidateID, 20)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"items": InstallReportResponsesFromRecords(records)})
}

func InstallReportResponsesFromRecords(records []AgentInstallReportRecord) []InstallReportResponse {
	items := make([]InstallReportResponse, 0, len(records))
	for _, record := range records {
		items = append(items, InstallReportResponseFromRecord(record))
	}
	return items
}

func InstallReportResponseFromRecord(record AgentInstallReportRecord) InstallReportResponse {
	return InstallReportResponse{
		ID:          record.ID,
		NodeID:      record.NodeID,
		CandidateID: record.CandidateID,
		JoinTokenID: record.JoinTokenID,
		Hostname:    record.Hostname,
		IP:          record.IP,
		OSType:      record.OSType,
		NodeType:    record.NodeType,
		Phase:       record.Phase,
		Status:      record.Status,
		Summary:     record.Summary,
		Checks:      record.Checks,
		LogsExcerpt: record.LogsExcerpt,
		Remediation: record.Remediation,
		StartedAt:   isoMillisPtr(record.StartedAtMs),
		FinishedAt:  isoMillisPtr(record.FinishedAtMs),
		CreatedAt:   isoMillis(record.CreatedAtMs),
	}
}

func requestBaseURL(r *http.Request) string {
	if r != nil && strings.TrimSpace(r.Host) != "" {
		return "http://" + r.Host
	}
	return "http://localhost:63382"
}
