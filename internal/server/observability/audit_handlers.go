package observability

import (
	"encoding/csv"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/iam"
)

const auditExportMaxRows = 10000

func (h Handlers) HandleAuditEvents(w http.ResponseWriter, r *http.Request, _ iam.AuthUser) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	filter := auditFilterFromRequest(r, 20)
	pageResult, err := ListAuditEvents(r.Context(), h.DB, filter)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"items": AuditEventResponsesFromRecords(pageResult.Items),
		"pagination": map[string]any{
			"page":        pageResult.Page,
			"page_size":   pageResult.PageSize,
			"total":       pageResult.Total,
			"total_pages": pageResult.TotalPages,
		},
	})
}

func (h Handlers) HandleAuditEventRoute(w http.ResponseWriter, r *http.Request, _ iam.AuthUser) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/audit-events/"), "/")
	if id == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "audit event not found"})
		return
	}
	record, ok, err := GetAuditEvent(r.Context(), h.DB, id)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if !ok {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "audit event not found"})
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, AuditEventDetailResponseFromRecord(record))
}

func (h Handlers) HandleAuditEventsExportCSV(w http.ResponseWriter, r *http.Request, actor iam.AuthUser) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.AuditExportPermission != "" && !iam.HasPermission(actor.Permissions, h.AuditExportPermission) {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "permission denied"})
		return
	}
	filter := auditFilterFromRequest(r, auditExportMaxRows)
	filter.Page = 1
	filter.PageSize = auditExportMaxRows
	pageResult, err := ListAuditEvents(r.Context(), h.DB, filter)
	if err != nil {
		_ = h.recordAuditExport(r, actor, AuditResultFailure, err.Error(), filter)
		httpapi.WriteError(w, err)
		return
	}
	if err := h.recordAuditExport(r, actor, AuditResultSuccess, "", filter); err != nil {
		httpapi.WriteError(w, err)
		return
	}

	w.Header().Set("content-type", "text/csv; charset=utf-8")
	w.Header().Set("content-disposition", `attachment; filename="audit-events.csv"`)
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return
	}
	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"事件时间", "用户", "显示名", "访问客户端", "客户端名称", "IP地址", "模块", "动作", "对象类型", "对象ID", "对象名称", "结果", "失败原因", "请求ID"})
	for _, record := range pageResult.Items {
		_ = writer.Write([]string{
			iso(record.EventTime),
			record.ActorUsername,
			record.ActorDisplayName,
			record.ClientType,
			record.ClientName,
			record.IPAddress,
			record.Module,
			record.Action,
			record.ObjectType,
			record.ObjectID,
			record.ObjectName,
			record.Result,
			record.FailureReason,
			record.RequestID,
		})
	}
	writer.Flush()
}

func (h Handlers) recordAuditExport(r *http.Request, user iam.AuthUser, result string, failureReason string, filter AuditEventFilter) error {
	if h.DB == nil {
		return errors.New("audit store database is required")
	}
	_, err := CreateAuditEvent(r.Context(), h.DB, AuditEventCreateRequest{
		NewID:     h.newID("aud"),
		NowMillis: h.now(r.Context()),
		Actor:     auditActorFromRequestUser(r, user, h.AuditContextOptions),
		EventInput: AuditEventInput{
			Module:        "audit",
			Action:        "export",
			ObjectType:    "audit_event",
			Result:        result,
			FailureReason: failureReason,
			ChangeSummary: map[string]any{"exported": result == AuditResultSuccess},
			Metadata: map[string]any{
				"filters": map[string]any{
					"start_time":    filter.StartTimeMillis,
					"end_time":      filter.EndTimeMillis,
					"actor_user_id": filter.ActorUserID,
					"client_type":   filter.ClientType,
					"module":        filter.Module,
					"action":        filter.Action,
					"object_type":   filter.ObjectType,
					"result":        filter.Result,
					"keyword":       filter.Keyword,
				},
				"max_rows": auditExportMaxRows,
			},
		},
	})
	return err
}

func auditActorFromRequestUser(r *http.Request, user iam.AuthUser, opts AuditContextOptions) AuditActorContext {
	actor := AuditContextFromRequest(r, opts)
	actor.UserID = user.ID
	actor.Username = user.Username
	actor.DisplayName = user.DisplayName
	actor.RoleCode = user.RoleCode
	return actor
}

func auditFilterFromRequest(r *http.Request, defaultPageSize int64) AuditEventFilter {
	page, pageSize := httpapi.PageParams(r, defaultPageSize)
	query := r.URL.Query()
	return AuditEventFilter{
		StartTimeMillis: parseAuditTimeMillis(firstQuery(query.Get("start_time_ms"), query.Get("start_time"))),
		EndTimeMillis:   parseAuditTimeMillis(firstQuery(query.Get("end_time_ms"), query.Get("end_time"))),
		ActorUserID:     strings.TrimSpace(query.Get("actor_user_id")),
		ClientType:      strings.TrimSpace(query.Get("client_type")),
		Module:          strings.TrimSpace(query.Get("module")),
		Action:          strings.TrimSpace(query.Get("action")),
		ObjectType:      strings.TrimSpace(query.Get("object_type")),
		Result:          strings.TrimSpace(query.Get("result")),
		Keyword:         strings.TrimSpace(query.Get("keyword")),
		Page:            int(page),
		PageSize:        int(pageSize),
	}
}

func parseAuditTimeMillis(raw string) int64 {
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || value <= 0 {
		return 0
	}
	return value
}

func firstQuery(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
