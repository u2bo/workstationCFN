package nodes

import (
	"encoding/json"
	"strings"
	"time"
)

type SchedulerCheckResult struct {
	OK      bool
	Status  string
	Message string
	Nodes   map[string]K3sNodeStatus
}

type NodePoolSummary struct {
	ID   string
	Name string
}

type NodeView struct {
	ID                      string
	Name                    string
	Hostname                string
	IP                      string
	OS                      string
	OSVersion               string
	Arch                    string
	NodeType                string
	NodeRole                string
	PoolID                  string
	PoolName                string
	Status                  string
	SchedulingState         string
	IsolationReason         string
	IsolatedAt              *string
	IsolatedBy              string
	Labels                  map[string]any
	K8sNodeName             string
	K8sReady                bool
	SchedulerStatus         map[string]any
	Onboarding              map[string]any
	AgentVersion            string
	AgentOnline             bool
	AcceleratorSummary      map[string]any
	ResourceSummary         map[string]any
	DockerStatus            string
	RuntimeInfo             string
	ServiceCount            int64
	LastHeartbeatAt         *string
	CreatedAt               string
	UpdatedAt               string
	Accelerators            []map[string]any
	Diagnostics             []map[string]any
	HardwareTopologySummary map[string]any
	NetworkInterfaces       []map[string]any
	DeviceLinks             []map[string]any
	Services                any
	Events                  any
}

type NodeRead struct {
	GetNode                    func(string) (NodeRecord, error)
	NowMillis                  func() int64
	ServiceCount               func(string) (int64, error)
	ListInstallReportSummaries func(string, int) ([]InstallReportSummary, error)
	PoolByNode                 func(string) (NodePoolSummary, bool, error)
	MetricSummary              func(string) map[string]any
	Accelerators               func(string) []map[string]any
	Diagnostics                func(string) []map[string]any
	HardwareTopologySummary    func(string) map[string]any
	NetworkInterfaces          func(string) []map[string]any
	DeviceLinks                func(string) []map[string]any
	Services                   func(string) any
	SchedulerStatus            func(NodeRecord, SchedulerCheckResult) map[string]any
}

func (r NodeRead) Detail(nodeID string, check SchedulerCheckResult) (NodeView, error) {
	if r.GetNode == nil {
		return NodeView{}, nil
	}
	row, err := r.GetNode(nodeID)
	if err != nil {
		return NodeView{}, err
	}
	return r.Build(row, true, check)
}

func (r NodeRead) Build(row NodeRecord, includeDetail bool, check SchedulerCheckResult) (NodeView, error) {
	metric := r.metricSummary(row.ID)
	accelerators := r.accelerators(row.ID)
	accUsage := avgFloatFromMaps(accelerators, "utilization_percent")
	status := r.nodeStatus(row)
	labels := map[string]any{}
	_ = json.Unmarshal([]byte(row.LabelsJSON), &labels)
	serviceCount := int64(0)
	if r.ServiceCount != nil {
		if count, err := r.ServiceCount(row.ID); err == nil {
			serviceCount = count
		}
	}
	schedulerStatus := r.schedulerStatus(row, check)
	k8sReady := row.K8sReady == 1
	if nodeReady, ok := schedulerStatus["node_ready"].(bool); ok {
		k8sReady = nodeReady
	}
	reports, err := r.installReportSummaries(row.ID, 1)
	if err != nil {
		return NodeView{}, err
	}
	view := NodeView{
		ID:              row.ID,
		Name:            row.Name,
		Hostname:        row.Hostname,
		IP:              row.IP,
		OS:              row.OS,
		OSVersion:       row.OSVersion,
		Arch:            row.Arch,
		NodeType:        row.NodeType,
		NodeRole:        row.NodeRole,
		Status:          status,
		SchedulingState: row.SchedulingState,
		IsolationReason: row.IsolationReason,
		IsolatedAt:      isoInt64Ptr(row.IsolatedAt),
		IsolatedBy:      row.IsolatedBy,
		Labels:          labels,
		K8sNodeName:     row.K8sNodeName,
		K8sReady:        k8sReady,
		SchedulerStatus: schedulerStatus,
		Onboarding: OnboardingForNode(NodeOnboardingInput{
			Role:            row.NodeRole,
			Status:          status,
			AgentOnline:     row.AgentOnline == 1,
			OS:              row.OS,
			SchedulingState: row.SchedulingState,
			SchedulerReady:  k8sReady,
			SchedulerStatus: stringValue(schedulerStatus["status"]),
		}, reports).Map(),
		AgentVersion:       row.AgentVersion,
		AgentOnline:        status != "offline" && row.AgentOnline == 1,
		AcceleratorSummary: AcceleratorSummary(accelerators, acceleratorModels(accelerators)),
		ResourceSummary: map[string]any{
			"cpu_usage_percent":         metric["cpu"],
			"memory_usage_percent":      percentAny(metric["mem_used"], metric["mem_total"]),
			"disk_usage_percent":        percentAny(metric["disk_used"], metric["disk_total"]),
			"accelerator_usage_percent": accUsage,
			"network_rx_bytes":          metric["network_rx_bytes"],
			"network_tx_bytes":          metric["network_tx_bytes"],
		},
		DockerStatus:    "unknown",
		RuntimeInfo:     "unknown",
		ServiceCount:    serviceCount,
		LastHeartbeatAt: isoInt64Ptr(row.LastHeartbeatAt),
		CreatedAt:       isoMillis(row.CreatedAt),
		UpdatedAt:       isoMillis(row.UpdatedAt),
		Accelerators:    accelerators,
	}
	if pool, ok, err := r.poolByNode(row.ID); err != nil {
		return NodeView{}, err
	} else if ok {
		view.PoolID = pool.ID
		view.PoolName = pool.Name
	}
	if includeDetail {
		view.Diagnostics = r.diagnostics(row.ID)
		view.HardwareTopologySummary = r.hardwareTopologySummary(row.ID)
		view.NetworkInterfaces = r.networkInterfaces(row.ID)
		view.DeviceLinks = r.deviceLinks(row.ID)
		view.DockerStatus, view.RuntimeInfo = RuntimeSummary(view.Diagnostics)
		view.Services = r.services(row.ID)
		view.Events = []any{}
	}
	return view, nil
}

func SchedulerStatusForNode(row NodeRecord, check SchedulerCheckResult) map[string]any {
	clusterStatus := strings.TrimSpace(check.Status)
	if clusterStatus == "" {
		if check.OK {
			clusterStatus = "ready"
		} else {
			clusterStatus = "unavailable"
		}
	}
	nodeName := strings.TrimSpace(row.K8sNodeName)
	nodeReady := row.K8sReady == 1
	message := strings.TrimSpace(check.Message)
	status := clusterStatus
	if !check.OK {
		if message == "" {
			message = "k3s API is not available"
		}
	} else if clusterStatus == "dry_run" {
		status = "dry_run"
		if message == "" {
			message = "dry run mode; k3s commands are not executed"
		}
	} else if len(check.Nodes) > 0 {
		if liveNode, ok := K3sNodeStatusForNode(K3sNodeMatchInput{
			Role:        row.NodeRole,
			K3sNodeName: row.K8sNodeName,
			Hostname:    row.Hostname,
			Name:        row.Name,
			OS:          row.OS,
			OSVersion:   row.OSVersion,
		}, check.Nodes); ok {
			nodeName = liveNode.Name
			nodeReady = liveNode.Ready
		} else {
			nodeReady = false
			if nodeName == "" {
				message = "node is not registered in k3s"
			} else {
				message = "node is not present in k3s cluster"
			}
		}
		if nodeReady {
			status = "ready"
			if message == "" || message == check.Message {
				message = "k3s API reachable and node is Ready"
			}
		} else {
			status = "not_ready"
			if message == "" || message == check.Message {
				message = "node is not Ready in k3s"
			}
		}
	} else if !nodeReady {
		status = "not_ready"
		if nodeName == "" {
			message = "node is not registered in k3s"
		} else {
			message = "node is not Ready in k3s"
		}
	} else {
		status = "ready"
		if message == "" {
			message = "k3s API reachable and node is Ready"
		}
	}
	return map[string]any{
		"status":         status,
		"message":        message,
		"cluster_status": clusterStatus,
		"cluster_ready":  check.OK,
		"node_ready":     nodeReady,
		"node_name":      nodeName,
	}
}

func (r NodeRead) nodeStatus(row NodeRecord) string {
	status := row.Status
	if !IsControlPlaneRole(row.NodeRole) && row.LastHeartbeatAt != nil && r.nowMillis()-*row.LastHeartbeatAt > 60_000 {
		status = "offline"
	}
	return status
}

func (r NodeRead) nowMillis() int64 {
	if r.NowMillis != nil {
		return r.NowMillis()
	}
	return time.Now().UnixMilli()
}

func (r NodeRead) metricSummary(nodeID string) map[string]any {
	if r.MetricSummary == nil {
		return map[string]any{}
	}
	return r.MetricSummary(nodeID)
}

func (r NodeRead) accelerators(nodeID string) []map[string]any {
	if r.Accelerators == nil {
		return []map[string]any{}
	}
	return r.Accelerators(nodeID)
}

func (r NodeRead) diagnostics(nodeID string) []map[string]any {
	if r.Diagnostics == nil {
		return []map[string]any{}
	}
	return r.Diagnostics(nodeID)
}

func (r NodeRead) hardwareTopologySummary(nodeID string) map[string]any {
	if r.HardwareTopologySummary == nil {
		return map[string]any{}
	}
	return r.HardwareTopologySummary(nodeID)
}

func (r NodeRead) networkInterfaces(nodeID string) []map[string]any {
	if r.NetworkInterfaces == nil {
		return []map[string]any{}
	}
	return r.NetworkInterfaces(nodeID)
}

func (r NodeRead) deviceLinks(nodeID string) []map[string]any {
	if r.DeviceLinks == nil {
		return []map[string]any{}
	}
	return r.DeviceLinks(nodeID)
}

func (r NodeRead) services(nodeID string) any {
	if r.Services == nil {
		return nil
	}
	return r.Services(nodeID)
}

func (r NodeRead) schedulerStatus(row NodeRecord, check SchedulerCheckResult) map[string]any {
	if r.SchedulerStatus != nil {
		return r.SchedulerStatus(row, check)
	}
	return SchedulerStatusForNode(row, check)
}

func (r NodeRead) installReportSummaries(nodeID string, limit int) ([]InstallReportSummary, error) {
	if r.ListInstallReportSummaries == nil {
		return nil, nil
	}
	return r.ListInstallReportSummaries(nodeID, limit)
}

func (r NodeRead) poolByNode(nodeID string) (NodePoolSummary, bool, error) {
	if r.PoolByNode == nil {
		return NodePoolSummary{}, false, nil
	}
	return r.PoolByNode(nodeID)
}

func acceleratorModels(accelerators []map[string]any) []string {
	models := make([]string, 0, len(accelerators))
	for _, accelerator := range accelerators {
		model := stringValue(accelerator["model"])
		if model != "" {
			models = append(models, model)
		}
	}
	return models
}

func percentAny(used, total any) any {
	usedValue, okUsed := toFloat(used)
	totalValue, okTotal := toFloat(total)
	if !okUsed || !okTotal || totalValue <= 0 {
		return nil
	}
	return round1((usedValue / totalValue) * 100)
}

func avgFloatFromMaps(items []map[string]any, key string) any {
	total := 0.0
	count := 0.0
	for _, item := range items {
		if value, ok := toFloat(item[key]); ok {
			total += value
			count++
		}
	}
	if count == 0 {
		return nil
	}
	return round1(total / count)
}

func isoInt64Ptr(value *int64) *string {
	if value == nil {
		return nil
	}
	return isoMillisPtr(*value)
}
