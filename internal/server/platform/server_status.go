package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

type ServerStatusResponse struct {
	Status            string         `json:"status"`
	Version           string         `json:"version"`
	StartedAtMillis   int64          `json:"started_at"`
	UptimeSeconds     int64          `json:"uptime_seconds"`
	ListenAddr        string         `json:"listen_addr"`
	PublicBaseURL     string         `json:"public_base_url"`
	RuntimeMode       string         `json:"runtime_mode"`
	Database          map[string]any `json:"database"`
	K3s               map[string]any `json:"k3s"`
	HasPendingRestart bool           `json:"has_pending_restart"`
}

type PreflightReportRecord struct {
	ID                 string           `json:"id"`
	Trigger            string           `json:"trigger"`
	Status             CheckSeverity    `json:"status"`
	Summary            string           `json:"summary"`
	Checks             []PreflightCheck `json:"checks"`
	ConfigSnapshotJSON string           `json:"config_snapshot_json"`
	CreatedAtMillis    int64            `json:"created_at"`
	CreatedBy          string           `json:"created_by,omitempty"`
}

type SavePreflightReportRequest struct {
	ID                 string
	Trigger            string
	Report             PreflightReport
	ConfigSnapshotJSON string
	CreatedAtMillis    int64
	CreatedBy          string
}

type serverConfigPatchPayload struct {
	Values map[string]string `json:"values"`
}

func (h Handlers) HandleServerStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeInstallMethodNotAllowed(w)
		return
	}
	response, err := h.serverStatus(r.Context())
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, response)
}

func (h Handlers) HandleServerConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := h.listServerConfig(r.Context())
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, items)
	case http.MethodPatch:
		var req serverConfigPatchPayload
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		if err := h.seedServerConfig(r.Context()); err != nil {
			httpapi.WriteError(w, err)
			return
		}
		items, err := PatchServerConfig(r.Context(), h.SQLDB, req.Values, "platform_admin", h.now(r.Context()))
		if err != nil {
			var validationErr ServerConfigValidationError
			if errors.As(err, &validationErr) {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "server config validation failed"})
				return
			}
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, shared.AuditEvent{
			Module:     "platform_config",
			Action:     "update_runtime_config",
			ObjectType: "server_config",
			ObjectName: "server_config",
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"config_keys": stringMapKeys(req.Values),
			},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, items)
	default:
		writeInstallMethodNotAllowed(w)
	}
}

func (h Handlers) HandleServerPreflight(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeInstallMethodNotAllowed(w)
		return
	}
	if err := h.seedServerConfig(r.Context()); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	report := h.runPreflight(r.Context())
	if report.CreatedAtMillis == 0 {
		report.CreatedAtMillis = h.now(r.Context())
	}
	snapshot, err := h.configSnapshotJSON(r.Context())
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	id, err := h.newID("pfr")
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if err := InsertPreflightReport(r.Context(), h.SQLDB, SavePreflightReportRequest{
		ID:                 id,
		Trigger:            "manual",
		Report:             report,
		ConfigSnapshotJSON: snapshot,
		CreatedAtMillis:    report.CreatedAtMillis,
		CreatedBy:          "platform_admin",
	}); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, report)
}

func (h Handlers) HandleServerPreflightReports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeInstallMethodNotAllowed(w)
		return
	}
	page, pageSize := httpapi.PageParams(r, 20)
	reports, err := ListPreflightReports(r.Context(), h.SQLDB, pageSize, (page-1)*pageSize)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"items": reports})
}

func (h Handlers) HandleServerComponents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeInstallMethodNotAllowed(w)
		return
	}
	components := h.collectComponents(r.Context())
	httpapi.WriteJSON(w, http.StatusOK, components)
}

func (h Handlers) serverStatus(ctx context.Context) (ServerStatusResponse, error) {
	items, err := h.listServerConfig(ctx)
	if err != nil {
		return ServerStatusResponse{}, err
	}
	now := h.now(ctx)
	startedAt := h.StartedAtMillis
	if startedAt == 0 {
		startedAt = now
	}
	version := strings.TrimSpace(h.Version)
	if version == "" {
		version = "dev"
	}
	return ServerStatusResponse{
		Status:          "healthy",
		Version:         version,
		StartedAtMillis: startedAt,
		UptimeSeconds:   maxInt64(0, (now-startedAt)/1000),
		ListenAddr:      h.Env.ServerListenAddr,
		PublicBaseURL:   configValue(items, "public_base_url", h.Env.PublicBaseURL),
		RuntimeMode:     "docker",
		Database: map[string]any{
			"path": h.Env.DatabasePath,
		},
		K3s:               h.k3sStatus(ctx),
		HasPendingRestart: HasPendingRestart(items),
	}, nil
}

func (h Handlers) listServerConfig(ctx context.Context) ([]ServerConfigItem, error) {
	if err := h.seedServerConfig(ctx); err != nil {
		return nil, err
	}
	return ListServerConfig(ctx, h.SQLDB)
}

func (h Handlers) seedServerConfig(ctx context.Context) error {
	return SeedDefaultServerConfig(ctx, h.SQLDB, DefaultServerConfig(h.Env), "system", h.now(ctx))
}

func (h Handlers) configSnapshotJSON(ctx context.Context) (string, error) {
	items, err := h.listServerConfig(ctx)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (h Handlers) collectComponents(ctx context.Context) []ComponentStatus {
	if h.Components != nil {
		return h.Components(ctx, h.Env)
	}
	return CollectServerComponents(ctx, h.Env, ComponentDeps{})
}

func (h Handlers) runPreflight(ctx context.Context) PreflightReport {
	if h.Preflight != nil {
		return h.Preflight(ctx, h.Env)
	}
	return RunDockerPreflight(ctx, h.Env, PreflightDeps{})
}

func (h Handlers) k3sStatus(ctx context.Context) map[string]any {
	if h.K3sStatus != nil {
		return h.K3sStatus(ctx, h.Env)
	}
	return map[string]any{"status": "unknown", "kubeconfig_path": h.Env.KubeconfigPath}
}

func (h Handlers) now(ctx context.Context) int64 {
	if h.NowMillis != nil {
		return h.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func (h Handlers) newID(prefix string) (string, error) {
	if h.NewID != nil {
		return h.NewID(prefix)
	}
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano()), nil
}

func InsertPreflightReport(ctx context.Context, sqlDB *sql.DB, req SavePreflightReportRequest) error {
	checksJSON, err := json.Marshal(req.Report.Checks)
	if err != nil {
		return err
	}
	configSnapshot := strings.TrimSpace(req.ConfigSnapshotJSON)
	if configSnapshot == "" {
		configSnapshot = "[]"
	}
	_, err = sqlDB.ExecContext(ctx, `
INSERT INTO platform_preflight_reports (
  id, trigger, status, summary, checks_json, config_snapshot_json, created_at, created_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		req.ID,
		req.Trigger,
		string(req.Report.Status),
		req.Report.Summary,
		string(checksJSON),
		configSnapshot,
		req.CreatedAtMillis,
		nullString(req.CreatedBy),
	)
	return err
}

func ListPreflightReports(ctx context.Context, sqlDB *sql.DB, limit, offset int64) ([]PreflightReportRecord, error) {
	rows, err := sqlDB.QueryContext(ctx, `
SELECT id, trigger, status, summary, checks_json, config_snapshot_json, created_at, created_by
FROM platform_preflight_reports
ORDER BY created_at DESC
LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []PreflightReportRecord
	for rows.Next() {
		var (
			report     PreflightReportRecord
			status     string
			checksJSON string
			createdBy  sql.NullString
		)
		if err := rows.Scan(&report.ID, &report.Trigger, &status, &report.Summary, &checksJSON, &report.ConfigSnapshotJSON, &report.CreatedAtMillis, &createdBy); err != nil {
			return nil, err
		}
		report.Status = CheckSeverity(status)
		report.CreatedBy = createdBy.String
		if err := json.Unmarshal([]byte(checksJSON), &report.Checks); err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return reports, nil
}

func configValue(items []ServerConfigItem, key, fallback string) string {
	for _, item := range items {
		if item.Key == key {
			return item.Value
		}
	}
	return fallback
}

func maxInt64(left, right int64) int64 {
	if left > right {
		return left
	}
	return right
}
