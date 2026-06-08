package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	servercompute "workstation-cfn/internal/server/compute"
)

type ServicePoolPlannerConfig struct {
	DB *sql.DB

	LoadPool           func(context.Context, string) (servercompute.ComputePoolRecord, error)
	LoadPoolNodes      func(context.Context, string) ([]servercompute.ComputePoolNodeRecord, error)
	BuildNode          func(context.Context, servercompute.ComputePoolNodeRecord) (ServiceDeployPoolNode, error)
	PoolMap            func(servercompute.ComputePoolRecord) map[string]any
	ReservationCount   func(string) (int64, error)
	NodeHasAccelerator func(context.Context, string, string) (bool, error)
	PoolAdmission      func(context.Context, servercompute.ComputePoolRecord, string) servercompute.PoolAdmissionResult
}

type ServicePoolPlanner struct {
	config ServicePoolPlannerConfig
}

type ServicePoolPlan struct {
	SelectedNodeID string
	Candidates     []map[string]any
	Pool           map[string]any
	PoolAdmission  *servercompute.PoolAdmissionResult
}

func NewServicePoolPlanner(config ServicePoolPlannerConfig) ServicePoolPlanner {
	planner := ServicePoolPlanner{config: config}
	if planner.config.LoadPool == nil && planner.config.DB != nil {
		planner.config.LoadPool = func(_ context.Context, poolID string) (servercompute.ComputePoolRecord, error) {
			return servercompute.GetComputePool(planner.config.DB, poolID)
		}
	}
	if planner.config.LoadPoolNodes == nil && planner.config.DB != nil {
		planner.config.LoadPoolNodes = func(_ context.Context, poolID string) ([]servercompute.ComputePoolNodeRecord, error) {
			return servercompute.ListComputePoolNodes(planner.config.DB, poolID)
		}
	}
	if planner.config.ReservationCount == nil && planner.config.DB != nil {
		planner.config.ReservationCount = func(nodeID string) (int64, error) {
			return servercompute.CountActiveReservationsForNode(planner.config.DB, nodeID)
		}
	}
	if planner.config.PoolAdmission == nil && planner.config.DB != nil {
		planner.config.PoolAdmission = func(_ context.Context, row servercompute.ComputePoolRecord, templateType string) servercompute.PoolAdmissionResult {
			defaultQueueExists := true
			if strings.TrimSpace(row.DefaultQueueID) != "" {
				queue, err := servercompute.GetComputeQueue(planner.config.DB, row.DefaultQueueID)
				defaultQueueExists = err == nil && queue.Status == "active"
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					defaultQueueExists = false
				}
			}
			return servercompute.EvaluatePoolAdmission(servercompute.PoolAdmissionInput{
				Pool:               servercompute.PoolAdmissionPoolFromRecord(row),
				TaskType:           templateType,
				DefaultQueueExists: defaultQueueExists,
			})
		}
	}
	return planner
}

func (p ServicePoolPlanner) Select(ctx context.Context, poolID string, params map[string]any) (ServicePoolPlan, error) {
	poolRow, err := p.loadPool(ctx, poolID)
	if err != nil {
		return ServicePoolPlan{}, err
	}
	pool := p.poolMap(poolRow)
	if p.config.PoolAdmission != nil {
		admission := p.config.PoolAdmission(ctx, poolRow, stringValue(params["template_type"]))
		if !admission.Allowed {
			return ServicePoolPlan{Pool: pool, PoolAdmission: &admission}, nil
		}
	}
	rows, err := p.loadPoolNodes(ctx, poolID)
	if err != nil {
		return ServicePoolPlan{Pool: pool}, err
	}
	nodes := make([]ServiceDeployPoolNode, 0, len(rows))
	for _, row := range rows {
		node, err := p.buildNode(ctx, row)
		if err != nil {
			return ServicePoolPlan{Pool: pool}, err
		}
		nodes = append(nodes, node)
	}
	deviceTypeRequired := ServiceDeployDeviceType(params)
	selectedID, items, err := ServicePoolSelector{
		ReservationCount: p.config.ReservationCount,
		DeviceAvailable: func(ctx context.Context, node ServiceDeployPoolNode) (bool, error) {
			return p.deviceAvailable(ctx, node, deviceTypeRequired)
		},
	}.Select(ctx, ServicePoolSelectionInput{
		PoolID:             poolRow.ID,
		PoolName:           poolRow.Name,
		PoolStatus:         poolRow.Status,
		DeviceTypeRequired: deviceTypeRequired,
		Nodes:              nodes,
	})
	if err != nil {
		return ServicePoolPlan{Pool: pool}, err
	}
	return ServicePoolPlan{
		SelectedNodeID: selectedID,
		Candidates:     items,
		Pool:           pool,
	}, nil
}

func (p ServicePoolPlanner) loadPool(ctx context.Context, poolID string) (servercompute.ComputePoolRecord, error) {
	if p.config.LoadPool == nil {
		return servercompute.ComputePoolRecord{}, nil
	}
	return p.config.LoadPool(ctx, poolID)
}

func (p ServicePoolPlanner) loadPoolNodes(ctx context.Context, poolID string) ([]servercompute.ComputePoolNodeRecord, error) {
	if p.config.LoadPoolNodes == nil {
		return nil, nil
	}
	return p.config.LoadPoolNodes(ctx, poolID)
}

func (p ServicePoolPlanner) buildNode(ctx context.Context, row servercompute.ComputePoolNodeRecord) (ServiceDeployPoolNode, error) {
	if p.config.BuildNode == nil {
		return ServiceDeployPoolNode{}, nil
	}
	return p.config.BuildNode(ctx, row)
}

func (p ServicePoolPlanner) poolMap(row servercompute.ComputePoolRecord) map[string]any {
	if p.config.PoolMap != nil {
		return p.config.PoolMap(row)
	}
	return map[string]any{
		"id":     row.ID,
		"name":   row.Name,
		"status": row.Status,
	}
}

func (p ServicePoolPlanner) deviceAvailable(ctx context.Context, node ServiceDeployPoolNode, deviceType string) (bool, error) {
	deviceType = strings.ToLower(strings.TrimSpace(deviceType))
	if deviceType == "" || deviceType == "cpu" {
		return true, nil
	}
	if strings.EqualFold(strings.TrimSpace(node.NodeType), deviceType) {
		return true, nil
	}
	if p.config.NodeHasAccelerator == nil {
		return false, nil
	}
	return p.config.NodeHasAccelerator(ctx, node.ID, deviceType)
}
