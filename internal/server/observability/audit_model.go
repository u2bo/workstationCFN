package observability

const (
	AuditResultSuccess = "success"
	AuditResultFailure = "failure"
	AuditResultDenied  = "denied"

	AuditClientWebConsole    = "web_console"
	AuditClientAPIClient     = "api_client"
	AuditClientInstallWizard = "install_wizard"
	AuditClientSystemSetup   = "system_setup"
	AuditClientUnknown       = "unknown"
)

type AuditActorContext struct {
	RequestID   string
	UserID      string
	Username    string
	DisplayName string
	RoleCode    string
	ClientType  string
	ClientName  string
	UserAgent   string
	IPAddress   string
}

type AuditEventInput struct {
	Module        string
	Action        string
	ObjectType    string
	ObjectID      string
	ObjectName    string
	Result        string
	FailureReason string
	ChangeSummary map[string]any
	Metadata      map[string]any
}

type AuditEventCreateRequest struct {
	NewID      string
	NowMillis  int64
	Actor      AuditActorContext
	EventInput AuditEventInput
}

type AuditEventRecord struct {
	ID               string
	EventTime        int64
	RequestID        string
	ActorUserID      string
	ActorUsername    string
	ActorDisplayName string
	ActorRoleCode    string
	ClientType       string
	ClientName       string
	UserAgent        string
	IPAddress        string
	Module           string
	Action           string
	ObjectType       string
	ObjectID         string
	ObjectName       string
	Result           string
	FailureReason    string
	ChangeSummary    map[string]any
	Metadata         map[string]any
	CreatedAt        int64
}

type AuditEventFilter struct {
	StartTimeMillis int64
	EndTimeMillis   int64
	ActorUserID     string
	ClientType      string
	Module          string
	Action          string
	ObjectType      string
	Result          string
	Keyword         string
	Page            int
	PageSize        int
}

type AuditEventPage struct {
	Items      []AuditEventRecord
	Page       int
	PageSize   int
	Total      int
	TotalPages int
}

type AuditEventResponse struct {
	ID               string `json:"id"`
	EventTime        string `json:"event_time"`
	RequestID        string `json:"request_id,omitempty"`
	ActorUserID      string `json:"actor_user_id,omitempty"`
	ActorUsername    string `json:"actor_username,omitempty"`
	ActorDisplayName string `json:"actor_display_name,omitempty"`
	ClientType       string `json:"client_type"`
	ClientName       string `json:"client_name"`
	IPAddress        string `json:"ip_address,omitempty"`
	Module           string `json:"module"`
	Action           string `json:"action"`
	ObjectType       string `json:"object_type"`
	ObjectID         string `json:"object_id,omitempty"`
	ObjectName       string `json:"object_name,omitempty"`
	Result           string `json:"result"`
	FailureReason    string `json:"failure_reason,omitempty"`
}

type AuditEventDetailResponse struct {
	AuditEventResponse
	ActorRoleCode string         `json:"actor_role_code,omitempty"`
	UserAgent     string         `json:"user_agent,omitempty"`
	ChangeSummary map[string]any `json:"change_summary"`
	Metadata      map[string]any `json:"metadata"`
	CreatedAt     string         `json:"created_at"`
}

func AuditEventResponsesFromRecords(records []AuditEventRecord) []AuditEventResponse {
	items := make([]AuditEventResponse, 0, len(records))
	for _, record := range records {
		items = append(items, AuditEventResponseFromRecord(record))
	}
	return items
}

func AuditEventResponseFromRecord(record AuditEventRecord) AuditEventResponse {
	return AuditEventResponse{
		ID:               record.ID,
		EventTime:        iso(record.EventTime),
		RequestID:        record.RequestID,
		ActorUserID:      record.ActorUserID,
		ActorUsername:    record.ActorUsername,
		ActorDisplayName: record.ActorDisplayName,
		ClientType:       record.ClientType,
		ClientName:       record.ClientName,
		IPAddress:        record.IPAddress,
		Module:           record.Module,
		Action:           record.Action,
		ObjectType:       record.ObjectType,
		ObjectID:         record.ObjectID,
		ObjectName:       record.ObjectName,
		Result:           record.Result,
		FailureReason:    record.FailureReason,
	}
}

func AuditEventDetailResponseFromRecord(record AuditEventRecord) AuditEventDetailResponse {
	return AuditEventDetailResponse{
		AuditEventResponse: AuditEventResponseFromRecord(record),
		ActorRoleCode:      record.ActorRoleCode,
		UserAgent:          record.UserAgent,
		ChangeSummary:      record.ChangeSummary,
		Metadata:           record.Metadata,
		CreatedAt:          iso(record.CreatedAt),
	}
}
