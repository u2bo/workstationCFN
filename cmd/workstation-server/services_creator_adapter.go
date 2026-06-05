package main

import (
	"context"

	serverservices "workstation-cfn/internal/server/services"
)

func (a *app) serviceCreator() serverservices.ServiceCreator {
	return serverservices.NewServiceCreator(serverservices.ServiceCreatorConfig{
		DB: a.sqlDB,
		Normalize: func(ctx context.Context, req serverservices.DeployRequestInput) (serverservices.DeployRequestInput, error) {
			normalized, err := a.normalizeDeployRequest(ctx, deployRequestFromInput(req))
			if err != nil {
				return serverservices.DeployRequestInput{}, err
			}
			return deployRequestInputFrom(normalized), nil
		},
		Validate: func(ctx context.Context, req serverservices.DeployRequestInput) (map[string]any, error) {
			return a.serviceDeployValidator().Validate(ctx, req)
		},
		LoadNode: func(_ context.Context, nodeID string) (serverservices.ServiceCreateNode, error) {
			node, err := a.nodeDetail(nodeID)
			if err != nil {
				return serverservices.ServiceCreateNode{}, err
			}
			return serviceCreateNodeFromAPI(node), nil
		},
		SelectPoolPlan: func(ctx context.Context, poolID string, params map[string]any) (serverservices.ServicePoolPlan, error) {
			return a.servicePoolPlanner().Select(ctx, poolID, params)
		},
		ResolveParameters: func(_ context.Context, template serverservices.ServiceCreateTemplate, params map[string]any) (map[string]any, error) {
			return a.resolveServiceParameters(template.Type, params), nil
		},
		Now: func(_ context.Context) int64 {
			return contextNow(contextBackground())
		},
		NewID: func(prefix string) string {
			return mustID(prefix)
		},
		EncodeRequest: func(req serverservices.DeployRequestInput) string {
			return mustJSON(req)
		},
	})
}

func deployRequestInputFrom(req deployRequest) serverservices.DeployRequestInput {
	return serverservices.DeployRequestInput{
		TemplateID:     req.TemplateID,
		NodeID:         req.NodeID,
		PoolID:         req.PoolID,
		SchedulingMode: req.SchedulingMode,
		Parameters:     req.Parameters,
	}
}

func deployRequestFromInput(req serverservices.DeployRequestInput) deployRequest {
	return deployRequest{
		TemplateID:     req.TemplateID,
		NodeID:         req.NodeID,
		PoolID:         req.PoolID,
		SchedulingMode: req.SchedulingMode,
		Parameters:     req.Parameters,
	}
}

func serviceCreateNodeFromAPI(node apiNode) serverservices.ServiceCreateNode {
	return serverservices.ServiceCreateNode{
		ID:              node.ID,
		IP:              node.IP,
		K8sNodeName:     node.K8sNodeName,
		Hostname:        node.Hostname,
		Name:            node.Name,
		SchedulerStatus: node.SchedulerStatus,
	}
}

func apiNodeFromCreateNode(node serverservices.ServiceCreateNode) apiNode {
	return apiNode{
		ID:              node.ID,
		IP:              node.IP,
		K8sNodeName:     node.K8sNodeName,
		Hostname:        node.Hostname,
		Name:            node.Name,
		SchedulerStatus: node.SchedulerStatus,
	}
}
