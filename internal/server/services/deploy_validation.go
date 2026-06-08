package services

import (
	"fmt"
	"strings"

	servercompute "workstation-cfn/internal/server/compute"
)

type NodeDeployValidationInput struct {
	NodeExists       bool
	NodeRoleAllowed  bool
	NodeOnline       bool
	AgentOnline      bool
	SchedulingActive bool
	SchedulerReady   bool
	PortAvailable    bool
	Port             int64
	MinPort          int64
	MaxPort          int64
	K3sOK            bool
	K3sMessage       string
	RequiredChecks   []map[string]any
	AdditionalChecks []map[string]any
}

type NodeDeployValidationResultInput struct {
	NodeExists                bool
	NodeRoleAllowed           bool
	NodeOnline                bool
	AgentOnline               bool
	SchedulingActive          bool
	SchedulerReady            bool
	PortAvailable             bool
	Port                      int64
	MinPort                   int64
	MaxPort                   int64
	K3sOK                     bool
	K3sMessage                string
	ParametersSchema          []any
	Params                    map[string]any
	TemplateType              string
	ExternalModelReachable    bool
	InternalOllamaAvailable   bool
	RequiredSuccessSuffix     string
	ExternalPassMessage       string
	ExternalFailMessage       string
	InternalOllamaPassMessage string
	InternalOllamaFailMessage string
}

type PoolDeployValidationInput struct {
	SchedulingMode   string
	PoolActive       bool
	SelectedNode     map[string]any
	Pool             map[string]any
	PoolAdmission    *servercompute.PoolAdmissionResult
	Candidates       []map[string]any
	PortAvailable    bool
	Port             int64
	MinPort          int64
	MaxPort          int64
	K3sOK            bool
	K3sMessage       string
	RequiredChecks   []map[string]any
	AdditionalChecks []map[string]any
}

type PoolDeployValidationResultInput struct {
	SchedulingMode            string
	Pool                      map[string]any
	PoolAdmission             *servercompute.PoolAdmissionResult
	Candidates                []map[string]any
	SelectedNode              *ServiceDeployNodeSummaryInput
	PortAvailable             bool
	Port                      int64
	MinPort                   int64
	MaxPort                   int64
	K3sOK                     bool
	K3sMessage                string
	ParametersSchema          []any
	Params                    map[string]any
	TemplateType              string
	ExternalModelReachable    bool
	InternalOllamaAvailable   bool
	RequiredSuccessSuffix     string
	ExternalPassMessage       string
	ExternalFailMessage       string
	InternalOllamaPassMessage string
	InternalOllamaFailMessage string
}

func RequiredParameterChecks(schema []any, params map[string]any, successSuffix string) []map[string]any {
	checks := make([]map[string]any, 0, len(schema))
	for _, raw := range schema {
		field, ok := raw.(map[string]any)
		if !ok || field["required"] != true {
			continue
		}
		key := stringValue(field["key"])
		label := firstNonEmpty(stringValue(field["label"]), key)
		value := params[key]
		checks = append(checks, CheckMap("param."+key, value != nil && stringValue(value) != "", label+" "+strings.TrimSpace(successSuffix), label+" is required"))
	}
	return checks
}

func ExternalModelReachabilityChecks(templateType string, params map[string]any, reachable bool, passMessage, failMessage string) []map[string]any {
	if !strings.EqualFold(strings.TrimSpace(templateType), "openwebui") {
		return nil
	}
	if stringDefault(params["model_service_source"], "internal_ollama") != "external" {
		return nil
	}
	return []map[string]any{CheckMap("external.url", reachable, passMessage, failMessage)}
}

func InternalOllamaAvailabilityChecks(templateType string, params map[string]any, available bool, passMessage, failMessage string) []map[string]any {
	if !strings.EqualFold(strings.TrimSpace(templateType), "openwebui") {
		return nil
	}
	if stringDefault(params["model_service_source"], "internal_ollama") != "internal_ollama" {
		return nil
	}
	return []map[string]any{CheckMap("internal.ollama", available, passMessage, failMessage)}
}

func BuildNodeDeployValidation(input NodeDeployValidationInput) map[string]any {
	checks := []map[string]any{
		CheckMap("template.exists", true, "template exists", "template not found"),
		CheckMap("node.exists", input.NodeExists, "node exists", "node not found"),
		CheckMap("node.role", input.NodeRoleAllowed, "node can run services", "control-plane node cannot run services"),
		CheckMap("node.online", input.NodeOnline, "node is online", "node is offline"),
		CheckMap("agent.online", input.AgentOnline, "agent is online", "agent is offline"),
		CheckMap("node.schedulable", input.SchedulingActive, "node is schedulable", "node is not schedulable"),
		CheckMap("node.scheduler", input.SchedulerReady, "scheduler is Ready", "target node is not Ready in scheduler"),
		CheckMap("port.available", input.PortAvailable, "port is available", fmt.Sprintf("port %d is already in use", input.Port)),
		CheckMap("port.node_port_range", input.Port >= input.MinPort && input.Port <= input.MaxPort, "NodePort is in range", fmt.Sprintf("NodePort must be between %d and %d, got %d", input.MinPort, input.MaxPort, input.Port)),
		CheckMap("k3s.api", input.K3sOK, "k3s API is available", "k3s API is unavailable: "+input.K3sMessage),
	}
	checks = append(checks, input.RequiredChecks...)
	checks = append(checks, input.AdditionalChecks...)
	return validationResult(checks, nil)
}

func BuildNodeDeployValidationResult(input NodeDeployValidationResultInput) map[string]any {
	requiredChecks := RequiredParameterChecks(input.ParametersSchema, input.Params, input.RequiredSuccessSuffix)
	additionalChecks := append(
		ExternalModelReachabilityChecks(
			input.TemplateType,
			input.Params,
			input.ExternalModelReachable,
			input.ExternalPassMessage,
			input.ExternalFailMessage,
		),
		InternalOllamaAvailabilityChecks(
			input.TemplateType,
			input.Params,
			input.InternalOllamaAvailable,
			input.InternalOllamaPassMessage,
			input.InternalOllamaFailMessage,
		)...,
	)
	return BuildNodeDeployValidation(NodeDeployValidationInput{
		NodeExists:       input.NodeExists,
		NodeRoleAllowed:  input.NodeRoleAllowed,
		NodeOnline:       input.NodeOnline,
		AgentOnline:      input.AgentOnline,
		SchedulingActive: input.SchedulingActive,
		SchedulerReady:   input.SchedulerReady,
		PortAvailable:    input.PortAvailable,
		Port:             input.Port,
		MinPort:          input.MinPort,
		MaxPort:          input.MaxPort,
		K3sOK:            input.K3sOK,
		K3sMessage:       input.K3sMessage,
		RequiredChecks:   requiredChecks,
		AdditionalChecks: additionalChecks,
	})
}

func BuildPoolDeployValidation(input PoolDeployValidationInput) map[string]any {
	checks := []map[string]any{
		CheckMap("template.exists", true, "service template is available", "service template not found"),
	}
	if input.PoolAdmission != nil {
		checks = append(checks, CheckMap("pool.admission", input.PoolAdmission.Allowed, "compute pool admission passed", input.PoolAdmission.Message))
	}
	checks = append(checks,
		CheckMap("pool.active", input.PoolActive, "compute pool is active", "compute pool is not active"),
		CheckMap("pool.node.selected", len(input.SelectedNode) > 0, "pool has a deployable worker node", "no deployable node in compute pool"),
		CheckMap("port.available", input.PortAvailable, "port is available", fmt.Sprintf("port %d is already in use", input.Port)),
		CheckMap("port.node_port_range", input.Port >= input.MinPort && input.Port <= input.MaxPort, "NodePort is in range", fmt.Sprintf("NodePort must be between %d and %d, got %d", input.MinPort, input.MaxPort, input.Port)),
		CheckMap("k3s.api", input.K3sOK, "k3s API is available", "k3s API unavailable: "+input.K3sMessage),
	)
	checks = append(checks, input.RequiredChecks...)
	checks = append(checks, input.AdditionalChecks...)
	extra := map[string]any{
		"scheduling_mode": input.SchedulingMode,
		"pool":            input.Pool,
		"candidates":      input.Candidates,
	}
	if input.PoolAdmission != nil {
		extra["pool_admission"] = input.PoolAdmission
		if !input.PoolAdmission.Allowed {
			extra["reason"] = input.PoolAdmission.ReasonCode
		}
	}
	if len(input.SelectedNode) > 0 {
		extra["selected_node"] = input.SelectedNode
	}
	return validationResult(checks, extra)
}

func BuildPoolDeployValidationResult(input PoolDeployValidationResultInput) map[string]any {
	requiredChecks := RequiredParameterChecks(input.ParametersSchema, input.Params, input.RequiredSuccessSuffix)
	additionalChecks := append(
		ExternalModelReachabilityChecks(
			input.TemplateType,
			input.Params,
			input.ExternalModelReachable,
			input.ExternalPassMessage,
			input.ExternalFailMessage,
		),
		InternalOllamaAvailabilityChecks(
			input.TemplateType,
			input.Params,
			input.InternalOllamaAvailable,
			input.InternalOllamaPassMessage,
			input.InternalOllamaFailMessage,
		)...,
	)
	selectedNode := map[string]any{}
	if input.SelectedNode != nil {
		selectedNode = ServiceDeployNodeSummary(*input.SelectedNode)
	}
	return BuildPoolDeployValidation(PoolDeployValidationInput{
		SchedulingMode:   input.SchedulingMode,
		PoolActive:       stringValue(input.Pool["status"]) == "active",
		SelectedNode:     selectedNode,
		Pool:             input.Pool,
		PoolAdmission:    input.PoolAdmission,
		Candidates:       input.Candidates,
		PortAvailable:    input.PortAvailable,
		Port:             input.Port,
		MinPort:          input.MinPort,
		MaxPort:          input.MaxPort,
		K3sOK:            input.K3sOK,
		K3sMessage:       input.K3sMessage,
		RequiredChecks:   requiredChecks,
		AdditionalChecks: additionalChecks,
	})
}

func validationResult(checks []map[string]any, extra map[string]any) map[string]any {
	blocking := make([]map[string]any, 0, len(checks))
	for _, item := range checks {
		if item["status"] == "failing" {
			blocking = append(blocking, item)
		}
	}
	result := map[string]any{
		"valid":           len(blocking) == 0,
		"checks":          checks,
		"warnings":        []any{},
		"blocking_errors": blocking,
	}
	for key, value := range extra {
		result[key] = value
	}
	return result
}
