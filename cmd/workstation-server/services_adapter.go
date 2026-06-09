package main

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"workstation-cfn/internal/server/httpapi"
	servernodes "workstation-cfn/internal/server/nodes"
	serverservices "workstation-cfn/internal/server/services"
)

func (a *app) serviceHandlers() serverservices.Handlers {
	return serverservices.Handlers{
		DB:            a.sqlDB,
		AuditRecorder: a.auditRecorder(),
		BuildService: func(row serverservices.ServiceInstanceRecord) (any, error) {
			return apiServiceFromResponse(a.serviceResponseFromStore(row)), nil
		},
		CreateService: func(_ context.Context, req serverservices.DeployRequestInput, actorID string) (any, error) {
			return a.createService(deployRequest{
				TemplateID:     req.TemplateID,
				NodeID:         req.NodeID,
				PoolID:         req.PoolID,
				SchedulingMode: req.SchedulingMode,
				Parameters:     req.Parameters,
			}, apiUser{ID: actorID})
		},
		ValidateDeploy: func(_ context.Context, req serverservices.DeployRequestInput) (any, error) {
			return a.validateDeploy(deployRequest{
				TemplateID:     req.TemplateID,
				NodeID:         req.NodeID,
				PoolID:         req.PoolID,
				SchedulingMode: req.SchedulingMode,
				Parameters:     req.Parameters,
			})
		},
		ServiceDetail: func(serviceID string) (any, error) {
			service, err := a.serviceDetail(serviceID)
			if err != nil {
				return nil, serviceRouteAPIError(err)
			}
			return service, nil
		},
		ServiceLogs: func(serviceID string, tail int) (any, error) {
			lines, err := a.serviceLogs(serviceID, tail)
			if err != nil {
				return nil, serviceRouteAPIError(err)
			}
			return lines, nil
		},
		ServiceEvents: func(serviceID string, limit int) (any, error) {
			events, err := serverservices.ListServiceEventResponses(a.sqlDB, serviceID, limit)
			if err != nil {
				return nil, serviceRouteAPIError(err)
			}
			return events, nil
		},
		ServiceAction: func(serviceID, action, actorID string) (any, error) {
			result, err := a.serviceAction(serviceID, action, apiUser{ID: actorID})
			if err != nil {
				return nil, serviceRouteAPIError(err)
			}
			return result, nil
		},
	}
}

func serviceRouteAPIError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return httpapi.HTTPError{Status: 404, Code: "NOT_FOUND", Message: "service not found"}
	}
	var apiErr httpError
	if errors.As(err, &apiErr) {
		return httpapi.HTTPError{Status: apiErr.status, Code: apiErr.code, Message: apiErr.message}
	}
	return err
}

func (a *app) createService(req deployRequest, user apiUser) (map[string]any, error) {
	plan, err := a.serviceCreator().Create(contextBackground(), deployRequestInputFrom(req), user.ID)
	if err != nil {
		return nil, err
	}
	service, err := a.serviceDetail(plan.ServiceID)
	if err != nil {
		return nil, err
	}
	node := apiNodeFromCreateNode(plan.Node)
	template := apiTemplateFromCreateTemplate(plan.Template)
	if a.deployAsync {
		go a.runDeployTask(plan.ServiceID, plan.TaskID, service, node, template, plan.Params)
		return map[string]any{"task_id": plan.TaskID, "service_id": plan.ServiceID, "status": "deploying"}, nil
	}
	result := a.runDeployTask(plan.ServiceID, plan.TaskID, service, node, template, plan.Params)
	status := "abnormal"
	if result.OK {
		status = "running"
	} else if current, err := a.serviceDetail(plan.ServiceID); err == nil {
		status = current.Status
	}
	return map[string]any{"task_id": plan.TaskID, "service_id": plan.ServiceID, "status": status}, nil
}

func (a *app) serviceAction(serviceID, action string, user apiUser) (map[string]any, error) {
	service, err := a.serviceDetail(serviceID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	taskID := mustID("task")
	if err := serverservices.CreateServiceActionTask(a.sqlDB, serverservices.ServiceActionTaskRequest{
		TaskID:    taskID,
		ServiceID: serviceID,
		Action:    action,
		CreatedBy: user.ID,
		NowMillis: now,
	}); err != nil {
		return nil, err
	}
	result := a.deployer.Action(action, service)
	outcome, err := serverservices.FinishServiceActionOutcome(a.sqlDB, serverservices.ServiceActionOutcomeInput{
		ServiceID:  serviceID,
		TaskID:     taskID,
		LogID:      mustID("log"),
		Action:     action,
		Result:     serverservices.DeployResult{OK: result.OK, Code: result.Code, Message: result.Message},
		ResultJSON: mustJSON(result),
		NowMillis:  now,
	})
	if err != nil {
		return nil, err
	}
	response := map[string]any{"task_id": outcome.TaskID}
	if outcome.Status != "" {
		response["status"] = outcome.Status
	}
	return response, nil
}

func (a *app) serviceDetail(serviceID string) (apiService, error) {
	row, err := serverservices.GetServiceInstance(a.sqlDB, serviceID)
	if err != nil {
		return apiService{}, err
	}
	service := apiServiceFromResponse(a.serviceResponseFromStore(row))
	service.Health = map[string]any{
		"status":     service.HealthStatus,
		"checked_at": service.UpdatedAt,
		"method":     "HTTP endpoint",
		"message":    firstNonEmpty(service.LastError, "health check passed"),
	}
	service.Config = map[string]any{
		"image":         service.Image,
		"ports":         service.Ports,
		"parameters":    service.Parameters,
		"namespace":     service.Namespace,
		"workload_kind": service.WorkloadKind,
		"workload_name": service.WorkloadName,
		"replicas":      1,
	}
	if events, err := serverservices.ListServiceEventResponses(a.sqlDB, serviceID, 20); err == nil {
		service.Events = events
	}
	return service, nil
}

func (a *app) serviceLogs(serviceID string, tail int) ([]serverservices.ServiceLogResponse, error) {
	service, err := a.serviceDetail(serviceID)
	if err != nil {
		return nil, err
	}
	lines, err := serverservices.ListServiceLogResponses(a.sqlDB, serviceID, tail)
	if err != nil {
		return nil, err
	}
	if deployerLogs := a.deployer.Logs(service, tail); len(deployerLogs) > 0 {
		for _, line := range deployerLogs {
			lines = append(lines, serverservices.ServiceLogResponse{
				Timestamp: line.Timestamp,
				Source:    line.Source,
				Message:   line.Message,
			})
		}
	}
	return lines, nil
}

func (a *app) servicesForNode(nodeID string) []apiService {
	serviceIDs, err := serverservices.ListServiceIDsForNode(a.sqlDB, nodeID)
	if err != nil {
		return nil
	}
	items := make([]apiService, 0, len(serviceIDs))
	for _, id := range serviceIDs {
		if service, err := a.serviceDetail(id); err == nil {
			items = append(items, service)
		}
	}
	return items
}

func (a *app) servicesForTemplate(templateType string) []apiService {
	serviceIDs, err := serverservices.ListServiceIDsForTemplate(a.sqlDB, templateType)
	if err != nil {
		return nil
	}
	items := make([]apiService, 0, len(serviceIDs))
	for _, id := range serviceIDs {
		if service, err := a.serviceDetail(id); err == nil {
			items = append(items, service)
		}
	}
	return items
}

func (a *app) serviceResourceSummary(serviceID, nodeID string) map[string]any {
	summary := serverservices.EmptyServiceResourceSummary()
	snapshot, ok, err := serverservices.LatestServiceRuntimeSnapshot(a.sqlDB, serviceID)
	if err != nil || !ok {
		if nodeID == "" {
			return summary
		}
		activeServices := int64(1)
		if count, err := serverservices.CountActiveServicesForNode(a.sqlDB, nodeID); err == nil {
			activeServices = count
		}
		metric := servernodes.NodeMetricMap(a.latestNodeMetric(nodeID))
		if len(metric) == 0 {
			return summary
		}
		var acceleratorUsage *float64
		if value, ok := toFloat(avgFloatFromMaps(a.nodeAccelerators(nodeID), "utilization_percent")); ok {
			acceleratorUsage = &value
		}
		return serverservices.EstimatedServiceResourceSummary(summary, serverservices.EstimatedServiceResourceSummaryInput{
			ActiveServices:          activeServices,
			NodeMetric:              metric,
			AcceleratorUsagePercent: acceleratorUsage,
		})
	}
	return serverservices.ServiceResourceSummaryFromRuntimeSnapshot(snapshot)
}

func (a *app) resolveServiceParameters(templateType string, params map[string]any) map[string]any {
	var internalOllama *serverservices.ServiceEndpoint
	if templateType == "openwebui" &&
		stringDefault(params["model_service_source"], "internal_ollama") != "external" &&
		stringValue(params["ollama_base_url"]) == "" {
		var ollama *apiService
		if id := stringValue(params["ollama_service_id"]); id != "" {
			if service, err := a.serviceDetail(id); err == nil && service.TemplateType == "ollama" && service.Status == "running" {
				ollama = &service
			}
		} else {
			for _, service := range a.servicesForTemplate("ollama") {
				if service.Status == "running" {
					ollama = &service
					break
				}
			}
		}
		if ollama != nil {
			internalOllama = &serverservices.ServiceEndpoint{
				ServiceName: ollama.ServiceName,
				Namespace:   ollama.Namespace,
				Ports:       ollama.Ports,
				AccessURL:   ollama.AccessURL,
			}
		}
	}
	return serverservices.ResolveServiceParameters(templateType, params, internalOllama)
}

func apiTemplateFromCreateTemplate(template serverservices.ServiceCreateTemplate) apiTemplate {
	return apiTemplate{
		ID:            template.ID,
		Type:          template.Type,
		DefaultImage:  template.DefaultImage,
		DefaultValues: template.DefaultValues,
		Healthcheck:   template.Healthcheck,
	}
}

func serviceClusterURL(service apiService) string {
	return serverservices.ClusterURL(service.ServiceName, service.Namespace, service.Ports)
}

func envForTemplate(templateType string, params map[string]any) map[string]any {
	return serverservices.EnvForTemplate(templateType, params)
}

func volumesForTemplate(templateType string, params map[string]any) []map[string]any {
	return serverservices.VolumesForTemplate(templateType, params)
}
