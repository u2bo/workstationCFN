package main

import (
	"context"

	servernodes "workstation-cfn/internal/server/nodes"
)

type discoveryScanRequest = servernodes.DiscoveryScanHTTPRequest
type discoveryCandidate = servernodes.DiscoveryCandidateResponse
type discoveryScanJob = servernodes.DiscoveryScanJobResponse
type discoveryCandidateList = servernodes.DiscoveryCandidateListResponse
type paginationResult = servernodes.PaginationResponse

func (a *app) scanDiscoverySubnet(req servernodes.DiscoveryScanHTTPRequest) ([]servernodes.DiscoveryCandidateResponse, error) {
	candidates, err := a.discoveryScanner(discoveryScanRequest{
		Subnet:   req.Subnet,
		NodeType: req.NodeType,
	})
	if err != nil {
		return nil, err
	}
	items := make([]servernodes.DiscoveryCandidateResponse, 0, len(candidates))
	for _, candidate := range candidates {
		items = append(items, candidate)
	}
	return items, nil
}

func (a *app) createDiscoveryScanJobRecord(ctx context.Context, req servernodes.DiscoveryScanHTTPRequest, actorID string) (servernodes.DiscoveryScanJobResponse, error) {
	return a.discoveryManager().CreateScanJob(ctx, req, actorID)
}

func (a *app) finishDiscoveryScanJobRecord(jobID, status string, candidateCount int64, errorMessage string) error {
	return a.discoveryManager().FinishScanJob(contextBackground(), jobID, status, candidateCount, errorMessage)
}

func (a *app) getDiscoveryScanJobRecord(jobID string) (servernodes.DiscoveryScanJobResponse, error) {
	return a.discoveryManager().GetScanJob(jobID)
}

func (a *app) cancelDiscoveryScanJobRecord(jobID string) (servernodes.DiscoveryScanJobResponse, error) {
	return a.discoveryManager().CancelScanJob(contextBackground(), jobID)
}

func (a *app) listDiscoveryScanJobRecords(limit int) ([]servernodes.DiscoveryScanJobResponse, error) {
	return a.discoveryManager().ListScanJobs(limit)
}

func (a *app) upsertDiscoveryCandidateRecord(candidate servernodes.DiscoveryCandidateResponse, touchSeen bool) (servernodes.DiscoveryCandidateResponse, error) {
	result, err := servernodes.UpsertDiscoveryCandidate(a.sqlDB, servernodes.UpsertDiscoveryCandidateRequest{
		NewID:     mustID("cand"),
		NowMillis: timeNowMillis(),
		TouchSeen: touchSeen,
		Candidate: servernodes.DiscoveryCandidateInput{
			ScanJobID:          candidate.ScanJobID,
			Source:             candidate.Source,
			Hostname:           candidate.Hostname,
			IP:                 candidate.IP,
			OSType:             candidate.OSType,
			NodeType:           candidate.NodeType,
			Status:             candidate.Status,
			Reachability:       candidate.Reachability,
			Notes:              candidate.Notes,
			LastError:          candidate.LastError,
			LastJoinTokenID:    candidate.LastJoinTokenID,
			RegisteredNodeID:   candidate.RegisteredNodeID,
			ManagementProtocol: candidate.ManagementProtocol,
			OpenPorts:          candidate.OpenPorts,
			ConfidenceScore:    candidate.ConfidenceScore,
			Evidence:           candidate.Evidence,
			Metadata:           candidate.Metadata,
		},
	})
	if err != nil {
		return servernodes.DiscoveryCandidateResponse{}, err
	}
	if err := servernodes.DiscoveryCandidateUpsertAPIError(result); err != nil {
		return servernodes.DiscoveryCandidateResponse{}, err
	}
	return a.discoveryManager().CandidateByID(result.ID)
}

func (a *app) getDiscoveryCandidateRecord(id string) (servernodes.DiscoveryCandidateResponse, error) {
	return a.discoveryManager().CandidateByID(id)
}

func (a *app) listDiscoveryCandidateRecords(page, pageSize int, scanJobID string) ([]servernodes.DiscoveryCandidateResponse, int, error) {
	return a.discoveryManager().ListCandidates(page, pageSize, scanJobID)
}

func (a *app) issueDiscoveryCandidateJoinToken(ctx context.Context, candidate servernodes.DiscoveryCandidateResponse, req servernodes.DiscoveryInviteRequest, actorID string, baseURL string) (servernodes.JoinTokenIssueResult, servernodes.DiscoveryCandidateResponse, error) {
	now := contextNow(ctx)
	token, err := randomToken("join")
	if err != nil {
		return servernodes.JoinTokenIssueResult{}, servernodes.DiscoveryCandidateResponse{}, err
	}
	tokenID, err := randomID("join")
	if err != nil {
		return servernodes.JoinTokenIssueResult{}, servernodes.DiscoveryCandidateResponse{}, err
	}
	if err := servernodes.CreateAgentRegistrationToken(a.sqlDB, servernodes.CreateAgentRegistrationTokenRequest{
		ID:              tokenID,
		TokenHash:       hash(token),
		Name:            firstNonEmpty(candidate.Hostname, candidate.IP),
		ExpiresAtMillis: now + req.ExpiresInMinutes*60_000,
		MaxUses:         req.MaxUses,
		CreatedBy:       actorID,
		CreatedAtMillis: now,
	}); err != nil {
		return servernodes.JoinTokenIssueResult{}, servernodes.DiscoveryCandidateResponse{}, err
	}
	if err := servernodes.MarkDiscoveryCandidateInvited(a.sqlDB, servernodes.MarkDiscoveryCandidateInvitedRequest{
		CandidateID: candidate.ID,
		TokenID:     tokenID,
		NowMillis:   now,
	}); err != nil {
		return servernodes.JoinTokenIssueResult{}, servernodes.DiscoveryCandidateResponse{}, err
	}
	refreshed, err := a.discoveryManager().CandidateByID(candidate.ID)
	if err != nil {
		return servernodes.JoinTokenIssueResult{}, servernodes.DiscoveryCandidateResponse{}, err
	}
	k3sJoin := a.k3sJoinInfo(baseURL)
	return servernodes.JoinTokenIssueResult{
		Token:       token,
		ExpiresAt:   iso(now + req.ExpiresInMinutes*60_000),
		OSType:      refreshed.OSType,
		NodeType:    refreshed.NodeType,
		K3sManaged:  k3sJoin.Token != "" && k3sJoin.Token != placeholderK3sToken,
		JoinCommand: joinCommand(baseURL, token, refreshed.OSType, refreshed.NodeType, k3sJoin),
	}, refreshed, nil
}

func (a *app) issueNodeJoinToken(ctx context.Context, req servernodes.JoinTokenIssueRequest) (servernodes.JoinTokenIssueResult, error) {
	now := contextNow(ctx)
	token, err := randomToken("join")
	if err != nil {
		return servernodes.JoinTokenIssueResult{}, err
	}
	id, err := randomID("join")
	if err != nil {
		return servernodes.JoinTokenIssueResult{}, err
	}
	if err := servernodes.CreateAgentRegistrationToken(a.sqlDB, servernodes.CreateAgentRegistrationTokenRequest{
		ID:              id,
		TokenHash:       hash(token),
		Name:            req.Name,
		ExpiresAtMillis: now + req.ExpiresInMinutes*60_000,
		MaxUses:         req.MaxUses,
		CreatedBy:       req.CreatedBy,
		CreatedAtMillis: now,
	}); err != nil {
		return servernodes.JoinTokenIssueResult{}, err
	}
	k3sJoin := a.k3sJoinInfo(req.BaseURL)
	return servernodes.JoinTokenIssueResult{
		Token:       token,
		ExpiresAt:   iso(now + req.ExpiresInMinutes*60_000),
		OSType:      req.OSType,
		NodeType:    req.NodeType,
		K3sManaged:  k3sJoin.Token != "" && k3sJoin.Token != placeholderK3sToken,
		JoinCommand: joinCommand(req.BaseURL, token, req.OSType, req.NodeType, k3sJoin),
	}, nil
}

func (a *app) resolveNodeK3sJoinConfig(ctx context.Context, req servernodes.K3sJoinConfigRequest) (servernodes.K3sJoinConfigResponse, error) {
	if _, err := a.validateRegistrationToken(req.RegistrationToken); err != nil {
		return servernodes.K3sJoinConfigResponse{}, nodesAPIError(err)
	}
	join := a.k3sJoinInfo(req.BaseURL)
	version := getenv("WORKSTATION_K3S_VERSION", "v1.35.5+k3s1")
	enabled := join.Token != "" && join.Token != placeholderK3sToken
	if !enabled {
		return servernodes.K3sJoinConfigResponse{Enabled: false, Server: "", Token: "", Version: version}, nil
	}
	return servernodes.K3sJoinConfigResponse{
		Enabled: true,
		Server:  join.ServerURL,
		Token:   join.Token,
		Version: version,
	}, nil
}

func (a *app) discoveryCandidateIDForJoinToken(joinTokenID string) string {
	candidateID, _ := servernodes.DiscoveryCandidateIDForJoinToken(a.sqlDB, joinTokenID)
	return candidateID
}

func timeNowMillis() int64 {
	return contextNow(context.Background())
}

func (a *app) discoveryManager() servernodes.DiscoveryManager {
	return servernodes.DiscoveryManager{
		DB: a.sqlDB,
		Now: func(ctx context.Context) int64 {
			return contextNow(ctx)
		},
		NewID: randomID,
	}
}
