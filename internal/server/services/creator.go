package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	servercompute "workstation-cfn/internal/server/compute"
	"workstation-cfn/internal/server/httpapi"
)

type ServiceCreateTemplate struct {
	ID            string
	Type          string
	DefaultImage  string
	DefaultValues map[string]any
	Healthcheck   map[string]any
}

type ServiceCreateNode struct {
	ID              string
	IP              string
	K8sNodeName     string
	Hostname        string
	Name            string
	SchedulerStatus map[string]any
}

type ServiceCreatePlan struct {
	ServiceID string
	TaskID    string
	Template  ServiceCreateTemplate
	Node      ServiceCreateNode
	Params    map[string]any
}

type ServiceCreatorConfig struct {
	DB                *sql.DB
	Normalize         func(context.Context, DeployRequestInput) (DeployRequestInput, error)
	Validate          func(context.Context, DeployRequestInput) (map[string]any, error)
	LoadTemplate      func(context.Context, string) (ServiceCreateTemplate, error)
	LoadNode          func(context.Context, string) (ServiceCreateNode, error)
	SelectPoolPlan    func(context.Context, string, map[string]any) (ServicePoolPlan, error)
	ResolveParameters func(context.Context, ServiceCreateTemplate, map[string]any) (map[string]any, error)
	CreateDeployment  func(context.Context, CreateServiceDeploymentRequest) error
	Now               func(context.Context) int64
	NewID             func(string) string
	EncodeRequest     func(DeployRequestInput) string
}

type ServiceCreator struct {
	config ServiceCreatorConfig
}

func NewServiceCreator(config ServiceCreatorConfig) ServiceCreator {
	if config.LoadTemplate == nil && config.DB != nil {
		config.LoadTemplate = func(_ context.Context, templateID string) (ServiceCreateTemplate, error) {
			row, err := GetServiceTemplate(config.DB, templateID)
			if err != nil {
				return ServiceCreateTemplate{}, err
			}
			return ServiceCreateTemplateFromRecord(row), nil
		}
	}
	if config.CreateDeployment == nil && config.DB != nil {
		config.CreateDeployment = func(_ context.Context, req CreateServiceDeploymentRequest) error {
			return CreateServiceDeployment(config.DB, req)
		}
	}
	return ServiceCreator{config: config}
}

func (c ServiceCreator) Create(ctx context.Context, req DeployRequestInput, actorID string) (ServiceCreatePlan, error) {
	req, err := c.normalize(ctx, req)
	if err != nil {
		return ServiceCreatePlan{}, err
	}
	validation, err := c.validate(ctx, req)
	if err != nil {
		return ServiceCreatePlan{}, err
	}
	if validation["valid"] != true {
		return ServiceCreatePlan{}, deploymentValidationError(validation)
	}

	template, err := c.loadTemplate(ctx, req.TemplateID)
	if err != nil {
		return ServiceCreatePlan{}, err
	}
	params := MergeMaps(template.DefaultValues, req.Parameters)
	params, err = c.applyPoolGPUResourceMapping(ctx, req, params)
	if err != nil {
		return ServiceCreatePlan{}, err
	}
	node, err := c.resolveNode(ctx, req, params)
	if err != nil {
		return ServiceCreatePlan{}, err
	}
	if node.ID == "" {
		return ServiceCreatePlan{}, httpapi.HTTPError{Status: 400, Code: "VALIDATION_FAILED", Message: "no deployable node in compute pool"}
	}

	serviceID := c.newID("svc")
	taskID := c.newID("task")
	params, err = c.resolveParameters(ctx, template, params)
	if err != nil {
		return ServiceCreatePlan{}, err
	}
	deploymentReq := BuildCreateServiceDeploymentRequest(CreateServiceDeploymentPlanInput{
		ServiceID:      serviceID,
		TaskID:         taskID,
		LogID:          c.newID("log"),
		TemplateID:     template.ID,
		TemplateType:   template.Type,
		DefaultImage:   template.DefaultImage,
		NodeID:         node.ID,
		NodeIP:         node.IP,
		PoolID:         req.PoolID,
		SchedulingMode: req.SchedulingMode,
		Params:         params,
		CreatedBy:      actorID,
		RequestJSON:    c.encodeRequest(req),
		NowMillis:      c.now(ctx),
	})
	if err := c.createDeployment(ctx, deploymentReq); err != nil {
		return ServiceCreatePlan{}, err
	}
	return ServiceCreatePlan{
		ServiceID: serviceID,
		TaskID:    taskID,
		Template:  template,
		Node:      node,
		Params:    params,
	}, nil
}

func deploymentValidationError(validation map[string]any) error {
	if apiErr, ok := poolAdmissionValidationError(validation["pool_admission"]); ok {
		return apiErr
	}
	return httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "deployment validation failed"}
}

func poolAdmissionValidationError(value any) (httpapi.HTTPError, bool) {
	result, ok := poolAdmissionResultFromAny(value)
	if !ok || result.Allowed {
		return httpapi.HTTPError{}, false
	}
	code := stringDefault(result.ReasonCode, "POOL_ADMISSION_FAILED")
	message := stringDefault(result.Message, "compute pool admission failed")
	return httpapi.HTTPError{Status: http.StatusConflict, Code: code, Message: message}, true
}

func poolAdmissionResultFromAny(value any) (servercompute.PoolAdmissionResult, bool) {
	switch typed := value.(type) {
	case servercompute.PoolAdmissionResult:
		return typed, true
	case *servercompute.PoolAdmissionResult:
		if typed == nil {
			return servercompute.PoolAdmissionResult{}, false
		}
		return *typed, true
	case map[string]any:
		return servercompute.PoolAdmissionResult{
			Allowed:    typed["allowed"] == true,
			ReasonCode: stringValue(typed["reason_code"]),
			Message:    stringValue(typed["message"]),
		}, true
	default:
		return servercompute.PoolAdmissionResult{}, false
	}
}

func (c ServiceCreator) normalize(ctx context.Context, req DeployRequestInput) (DeployRequestInput, error) {
	if c.config.Normalize == nil {
		return req, nil
	}
	return c.config.Normalize(ctx, req)
}

func (c ServiceCreator) validate(ctx context.Context, req DeployRequestInput) (map[string]any, error) {
	if c.config.Validate == nil {
		return map[string]any{"valid": true}, nil
	}
	return c.config.Validate(ctx, req)
}

func (c ServiceCreator) loadTemplate(ctx context.Context, templateID string) (ServiceCreateTemplate, error) {
	if c.config.LoadTemplate == nil {
		return ServiceCreateTemplate{}, httpapi.HTTPError{Status: 500, Code: "INTERNAL_ERROR", Message: "service template loader is not configured"}
	}
	return c.config.LoadTemplate(ctx, templateID)
}

func (c ServiceCreator) resolveNode(ctx context.Context, req DeployRequestInput, params map[string]any) (ServiceCreateNode, error) {
	if req.SchedulingMode == "pool" {
		plan, err := c.selectPoolPlan(ctx, req.PoolID, params)
		if err != nil {
			return ServiceCreateNode{}, err
		}
		if plan.SelectedNodeID == "" {
			return ServiceCreateNode{}, nil
		}
		return c.loadNode(ctx, plan.SelectedNodeID)
	}
	return c.loadNode(ctx, req.NodeID)
}

func (c ServiceCreator) loadNode(ctx context.Context, nodeID string) (ServiceCreateNode, error) {
	if c.config.LoadNode == nil {
		return ServiceCreateNode{}, httpapi.HTTPError{Status: 500, Code: "INTERNAL_ERROR", Message: "service node loader is not configured"}
	}
	return c.config.LoadNode(ctx, nodeID)
}

func (c ServiceCreator) selectPoolPlan(ctx context.Context, poolID string, params map[string]any) (ServicePoolPlan, error) {
	if c.config.SelectPoolPlan == nil {
		return ServicePoolPlan{}, httpapi.HTTPError{Status: 500, Code: "INTERNAL_ERROR", Message: "service pool planner is not configured"}
	}
	return c.config.SelectPoolPlan(ctx, poolID, params)
}

func (c ServiceCreator) resolveParameters(ctx context.Context, template ServiceCreateTemplate, params map[string]any) (map[string]any, error) {
	if c.config.ResolveParameters == nil {
		return params, nil
	}
	return c.config.ResolveParameters(ctx, template, params)
}

func (c ServiceCreator) applyPoolGPUResourceMapping(ctx context.Context, req DeployRequestInput, params map[string]any) (map[string]any, error) {
	if c.config.DB == nil || !NeedsGPU(params) || serviceResourceNameIsExplicit(params) {
		return params, nil
	}
	poolID := strings.TrimSpace(req.PoolID)
	if poolID == "" && strings.TrimSpace(req.NodeID) != "" {
		pool, err := servercompute.GetComputePoolForNode(c.config.DB, req.NodeID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return params, nil
			}
			return nil, err
		}
		poolID = pool.ID
	}
	if poolID == "" {
		return params, nil
	}
	pool, err := servercompute.GetComputePool(c.config.DB, poolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return params, nil
		}
		return nil, err
	}
	name := strings.TrimSpace(stringValue(servercompute.JSONMap(pool.ResourceMappingJSON)["gpu_runtime_resource_name"]))
	if name == "" {
		return params, nil
	}
	return MergeMaps(params, map[string]any{"gpu_runtime_resource_name": name}), nil
}

func serviceResourceNameIsExplicit(params map[string]any) bool {
	for _, key := range []string{"gpu_runtime_resource_name", "runtime_resource_name", "resource_name"} {
		if strings.TrimSpace(stringValue(params[key])) != "" {
			return true
		}
	}
	return false
}

func (c ServiceCreator) createDeployment(ctx context.Context, req CreateServiceDeploymentRequest) error {
	if c.config.CreateDeployment == nil {
		return httpapi.HTTPError{Status: 500, Code: "INTERNAL_ERROR", Message: "service deployment store is not configured"}
	}
	return c.config.CreateDeployment(ctx, req)
}

func (c ServiceCreator) now(ctx context.Context) int64 {
	if c.config.Now != nil {
		return c.config.Now(ctx)
	}
	return time.Now().UnixMilli()
}

func (c ServiceCreator) newID(prefix string) string {
	if c.config.NewID != nil {
		return c.config.NewID(prefix)
	}
	return prefix
}

func (c ServiceCreator) encodeRequest(req DeployRequestInput) string {
	if c.config.EncodeRequest != nil {
		return c.config.EncodeRequest(req)
	}
	payload, err := json.Marshal(req)
	if err != nil {
		return "{}"
	}
	return string(payload)
}

func ServiceCreateTemplateFromRecord(row ServiceTemplateRecord) ServiceCreateTemplate {
	template := TemplateResponseFromRecord(row)
	return ServiceCreateTemplate{
		ID:            template.ID,
		Type:          template.Type,
		DefaultImage:  template.DefaultImage,
		DefaultValues: template.DefaultValues,
		Healthcheck:   template.Healthcheck,
	}
}
