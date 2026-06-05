package nodes

import (
	"database/sql"
	"errors"
	"math"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
)

func (h Handlers) HandleDiscoveryScan(w http.ResponseWriter, r *http.Request, actorID string) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.CreateScanJob == nil || h.ScanSubnet == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "discovery scan handlers are not configured"})
		return
	}
	var req DiscoveryScanHTTPRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Subnet) == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_SUBNET", Message: "subnet is required"})
		return
	}
	job, err := h.CreateScanJob(r.Context(), req, actorID)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	candidates, err := h.ScanSubnet(req)
	if err != nil {
		if h.FinishScanJob != nil {
			_ = h.FinishScanJob(job.ID, "failed", 0, err.Error())
		}
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "DISCOVERY_SCAN_FAILED", Message: err.Error()})
		return
	}
	items := make([]DiscoveryCandidateResponse, 0, len(candidates))
	for _, candidate := range candidates {
		candidate.ScanJobID = job.ID
		candidate.Source = "scan"
		candidate.Status = "discovered"
		candidate.NodeType = firstNonEmpty(candidate.NodeType, req.NodeType)
		saved, err := h.UpsertCandidate(candidate, true)
		if err != nil {
			if h.FinishScanJob != nil {
				_ = h.FinishScanJob(job.ID, "failed", int64(len(items)), err.Error())
			}
			httpapi.WriteError(w, err)
			return
		}
		items = append(items, saved)
	}
	if h.FinishScanJob != nil {
		_ = h.FinishScanJob(job.ID, "completed", int64(len(items)), "")
	}
	if h.GetScanJob != nil {
		if refreshed, err := h.GetScanJob(job.ID); err == nil {
			job = refreshed
		}
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"job":        job,
		"subnet":     req.Subnet,
		"candidates": items,
	})
}

func (h Handlers) HandleDiscoveryJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.ListScanJobs == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "discovery job list is not configured"})
		return
	}
	items, err := h.ListScanJobs(50)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h Handlers) HandleDiscoveryJobRoute(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/nodes/discovery/jobs/"), "/")
	if rest == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "scan job not found"})
		return
	}
	if strings.HasSuffix(rest, "/cancel") && r.Method == http.MethodPost {
		if h.CancelScanJob == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "discovery job cancel is not configured"})
			return
		}
		id := strings.Trim(strings.TrimSuffix(rest, "/cancel"), "/")
		job, err := h.CancelScanJob(id)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, job)
		return
	}
	if r.Method == http.MethodGet {
		if h.GetScanJob == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "discovery job lookup is not configured"})
			return
		}
		job, err := h.GetScanJob(rest)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "scan job not found"})
				return
			}
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, job)
		return
	}
	httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
}

func (h Handlers) HandleDiscoveryCandidates(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if h.ListCandidates == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "discovery candidate list is not configured"})
			return
		}
		page := int(httpapi.ParsePageQuery(r.URL.Query().Get("page"), 1))
		pageSize := int(httpapi.ParsePageQuery(r.URL.Query().Get("page_size"), 10))
		scanJobID := strings.TrimSpace(r.URL.Query().Get("scan_job_id"))
		items, total, err := h.ListCandidates(page, pageSize, scanJobID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		totalPages := 0
		if total > 0 {
			totalPages = int(math.Ceil(float64(total) / float64(pageSize)))
		}
		httpapi.WriteJSON(w, http.StatusOK, DiscoveryCandidateListResponse{
			Items: items,
			Pagination: PaginationResponse{
				Page:       page,
				PageSize:   pageSize,
				Total:      total,
				TotalPages: totalPages,
			},
		})
	case http.MethodPost:
		if h.UpsertCandidate == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "discovery candidate upsert is not configured"})
			return
		}
		var req DiscoveryCandidateUpsertRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		if strings.TrimSpace(req.IP) == "" {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_IP", Message: "ip is required"})
			return
		}
		candidate, err := h.UpsertCandidate(DiscoveryCandidateResponse{
			Source:       "manual",
			Hostname:     req.Hostname,
			IP:           strings.TrimSpace(req.IP),
			OSType:       req.OSType,
			NodeType:     req.NodeType,
			Status:       "manual",
			Reachability: "unknown",
			Notes:        req.Notes,
		}, false)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, candidate)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h Handlers) HandleDiscoveryCandidateRoute(w http.ResponseWriter, r *http.Request, actorID string) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/nodes/discovery/candidates/")
	if rest == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "candidate route not found"})
		return
	}
	if strings.HasSuffix(rest, "/invite") && r.Method == http.MethodPost {
		if h.IssueCandidateJoinToken == nil || h.GetCandidate == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "candidate invite handlers are not configured"})
			return
		}
		id := strings.Trim(strings.TrimSuffix(rest, "/invite"), "/")
		candidate, err := h.GetCandidate(id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "candidate not found"})
				return
			}
			httpapi.WriteError(w, err)
			return
		}
		var req DiscoveryInviteRequest
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		if req.ExpiresInMinutes == 0 {
			req.ExpiresInMinutes = 1440
		}
		result, refreshed, err := h.IssueCandidateJoinToken(r.Context(), candidate, req, actorID, requestBaseURL(r))
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]any{
			"token":        result.Token,
			"join_command": result.JoinCommand,
			"candidate":    refreshed,
		})
		return
	}
	if strings.HasSuffix(rest, "/install-reports") && r.Method == http.MethodGet {
		id := strings.TrimSuffix(rest, "/install-reports")
		h.HandleCandidateInstallReports(w, r, id)
		return
	}
	if r.Method == http.MethodGet {
		if h.GetCandidate == nil {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "candidate lookup is not configured"})
			return
		}
		id := strings.Trim(rest, "/")
		candidate, err := h.GetCandidate(id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "candidate not found"})
				return
			}
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, candidate)
		return
	}
	httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "candidate route not found"})
}

func DiscoveryCandidateResponseFromRecord(record DiscoveryCandidateRecord, onboarding map[string]any) DiscoveryCandidateResponse {
	candidate := DiscoveryCandidateResponse{
		ID:                 record.ID,
		ScanJobID:          record.ScanJobID,
		Source:             record.Source,
		Hostname:           record.Hostname,
		IP:                 record.IP,
		OSType:             record.OSType,
		NodeType:           record.NodeType,
		Status:             record.Status,
		Reachability:       record.Reachability,
		Notes:              record.Notes,
		LastError:          record.LastError,
		LastJoinTokenID:    record.LastJoinTokenID,
		RegisteredNodeID:   record.RegisteredNodeID,
		ConfidenceScore:    record.ConfidenceScore,
		ManagementProtocol: record.ManagementProtocol,
		OpenPorts:          record.OpenPorts,
		Evidence:           record.Evidence,
		Metadata:           record.Metadata,
		Onboarding:         onboarding,
		CreatedAt:          isoMillis(record.CreatedAtMillis),
		UpdatedAt:          isoMillis(record.UpdatedAtMillis),
	}
	if record.LastSeenAtMillis != nil {
		candidate.LastSeenAt = isoMillisPtr(*record.LastSeenAtMillis)
	}
	return candidate
}

func DiscoveryScanJobResponseFromRecord(record DiscoveryScanJobRecord) DiscoveryScanJobResponse {
	job := DiscoveryScanJobResponse{
		ID:              record.ID,
		Subnet:          record.Subnet,
		NodeType:        record.NodeType,
		Status:          record.Status,
		CandidateCount:  record.CandidateCount,
		ScannedCount:    record.ScannedCount,
		FailedCount:     record.FailedCount,
		ProgressPercent: record.ProgressPercent,
		ErrorMessage:    record.ErrorMessage,
		CreatedAt:       isoMillis(record.CreatedAtMillis),
	}
	if record.CancelRequestedAtMillis != nil {
		job.CancelRequestedAt = isoMillisPtr(*record.CancelRequestedAtMillis)
	}
	if record.FinishedAtMillis != nil {
		job.FinishedAt = isoMillisPtr(*record.FinishedAtMillis)
	}
	return job
}
