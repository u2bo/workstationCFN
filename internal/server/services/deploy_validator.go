package services

import (
	"context"
	"database/sql"

	"workstation-cfn/internal/server/httpapi"
)

type DeployValidationTemplate struct {
	ID               string
	Type             string
	DefaultValues    map[string]any
	ParametersSchema []any
}

type DeployValidationNode struct {
	ID              string
	Name            string
	IP              string
	NodeType        string
	NodeRole        string
	Status          string
	AgentOnline     bool
	SchedulingState string
	K8sReady        bool
	SchedulerStatus map[string]any
	NodeRoleAllowed bool
	SchedulerReady  bool
}

type DeployValidationK3sStatus struct {
	OK      bool
	Message string
}

type DeployValidatorConfig struct {
	DB                      *sql.DB
	Normalize               func(context.Context, DeployRequestInput) (DeployRequestInput, error)
	LoadTemplate            func(context.Context, string) (DeployValidationTemplate, error)
	LoadNode                func(context.Context, string) (DeployValidationNode, error)
	SelectPoolPlan          func(context.Context, string, map[string]any) (ServicePoolPlan, error)
	PortAvailable           func(int64) bool
	K3sStatus               func(context.Context) DeployValidationK3sStatus
	ExternalModelReachable  func(context.Context, map[string]any) bool
	InternalOllamaAvailable func(context.Context, map[string]any) bool
}

type DeployValidator struct {
	config DeployValidatorConfig
}

func NewDeployValidator(config DeployValidatorConfig) DeployValidator {
	if config.LoadTemplate == nil && config.DB != nil {
		config.LoadTemplate = func(_ context.Context, templateID string) (DeployValidationTemplate, error) {
			row, err := GetServiceTemplate(config.DB, templateID)
			if err != nil {
				return DeployValidationTemplate{}, err
			}
			template := TemplateResponseFromRecord(row)
			return DeployValidationTemplate{
				ID:               template.ID,
				Type:             template.Type,
				DefaultValues:    template.DefaultValues,
				ParametersSchema: template.ParametersSchema,
			}, nil
		}
	}
	return DeployValidator{config: config}
}

func (v DeployValidator) Validate(ctx context.Context, req DeployRequestInput) (map[string]any, error) {
	req, err := v.normalize(ctx, req)
	if err != nil {
		return nil, err
	}
	template, err := v.loadTemplate(ctx, req.TemplateID)
	if err != nil {
		return nil, err
	}
	params := MergeMaps(template.DefaultValues, req.Parameters)
	if req.SchedulingMode == "pool" {
		return v.validatePool(ctx, req, template, params)
	}
	node, err := v.loadNode(ctx, req.NodeID)
	if err != nil {
		return nil, err
	}
	k3s := v.k3sStatus(ctx)
	port := v.hostPort(template, params)
	return BuildNodeDeployValidationResult(NodeDeployValidationResultInput{
		NodeExists:                node.ID != "",
		NodeRoleAllowed:           node.NodeRoleAllowed,
		NodeOnline:                node.Status != "offline",
		AgentOnline:               node.AgentOnline,
		SchedulingActive:          node.SchedulingState == "" || node.SchedulingState == "active",
		SchedulerReady:            node.SchedulerReady,
		PortAvailable:             v.portAvailable(port),
		Port:                      port,
		MinPort:                   30000,
		MaxPort:                   32767,
		K3sOK:                     k3s.OK,
		K3sMessage:                k3s.Message,
		ParametersSchema:          template.ParametersSchema,
		Params:                    params,
		TemplateType:              template.Type,
		ExternalModelReachable:    v.externalModelReachable(ctx, params),
		InternalOllamaAvailable:   v.internalOllamaAvailable(ctx, params),
		RequiredSuccessSuffix:     "provided",
		ExternalPassMessage:       "external model URL is reachable",
		ExternalFailMessage:       "external model URL is unreachable",
		InternalOllamaPassMessage: "internal Ollama is available",
		InternalOllamaFailMessage: "no running internal Ollama service",
	}), nil
}

func (v DeployValidator) validatePool(ctx context.Context, req DeployRequestInput, template DeployValidationTemplate, params map[string]any) (map[string]any, error) {
	planParams := MergeMaps(params, map[string]any{"template_type": template.Type})
	plan, err := v.selectPoolPlan(ctx, req.PoolID, planParams)
	if err != nil {
		return nil, err
	}
	var selectedNode *ServiceDeployNodeSummaryInput
	if plan.SelectedNodeID != "" {
		node, err := v.loadNode(ctx, plan.SelectedNodeID)
		if err != nil {
			return nil, err
		}
		selectedNode = &ServiceDeployNodeSummaryInput{
			ID:              node.ID,
			Name:            node.Name,
			IP:              node.IP,
			NodeType:        node.NodeType,
			NodeRole:        node.NodeRole,
			Status:          node.Status,
			SchedulingState: node.SchedulingState,
			K8sReady:        node.K8sReady,
			SchedulerStatus: node.SchedulerStatus,
		}
	}
	k3s := v.k3sStatus(ctx)
	port := v.hostPort(template, params)
	return BuildPoolDeployValidationResult(PoolDeployValidationResultInput{
		SchedulingMode:            req.SchedulingMode,
		Pool:                      plan.Pool,
		PoolAdmission:             plan.PoolAdmission,
		Candidates:                plan.Candidates,
		SelectedNode:              selectedNode,
		PortAvailable:             v.portAvailable(port),
		Port:                      port,
		MinPort:                   30000,
		MaxPort:                   32767,
		K3sOK:                     k3s.OK,
		K3sMessage:                k3s.Message,
		ParametersSchema:          template.ParametersSchema,
		Params:                    params,
		TemplateType:              template.Type,
		ExternalModelReachable:    v.externalModelReachable(ctx, params),
		InternalOllamaAvailable:   v.internalOllamaAvailable(ctx, params),
		RequiredSuccessSuffix:     "is filled",
		ExternalPassMessage:       "external model service is reachable",
		ExternalFailMessage:       "external model service URL is unreachable",
		InternalOllamaPassMessage: "internal Ollama is available",
		InternalOllamaFailMessage: "no running internal Ollama service",
	}), nil
}

func (v DeployValidator) normalize(ctx context.Context, req DeployRequestInput) (DeployRequestInput, error) {
	if v.config.Normalize == nil {
		return req, nil
	}
	return v.config.Normalize(ctx, req)
}

func (v DeployValidator) loadTemplate(ctx context.Context, templateID string) (DeployValidationTemplate, error) {
	if v.config.LoadTemplate == nil {
		return DeployValidationTemplate{}, httpapi.HTTPError{Status: 500, Code: "INTERNAL_ERROR", Message: "service deploy template loader is not configured"}
	}
	return v.config.LoadTemplate(ctx, templateID)
}

func (v DeployValidator) loadNode(ctx context.Context, nodeID string) (DeployValidationNode, error) {
	if v.config.LoadNode == nil {
		return DeployValidationNode{}, httpapi.HTTPError{Status: 500, Code: "INTERNAL_ERROR", Message: "service deploy node loader is not configured"}
	}
	return v.config.LoadNode(ctx, nodeID)
}

func (v DeployValidator) selectPoolPlan(ctx context.Context, poolID string, params map[string]any) (ServicePoolPlan, error) {
	if v.config.SelectPoolPlan == nil {
		return ServicePoolPlan{}, httpapi.HTTPError{Status: 500, Code: "INTERNAL_ERROR", Message: "service deploy pool planner is not configured"}
	}
	return v.config.SelectPoolPlan(ctx, poolID, params)
}

func (v DeployValidator) portAvailable(port int64) bool {
	if v.config.PortAvailable == nil {
		return true
	}
	return v.config.PortAvailable(port)
}

func (v DeployValidator) k3sStatus(ctx context.Context) DeployValidationK3sStatus {
	if v.config.K3sStatus == nil {
		return DeployValidationK3sStatus{}
	}
	return v.config.K3sStatus(ctx)
}

func (v DeployValidator) externalModelReachable(ctx context.Context, params map[string]any) bool {
	if v.config.ExternalModelReachable == nil {
		return false
	}
	return v.config.ExternalModelReachable(ctx, params)
}

func (v DeployValidator) internalOllamaAvailable(ctx context.Context, params map[string]any) bool {
	if v.config.InternalOllamaAvailable == nil {
		return false
	}
	return v.config.InternalOllamaAvailable(ctx, params)
}

func (v DeployValidator) hostPort(template DeployValidationTemplate, params map[string]any) int64 {
	return HostPort(intValue(template.DefaultValues["port"]), params)
}
