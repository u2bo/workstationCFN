package platform

type DeployOptionsResponse struct {
	ServerURL          string               `json:"server_url"`
	SupportedNodeTypes []string             `json:"supported_node_types"`
	Targets            []DeployTargetOption `json:"targets"`
}

type DeployTargetOption struct {
	Kind        string              `json:"kind"`
	Label       string              `json:"label"`
	Description string              `json:"description"`
	OSTypes     []string            `json:"os_types"`
	ActionsByOS map[string][]string `json:"actions_by_os"`
}

type DeployPlanRequest struct {
	TargetKind         string `json:"target_kind"`
	OSType             string `json:"os_type"`
	Action             string `json:"action"`
	ServerURL          string `json:"server_url"`
	NodeType           string `json:"node_type"`
	Port               int64  `json:"port"`
	WaitTimeoutSeconds int64  `json:"wait_timeout_seconds"`
	ExpiresInMinutes   int64  `json:"expires_in_minutes"`
	MaxUses            *int64 `json:"max_uses"`
	InstallDir         string `json:"install_dir"`
	DataDir            string `json:"data_dir"`
	ConfigPath         string `json:"config_path"`
	LogPath            string `json:"log_path"`
	ReportDir          string `json:"report_dir"`
	SkipK3s            bool   `json:"skip_k3s"`
}

type DeployPlanResponse struct {
	TargetKind    string          `json:"target_kind"`
	OSType        string          `json:"os_type"`
	Action        string          `json:"action"`
	Title         string          `json:"title"`
	Summary       string          `json:"summary"`
	ServerURL     string          `json:"server_url"`
	Parameters    map[string]any  `json:"parameters"`
	Commands      []DeployCommand `json:"commands"`
	Steps         []DeployStep    `json:"steps"`
	EvidenceFiles []string        `json:"evidence_files"`
	Scripts       []string        `json:"scripts"`
	Warnings      []string        `json:"warnings,omitempty"`
	JoinToken     string          `json:"join_token,omitempty"`
}

type DeployCommand struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Shell       string `json:"shell"`
	Command     string `json:"command"`
	Description string `json:"description,omitempty"`
}

type DeployStep struct {
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type JoinTokenIssueRequest struct {
	BaseURL          string
	OSType           string
	NodeType         string
	ExpiresInMinutes int64
	MaxUses          *int64
	CreatedBy        string
}

type JoinTokenIssueResult struct {
	Token   string
	Command string
}
