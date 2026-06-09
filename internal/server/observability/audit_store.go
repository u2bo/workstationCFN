package observability

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	dbgen "workstation-cfn/internal/db"
	"workstation-cfn/internal/server/shared"
)

func CreateAuditEvent(ctx context.Context, sqlDB *sql.DB, req AuditEventCreateRequest) (AuditEventRecord, error) {
	if sqlDB == nil {
		return AuditEventRecord{}, fmt.Errorf("audit store database is required")
	}
	if err := validateAuditEventInput(req.EventInput); err != nil {
		return AuditEventRecord{}, err
	}
	id := strings.TrimSpace(req.NewID)
	if id == "" {
		return AuditEventRecord{}, fmt.Errorf("audit event id is required")
	}
	now := req.NowMillis
	if now <= 0 {
		now = shared.ContextNow(ctx)
	}
	actor := normalizeAuditActor(req.Actor)
	input := normalizeAuditEventInput(req.EventInput)
	changeSummaryJSON, err := MarshalRedactedAuditJSON(input.ChangeSummary)
	if err != nil {
		return AuditEventRecord{}, fmt.Errorf("marshal audit change summary: %w", err)
	}
	metadataJSON, err := MarshalRedactedAuditJSON(input.Metadata)
	if err != nil {
		return AuditEventRecord{}, fmt.Errorf("marshal audit metadata: %w", err)
	}
	params := dbgen.CreateAuditEventParams{
		ID:                id,
		EventTime:         now,
		RequestID:         sqlNullString(actor.RequestID),
		ActorUserID:       sqlNullString(actor.UserID),
		ActorUsername:     sqlNullString(actor.Username),
		ActorDisplayName:  sqlNullString(actor.DisplayName),
		ActorRoleCode:     sqlNullString(actor.RoleCode),
		ClientType:        actor.ClientType,
		ClientName:        actor.ClientName,
		UserAgent:         sqlNullString(actor.UserAgent),
		IpAddress:         sqlNullString(actor.IPAddress),
		Module:            input.Module,
		Action:            input.Action,
		ObjectType:        input.ObjectType,
		ObjectID:          sqlNullString(input.ObjectID),
		ObjectName:        sqlNullString(input.ObjectName),
		Result:            input.Result,
		FailureReason:     sqlNullString(input.FailureReason),
		ChangeSummaryJson: changeSummaryJSON,
		MetadataJson:      metadataJSON,
		CreatedAt:         now,
	}
	if err := dbgen.New(sqlDB).CreateAuditEvent(ctx, params); err != nil {
		return AuditEventRecord{}, err
	}
	return auditRecordFromCreateParams(params)
}

func GetAuditEvent(ctx context.Context, sqlDB *sql.DB, id string) (AuditEventRecord, bool, error) {
	if sqlDB == nil {
		return AuditEventRecord{}, false, fmt.Errorf("audit store database is required")
	}
	row, err := dbgen.New(sqlDB).GetAuditEvent(ctx, strings.TrimSpace(id))
	if err == sql.ErrNoRows {
		return AuditEventRecord{}, false, nil
	}
	if err != nil {
		return AuditEventRecord{}, false, err
	}
	record, err := auditRecordFromDB(row)
	if err != nil {
		return AuditEventRecord{}, false, err
	}
	return record, true, nil
}

func ListAuditEvents(ctx context.Context, sqlDB *sql.DB, filter AuditEventFilter) (AuditEventPage, error) {
	if sqlDB == nil {
		return AuditEventPage{}, fmt.Errorf("audit store database is required")
	}
	filter = normalizeAuditEventFilter(filter)
	where, args := auditEventWhere(filter)
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_events WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return AuditEventPage{}, err
	}
	offset := (filter.Page - 1) * filter.PageSize
	queryArgs := append(append([]any{}, args...), filter.PageSize, offset)
	rows, err := sqlDB.QueryContext(ctx, `SELECT id, event_time, request_id, actor_user_id, actor_username, actor_display_name, actor_role_code,
       client_type, client_name, user_agent, ip_address, module, action, object_type, object_id,
       object_name, result, failure_reason, change_summary_json, metadata_json, created_at
FROM audit_events
WHERE `+whereSQL+`
ORDER BY event_time DESC
LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return AuditEventPage{}, err
	}
	defer rows.Close()
	items := []AuditEventRecord{}
	for rows.Next() {
		record, err := scanAuditEvent(rows)
		if err != nil {
			return AuditEventPage{}, err
		}
		items = append(items, record)
	}
	if err := rows.Err(); err != nil {
		return AuditEventPage{}, err
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + filter.PageSize - 1) / filter.PageSize
	}
	return AuditEventPage{Items: items, Page: filter.Page, PageSize: filter.PageSize, Total: total, TotalPages: totalPages}, nil
}

func auditEventWhere(filter AuditEventFilter) ([]string, []any) {
	where := []string{"1 = 1"}
	args := []any{}
	if filter.StartTimeMillis > 0 {
		where = append(where, "event_time >= ?")
		args = append(args, filter.StartTimeMillis)
	}
	if filter.EndTimeMillis > 0 {
		where = append(where, "event_time <= ?")
		args = append(args, filter.EndTimeMillis)
	}
	if value := strings.TrimSpace(filter.ActorUserID); value != "" {
		where = append(where, "actor_user_id = ?")
		args = append(args, value)
	}
	if value := strings.TrimSpace(filter.ClientType); value != "" {
		where = append(where, "client_type = ?")
		args = append(args, value)
	}
	if value := strings.TrimSpace(filter.Module); value != "" {
		where = append(where, "module = ?")
		args = append(args, value)
	}
	if value := strings.TrimSpace(filter.Action); value != "" {
		where = append(where, "action = ?")
		args = append(args, value)
	}
	if value := strings.TrimSpace(filter.ObjectType); value != "" {
		where = append(where, "object_type = ?")
		args = append(args, value)
	}
	if value := strings.TrimSpace(filter.Result); value != "" {
		where = append(where, "result = ?")
		args = append(args, value)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		where = append(where, "(actor_username LIKE ? OR actor_display_name LIKE ? OR object_name LIKE ? OR object_id LIKE ? OR request_id LIKE ?)")
		args = append(args, like, like, like, like, like)
	}
	return where, args
}

func scanAuditEvent(scanner interface{ Scan(dest ...any) error }) (AuditEventRecord, error) {
	var row dbgen.AuditEvent
	if err := scanner.Scan(
		&row.ID,
		&row.EventTime,
		&row.RequestID,
		&row.ActorUserID,
		&row.ActorUsername,
		&row.ActorDisplayName,
		&row.ActorRoleCode,
		&row.ClientType,
		&row.ClientName,
		&row.UserAgent,
		&row.IpAddress,
		&row.Module,
		&row.Action,
		&row.ObjectType,
		&row.ObjectID,
		&row.ObjectName,
		&row.Result,
		&row.FailureReason,
		&row.ChangeSummaryJson,
		&row.MetadataJson,
		&row.CreatedAt,
	); err != nil {
		return AuditEventRecord{}, err
	}
	return auditRecordFromDB(row)
}

func auditRecordFromDB(row dbgen.AuditEvent) (AuditEventRecord, error) {
	changeSummary, err := parseAuditJSON(row.ChangeSummaryJson)
	if err != nil {
		return AuditEventRecord{}, err
	}
	metadata, err := parseAuditJSON(row.MetadataJson)
	if err != nil {
		return AuditEventRecord{}, err
	}
	return AuditEventRecord{
		ID:               row.ID,
		EventTime:        row.EventTime,
		RequestID:        nullSQLString(row.RequestID),
		ActorUserID:      nullSQLString(row.ActorUserID),
		ActorUsername:    nullSQLString(row.ActorUsername),
		ActorDisplayName: nullSQLString(row.ActorDisplayName),
		ActorRoleCode:    nullSQLString(row.ActorRoleCode),
		ClientType:       row.ClientType,
		ClientName:       row.ClientName,
		UserAgent:        nullSQLString(row.UserAgent),
		IPAddress:        nullSQLString(row.IpAddress),
		Module:           row.Module,
		Action:           row.Action,
		ObjectType:       row.ObjectType,
		ObjectID:         nullSQLString(row.ObjectID),
		ObjectName:       nullSQLString(row.ObjectName),
		Result:           row.Result,
		FailureReason:    nullSQLString(row.FailureReason),
		ChangeSummary:    changeSummary,
		Metadata:         metadata,
		CreatedAt:        row.CreatedAt,
	}, nil
}

func auditRecordFromCreateParams(params dbgen.CreateAuditEventParams) (AuditEventRecord, error) {
	return auditRecordFromDB(dbgen.AuditEvent{
		ID:                params.ID,
		EventTime:         params.EventTime,
		RequestID:         params.RequestID,
		ActorUserID:       params.ActorUserID,
		ActorUsername:     params.ActorUsername,
		ActorDisplayName:  params.ActorDisplayName,
		ActorRoleCode:     params.ActorRoleCode,
		ClientType:        params.ClientType,
		ClientName:        params.ClientName,
		UserAgent:         params.UserAgent,
		IpAddress:         params.IpAddress,
		Module:            params.Module,
		Action:            params.Action,
		ObjectType:        params.ObjectType,
		ObjectID:          params.ObjectID,
		ObjectName:        params.ObjectName,
		Result:            params.Result,
		FailureReason:     params.FailureReason,
		ChangeSummaryJson: params.ChangeSummaryJson,
		MetadataJson:      params.MetadataJson,
		CreatedAt:         params.CreatedAt,
	})
}

func parseAuditJSON(raw string) (map[string]any, error) {
	if strings.TrimSpace(raw) == "" {
		return map[string]any{}, nil
	}
	var value map[string]any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return nil, err
	}
	if value == nil {
		return map[string]any{}, nil
	}
	return value, nil
}

func normalizeAuditEventInput(input AuditEventInput) AuditEventInput {
	input.Module = strings.TrimSpace(input.Module)
	input.Action = strings.TrimSpace(input.Action)
	input.ObjectType = strings.TrimSpace(input.ObjectType)
	input.ObjectID = strings.TrimSpace(input.ObjectID)
	input.ObjectName = strings.TrimSpace(input.ObjectName)
	input.Result = strings.TrimSpace(input.Result)
	input.FailureReason = strings.TrimSpace(input.FailureReason)
	return input
}

func validateAuditEventInput(input AuditEventInput) error {
	input = normalizeAuditEventInput(input)
	if input.Module == "" {
		return fmt.Errorf("audit module is required")
	}
	if input.Action == "" {
		return fmt.Errorf("audit action is required")
	}
	if input.ObjectType == "" {
		return fmt.Errorf("audit object type is required")
	}
	switch input.Result {
	case AuditResultSuccess, AuditResultFailure, AuditResultDenied:
		return nil
	default:
		return fmt.Errorf("invalid audit result: %s", input.Result)
	}
}

func normalizeAuditActor(actor AuditActorContext) AuditActorContext {
	actor.RequestID = strings.TrimSpace(actor.RequestID)
	actor.UserID = strings.TrimSpace(actor.UserID)
	actor.Username = strings.TrimSpace(actor.Username)
	actor.DisplayName = strings.TrimSpace(actor.DisplayName)
	actor.RoleCode = strings.TrimSpace(actor.RoleCode)
	actor.ClientType = NormalizeAuditClientType(actor.ClientType)
	actor.ClientName = strings.TrimSpace(actor.ClientName)
	if actor.ClientName == "" {
		actor.ClientName = AuditClientName(actor.ClientType)
	}
	actor.UserAgent = TruncateAuditUserAgent(strings.TrimSpace(actor.UserAgent))
	actor.IPAddress = strings.TrimSpace(actor.IPAddress)
	return actor
}

func normalizeAuditEventFilter(filter AuditEventFilter) AuditEventFilter {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.PageSize > 10000 {
		filter.PageSize = 10000
	}
	return filter
}

func sqlNullString(value string) sql.NullString {
	value = strings.TrimSpace(value)
	return sql.NullString{String: value, Valid: value != ""}
}

func nullSQLString(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}
