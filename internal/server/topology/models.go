package topology

type Data struct {
	Pools         []map[string]any
	Queues        []map[string]any
	QuotaPolicies []map[string]any
	Nodes         []map[string]any
	Services      []map[string]any
	Tasks         []map[string]any
	Reservations  []map[string]any
	Alerts        []map[string]any
}

type Response struct {
	Summary       ResponseSummary  `json:"summary"`
	Pools         []map[string]any `json:"pools"`
	Queues        []map[string]any `json:"queues"`
	QuotaPolicies []map[string]any `json:"quota_policies"`
	Nodes         []map[string]any `json:"nodes"`
	Services      []map[string]any `json:"services"`
	Tasks         []map[string]any `json:"tasks"`
	Reservations  []map[string]any `json:"reservations"`
	Alerts        []map[string]any `json:"alerts"`
	Edges         []ResponseEdge   `json:"edges"`
}

type ResponseEdge struct {
	ID     string `json:"id"`
	From   string `json:"from"`
	To     string `json:"to"`
	Type   string `json:"type"`
	Status string `json:"status,omitempty"`
}

type ResponseSummary struct {
	PoolCount              int64    `json:"pool_count"`
	NodeCount              int64    `json:"node_count"`
	OnlineNodeCount        int64    `json:"online_node_count"`
	SchedulableNodeCount   int64    `json:"schedulable_node_count"`
	ServiceCount           int64    `json:"service_count"`
	AbnormalServiceCount   int64    `json:"abnormal_service_count"`
	RunningTaskCount       int64    `json:"running_task_count"`
	QueuedTaskCount        int64    `json:"queued_task_count"`
	BlockedTaskCount       int64    `json:"blocked_task_count"`
	FailedTaskCount        int64    `json:"failed_task_count"`
	AlertCount             int64    `json:"alert_count"`
	TotalGPUCount          int64    `json:"total_gpu_count"`
	ReservedGPUCount       int64    `json:"reserved_gpu_count"`
	ReservedNPUCount       int64    `json:"reserved_npu_count"`
	TopologyReadyNodeCount int64    `json:"topology_ready_node_count"`
	HighSpeedNICCount      int64    `json:"high_speed_nic_count"`
	RDMACapableNodeCount   int64    `json:"rdma_capable_node_count"`
	TopologyWarnings       []string `json:"topology_warnings,omitempty"`
}

func BuildResponse(data Data) Response {
	graph := graphInputFromData(data)
	serverEdges := BuildEdges(graph)
	serverSummary := Summarize(graph)
	edges := make([]ResponseEdge, 0, len(serverEdges))
	for _, edge := range serverEdges {
		edges = append(edges, ResponseEdge{
			ID:     edge.ID,
			From:   edge.From,
			To:     edge.To,
			Type:   edge.Type,
			Status: edge.Status,
		})
	}
	return Response{
		Summary: ResponseSummary{
			PoolCount:              serverSummary.PoolCount,
			NodeCount:              serverSummary.NodeCount,
			OnlineNodeCount:        serverSummary.OnlineNodeCount,
			SchedulableNodeCount:   serverSummary.SchedulableNodeCount,
			ServiceCount:           serverSummary.ServiceCount,
			AbnormalServiceCount:   serverSummary.AbnormalServiceCount,
			RunningTaskCount:       serverSummary.RunningTaskCount,
			QueuedTaskCount:        serverSummary.QueuedTaskCount,
			BlockedTaskCount:       serverSummary.BlockedTaskCount,
			FailedTaskCount:        serverSummary.FailedTaskCount,
			AlertCount:             serverSummary.AlertCount,
			TotalGPUCount:          serverSummary.TotalGPUCount,
			ReservedGPUCount:       serverSummary.ReservedGPUCount,
			ReservedNPUCount:       serverSummary.ReservedNPUCount,
			TopologyReadyNodeCount: serverSummary.TopologyReadyNodeCount,
			HighSpeedNICCount:      serverSummary.HighSpeedNICCount,
			RDMACapableNodeCount:   serverSummary.RDMACapableNodeCount,
			TopologyWarnings:       serverSummary.TopologyWarnings,
		},
		Pools:         data.Pools,
		Queues:        data.Queues,
		QuotaPolicies: data.QuotaPolicies,
		Nodes:         data.Nodes,
		Services:      data.Services,
		Tasks:         data.Tasks,
		Reservations:  data.Reservations,
		Alerts:        data.Alerts,
		Edges:         edges,
	}
}

func graphInputFromData(data Data) GraphInput {
	nodes := make([]GraphNode, 0, len(data.Nodes))
	for _, node := range data.Nodes {
		nodes = append(nodes, GraphNode{
			ID:                      stringValue(node["id"]),
			PoolID:                  stringValue(node["pool_id"]),
			Status:                  stringValue(node["status"]),
			SchedulingState:         stringValue(node["scheduling_state"]),
			NodeRole:                stringValue(node["node_role"]),
			K8sReady:                boolValue(node["k8s_ready"]),
			SchedulerStatus:         mapValue(node["scheduler_status"]),
			Accelerators:            sliceMapValue(node["accelerators"]),
			HardwareTopologySummary: mapValue(node["hardware_topology_summary"]),
		})
	}
	services := make([]GraphService, 0, len(data.Services))
	for _, service := range data.Services {
		services = append(services, GraphService{
			ID:           stringValue(service["id"]),
			PoolID:       stringValue(service["pool_id"]),
			NodeID:       stringValue(service["node_id"]),
			Status:       stringValue(service["status"]),
			HealthStatus: stringValue(service["health_status"]),
			LastError:    stringValue(service["last_error"]),
		})
	}
	alerts := make([]GraphAlert, 0, len(data.Alerts))
	for _, alert := range data.Alerts {
		alerts = append(alerts, GraphAlert{
			ID:         stringValue(alert["id"]),
			SourceType: stringValue(alert["source_type"]),
			SourceID:   stringValue(alert["source_id"]),
			Status:     stringValue(alert["status"]),
		})
	}
	return GraphInput{
		Pools:         data.Pools,
		Queues:        data.Queues,
		QuotaPolicies: data.QuotaPolicies,
		Nodes:         nodes,
		Services:      services,
		Tasks:         data.Tasks,
		Reservations:  data.Reservations,
		Alerts:        alerts,
	}
}

func mapValue(value any) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	if typed, ok := value.(map[string]any); ok {
		return typed
	}
	return map[string]any{}
}

func sliceMapValue(value any) []map[string]any {
	if value == nil {
		return nil
	}
	items, ok := value.([]any)
	if !ok {
		if typed, ok := value.([]map[string]any); ok {
			return typed
		}
		return nil
	}
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if mapped, ok := item.(map[string]any); ok {
			result = append(result, mapped)
		}
	}
	return result
}

func boolValue(value any) bool {
	typed, ok := value.(bool)
	return ok && typed
}
