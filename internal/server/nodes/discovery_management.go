package nodes

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"workstation-cfn/internal/server/httpapi"
)

type NodeOperationError struct {
	Code    string
	Message string
}

func (e NodeOperationError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

type DiscoveryManager struct {
	DB    *sql.DB
	Now   func(context.Context) int64
	NewID func(string) (string, error)
}

func (m DiscoveryManager) CandidateByID(id string) (DiscoveryCandidateResponse, error) {
	record, err := DiscoveryCandidateByID(m.DB, id)
	if err != nil {
		return DiscoveryCandidateResponse{}, err
	}
	return m.enrichCandidate(record)
}

func (m DiscoveryManager) ListCandidates(page, pageSize int, scanJobID string) ([]DiscoveryCandidateResponse, int, error) {
	result, err := ListDiscoveryCandidates(m.DB, ListDiscoveryCandidatesRequest{
		Page:      page,
		PageSize:  pageSize,
		ScanJobID: scanJobID,
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]DiscoveryCandidateResponse, 0, len(result.Items))
	for _, record := range result.Items {
		item, err := m.enrichCandidate(record)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, result.Total, nil
}

func (m DiscoveryManager) CreateScanJob(ctx context.Context, req DiscoveryScanHTTPRequest, actorID string) (DiscoveryScanJobResponse, error) {
	id, err := m.nextID("scan")
	if err != nil {
		return DiscoveryScanJobResponse{}, err
	}
	record, err := CreateDiscoveryScanJob(m.DB, CreateDiscoveryScanJobRequest{
		ID:        id,
		Subnet:    req.Subnet,
		NodeType:  req.NodeType,
		CreatedBy: actorID,
		NowMillis: m.now(ctx),
	})
	if err != nil {
		return DiscoveryScanJobResponse{}, err
	}
	return DiscoveryScanJobResponseFromRecord(record), nil
}

func (m DiscoveryManager) FinishScanJob(ctx context.Context, jobID, status string, candidateCount int64, errorMessage string) error {
	_, err := FinishDiscoveryScanJob(m.DB, FinishDiscoveryScanJobRequest{
		ID:             jobID,
		Status:         status,
		CandidateCount: candidateCount,
		ErrorMessage:   errorMessage,
		NowMillis:      m.now(ctx),
	})
	return err
}

func (m DiscoveryManager) GetScanJob(jobID string) (DiscoveryScanJobResponse, error) {
	record, err := DiscoveryScanJobByID(m.DB, jobID)
	if err != nil {
		return DiscoveryScanJobResponse{}, err
	}
	return DiscoveryScanJobResponseFromRecord(record), nil
}

func (m DiscoveryManager) CancelScanJob(ctx context.Context, jobID string) (DiscoveryScanJobResponse, error) {
	record, err := CancelDiscoveryScanJob(m.DB, jobID, m.now(ctx))
	if err != nil {
		return DiscoveryScanJobResponse{}, DiscoveryScanJobMutationAPIError(err)
	}
	return DiscoveryScanJobResponseFromRecord(record), nil
}

func (m DiscoveryManager) ListScanJobs(limit int) ([]DiscoveryScanJobResponse, error) {
	records, err := ListDiscoveryScanJobs(m.DB, limit)
	if err != nil {
		return nil, err
	}
	items := make([]DiscoveryScanJobResponse, 0, len(records))
	for _, record := range records {
		items = append(items, DiscoveryScanJobResponseFromRecord(record))
	}
	return items, nil
}

func (m DiscoveryManager) SetSchedulingState(ctx context.Context, nodeID string, isolate bool, reason, userID string) error {
	nodeRole, ok, err := NodeRoleByID(m.DB, nodeID)
	if err != nil {
		return err
	}
	if decision := EvaluateSchedulingStateChange(ok, nodeRole, isolate); !decision.Allowed {
		return nodeOperationDecisionError(decision.Code)
	}
	return SetNodeSchedulingState(m.DB, SetNodeSchedulingStateRequest{
		NodeID:    nodeID,
		Isolate:   isolate,
		Reason:    reason,
		UserID:    userID,
		NowMillis: m.now(ctx),
	})
}

func (m DiscoveryManager) enrichCandidate(record DiscoveryCandidateRecord) (DiscoveryCandidateResponse, error) {
	var onboarding map[string]any
	latest, err := LatestAgentInstallReportForCandidate(m.DB, record.ID, record.LastJoinTokenID)
	if err != nil {
		return DiscoveryCandidateResponse{}, err
	}
	onboarding = OnboardingForCandidate(CandidateOnboardingInput{
		Status:           record.Status,
		RegisteredNodeID: record.RegisteredNodeID,
		LastJoinTokenID:  record.LastJoinTokenID,
	}, InstallReportSummaryPtrFromRecord(latest)).Map()
	return DiscoveryCandidateResponseFromRecord(record, onboarding), nil
}

func nodeOperationDecisionError(code string) error {
	switch code {
	case "NOT_FOUND":
		return NodeOperationError{Code: code, Message: "node not found"}
	case "CONTROL_PLANE_PROTECTED":
		return NodeOperationError{Code: code, Message: "control-plane node cannot be isolated"}
	default:
		return NodeOperationError{Code: code}
	}
}

func NodeSchedulingStateAPIError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "node not found"}
	}
	var opErr NodeOperationError
	if !errors.As(err, &opErr) {
		return err
	}
	status := http.StatusBadRequest
	switch opErr.Code {
	case "NOT_FOUND":
		status = http.StatusNotFound
	case "CONTROL_PLANE_PROTECTED":
		status = http.StatusConflict
	}
	return httpapi.HTTPError{Status: status, Code: opErr.Code, Message: opErr.Message}
}

func (m DiscoveryManager) now(ctx context.Context) int64 {
	if m.Now != nil {
		return m.Now(ctx)
	}
	return time.Now().UnixMilli()
}

func (m DiscoveryManager) nextID(prefix string) (string, error) {
	if m.NewID != nil {
		return m.NewID(prefix)
	}
	return "", errors.New("discovery id generator is not configured")
}
