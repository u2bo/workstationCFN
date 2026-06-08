package compute

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type SchedulePreviewPlannerInput struct {
	SchedulingMode  string
	NodeID          string
	PoolID          string
	Template        ComputeTaskTemplateRecord
	Parameters      map[string]any
	ResourceRequest map[string]any
}

type SchedulePreviewPlannerConfig struct {
	DB *sql.DB

	LoadNodeRows            func(context.Context) ([]ComputePoolNodeRecord, error)
	BuildCandidate          func(context.Context, ComputePoolNodeRecord) (SchedulePreviewCandidate, error)
	ResolvePool             func(context.Context, string) (map[string]any, []string, error)
	ResolveCandidatePool    func(context.Context, string) (string, string, error)
	NodeHasAccelerator      func(context.Context, string, string) (bool, error)
	ReservationAvailability func(context.Context, string, ResourceRequest) (bool, map[string]any, error)
	RequestedNodeExists     func(context.Context, string) (bool, error)
	PoolAdmission           func(context.Context, string, string) (PoolAdmissionResult, error)
}

type SchedulePreviewPlanner struct {
	config SchedulePreviewPlannerConfig
}

func NewSchedulePreviewPlanner(config SchedulePreviewPlannerConfig) SchedulePreviewPlanner {
	planner := SchedulePreviewPlanner{config: config}
	if planner.config.LoadNodeRows == nil && planner.config.DB != nil {
		planner.config.LoadNodeRows = func(context.Context) ([]ComputePoolNodeRecord, error) {
			return ListComputeNodes(planner.config.DB)
		}
	}
	if planner.config.RequestedNodeExists == nil && planner.config.DB != nil {
		planner.config.RequestedNodeExists = func(_ context.Context, nodeID string) (bool, error) {
			if strings.TrimSpace(nodeID) == "" {
				return false, nil
			}
			_, err := GetComputeNode(planner.config.DB, nodeID)
			if errors.Is(err, sql.ErrNoRows) {
				return false, nil
			}
			return err == nil, err
		}
	}
	if planner.config.ResolvePool == nil && planner.config.DB != nil {
		planner.config.ResolvePool = func(_ context.Context, poolID string) (map[string]any, []string, error) {
			pool, err := GetComputePool(planner.config.DB, poolID)
			if err != nil {
				return nil, nil, err
			}
			nodeIDs, err := ListComputePoolNodeIDs(planner.config.DB, poolID)
			if err != nil {
				return nil, nil, err
			}
			return PoolMap(pool), nodeIDs, nil
		}
	}
	if planner.config.ResolveCandidatePool == nil && planner.config.DB != nil {
		planner.config.ResolveCandidatePool = func(_ context.Context, nodeID string) (string, string, error) {
			pool, err := GetComputePoolForNode(planner.config.DB, nodeID)
			if errors.Is(err, sql.ErrNoRows) {
				return "", "", nil
			}
			if err != nil {
				return "", "", err
			}
			return pool.ID, pool.Name, nil
		}
	}
	if planner.config.PoolAdmission == nil && planner.config.DB != nil {
		planner.config.PoolAdmission = func(_ context.Context, poolID, taskType string) (PoolAdmissionResult, error) {
			pool, err := GetComputePool(planner.config.DB, poolID)
			if err != nil {
				return PoolAdmissionResult{}, err
			}
			defaultQueueExists := true
			if strings.TrimSpace(pool.DefaultQueueID) != "" {
				queue, err := GetComputeQueue(planner.config.DB, pool.DefaultQueueID)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return PoolAdmissionResult{}, err
				}
				defaultQueueExists = err == nil && queue.Status == "active"
			}
			return EvaluatePoolAdmission(PoolAdmissionInput{
				Pool:               PoolAdmissionPoolFromRecord(pool),
				TaskType:           taskType,
				DefaultQueueExists: defaultQueueExists,
				Now:                time.Now(),
			}), nil
		}
	}
	return planner
}

func (p SchedulePreviewPlanner) Preview(ctx context.Context, input SchedulePreviewPlannerInput) (SchedulePreview, error) {
	rows, err := p.loadNodeRows(ctx)
	if err != nil {
		return SchedulePreview{}, err
	}
	resource := ParseResourceRequest(input.ResourceRequest)
	deviceType := strings.ToLower(strings.TrimSpace(resource.DeviceType))
	if deviceType == "" {
		deviceType = "cpu"
	}

	previewReq := SchedulePreviewRequest{
		SchedulingMode:        input.SchedulingMode,
		NodeID:                input.NodeID,
		RequestedNodeExists:   true,
		TemplateEnabled:       input.Template.Enabled,
		RequiredParamsPresent: RequiredParamsPresent(input.Template.ParametersSchemaJSON, input.Parameters),
	}

	targetPoolNodes := map[string]struct{}{}
	if input.SchedulingMode == "pool" && strings.TrimSpace(input.PoolID) != "" && p.config.ResolvePool != nil {
		pool, nodeIDs, err := p.config.ResolvePool(ctx, input.PoolID)
		if err != nil {
			return SchedulePreview{}, err
		}
		previewReq.Pool = pool
		if p.config.PoolAdmission != nil {
			admission, err := p.config.PoolAdmission(ctx, input.PoolID, input.Template.Type)
			if err != nil {
				return SchedulePreview{}, err
			}
			previewReq.PoolAdmission = &admission
		}
		for _, nodeID := range nodeIDs {
			targetPoolNodes[nodeID] = struct{}{}
		}
	}

	candidates := make([]SchedulePreviewCandidate, 0, len(rows))
	for _, row := range rows {
		candidate, err := p.buildCandidate(ctx, row)
		if err != nil {
			return SchedulePreview{}, err
		}
		if p.config.ResolveCandidatePool != nil {
			poolID, poolName, err := p.config.ResolveCandidatePool(ctx, candidate.ID)
			if err != nil {
				return SchedulePreview{}, err
			}
			candidate.PoolID = poolID
			candidate.PoolName = poolName
		}
		if input.SchedulingMode == "pool" {
			_, candidate.InTargetPool = targetPoolNodes[candidate.ID]
		}
		ok, _ := EvaluateSchedulePreviewCandidate(previewReq, candidate)
		if ok && deviceType != "cpu" && candidate.NodeType != deviceType && p.config.NodeHasAccelerator != nil {
			hasAccelerator, err := p.config.NodeHasAccelerator(ctx, candidate.ID, deviceType)
			if err != nil {
				return SchedulePreview{}, err
			}
			if !hasAccelerator {
				candidate.MissingRequiredAccelerator = true
			}
		}
		ok, _ = EvaluateSchedulePreviewCandidate(previewReq, candidate)
		if ok && p.config.ReservationAvailability != nil {
			available, resourceCheck, err := p.config.ReservationAvailability(ctx, candidate.ID, resource)
			if err != nil {
				return SchedulePreview{}, err
			}
			candidate.ResourceAvailable = available
			candidate.ResourceCheck = resourceCheck
		}
		candidates = append(candidates, candidate)
	}

	preview := BuildSchedulePreview(previewReq, candidates)
	if !preview.Feasible && strings.TrimSpace(input.NodeID) != "" {
		exists, err := p.requestedNodeExists(ctx, input.NodeID)
		if err != nil {
			return SchedulePreview{}, err
		}
		if !exists {
			previewReq.RequestedNodeExists = false
			return BuildSchedulePreview(previewReq, candidates), nil
		}
	}
	return preview, nil
}

func (p SchedulePreviewPlanner) loadNodeRows(ctx context.Context) ([]ComputePoolNodeRecord, error) {
	if p.config.LoadNodeRows == nil {
		return nil, nil
	}
	return p.config.LoadNodeRows(ctx)
}

func (p SchedulePreviewPlanner) buildCandidate(ctx context.Context, row ComputePoolNodeRecord) (SchedulePreviewCandidate, error) {
	if p.config.BuildCandidate == nil {
		return SchedulePreviewCandidate{}, nil
	}
	return p.config.BuildCandidate(ctx, row)
}

func (p SchedulePreviewPlanner) requestedNodeExists(ctx context.Context, nodeID string) (bool, error) {
	if p.config.RequestedNodeExists == nil {
		return true, nil
	}
	return p.config.RequestedNodeExists(ctx, nodeID)
}
