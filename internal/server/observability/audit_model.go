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
