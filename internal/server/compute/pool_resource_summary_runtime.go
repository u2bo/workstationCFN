package compute

import (
	"context"

	serverShared "workstation-cfn/internal/server/shared"
)

type PoolResourceSummaryNode struct {
	ID              string
	Status          string
	SchedulingState string
	NodeRole        string
	SchedulerReady  bool
	Topology        PoolResourceTopology
}

func DerivePoolResourceSummaryNode(id, status, schedulingState, nodeRole string, k8sReady bool, schedulerStatus map[string]any, topology ...map[string]any) PoolResourceSummaryNode {
	node := PoolResourceSummaryNode{
		ID:              id,
		Status:          status,
		SchedulingState: schedulingState,
		NodeRole:        nodeRole,
		SchedulerReady:  serverShared.SchedulerReadyForWorkloads(k8sReady, serverShared.StringValue(schedulerStatus["status"])),
	}
	if len(topology) > 0 {
		node.Topology = PoolResourceTopologyFromMap(topology[0])
	}
	return node
}

type PoolResourceSummaryRuntime struct {
	CountActiveTasks func(context.Context, string) (int64, error)
	NodeCapacity     func(context.Context, string) (NodeCapacityRecord, error)
	ReservationUsage func(context.Context, string) (ReservationUsageRecord, error)
}

func NewDBPoolResourceSummaryRuntime(dbBackedCount func(context.Context, string) (int64, error), dbBackedCapacity func(context.Context, string) (NodeCapacityRecord, error), dbBackedUsage func(context.Context, string) (ReservationUsageRecord, error)) PoolResourceSummaryRuntime {
	return PoolResourceSummaryRuntime{
		CountActiveTasks: dbBackedCount,
		NodeCapacity:     dbBackedCapacity,
		ReservationUsage: dbBackedUsage,
	}
}

func (r PoolResourceSummaryRuntime) Summarize(ctx context.Context, poolID string, nodes []PoolResourceSummaryNode) (map[string]any, error) {
	summary := map[string]any{
		"node_count":             int64(len(nodes)),
		"online_node_count":      int64(0),
		"schedulable_node_count": int64(0),
		"total_gpu_count":        int64(0),
		"total_npu_count":        int64(0),
		"reserved_cpu_milli":     int64(0),
		"reserved_memory_bytes":  int64(0),
		"reserved_gpu_count":     int64(0),
		"reserved_npu_count":     int64(0),
		"active_task_count":      int64(0),
	}
	modelNodes := make([]PoolResourceModelNode, 0, len(nodes))
	for _, node := range nodes {
		schedulable := node.Status == "online" && node.SchedulingState == "active" && !serverShared.IsControlPlaneRole(node.NodeRole) && node.SchedulerReady
		if node.Status == "online" {
			summary["online_node_count"] = summary["online_node_count"].(int64) + 1
		}
		if schedulable {
			summary["schedulable_node_count"] = summary["schedulable_node_count"].(int64) + 1
		}
		capacity, err := r.nodeCapacity(ctx, node.ID)
		if err != nil {
			return nil, err
		}
		modelNodes = append(modelNodes, PoolResourceModelNode{
			ID:          node.ID,
			Online:      node.Status == "online",
			Schedulable: schedulable,
			Capacity:    capacity,
			Topology:    node.Topology,
		})
		summary["total_gpu_count"] = summary["total_gpu_count"].(int64) + capacity.GPUCount
		summary["total_npu_count"] = summary["total_npu_count"].(int64) + capacity.NPUCount
		usage, err := r.reservationUsage(ctx, node.ID)
		if err != nil {
			return nil, err
		}
		summary["reserved_cpu_milli"] = summary["reserved_cpu_milli"].(int64) + usage.CPUMilli
		summary["reserved_memory_bytes"] = summary["reserved_memory_bytes"].(int64) + usage.MemoryBytes
		summary["reserved_gpu_count"] = summary["reserved_gpu_count"].(int64) + usage.GPUCount
		summary["reserved_npu_count"] = summary["reserved_npu_count"].(int64) + usage.NPUCount
	}
	activeTasks, err := r.countActiveTasks(ctx, poolID)
	if err != nil {
		return nil, err
	}
	summary["active_task_count"] = activeTasks
	model := BuildPoolResourceModel(modelNodes)
	summary["resource_model"] = model
	summary["gpu_memory_bytes"] = model.GPUMemoryBytes
	return summary, nil
}

func (r PoolResourceSummaryRuntime) countActiveTasks(ctx context.Context, poolID string) (int64, error) {
	if r.CountActiveTasks == nil {
		return 0, nil
	}
	return r.CountActiveTasks(ctx, poolID)
}

func (r PoolResourceSummaryRuntime) nodeCapacity(ctx context.Context, nodeID string) (NodeCapacityRecord, error) {
	if r.NodeCapacity == nil {
		return NodeCapacityRecord{}, nil
	}
	return r.NodeCapacity(ctx, nodeID)
}

func (r PoolResourceSummaryRuntime) reservationUsage(ctx context.Context, nodeID string) (ReservationUsageRecord, error) {
	if r.ReservationUsage == nil {
		return ReservationUsageRecord{}, nil
	}
	return r.ReservationUsage(ctx, nodeID)
}
