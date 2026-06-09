package platform

type InstallationStatus string

const (
	InstallationUninitialized InstallationStatus = "uninitialized"
	InstallationInitialized   InstallationStatus = "initialized"

	defaultInstallationID = "platform"
	defaultInstallMode    = "docker"
)

type RuntimeEnvironment struct {
	PublicBaseURL        string
	AppVersion           string
	DataDir              string
	DatabasePath         string
	LogsDir              string
	PreflightReportDir   string
	KubeconfigPath       string
	ServerListenAddr     string
	StaticPublicDir      string
	AgentDistributionDir string
	ImageRegistry        string
	ModelSource          string
}

type PlatformInstallation struct {
	ID                    string
	Status                InstallationStatus
	InitializedAtMillis   *int64
	InitializedBy         string
	InstallMode           string
	AdminUserID           string
	LastPreflightStatus   string
	LastPreflightAtMillis *int64
	CreatedAtMillis       int64
	UpdatedAtMillis       int64
}

type ServerConfigItem struct {
	Key             string `json:"key"`
	Value           string `json:"value"`
	PendingValue    string `json:"pending_value,omitempty"`
	ValueType       string `json:"value_type"`
	Scope           string `json:"scope"`
	Editable        bool   `json:"editable"`
	RequiresRestart bool   `json:"requires_restart"`
	Description     string `json:"description"`
	UpdatedAtMillis int64  `json:"updated_at"`
	UpdatedBy       string `json:"updated_by,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type CompleteInstallationStoreRequest struct {
	InstallationID string
	AdminUserID    string
	ActorID        string
	NowMillis      int64
}
