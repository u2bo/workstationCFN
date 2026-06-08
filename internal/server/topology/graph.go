package topology

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type GraphInput struct {
	Pools         []map[string]any
	Queues        []map[string]any
	QuotaPolicies []map[string]any
	Nodes         []GraphNode
	Services      []GraphService
	Tasks         []map[string]any
	Reservations  []map[string]any
	Alerts        []GraphAlert
}

type GraphNode struct {
	ID                      string
	PoolID                  string
	Status                  string
	SchedulingState         string
	NodeRole                string
	K8sReady                bool
	SchedulerStatus         map[string]any
	Accelerators            []map[string]any
	HardwareTopologySummary map[string]any
}

type GraphService struct {
	ID           string
	PoolID       string
	NodeID       string
	Status       string
	HealthStatus string
	LastError    string
}

type GraphAlert struct {
	ID         string
	SourceType string
	SourceID   string
	Status     string
}

type Edge struct {
	ID     string
	From   string
	To     string
	Type   string
	Status string
}

type Summary struct {
	PoolCount              int64
	NodeCount              int64
	OnlineNodeCount        int64
	SchedulableNodeCount   int64
	ServiceCount           int64
	AbnormalServiceCount   int64
	RunningTaskCount       int64
	QueuedTaskCount        int64
	BlockedTaskCount       int64
	FailedTaskCount        int64
	AlertCount             int64
	TotalGPUCount          int64
	ReservedGPUCount       int64
	ReservedNPUCount       int64
	TopologyReadyNodeCount int64
	HighSpeedNICCount      int64
	RDMACapableNodeCount   int64
	TopologyWarnings       []string
}

func BuildEdges(input GraphInput) []Edge {
	edgesByID := map[string]Edge{}
	add := func(from, to, edgeType, status string) {
		if from == "" || to == "" {
			return
		}
		id := from + "->" + to + ":" + edgeType
		edgesByID[id] = Edge{ID: id, From: from, To: to, Type: edgeType, Status: status}
	}
	for _, queue := range input.Queues {
		add("queue:"+stringValue(queue["id"]), "pool:"+stringValue(queue["compute_pool_id"]), "queue_pool", stringValue(queue["status"]))
	}
	for _, quota := range input.QuotaPolicies {
		quotaID := "quota:" + stringValue(quota["id"])
		add(quotaID, "pool:"+stringValue(quota["pool_id"]), "quota_pool", stringValue(quota["status"]))
		add(quotaID, "queue:"+stringValue(quota["queue_id"]), "quota_queue", stringValue(quota["status"]))
	}
	for _, node := range input.Nodes {
		add("pool:"+node.PoolID, "node:"+node.ID, "pool_node", node.Status)
	}
	for _, service := range input.Services {
		add("pool:"+service.PoolID, "service:"+service.ID, "pool_service", service.Status)
		add("node:"+service.NodeID, "service:"+service.ID, "node_service", service.Status)
	}
	for _, task := range input.Tasks {
		taskID := "task:" + stringValue(task["id"])
		add("pool:"+stringValue(task["pool_id"]), taskID, "pool_task", stringValue(task["status"]))
		add("queue:"+stringValue(task["queue_id"]), taskID, "queue_task", stringValue(task["status"]))
		add("node:"+stringValue(task["node_id"]), taskID, "node_task", stringValue(task["status"]))
	}
	for _, reservation := range input.Reservations {
		add("task:"+stringValue(reservation["task_id"]), "reservation:"+stringValue(reservation["id"]), "task_reservation", stringValue(reservation["status"]))
		add("reservation:"+stringValue(reservation["id"]), "node:"+stringValue(reservation["node_id"]), "reservation_node", stringValue(reservation["status"]))
	}
	for _, alert := range input.Alerts {
		switch alert.SourceType {
		case "service":
			add("service:"+alert.SourceID, "alert:"+alert.ID, "service_alert", alert.Status)
		case "task", "compute_task":
			add("task:"+alert.SourceID, "alert:"+alert.ID, "task_alert", alert.Status)
		case "node":
			add("node:"+alert.SourceID, "alert:"+alert.ID, "node_alert", alert.Status)
		}
	}
	ids := make([]string, 0, len(edgesByID))
	for id := range edgesByID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	edges := make([]Edge, 0, len(ids))
	for _, id := range ids {
		edges = append(edges, edgesByID[id])
	}
	return edges
}

func Summarize(input GraphInput) Summary {
	summary := Summary{
		PoolCount:    int64(len(input.Pools)),
		NodeCount:    int64(len(input.Nodes)),
		ServiceCount: int64(len(input.Services)),
		AlertCount:   int64(len(input.Alerts)),
	}
	for _, node := range input.Nodes {
		if node.Status == "online" {
			summary.OnlineNodeCount++
		}
		if NodeSchedulable(NodeState{
			Status:          node.Status,
			SchedulingState: node.SchedulingState,
			NodeRole:        node.NodeRole,
			K8sReady:        node.K8sReady,
			SchedulerStatus: stringValue(node.SchedulerStatus["status"]),
		}) {
			summary.SchedulableNodeCount++
		}
		for _, accelerator := range node.Accelerators {
			accType := strings.ToLower(stringValue(accelerator["type"]) + " " + stringValue(accelerator["vendor"]))
			if strings.Contains(accType, "gpu") || strings.Contains(accType, "nvidia") {
				summary.TotalGPUCount++
			}
		}
		if node.Status == "online" {
			topology := node.HardwareTopologySummary
			if strings.EqualFold(stringValue(topology["status"]), "ok") {
				summary.TopologyReadyNodeCount++
			}
			summary.HighSpeedNICCount += intValue(topology["high_speed_nic_count"])
			if boolGraphValue(topology["rdma_capable"]) {
				summary.RDMACapableNodeCount++
			}
			for _, warning := range stringSliceValue(topology["warnings"]) {
				if warning == "" {
					continue
				}
				summary.TopologyWarnings = append(summary.TopologyWarnings, node.ID+": "+warning)
			}
		}
	}
	for _, service := range input.Services {
		if ServiceAbnormal(ServiceState{Status: service.Status, HealthStatus: service.HealthStatus, LastError: service.LastError}) {
			summary.AbnormalServiceCount++
		}
	}
	for _, task := range input.Tasks {
		switch stringValue(task["status"]) {
		case "running", "pulling", "scheduling":
			summary.RunningTaskCount++
		case "queued":
			summary.QueuedTaskCount++
		case "blocked":
			summary.BlockedTaskCount++
		case "failed":
			summary.FailedTaskCount++
		}
	}
	for _, reservation := range input.Reservations {
		if stringValue(reservation["status"]) == "active" {
			summary.ReservedGPUCount += intValue(reservation["gpu_count"])
			summary.ReservedNPUCount += intValue(reservation["npu_count"])
		}
	}
	return summary
}

func boolGraphValue(value any) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		parsed, _ := strconv.ParseBool(strings.TrimSpace(typed))
		return parsed
	default:
		return false
	}
}

func stringSliceValue(value any) []string {
	switch typed := value.(type) {
	case []string:
		return typed
	case []any:
		items := make([]string, 0, len(typed))
		for _, item := range typed {
			text := strings.TrimSpace(stringValue(item))
			if text != "" {
				items = append(items, text)
			}
		}
		return items
	default:
		return nil
	}
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

func intValue(value any) int64 {
	switch typed := value.(type) {
	case int:
		return int64(typed)
	case int64:
		return typed
	case float64:
		return int64(typed)
	case float32:
		return int64(typed)
	case string:
		parsed, _ := strconv.ParseInt(strings.TrimSpace(typed), 10, 64)
		return parsed
	default:
		return 0
	}
}
