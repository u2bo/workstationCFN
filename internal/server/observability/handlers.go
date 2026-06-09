package observability

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/iam"
)

type Handlers struct {
	DB                    *sql.DB
	NowMillis             func(context.Context) int64
	NewID                 func(string) string
	AckPermission         string
	ResolvePermission     string
	AuditExportPermission string
	AuditContextOptions   AuditContextOptions
	K3sStatus             func(*http.Request) map[string]any
}

func (h Handlers) HandleAlerts(w http.ResponseWriter, r *http.Request, _ iam.AuthUser) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if err := h.SyncAlertsSnapshot(); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	records, err := ListAlerts(h.DB)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, AlertResponsesFromRecords(records))
}

func (h Handlers) HandleAlertRoute(w http.ResponseWriter, r *http.Request, actor iam.AuthUser) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/alerts/")
	switch {
	case strings.HasSuffix(rest, "/ack") && r.Method == http.MethodPost:
		if !iam.HasPermission(actor.Permissions, h.AckPermission) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		id := strings.Trim(strings.TrimSuffix(rest, "/ack"), "/")
		alert, err := h.UpdateAlertStatus(id, "acknowledged", actor.ID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, alert)
	case strings.HasSuffix(rest, "/resolve") && r.Method == http.MethodPost:
		if !iam.HasPermission(actor.Permissions, h.ResolvePermission) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
			return
		}
		id := strings.Trim(strings.TrimSuffix(rest, "/resolve"), "/")
		alert, err := h.UpdateAlertStatus(id, "resolved", actor.ID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, alert)
	case r.Method == http.MethodGet:
		if err := h.SyncAlertsSnapshot(); err != nil {
			httpapi.WriteError(w, err)
			return
		}
		alert, err := h.AlertByID(strings.Trim(rest, "/"))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "alert not found"})
				return
			}
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, alert)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "alert route not found"})
	}
}

func (h Handlers) HandlePlatformLogs(w http.ResponseWriter, r *http.Request, _ iam.AuthUser) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if err := h.SyncPlatformLogsSnapshot(); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	page, pageSize := httpapi.PageParams(r, 20)
	pageResult, err := ListPlatformLogs(h.DB, PlatformLogFilter{
		Keyword:    strings.TrimSpace(r.URL.Query().Get("keyword")),
		SourceType: strings.TrimSpace(r.URL.Query().Get("source_type")),
		NodeID:     strings.TrimSpace(r.URL.Query().Get("node_id")),
		ServiceID:  strings.TrimSpace(r.URL.Query().Get("service_id")),
		Severity:   strings.TrimSpace(r.URL.Query().Get("severity")),
		Page:       int(page),
		PageSize:   int(pageSize),
	})
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"items": PlatformLogResponsesFromRecords(pageResult.Items),
		"pagination": map[string]any{
			"page":        pageResult.Page,
			"page_size":   pageResult.PageSize,
			"total":       pageResult.Total,
			"total_pages": pageResult.TotalPages,
		},
	})
}

func (h Handlers) HandlePlatformLogsSummary(w http.ResponseWriter, r *http.Request, _ iam.AuthUser) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if err := h.SyncPlatformLogsSnapshot(); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	summary, err := PlatformLogSummary(h.DB)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"total":       summary.Total,
		"by_severity": summary.BySeverity,
	})
}

func (h Handlers) HandleDashboardOverview(w http.ResponseWriter, r *http.Request, _ iam.AuthUser) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.DB == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "dashboard store is not configured"})
		return
	}

	snapshot, err := LoadOpsSnapshot(h.DB, 5)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	now := h.now(r.Context())
	acceleratorSummary := dashboardAcceleratorSummary(h.DB, snapshot.Nodes)
	incidents := appendHardwareWarningIncident(dashboardIncidentResponses(snapshot, now), acceleratorSummary, now)

	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"control_plane": map[string]any{
			"status":            "healthy",
			"k3s_status":        dashboardK3sStatus(h.K3sStatus, r),
			"last_refreshed_at": iso(now),
		},
		"node_health":         dashboardStatusCounts(len(snapshot.Nodes), dashboardNodeStatuses(snapshot.Nodes)),
		"service_health":      dashboardStatusCounts(len(snapshot.Services), dashboardServiceStatuses(snapshot.Services)),
		"accelerator_summary": acceleratorSummary,
		"resource_summary":    dashboardResourceSummary(h.DB),
		"incidents":           incidents,
		"node_summaries":      []any{},
		"service_summaries":   []any{},
		"recent_tasks":        dashboardRecentTasks(snapshot),
	})
}

func (h Handlers) HandleOpsWorkbench(w http.ResponseWriter, r *http.Request, _ iam.AuthUser) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if err := h.SyncAlertsSnapshot(); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if err := h.SyncPlatformLogsSnapshot(); err != nil {
		httpapi.WriteError(w, err)
		return
	}

	alerts, err := h.ListAlertsByStatus("open", 10)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	snapshot, err := LoadOpsSnapshot(h.DB, 20)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	now := h.now(r.Context())
	unhealthyNodes := opsMapsWithISOTimes(UnhealthyNodes(snapshot, now))
	unhealthyServices := UnhealthyServices(snapshot)
	recentFailedTasks := opsTaskMapsWithISOTimes(RecentFailedTasks(snapshot))
	quickLogs, err := h.ListRecentPlatformLogs(8)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}

	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"open_alerts":         alerts,
		"unhealthy_nodes":     unhealthyNodes,
		"unhealthy_services":  unhealthyServices,
		"recent_failed_tasks": recentFailedTasks,
		"recent_logs":         quickLogs,
		"summary": map[string]any{
			"open_alert_count":         len(alerts),
			"unhealthy_node_count":     len(unhealthyNodes),
			"unhealthy_service_count":  len(unhealthyServices),
			"recent_failed_task_count": len(recentFailedTasks),
		},
	})
}

func (h Handlers) SyncAlertsSnapshot() error {
	snapshot, err := LoadOpsSnapshot(h.DB, 100)
	if err != nil {
		return err
	}
	now := h.now(context.Background())
	openKeys := map[string]bool{}
	for _, incident := range DashboardIncidents(snapshot, now) {
		sourceType := stringValue(firstNonNil(incident["object_type"], incident["type"]))
		sourceID := stringValue(incident["object_id"])
		title := stringValue(incident["title"])
		message := stringValue(incident["message"])
		severity := stringDefault(incident["severity"], "warning")
		dedupeKey := strings.Join([]string{sourceType, sourceID, title}, "::")
		openKeys[dedupeKey] = true
		if err := h.upsertAlert(AlertResponse{
			Severity:        severity,
			Category:        strings.ToLower(sourceType),
			SourceType:      sourceType,
			SourceID:        sourceID,
			SourceName:      title,
			Title:           title,
			Message:         message,
			Status:          "open",
			DedupeKey:       dedupeKey,
			OccurrenceCount: 1,
			Payload:         incident,
			FirstSeenAt:     iso(now),
			LastSeenAt:      iso(now),
			CreatedAt:       iso(now),
			UpdatedAt:       iso(now),
		}); err != nil {
			return err
		}
	}
	return ResolveStaleActiveAlerts(h.DB, openKeys, now)
}

func (h Handlers) SyncPlatformLogsSnapshot() error {
	_ = h.SyncAlertsSnapshot()
	return RebuildPlatformLogsSnapshot(h.DB)
}

func (h Handlers) AlertByID(id string) (AlertResponse, error) {
	record, ok, err := AlertByID(h.DB, id)
	if err != nil {
		return AlertResponse{}, err
	}
	if !ok {
		return AlertResponse{}, sql.ErrNoRows
	}
	return AlertResponseFromRecord(record), nil
}

func (h Handlers) ListAlertsByStatus(status string, limit int) ([]AlertResponse, error) {
	records, err := ListAlertsByStatus(h.DB, status, limit)
	if err != nil {
		return nil, err
	}
	return AlertResponsesFromRecords(records), nil
}

func (h Handlers) UpdateAlertStatus(id, status, userID string) (AlertResponse, error) {
	switch status {
	case "acknowledged", "resolved":
	default:
		return AlertResponse{}, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "invalid alert status"}
	}
	if err := UpdateAlertStatus(h.DB, id, status, userID, h.now(context.Background())); err != nil {
		return AlertResponse{}, err
	}
	return h.AlertByID(id)
}

func (h Handlers) ListRecentPlatformLogs(limit int) ([]PlatformLogResponse, error) {
	records, err := ListRecentPlatformLogs(h.DB, limit)
	if err != nil {
		return nil, err
	}
	return PlatformLogResponsesFromRecords(records), nil
}

func (h Handlers) upsertAlert(alert AlertResponse) error {
	return UpsertAlert(h.DB, UpsertAlertRequest{
		NewID:      h.newID("alert"),
		NowMillis:  h.now(context.Background()),
		Severity:   alert.Severity,
		Category:   alert.Category,
		SourceType: alert.SourceType,
		SourceID:   alert.SourceID,
		SourceName: alert.SourceName,
		Title:      alert.Title,
		Message:    alert.Message,
		DedupeKey:  alert.DedupeKey,
		Payload:    alert.Payload,
	})
}

func (h Handlers) now(ctx context.Context) int64 {
	if h.NowMillis == nil {
		return time.Now().UnixMilli()
	}
	return h.NowMillis(ctx)
}

func (h Handlers) newID(prefix string) string {
	if h.NewID == nil {
		return prefix
	}
	return h.NewID(prefix)
}

func opsMapsWithISOTimes(items []map[string]any) []map[string]any {
	for _, item := range items {
		if value, ok := item["last_heartbeat_at"].(int64); ok {
			item["last_heartbeat_at"] = iso(value)
		}
	}
	return items
}

func opsTaskMapsWithISOTimes(items []map[string]any) []map[string]any {
	for _, item := range items {
		if value, ok := item["created_at"].(int64); ok {
			item["created_at"] = iso(value)
		}
		item["started_at"] = isoAny(item["started_at"])
		item["finished_at"] = isoAny(item["finished_at"])
	}
	return items
}

func isoAny(value any) any {
	switch typed := value.(type) {
	case nil:
		return nil
	case *int64:
		if typed == nil {
			return nil
		}
		return iso(*typed)
	case int64:
		return iso(typed)
	default:
		return value
	}
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func stringDefault(value any, fallback string) string {
	text := stringValue(value)
	if text == "" {
		return fallback
	}
	return text
}

func firstNonNil(values ...any) any {
	for _, value := range values {
		if value != nil && value != "" {
			return value
		}
	}
	return nil
}
