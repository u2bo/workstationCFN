package main

import (
	"context"
	"time"

	servercompute "workstation-cfn/internal/server/compute"
	serverservices "workstation-cfn/internal/server/services"
)

func (a *app) normalizeDeployRequest(ctx context.Context, req deployRequest) (deployRequest, error) {
	normalized, err := a.serviceRequestNormalizer().Normalize(ctx, deployRequestInputFrom(req))
	return deployRequestFromInput(normalized), err
}

func (a *app) serviceRequestNormalizer() serverservices.DeployRequestNormalizer {
	return serverservices.NewDBDeployRequestNormalizer(a.sqlDB)
}

func (a *app) validateDeploy(req deployRequest) (map[string]any, error) {
	return a.serviceDeployValidator().Validate(contextBackground(), serverservices.DeployRequestInput{
		TemplateID:     req.TemplateID,
		NodeID:         req.NodeID,
		PoolID:         req.PoolID,
		SchedulingMode: req.SchedulingMode,
		Parameters:     req.Parameters,
	})
}

func (a *app) serviceDeployValidator() serverservices.DeployValidator {
	probe := a.serviceDependencyProbe()
	return serverservices.NewDeployValidator(serverservices.DeployValidatorConfig{
		DB: a.sqlDB,
		Normalize: func(ctx context.Context, req serverservices.DeployRequestInput) (serverservices.DeployRequestInput, error) {
			normalized, err := a.normalizeDeployRequest(ctx, deployRequestFromInput(req))
			if err != nil {
				return serverservices.DeployRequestInput{}, err
			}
			return deployRequestInputFrom(normalized), nil
		},
		LoadNode: func(_ context.Context, nodeID string) (serverservices.DeployValidationNode, error) {
			node, err := a.nodeDetail(nodeID)
			if err != nil {
				return serverservices.DeployValidationNode{}, err
			}
			return serverservices.DeployValidationNode{
				ID:              node.ID,
				Name:            node.Name,
				IP:              node.IP,
				NodeType:        node.NodeType,
				NodeRole:        node.NodeRole,
				Status:          node.Status,
				AgentOnline:     node.AgentOnline,
				SchedulingState: node.SchedulingState,
				K8sReady:        node.K8sReady,
				SchedulerStatus: node.SchedulerStatus,
				NodeRoleAllowed: serverservices.ServiceWorkloadNodeRoleAllowed(node.NodeRole),
				SchedulerReady:  serverservices.ServiceWorkloadSchedulerReady(node.K8sReady, node.SchedulerStatus),
			}, nil
		},
		SelectPoolPlan: func(ctx context.Context, poolID string, params map[string]any) (serverservices.ServicePoolPlan, error) {
			return a.servicePoolPlanner().Select(ctx, poolID, params)
		},
		PortAvailable: func(port int64) bool {
			return !a.portInUse(port)
		},
		K3sStatus: func(context.Context) serverservices.DeployValidationK3sStatus {
			k3s := a.k3sChecker()
			return serverservices.DeployValidationK3sStatus{
				OK:      k3s.OK,
				Message: k3s.Message,
			}
		},
		ExternalModelReachable: func(_ context.Context, params map[string]any) bool {
			return probe.ExternalModelReachable(params)
		},
		InternalOllamaAvailable: func(_ context.Context, params map[string]any) bool {
			return probe.InternalOllamaAvailable(params)
		},
	})
}

func (a *app) serviceDependencyProbe() serverservices.ServiceDependencyProbe {
	return serverservices.ServiceDependencyProbe{
		LoadService:          a.serviceDependencyStatus,
		ListTemplateServices: a.serviceTemplateDependencyStatuses,
	}
}

func (a *app) serviceDependencyStatus(serviceID string) (serverservices.ServiceDependencyStatus, error) {
	service, err := a.serviceDetail(serviceID)
	if err != nil {
		return serverservices.ServiceDependencyStatus{}, err
	}
	return serviceDependencyStatusFromAPI(service), nil
}

func (a *app) serviceTemplateDependencyStatuses(templateType string) ([]serverservices.ServiceDependencyStatus, error) {
	services := a.servicesForTemplate(templateType)
	items := make([]serverservices.ServiceDependencyStatus, 0, len(services))
	for _, service := range services {
		items = append(items, serviceDependencyStatusFromAPI(service))
	}
	return items, nil
}

func serviceDependencyStatusFromAPI(service apiService) serverservices.ServiceDependencyStatus {
	return serverservices.ServiceDependencyStatus{
		TemplateType: service.TemplateType,
		Status:       service.Status,
	}
}

func (a *app) servicePoolPlanner() serverservices.ServicePoolPlanner {
	k3s := a.k3sChecker()
	return serverservices.NewServicePoolPlanner(serverservices.ServicePoolPlannerConfig{
		DB: a.sqlDB,
		BuildNode: func(_ context.Context, row servercompute.ComputePoolNodeRecord) (serverservices.ServiceDeployPoolNode, error) {
			node, err := a.enrichNode(servercompute.ComputePoolNodeRecordToNodeRecord(row), false, k3s)
			if err != nil {
				return serverservices.ServiceDeployPoolNode{}, err
			}
			return serverservices.ServiceDeployPoolNode{
				ID:              node.ID,
				Name:            node.Name,
				IP:              node.IP,
				NodeType:        node.NodeType,
				NodeRole:        node.NodeRole,
				Status:          node.Status,
				AgentOnline:     node.AgentOnline,
				SchedulingState: node.SchedulingState,
				K8sReady:        node.K8sReady,
				SchedulerReady:  serverservices.ServiceWorkloadSchedulerReady(node.K8sReady, node.SchedulerStatus),
				SchedulerStatus: node.SchedulerStatus,
				ServiceCount:    node.ServiceCount,
			}, nil
		},
		PoolMap: computePoolFromStoreRow,
		NodeHasAccelerator: func(ctx context.Context, nodeID, deviceType string) (bool, error) {
			return a.nodeHasAccelerator(ctx, nodeID, deviceType)
		},
	})
}

func (a *app) selectServiceDeployNodeFromPool(ctx context.Context, poolID string, _ apiTemplate, params map[string]any) (apiNode, []map[string]any, map[string]any, error) {
	plan, err := a.servicePoolPlanner().Select(ctx, poolID, params)
	if err != nil {
		return apiNode{}, nil, nil, err
	}
	selected := apiNode{}
	if plan.SelectedNodeID != "" {
		selected, err = a.nodeDetail(plan.SelectedNodeID)
		if err != nil {
			return apiNode{}, plan.Candidates, plan.Pool, err
		}
	}
	return selected, plan.Candidates, plan.Pool, nil
}

func (a *app) portInUse(port int64) bool {
	if port == 0 {
		return false
	}
	inUse, err := serverservices.HostPortInUse(a.sqlDB, int(port))
	return err == nil && inUse
}

func (a *app) runDeployTask(serviceID, taskID string, service apiService, node apiNode, template apiTemplate, params map[string]any) deployResult {
	result := a.deployer.Deploy(deployContext{Service: service, Node: node, Template: template, Parameters: params})
	a.finishDeploy(serviceID, taskID, result)
	return result
}

func (a *app) finishDeploy(serviceID, taskID string, result deployResult) {
	now := time.Now().UnixMilli()
	var observation *serverservices.RuntimeObservation
	if serverservices.DeployResultMayStillBeProgressing(serverservices.DeployResult{OK: result.OK, Code: result.Code, Message: result.Message}) {
		if service, err := a.serviceDetail(serviceID); err == nil {
			if snapshot, ok := a.runtimeCollector(service); ok {
				observed := serviceRuntimeObservation(snapshot)
				observation = &observed
			}
		}
	}
	_ = serverservices.FinishDeploymentOutcome(a.sqlDB, serverservices.DeploymentOutcomeInput{
		ServiceID:   serviceID,
		TaskID:      taskID,
		LogID:       mustID("log"),
		RuntimeID:   mustID("rt"),
		Result:      serverservices.DeployResult{OK: result.OK, Code: result.Code, Message: result.Message},
		ResultJSON:  mustJSON(result),
		Observation: observation,
		NowMillis:   now,
	})
}
