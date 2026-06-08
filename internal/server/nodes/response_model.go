package nodes

type NodeResponse struct {
	ID                      string           `json:"id"`
	Name                    string           `json:"name"`
	Hostname                string           `json:"hostname"`
	IP                      string           `json:"ip"`
	OS                      string           `json:"os"`
	OSVersion               string           `json:"os_version"`
	Arch                    string           `json:"arch"`
	NodeType                string           `json:"node_type"`
	NodeRole                string           `json:"node_role"`
	PoolID                  string           `json:"pool_id,omitempty"`
	PoolName                string           `json:"pool_name,omitempty"`
	Status                  string           `json:"status"`
	SchedulingState         string           `json:"scheduling_state"`
	IsolationReason         string           `json:"isolation_reason,omitempty"`
	IsolatedAt              *string          `json:"isolated_at,omitempty"`
	IsolatedBy              string           `json:"isolated_by,omitempty"`
	Labels                  map[string]any   `json:"labels"`
	K8sNodeName             string           `json:"k8s_node_name"`
	K8sReady                bool             `json:"k8s_ready"`
	SchedulerStatus         map[string]any   `json:"scheduler_status"`
	Onboarding              map[string]any   `json:"onboarding,omitempty"`
	AgentVersion            string           `json:"agent_version"`
	AgentOnline             bool             `json:"agent_online"`
	AcceleratorSummary      map[string]any   `json:"accelerator_summary"`
	ResourceSummary         map[string]any   `json:"resource_summary"`
	DockerStatus            string           `json:"docker_status"`
	RuntimeInfo             string           `json:"runtime_info"`
	ServiceCount            int64            `json:"service_count"`
	LastHeartbeatAt         *string          `json:"last_heartbeat_at"`
	CreatedAt               string           `json:"created_at"`
	UpdatedAt               string           `json:"updated_at"`
	Accelerators            []map[string]any `json:"accelerators,omitempty"`
	Diagnostics             []map[string]any `json:"diagnostics,omitempty"`
	HardwareTopologySummary map[string]any   `json:"hardware_topology_summary,omitempty"`
	NetworkInterfaces       []map[string]any `json:"network_interfaces,omitempty"`
	DeviceLinks             []map[string]any `json:"device_links,omitempty"`
	Services                any              `json:"services,omitempty"`
	Events                  any              `json:"events,omitempty"`
}

func NodeResponseFromView(view NodeView) NodeResponse {
	return NodeResponse{
		ID:                      view.ID,
		Name:                    view.Name,
		Hostname:                view.Hostname,
		IP:                      view.IP,
		OS:                      view.OS,
		OSVersion:               view.OSVersion,
		Arch:                    view.Arch,
		NodeType:                view.NodeType,
		NodeRole:                view.NodeRole,
		PoolID:                  view.PoolID,
		PoolName:                view.PoolName,
		Status:                  view.Status,
		SchedulingState:         view.SchedulingState,
		IsolationReason:         view.IsolationReason,
		IsolatedAt:              view.IsolatedAt,
		IsolatedBy:              view.IsolatedBy,
		Labels:                  view.Labels,
		K8sNodeName:             view.K8sNodeName,
		K8sReady:                view.K8sReady,
		SchedulerStatus:         view.SchedulerStatus,
		Onboarding:              view.Onboarding,
		AgentVersion:            view.AgentVersion,
		AgentOnline:             view.AgentOnline,
		AcceleratorSummary:      view.AcceleratorSummary,
		ResourceSummary:         view.ResourceSummary,
		DockerStatus:            view.DockerStatus,
		RuntimeInfo:             view.RuntimeInfo,
		ServiceCount:            view.ServiceCount,
		LastHeartbeatAt:         view.LastHeartbeatAt,
		CreatedAt:               view.CreatedAt,
		UpdatedAt:               view.UpdatedAt,
		Accelerators:            view.Accelerators,
		Diagnostics:             view.Diagnostics,
		HardwareTopologySummary: view.HardwareTopologySummary,
		NetworkInterfaces:       view.NetworkInterfaces,
		DeviceLinks:             view.DeviceLinks,
		Services:                view.Services,
		Events:                  view.Events,
	}
}
