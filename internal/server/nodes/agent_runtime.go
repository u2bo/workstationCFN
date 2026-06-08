package nodes

import (
	"context"
	"database/sql"
	"strings"

	"workstation-cfn/internal/server/httpapi"
)

type AgentRuntime struct {
	DB                      *sql.DB
	NowMillis               func(context.Context) int64
	TokenNowMillis          func() int64
	NewID                   func(prefix string) (string, error)
	NewToken                func(prefix string) (string, error)
	HashToken               func(string) string
	AgentAuthorizedToken    func(nodeID, token string) bool
	EnsureNodeInDefaultPool func(context.Context, string) error
}

func (r AgentRuntime) UploadInstallReport(ctx context.Context, req AgentInstallReportUploadRequest, bearerToken string) (InstallReportResponse, error) {
	req.NodeID = strings.TrimSpace(req.NodeID)
	req.CandidateID = strings.TrimSpace(req.CandidateID)

	joinTokenID, err := r.resolveRegistrationTokenID(req.RegistrationToken)
	if err != nil {
		return InstallReportResponse{}, err
	}
	if req.NodeID == "" && joinTokenID == "" {
		return InstallReportResponse{}, httpapi.HTTPError{Status: 401, Code: "UNAUTHORIZED", Message: "agent token or registration token is required"}
	}
	if req.NodeID != "" && !r.agentAuthorizedToken(req.NodeID, bearerToken) {
		return InstallReportResponse{}, httpapi.HTTPError{Status: 401, Code: "UNAUTHORIZED", Message: "invalid agent token"}
	}
	if req.CandidateID == "" && joinTokenID != "" {
		req.CandidateID = r.discoveryCandidateIDForJoinToken(joinTokenID)
	}

	normalized := NormalizeInstallReportInput(InstallReportInput{
		NodeID:       req.NodeID,
		CandidateID:  req.CandidateID,
		Hostname:     req.Hostname,
		IP:           req.IP,
		OSType:       req.OSType,
		NodeType:     req.NodeType,
		Phase:        req.Phase,
		Status:       req.Status,
		Summary:      req.Summary,
		Checks:       req.Checks,
		LogsExcerpt:  req.LogsExcerpt,
		Remediation:  req.Remediation,
		StartedAtMs:  req.StartedAt,
		FinishedAtMs: req.FinishedAt,
	})

	reportID, err := r.newID("air")
	if err != nil {
		return InstallReportResponse{}, err
	}
	record, err := CreateAgentInstallReport(r.DB, AgentInstallReportRecord{
		ID:           reportID,
		NodeID:       normalized.NodeID,
		CandidateID:  normalized.CandidateID,
		JoinTokenID:  joinTokenID,
		Hostname:     normalized.Hostname,
		IP:           normalized.IP,
		OSType:       normalized.OSType,
		NodeType:     normalized.NodeType,
		Phase:        normalized.Phase,
		Status:       normalized.Status,
		Summary:      normalized.Summary,
		Checks:       normalized.Checks,
		LogsExcerpt:  normalized.LogsExcerpt,
		Remediation:  normalized.Remediation,
		StartedAtMs:  normalized.StartedAtMs,
		FinishedAtMs: normalized.FinishedAtMs,
		CreatedAtMs:  r.nowMillis(ctx),
	})
	if err != nil {
		return InstallReportResponse{}, err
	}
	return InstallReportResponseFromRecord(record), nil
}

func (r AgentRuntime) RegisterAgent(ctx context.Context, req AgentRegisterRequest) (AgentRegisterResponse, error) {
	tokenID, err := r.validateRegistrationToken(req.RegistrationToken)
	if err != nil {
		return AgentRegisterResponse{}, err
	}
	now := r.nowMillis(ctx)
	nodeID, err := r.newID("node")
	if err != nil {
		return AgentRegisterResponse{}, err
	}
	agentToken, err := r.newToken("agent")
	if err != nil {
		return AgentRegisterResponse{}, err
	}
	diagnosticID, err := r.newID("diag")
	if err != nil {
		return AgentRegisterResponse{}, err
	}
	name := strings.TrimSpace(req.Hostname)
	if name == "" {
		name = nodeID
	}
	if err := RegisterAgentNode(r.DB, RegisterAgentNodeRequest{
		NodeID:             nodeID,
		Name:               name,
		Hostname:           req.Hostname,
		IP:                 req.IP,
		OS:                 req.OS,
		OSVersion:          req.OSVersion,
		Arch:               req.Arch,
		NodeType:           req.NodeType,
		K3sNodeName:        req.K8sNodeName,
		AgentVersion:       req.AgentVersion,
		AgentTokenHash:     r.hashToken(agentToken),
		DiagnosticID:       diagnosticID,
		DiagnosticMessage:  "Agent registered and online",
		DiagnosticSeverity: "info",
		NowMillis:          now,
	}); err != nil {
		return AgentRegisterResponse{}, err
	}
	if err := r.ensureNodeInDefaultPool(ctx, nodeID); err != nil {
		return AgentRegisterResponse{}, err
	}
	_ = ConsumeAgentRegistrationToken(r.DB, tokenID)
	_ = MarkDiscoveryCandidateRegistered(r.DB, MarkDiscoveryCandidateRegisteredRequest{
		TokenID:   tokenID,
		NodeID:    nodeID,
		NowMillis: now,
		Hostname:  req.Hostname,
		IP:        req.IP,
		OSType:    req.OS,
		NodeType:  req.NodeType,
	})
	return AgentRegisterResponse{
		NodeID:                   nodeID,
		AgentToken:               agentToken,
		HeartbeatIntervalSeconds: 15,
		MetricsIntervalSeconds:   30,
		TopologyIntervalSeconds:  600,
	}, nil
}

func (r AgentRuntime) validateRegistrationToken(registrationToken string) (string, error) {
	result, err := ValidateAgentRegistrationTokenForRegistration(r.DB, r.hashToken(registrationToken), r.tokenNowMillis())
	if result.Invalid {
		return "", httpapi.HTTPError{Status: 401, Code: "INVALID_JOIN_TOKEN", Message: "invalid join token"}
	}
	if err != nil {
		return "", err
	}
	return result.ID, nil
}

func (r AgentRuntime) resolveRegistrationTokenID(registrationToken string) (string, error) {
	registrationToken = strings.TrimSpace(registrationToken)
	if registrationToken == "" {
		return "", nil
	}
	result, err := ResolveAgentRegistrationTokenID(r.DB, r.hashToken(registrationToken), r.tokenNowMillis())
	if result.Invalid {
		return "", httpapi.HTTPError{Status: 401, Code: "INVALID_JOIN_TOKEN", Message: "invalid join token"}
	}
	if err != nil {
		return "", err
	}
	return result.ID, nil
}

func (r AgentRuntime) discoveryCandidateIDForJoinToken(joinTokenID string) string {
	candidateID, _ := DiscoveryCandidateIDForJoinToken(r.DB, joinTokenID)
	return candidateID
}

func (r AgentRuntime) nowMillis(ctx context.Context) int64 {
	if r.NowMillis != nil {
		return r.NowMillis(ctx)
	}
	return 0
}

func (r AgentRuntime) tokenNowMillis() int64 {
	if r.TokenNowMillis != nil {
		return r.TokenNowMillis()
	}
	return 0
}

func (r AgentRuntime) newID(prefix string) (string, error) {
	if r.NewID == nil {
		return "", errRequired("new id generator")
	}
	return r.NewID(prefix)
}

func (r AgentRuntime) newToken(prefix string) (string, error) {
	if r.NewToken == nil {
		return "", errRequired("new token generator")
	}
	return r.NewToken(prefix)
}

func (r AgentRuntime) hashToken(token string) string {
	if r.HashToken == nil {
		return token
	}
	return r.HashToken(token)
}

func (r AgentRuntime) agentAuthorizedToken(nodeID, token string) bool {
	if r.AgentAuthorizedToken == nil {
		return false
	}
	return r.AgentAuthorizedToken(nodeID, token)
}

func (r AgentRuntime) ensureNodeInDefaultPool(ctx context.Context, nodeID string) error {
	if r.EnsureNodeInDefaultPool == nil {
		return nil
	}
	return r.EnsureNodeInDefaultPool(ctx, nodeID)
}
