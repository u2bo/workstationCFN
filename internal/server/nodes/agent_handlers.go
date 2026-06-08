package nodes

import (
	"fmt"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
)

type AgentInstallReportUploadRequest struct {
	NodeID            string           `json:"node_id"`
	CandidateID       string           `json:"candidate_id"`
	RegistrationToken string           `json:"registration_token"`
	Hostname          string           `json:"hostname"`
	IP                string           `json:"ip"`
	OSType            string           `json:"os_type"`
	NodeType          string           `json:"node_type"`
	Phase             string           `json:"phase"`
	Status            string           `json:"status"`
	Summary           string           `json:"summary"`
	Checks            []map[string]any `json:"checks"`
	LogsExcerpt       string           `json:"logs_excerpt"`
	Remediation       string           `json:"remediation"`
	StartedAt         int64            `json:"started_at"`
	FinishedAt        int64            `json:"finished_at"`
}

type AgentRegisterRequest struct {
	RegistrationToken string `json:"registration_token"`
	Hostname          string `json:"hostname"`
	IP                string `json:"ip"`
	OS                string `json:"os"`
	OSVersion         string `json:"os_version"`
	Arch              string `json:"arch"`
	K8sNodeName       string `json:"k8s_node_name"`
	AgentVersion      string `json:"agent_version"`
	NodeType          string `json:"node_type"`
}

type AgentRegisterResponse struct {
	NodeID                   string `json:"node_id"`
	AgentToken               string `json:"agent_token"`
	HeartbeatIntervalSeconds int64  `json:"heartbeat_interval_seconds"`
	MetricsIntervalSeconds   int64  `json:"metrics_interval_seconds"`
	TopologyIntervalSeconds  int64  `json:"topology_interval_seconds"`
}

type AgentHeartbeatPayload map[string]any
type AgentMetricsPayload map[string]any

type AgentAcceleratorUploadRequest struct {
	NodeID       string           `json:"node_id"`
	Accelerators []map[string]any `json:"accelerators"`
}

type AgentDiagnosticsUploadRequest struct {
	NodeID string           `json:"node_id"`
	Checks []map[string]any `json:"checks"`
}

type AgentHardwareTopologyUploadRequest struct {
	NodeID            string            `json:"node_id"`
	Status            string            `json:"status"`
	CollectorVersion  string            `json:"collector_version"`
	Capabilities      map[string]string `json:"capabilities"`
	NUMANodes         []map[string]any  `json:"numa_nodes"`
	PCIeDevices       []map[string]any  `json:"pcie_devices"`
	NetworkInterfaces []map[string]any  `json:"network_interfaces"`
	DeviceLinks       []map[string]any  `json:"device_links"`
	Raw               map[string]any    `json:"raw"`
}

func (h Handlers) HandleAgentInstallReports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.UploadInstallReport == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "agent install report uploader is not configured"})
		return
	}
	var req AgentInstallReportUploadRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	result, err := h.UploadInstallReport(r.Context(), req, bearerToken(r))
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}

func (h Handlers) HandleAgentRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.RegisterAgent == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "agent register handler is not configured"})
		return
	}
	var req AgentRegisterRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	result, err := h.RegisterAgent(r.Context(), req)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSONStatus(w, http.StatusCreated, result)
}

func (h Handlers) HandleAgentHeartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.RecordAgentHeartbeat == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "agent heartbeat recorder is not configured"})
		return
	}
	var req AgentHeartbeatPayload
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.RecordAgentHeartbeat(r.Context(), req, bearerToken(r)); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h Handlers) HandleAgentMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.RecordAgentMetrics == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "agent metrics recorder is not configured"})
		return
	}
	var req AgentMetricsPayload
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.RecordAgentMetrics(r.Context(), req, bearerToken(r)); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h Handlers) HandleAgentAccelerators(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.RecordAgentAccelerators == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "agent accelerator recorder is not configured"})
		return
	}
	var req AgentAcceleratorUploadRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.RecordAgentAccelerators(r.Context(), req, bearerToken(r)); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h Handlers) HandleAgentDiagnostics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.RecordAgentDiagnostics == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "agent diagnostics recorder is not configured"})
		return
	}
	var req AgentDiagnosticsUploadRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.RecordAgentDiagnostics(r.Context(), req, bearerToken(r)); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h Handlers) HandleAgentHardwareTopology(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.RecordAgentHardwareTopology == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "agent hardware topology recorder is not configured"})
		return
	}
	var req AgentHardwareTopologyUploadRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.RecordAgentHardwareTopology(r.Context(), req, bearerToken(r)); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func bearerToken(r *http.Request) string {
	if r == nil {
		return ""
	}
	header := r.Header.Get("authorization")
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return strings.TrimSpace(header[7:])
	}
	return ""
}

func mapValue(value any) map[string]any {
	if typed, ok := value.(map[string]any); ok {
		return typed
	}
	return map[string]any{}
}

func numberValue(value any) float64 {
	switch typed := value.(type) {
	case nil:
		return 0
	case float64:
		return typed
	case float32:
		return float64(typed)
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	case int32:
		return float64(typed)
	case string:
		var parsed float64
		_, _ = fmt.Sscanf(strings.TrimSpace(typed), "%f", &parsed)
		return parsed
	default:
		return 0
	}
}
