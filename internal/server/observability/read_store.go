package observability

import (
	"database/sql"
	"encoding/json"
	"strings"
)

type PlatformLogRecord struct {
	ID         string
	LogTime    int64
	SourceType string
	SourceID   string
	SourceName string
	NodeID     string
	ServiceID  string
	Severity   string
	Category   string
	Message    string
	Payload    map[string]any
}

type PlatformLogFilter struct {
	Keyword    string
	SourceType string
	NodeID     string
	ServiceID  string
	Severity   string
	Page       int
	PageSize   int
}

type PlatformLogPage struct {
	Items      []PlatformLogRecord
	Page       int
	PageSize   int
	Total      int
	TotalPages int
}

type PlatformLogSummaryRecord struct {
	Total      int64
	BySeverity map[string]int64
}

type AlertRecord struct {
	ID              string
	Severity        string
	Category        string
	SourceType      string
	SourceID        string
	SourceName      string
	Title           string
	Message         string
	Status          string
	DedupeKey       string
	FirstSeenAt     int64
	LastSeenAt      int64
	AckedAt         *int64
	AckedBy         string
	ResolvedAt      *int64
	ResolvedBy      string
	OccurrenceCount int64
	Payload         map[string]any
	CreatedAt       int64
	UpdatedAt       int64
}

type UpsertAlertRequest struct {
	NewID      string
	NowMillis  int64
	Severity   string
	Category   string
	SourceType string
	SourceID   string
	SourceName string
	Title      string
	Message    string
	DedupeKey  string
	Payload    map[string]any
}

const alertReadColumns = `id, severity, category, source_type, source_id, source_name, title, message, status, dedupe_key, first_seen_at, last_seen_at, acked_at, acked_by, resolved_at, resolved_by, occurrence_count, payload_json, created_at, updated_at`

func ListAlerts(sqlDB *sql.DB) ([]AlertRecord, error) {
	rows, err := sqlDB.Query(`SELECT ` + alertReadColumns + ` FROM alerts ORDER BY CASE status WHEN 'open' THEN 0 WHEN 'acknowledged' THEN 1 ELSE 2 END, last_seen_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAlertRows(rows)
}

func AlertByID(sqlDB *sql.DB, id string) (AlertRecord, bool, error) {
	row := sqlDB.QueryRow(`SELECT `+alertReadColumns+` FROM alerts WHERE id = ?`, id)
	item, err := scanAlert(row)
	if err == sql.ErrNoRows {
		return AlertRecord{}, false, nil
	}
	if err != nil {
		return AlertRecord{}, false, err
	}
	return item, true, nil
}

func ListAlertsByStatus(sqlDB *sql.DB, status string, limit int) ([]AlertRecord, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := sqlDB.Query(`SELECT `+alertReadColumns+` FROM alerts WHERE status = ? ORDER BY last_seen_at DESC LIMIT ?`, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAlertRows(rows)
}

func ListUnresolvedAlerts(sqlDB *sql.DB) ([]AlertRecord, error) {
	rows, err := sqlDB.Query(`SELECT ` + alertReadColumns + ` FROM alerts WHERE status != 'resolved' ORDER BY CASE status WHEN 'open' THEN 0 WHEN 'acknowledged' THEN 1 ELSE 2 END, last_seen_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAlertRows(rows)
}

func UpsertAlert(sqlDB *sql.DB, req UpsertAlertRequest) error {
	payloadJSON, err := marshalPayload(req.Payload)
	if err != nil {
		return err
	}
	var existingID string
	var existingStatus string
	var existingCount int64
	err = sqlDB.QueryRow(`SELECT id, status, occurrence_count FROM alerts WHERE dedupe_key = ?`, req.DedupeKey).Scan(&existingID, &existingStatus, &existingCount)
	if err == nil {
		nextStatus := existingStatus
		if nextStatus == "" {
			nextStatus = "open"
		}
		_, err = sqlDB.Exec(`UPDATE alerts SET severity=?, category=?, source_type=?, source_id=?, source_name=?, title=?, message=?, status=?, last_seen_at=?, occurrence_count=?, payload_json=?, updated_at=? WHERE id=?`,
			req.Severity, req.Category, req.SourceType, nullableString(req.SourceID), nullableString(req.SourceName), req.Title, req.Message, nextStatus, req.NowMillis, existingCount+1, payloadJSON, req.NowMillis, existingID)
		return err
	}
	if err != sql.ErrNoRows {
		return err
	}
	_, err = sqlDB.Exec(`INSERT INTO alerts (id, severity, category, source_type, source_id, source_name, title, message, status, dedupe_key, first_seen_at, last_seen_at, occurrence_count, payload_json, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'open', ?, ?, ?, 1, ?, ?, ?)`,
		req.NewID, req.Severity, req.Category, req.SourceType, nullableString(req.SourceID), nullableString(req.SourceName), req.Title, req.Message, req.DedupeKey, req.NowMillis, req.NowMillis, payloadJSON, req.NowMillis, req.NowMillis)
	return err
}

func ResolveStaleActiveAlerts(sqlDB *sql.DB, openKeys map[string]bool, nowMillis int64) error {
	rows, err := sqlDB.Query(`SELECT id, dedupe_key, status FROM alerts WHERE status IN ('open', 'acknowledged')`)
	if err != nil {
		return err
	}
	staleAlertIDs := []string{}
	for rows.Next() {
		var id, key, status string
		if err := rows.Scan(&id, &key, &status); err != nil {
			_ = rows.Close()
			return err
		}
		if !openKeys[key] && status != "resolved" {
			staleAlertIDs = append(staleAlertIDs, id)
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, id := range staleAlertIDs {
		if _, err := sqlDB.Exec(`UPDATE alerts SET status='resolved', resolved_at=?, updated_at=? WHERE id=?`, nowMillis, nowMillis, id); err != nil {
			return err
		}
	}
	return nil
}

func UpdateAlertStatus(sqlDB *sql.DB, id, status, userID string, nowMillis int64) error {
	switch status {
	case "acknowledged":
		_, err := sqlDB.Exec(`UPDATE alerts SET status=?, acked_at=?, acked_by=?, updated_at=? WHERE id=?`, status, nowMillis, userID, nowMillis, id)
		return err
	case "resolved":
		_, err := sqlDB.Exec(`UPDATE alerts SET status=?, resolved_at=?, resolved_by=?, updated_at=? WHERE id=?`, status, nowMillis, userID, nowMillis, id)
		return err
	default:
		return sql.ErrNoRows
	}
}

func ListPlatformLogs(sqlDB *sql.DB, filter PlatformLogFilter) (PlatformLogPage, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	where, args := platformLogWhere(filter)
	var total int
	countQuery := `SELECT COUNT(*) FROM platform_logs WHERE ` + strings.Join(where, " AND ")
	if err := sqlDB.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return PlatformLogPage{}, err
	}

	offset := (filter.Page - 1) * filter.PageSize
	queryArgs := append(append([]any{}, args...), filter.PageSize, offset)
	rows, err := sqlDB.Query(`SELECT id, log_time, source_type, source_id, source_name, node_id, service_id, severity, category, message, payload_json FROM platform_logs WHERE `+strings.Join(where, " AND ")+` ORDER BY log_time DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return PlatformLogPage{}, err
	}
	defer rows.Close()
	items, err := scanPlatformLogRows(rows)
	if err != nil {
		return PlatformLogPage{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + filter.PageSize - 1) / filter.PageSize
	}
	return PlatformLogPage{Items: items, Page: filter.Page, PageSize: filter.PageSize, Total: total, TotalPages: totalPages}, nil
}

func ListRecentPlatformLogs(sqlDB *sql.DB, limit int) ([]PlatformLogRecord, error) {
	if limit <= 0 {
		limit = 8
	}
	rows, err := sqlDB.Query(`SELECT id, log_time, source_type, source_id, source_name, node_id, service_id, severity, category, message, payload_json FROM platform_logs ORDER BY log_time DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPlatformLogRows(rows)
}

func PlatformLogSummary(sqlDB *sql.DB) (PlatformLogSummaryRecord, error) {
	var total int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM platform_logs`).Scan(&total); err != nil {
		return PlatformLogSummaryRecord{}, err
	}
	rows, err := sqlDB.Query(`SELECT severity, COUNT(*) FROM platform_logs GROUP BY severity`)
	if err != nil {
		return PlatformLogSummaryRecord{}, err
	}
	defer rows.Close()
	bySeverity := map[string]int64{}
	for rows.Next() {
		var key string
		var count int64
		if err := rows.Scan(&key, &count); err != nil {
			return PlatformLogSummaryRecord{}, err
		}
		bySeverity[key] = count
	}
	if err := rows.Err(); err != nil {
		return PlatformLogSummaryRecord{}, err
	}
	return PlatformLogSummaryRecord{Total: total, BySeverity: bySeverity}, nil
}

func RebuildPlatformLogsSnapshot(sqlDB *sql.DB) error {
	if _, err := sqlDB.Exec(`DELETE FROM platform_logs`); err != nil {
		return err
	}
	if err := backfillServiceLogs(sqlDB); err != nil {
		return err
	}
	if err := backfillServiceEvents(sqlDB); err != nil {
		return err
	}
	if err := backfillNodeDiagnostics(sqlDB); err != nil {
		return err
	}
	return backfillAlerts(sqlDB)
}

func backfillServiceLogs(sqlDB *sql.DB) error {
	rows, err := sqlDB.Query(`SELECT id, service_id, source, message, created_at FROM service_logs ORDER BY created_at DESC LIMIT 300`)
	if err != nil {
		return err
	}
	type serviceLogSnapshot struct {
		id, serviceID, source, message string
		createdAt                      int64
	}
	snapshots := []serviceLogSnapshot{}
	for rows.Next() {
		var item serviceLogSnapshot
		if err := rows.Scan(&item.id, &item.serviceID, &item.source, &item.message, &item.createdAt); err != nil {
			_ = rows.Close()
			return err
		}
		snapshots = append(snapshots, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, item := range snapshots {
		_ = insertPlatformLog(sqlDB, item.id, item.createdAt, "service_log", item.serviceID, item.source, "", item.serviceID, InferSeverityFromMessage(item.message), item.source, item.message, map[string]any{"source": item.source})
	}
	return nil
}

func backfillServiceEvents(sqlDB *sql.DB) error {
	rows, err := sqlDB.Query(`SELECT id, service_id, node_id, severity, reason, message, source, occurred_at FROM service_events ORDER BY occurred_at DESC LIMIT 300`)
	if err != nil {
		return err
	}
	type serviceEventSnapshot struct {
		id, serviceID, severity, reason, message, source string
		nodeID                                           sql.NullString
		occurredAt                                       int64
	}
	snapshots := []serviceEventSnapshot{}
	for rows.Next() {
		var item serviceEventSnapshot
		if err := rows.Scan(&item.id, &item.serviceID, &item.nodeID, &item.severity, &item.reason, &item.message, &item.source, &item.occurredAt); err != nil {
			_ = rows.Close()
			return err
		}
		snapshots = append(snapshots, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, item := range snapshots {
		_ = insertPlatformLog(sqlDB, item.id, item.occurredAt, "service_event", item.serviceID, item.source, nullString(item.nodeID), item.serviceID, item.severity, item.reason, item.message, map[string]any{"source": item.source})
	}
	return nil
}

func backfillNodeDiagnostics(sqlDB *sql.DB) error {
	rows, err := sqlDB.Query(`SELECT id, node_id, check_key, status, severity, message, checked_at FROM node_diagnostics ORDER BY checked_at DESC LIMIT 300`)
	if err != nil {
		return err
	}
	type nodeDiagnosticSnapshot struct {
		id, nodeID, checkKey, status, severity, message string
		checkedAt                                       int64
	}
	snapshots := []nodeDiagnosticSnapshot{}
	for rows.Next() {
		var item nodeDiagnosticSnapshot
		if err := rows.Scan(&item.id, &item.nodeID, &item.checkKey, &item.status, &item.severity, &item.message, &item.checkedAt); err != nil {
			_ = rows.Close()
			return err
		}
		snapshots = append(snapshots, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, item := range snapshots {
		combined := strings.TrimSpace(item.checkKey + " " + item.status + " " + item.message)
		_ = insertPlatformLog(sqlDB, item.id, item.checkedAt, "node_diagnostic", item.nodeID, item.checkKey, item.nodeID, "", item.severity, "diagnostic", combined, map[string]any{"status": item.status})
	}
	return nil
}

func backfillAlerts(sqlDB *sql.DB) error {
	rows, err := sqlDB.Query(`SELECT id, severity, category, source_type, source_id, source_name, title, message, status, updated_at FROM alerts ORDER BY updated_at DESC LIMIT 300`)
	if err != nil {
		return err
	}
	type alertSnapshot struct {
		id, severity, category, sourceType, title, message, status string
		sourceID, sourceName                                       sql.NullString
		updatedAt                                                  int64
	}
	snapshots := []alertSnapshot{}
	for rows.Next() {
		var item alertSnapshot
		if err := rows.Scan(&item.id, &item.severity, &item.category, &item.sourceType, &item.sourceID, &item.sourceName, &item.title, &item.message, &item.status, &item.updatedAt); err != nil {
			_ = rows.Close()
			return err
		}
		snapshots = append(snapshots, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, item := range snapshots {
		_ = insertPlatformLog(sqlDB, item.id, item.updatedAt, "alert", nullString(item.sourceID), nullString(item.sourceName), "", "", item.severity, item.category, item.title+" "+item.message, map[string]any{"status": item.status, "source_type": item.sourceType})
	}
	return nil
}

func insertPlatformLog(sqlDB *sql.DB, id string, logTime int64, sourceType, sourceID, sourceName, nodeID, serviceID, severity, category, message string, payload map[string]any) error {
	payloadJSON, err := marshalPayload(payload)
	if err != nil {
		return err
	}
	_, err = sqlDB.Exec(`INSERT OR IGNORE INTO platform_logs (id, log_time, source_type, source_id, source_name, node_id, service_id, severity, category, message, payload_json, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"log_"+id, logTime, sourceType, nullableString(sourceID), nullableString(sourceName), nullableString(nodeID), nullableString(serviceID), firstNonEmpty(severity, "info"), firstNonEmpty(category, "general"), message, payloadJSON, logTime)
	return err
}

func platformLogWhere(filter PlatformLogFilter) ([]string, []any) {
	where := []string{"1 = 1"}
	args := []any{}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		where = append(where, "message LIKE ?")
		args = append(args, "%"+keyword+"%")
	}
	if sourceType := strings.TrimSpace(filter.SourceType); sourceType != "" {
		where = append(where, "source_type = ?")
		args = append(args, sourceType)
	}
	if nodeID := strings.TrimSpace(filter.NodeID); nodeID != "" {
		where = append(where, "node_id = ?")
		args = append(args, nodeID)
	}
	if serviceID := strings.TrimSpace(filter.ServiceID); serviceID != "" {
		where = append(where, "service_id = ?")
		args = append(args, serviceID)
	}
	if severity := strings.TrimSpace(filter.Severity); severity != "" {
		where = append(where, "severity = ?")
		args = append(args, severity)
	}
	return where, args
}

func scanPlatformLogRows(rows *sql.Rows) ([]PlatformLogRecord, error) {
	items := make([]PlatformLogRecord, 0)
	for rows.Next() {
		item, err := scanPlatformLog(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanPlatformLog(scanner interface{ Scan(dest ...any) error }) (PlatformLogRecord, error) {
	var item PlatformLogRecord
	var sourceID, sourceName, nodeID, serviceID sql.NullString
	var payloadJSON string
	if err := scanner.Scan(&item.ID, &item.LogTime, &item.SourceType, &sourceID, &sourceName, &nodeID, &serviceID, &item.Severity, &item.Category, &item.Message, &payloadJSON); err != nil {
		return PlatformLogRecord{}, err
	}
	item.SourceID = nullString(sourceID)
	item.SourceName = nullString(sourceName)
	item.NodeID = nullString(nodeID)
	item.ServiceID = nullString(serviceID)
	item.Payload = map[string]any{}
	if strings.TrimSpace(payloadJSON) != "" {
		_ = json.Unmarshal([]byte(payloadJSON), &item.Payload)
	}
	return item, nil
}

func scanAlertRows(rows *sql.Rows) ([]AlertRecord, error) {
	items := make([]AlertRecord, 0)
	for rows.Next() {
		item, err := scanAlert(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanAlert(scanner interface{ Scan(dest ...any) error }) (AlertRecord, error) {
	var item AlertRecord
	var sourceID, sourceName, ackedBy, resolvedBy sql.NullString
	var ackedAt, resolvedAt sql.NullInt64
	var payloadJSON string
	if err := scanner.Scan(&item.ID, &item.Severity, &item.Category, &item.SourceType, &sourceID, &sourceName, &item.Title, &item.Message, &item.Status, &item.DedupeKey, &item.FirstSeenAt, &item.LastSeenAt, &ackedAt, &ackedBy, &resolvedAt, &resolvedBy, &item.OccurrenceCount, &payloadJSON, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return AlertRecord{}, err
	}
	item.SourceID = nullString(sourceID)
	item.SourceName = nullString(sourceName)
	item.AckedAt = nullableInt64Ptr(ackedAt)
	item.AckedBy = nullString(ackedBy)
	item.ResolvedAt = nullableInt64Ptr(resolvedAt)
	item.ResolvedBy = nullString(resolvedBy)
	item.Payload = map[string]any{}
	if strings.TrimSpace(payloadJSON) != "" {
		_ = json.Unmarshal([]byte(payloadJSON), &item.Payload)
	}
	return item, nil
}

func nullableInt64Ptr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}

func nullableString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func marshalPayload(payload map[string]any) (string, error) {
	if payload == nil {
		payload = map[string]any{}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func nullString(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}
