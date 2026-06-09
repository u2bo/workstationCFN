package main

import (
	"context"
	"errors"
	"strings"

	servercompute "workstation-cfn/internal/server/compute"
)

func defaultComputeSchedulerConfig() computeSchedulerConfig {
	return servercompute.DefaultSchedulerConfig()
}

func (a *app) computeSchedulerConfig(ctx context.Context) (computeSchedulerConfig, error) {
	if a.computeScheduler != nil {
		config := *a.computeScheduler
		if config.OrphanReservationGraceSeconds <= 0 {
			config.OrphanReservationGraceSeconds = defaultComputeSchedulerConfig().OrphanReservationGraceSeconds
		}
		return config, nil
	}
	if a.queries != nil {
		policy, err := a.loadComputeSchedulerPolicy(ctx)
		if err != nil {
			return computeSchedulerConfig{}, err
		}
		return computeSchedulerPolicyConfig(policy), nil
	}
	return defaultComputeSchedulerConfig(), nil
}

func (a *app) computeSchedulerPolicyHandlers() servercompute.SchedulerPolicyHandlers {
	return servercompute.SchedulerPolicyHandlers{
		AuditRecorder: a.auditRecorder(),
		LoadPolicy: func(ctx context.Context) (servercompute.SchedulerPolicy, error) {
			return a.loadComputeSchedulerPolicy(ctx)
		},
		SavePolicy: func(ctx context.Context, policy servercompute.SchedulerPolicy, actorID string) error {
			return a.saveComputeSchedulerPolicy(ctx, computeSchedulerPolicy(policy), actorID)
		},
	}
}

func (a *app) countActiveComputeTasks(ctx context.Context) (int64, error) {
	return servercompute.CountActiveComputeTasks(a.sqlDB)
}

func (a *app) countActiveComputeTasksByNode(ctx context.Context, nodeID string) (int64, error) {
	return servercompute.CountActiveComputeTasksByNode(a.sqlDB, nodeID)
}

func (a *app) computeGovernanceAvailability(ctx context.Context, nodeID string) (bool, map[string]any, error) {
	config, err := a.computeSchedulerConfig(ctx)
	if err != nil {
		return false, nil, err
	}
	activeCount, err := a.countActiveComputeTasks(ctx)
	if err != nil {
		return false, nil, err
	}
	nodeActiveCount, err := a.countActiveComputeTasksByNode(ctx, nodeID)
	if err != nil {
		return false, nil, err
	}
	available, result := servercompute.GovernanceAvailability(config, activeCount, nodeActiveCount)
	return available, result, nil
}

func (a *app) computeQueueGovernanceAvailability(ctx context.Context, queueID string) (bool, map[string]any, error) {
	queue, err := a.computeQueueForRequest(ctx, queueID)
	if err != nil {
		var apiErr httpError
		if errors.As(err, &apiErr) && apiErr.code == "QUEUE_NOT_FOUND" {
			return false, map[string]any{
				"queue_id":   strings.TrimSpace(queueID),
				"blocked_by": "QUEUE_NOT_FOUND",
				"reason":     "compute queue not found",
			}, nil
		}
		return false, nil, err
	}
	activeCount, err := servercompute.CountActiveComputeTasksByQueue(a.sqlDB, queue.ID)
	if err != nil {
		return false, nil, err
	}
	available, result := servercompute.QueueGovernanceAvailability(queue, activeCount)
	return available, result, nil
}

func (a *app) nodeHasAccelerator(ctx context.Context, nodeID, deviceType string) (bool, error) {
	return servercompute.NodeHasAccelerator(a.sqlDB, nodeID, deviceType)
}

func parseComputeResourceRequest(resource map[string]any) computeResourceRequest {
	req := servercompute.ParseResourceRequest(resource)
	return computeResourceRequest{
		DeviceType:  req.DeviceType,
		CPUMilli:    req.CPUMilli,
		MemoryBytes: req.MemoryBytes,
		GPUCount:    req.GPUCount,
		NPUCount:    req.NPUCount,
	}
}

func parseComputeCPUMilli(value any) int64 {
	return servercompute.ParseCPUMilli(value)
}

func parseComputeMemoryRequest(resource map[string]any) int64 {
	return servercompute.ParseMemoryRequest(resource)
}

func parseComputeMemoryBytes(value any) int64 {
	return servercompute.ParseMemoryBytes(value)
}

func (a *app) computeNodeCapacity(ctx context.Context, nodeID string) (computeNodeCapacity, error) {
	return servercompute.NodeCapacity(a.sqlDB, nodeID)
}

func (a *app) activeComputeReservationUsage(ctx context.Context, nodeID string) (computeReservationUsage, error) {
	return servercompute.ActiveReservationUsageByNode(a.sqlDB, nodeID)
}

func (a *app) computeReservationAvailability(ctx context.Context, nodeID string, req computeResourceRequest) (bool, map[string]any, error) {
	capacity, err := a.computeNodeCapacity(ctx, nodeID)
	if err != nil {
		return false, nil, err
	}
	used, err := a.activeComputeReservationUsage(ctx, nodeID)
	if err != nil {
		return false, nil, err
	}
	available, result := servercompute.ReservationAvailability(capacity, used, servercompute.ResourceRequest{
		DeviceType:  req.DeviceType,
		CPUMilli:    req.CPUMilli,
		MemoryBytes: req.MemoryBytes,
		GPUCount:    req.GPUCount,
		NPUCount:    req.NPUCount,
	})
	return available, result, nil
}

func (a *app) computeReservationHandlers() servercompute.ReservationHandlers {
	return servercompute.ReservationHandlers{
		ListReservations: func() ([]servercompute.ReservationRecord, error) {
			return servercompute.ListActiveReservations(a.sqlDB)
		},
		ListNodeReservations: func(nodeID string) ([]servercompute.ReservationRecord, error) {
			return servercompute.ListActiveReservationsForNode(a.sqlDB, nodeID)
		},
	}
}

func (a *app) previewComputeSchedule(ctx context.Context, req computeTaskRequest, template servercompute.ComputeTaskTemplateRecord, parameters, resourceRequest map[string]any) (computeSchedulePreview, error) {
	return a.computeSchedulePreviewPlanner().Preview(ctx, servercompute.SchedulePreviewPlannerInput{
		SchedulingMode:  req.SchedulingMode,
		NodeID:          req.NodeID,
		PoolID:          req.PoolID,
		Template:        template,
		Parameters:      parameters,
		ResourceRequest: resourceRequest,
	})
}

func (a *app) computeSchedulePreviewPlanner() servercompute.SchedulePreviewPlanner {
	return servercompute.NewSchedulePreviewPlanner(a.newComputeSchedulePreviewPlannerConfig())
}

func (a *app) newComputeSchedulePreviewPlannerConfig() servercompute.SchedulePreviewPlannerConfig {
	k3s := a.k3sChecker()
	return servercompute.SchedulePreviewPlannerConfig{
		DB: a.sqlDB,
		BuildCandidate: func(_ context.Context, row servercompute.ComputePoolNodeRecord) (servercompute.SchedulePreviewCandidate, error) {
			node, err := a.enrichNode(servercompute.ComputePoolNodeRecordToNodeRecord(row), false, k3s)
			if err != nil {
				return servercompute.SchedulePreviewCandidate{}, err
			}
			runtime := servercompute.DeriveSchedulePreviewRuntime(node.NodeRole, node.K8sReady, node.SchedulerStatus)
			return servercompute.SchedulePreviewCandidate{
				ID:              node.ID,
				Name:            node.Name,
				NodeType:        node.NodeType,
				NodeRole:        node.NodeRole,
				Status:          node.Status,
				SchedulingState: node.SchedulingState,
				K8sReady:        node.K8sReady,
				SchedulerStatus: node.SchedulerStatus,
				IsControlPlane:  runtime.IsControlPlane,
				SchedulerReady:  runtime.SchedulerReady,
			}, nil
		},
		NodeHasAccelerator: func(ctx context.Context, nodeID, deviceType string) (bool, error) {
			return a.nodeHasAccelerator(ctx, nodeID, deviceType)
		},
		ReservationAvailability: func(ctx context.Context, nodeID string, req servercompute.ResourceRequest) (bool, map[string]any, error) {
			return a.computeReservationAvailability(ctx, nodeID, computeResourceRequestFromInternal(req))
		},
	}
}
