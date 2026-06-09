package nodes

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

type JoinTokenIssueRequest struct {
	Name             string
	ExpiresInMinutes int64
	MaxUses          *int64
	OSType           string
	NodeType         string
	CreatedBy        string
	BaseURL          string
}

type JoinTokenIssueResult struct {
	Token       string
	ExpiresAt   string
	OSType      string
	NodeType    string
	K3sManaged  bool
	JoinCommand string
}

type JoinRecordResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	UsedCount int64   `json:"used_count"`
	ExpiresAt string  `json:"expires_at"`
	RevokedAt *string `json:"revoked_at,omitempty"`
	CreatedAt string  `json:"created_at"`
	Status    string  `json:"status"`
}

type InstallReportResponse struct {
	ID          string           `json:"id"`
	NodeID      string           `json:"node_id,omitempty"`
	CandidateID string           `json:"candidate_id,omitempty"`
	JoinTokenID string           `json:"join_token_id,omitempty"`
	Hostname    string           `json:"hostname,omitempty"`
	IP          string           `json:"ip,omitempty"`
	OSType      string           `json:"os_type,omitempty"`
	NodeType    string           `json:"node_type,omitempty"`
	Phase       string           `json:"phase"`
	Status      string           `json:"status"`
	Summary     string           `json:"summary,omitempty"`
	Checks      []map[string]any `json:"checks"`
	LogsExcerpt string           `json:"logs_excerpt,omitempty"`
	Remediation string           `json:"remediation,omitempty"`
	StartedAt   *string          `json:"started_at,omitempty"`
	FinishedAt  *string          `json:"finished_at,omitempty"`
	CreatedAt   string           `json:"created_at"`
}

type DiscoveryCandidateResponse struct {
	ID                 string         `json:"id,omitempty"`
	ScanJobID          string         `json:"scan_job_id,omitempty"`
	Source             string         `json:"source,omitempty"`
	Hostname           string         `json:"hostname,omitempty"`
	IP                 string         `json:"ip"`
	OSType             string         `json:"os_type"`
	NodeType           string         `json:"node_type"`
	Status             string         `json:"status"`
	Reachability       string         `json:"reachability,omitempty"`
	Notes              string         `json:"notes,omitempty"`
	LastError          string         `json:"last_error,omitempty"`
	LastJoinTokenID    string         `json:"last_join_token_id,omitempty"`
	RegisteredNodeID   string         `json:"registered_node_id,omitempty"`
	ConfidenceScore    float64        `json:"confidence_score,omitempty"`
	ManagementProtocol string         `json:"management_protocol,omitempty"`
	OpenPorts          []int          `json:"open_ports,omitempty"`
	Evidence           map[string]any `json:"evidence,omitempty"`
	Metadata           map[string]any `json:"metadata,omitempty"`
	Onboarding         map[string]any `json:"onboarding,omitempty"`
	LastSeenAt         *string        `json:"last_seen_at,omitempty"`
	CreatedAt          string         `json:"created_at,omitempty"`
	UpdatedAt          string         `json:"updated_at,omitempty"`
}

type DiscoveryScanJobResponse struct {
	ID                string  `json:"id"`
	Subnet            string  `json:"subnet"`
	NodeType          string  `json:"node_type"`
	Status            string  `json:"status"`
	CandidateCount    int64   `json:"candidate_count"`
	ScannedCount      int64   `json:"scanned_count"`
	FailedCount       int64   `json:"failed_count"`
	ProgressPercent   float64 `json:"progress_percent"`
	ErrorMessage      string  `json:"error_message,omitempty"`
	CancelRequestedAt *string `json:"cancel_requested_at,omitempty"`
	CreatedAt         string  `json:"created_at"`
	FinishedAt        *string `json:"finished_at,omitempty"`
}

type DiscoveryCandidateListResponse struct {
	Items      []DiscoveryCandidateResponse `json:"items"`
	Pagination PaginationResponse           `json:"pagination"`
}

type PaginationResponse struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type DiscoveryScanHTTPRequest struct {
	Subnet   string `json:"subnet"`
	NodeType string `json:"node_type"`
}

type DiscoveryCandidateUpsertRequest struct {
	IP       string `json:"ip"`
	Hostname string `json:"hostname"`
	OSType   string `json:"os_type"`
	NodeType string `json:"node_type"`
	Notes    string `json:"notes"`
}

type DiscoveryInviteRequest struct {
	ExpiresInMinutes int64  `json:"expires_in_minutes"`
	MaxUses          *int64 `json:"max_uses"`
}

type K3sJoinConfigRequest struct {
	RegistrationToken string
	BaseURL           string
}

type K3sJoinConfigResponse struct {
	Enabled bool   `json:"enabled"`
	Server  string `json:"server"`
	Token   string `json:"token"`
	Version string `json:"version"`
}

type Handlers struct {
	DB                          *sql.DB
	NowMillis                   func(context.Context) int64
	BuildNode                   func(NodeRecord) (any, error)
	NodeDetail                  func(string) (any, error)
	DeleteNode                  func(string) error
	UpdateNodeLabels            func(context.Context, string, map[string]any) (any, error)
	SetNodeSchedulingState      func(string, bool, string, string) (any, error)
	IssueJoinToken              func(context.Context, JoinTokenIssueRequest) (JoinTokenIssueResult, error)
	UploadInstallReport         func(context.Context, AgentInstallReportUploadRequest, string) (InstallReportResponse, error)
	RegisterAgent               func(context.Context, AgentRegisterRequest) (AgentRegisterResponse, error)
	RecordAgentHeartbeat        func(context.Context, AgentHeartbeatPayload, string) error
	RecordAgentMetrics          func(context.Context, AgentMetricsPayload, string) error
	RecordAgentAccelerators     func(context.Context, AgentAcceleratorUploadRequest, string) error
	RecordAgentDiagnostics      func(context.Context, AgentDiagnosticsUploadRequest, string) error
	RecordAgentHardwareTopology func(context.Context, AgentHardwareTopologyUploadRequest, string) error
	ScanSubnet                  func(DiscoveryScanHTTPRequest) ([]DiscoveryCandidateResponse, error)
	CreateScanJob               func(context.Context, DiscoveryScanHTTPRequest, string) (DiscoveryScanJobResponse, error)
	FinishScanJob               func(string, string, int64, string) error
	GetScanJob                  func(string) (DiscoveryScanJobResponse, error)
	CancelScanJob               func(string) (DiscoveryScanJobResponse, error)
	ListScanJobs                func(int) ([]DiscoveryScanJobResponse, error)
	UpsertCandidate             func(DiscoveryCandidateResponse, bool) (DiscoveryCandidateResponse, error)
	GetCandidate                func(string) (DiscoveryCandidateResponse, error)
	ListCandidates              func(int, int, string) ([]DiscoveryCandidateResponse, int, error)
	IssueCandidateJoinToken     func(context.Context, DiscoveryCandidateResponse, DiscoveryInviteRequest, string, string) (JoinTokenIssueResult, DiscoveryCandidateResponse, error)
	ResolveK3sJoinConfig        func(context.Context, K3sJoinConfigRequest) (K3sJoinConfigResponse, error)
	AuditRecorder               shared.AuditRecorder
}

func (h Handlers) HandleNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.DB == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "node store is not configured"})
		return
	}
	if h.BuildNode == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "node response builder is not configured"})
		return
	}
	rows, err := ListNodes(h.DB)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	items := make([]any, 0, len(rows))
	for _, row := range rows {
		node, err := h.BuildNode(row)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		items = append(items, node)
	}
	httpapi.WriteJSON(w, http.StatusOK, items)
}

func (h Handlers) nowMillis(ctx context.Context) int64 {
	if h.NowMillis != nil {
		return h.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func isoMillis(value int64) string {
	return time.UnixMilli(value).UTC().Format(time.RFC3339Nano)
}

func isoMillisPtr(value int64) *string {
	if value <= 0 {
		return nil
	}
	text := isoMillis(value)
	return &text
}
