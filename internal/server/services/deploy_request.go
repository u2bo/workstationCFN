package services

import "strings"

type DeployRequestInput struct {
	TemplateID     string         `json:"template_id"`
	NodeID         string         `json:"node_id"`
	PoolID         string         `json:"pool_id"`
	SchedulingMode string         `json:"scheduling_mode"`
	Parameters     map[string]any `json:"parameters"`
}

type ValidationError struct {
	Code    string
	Message string
}

func NormalizeDeployRequest(req DeployRequestInput) (DeployRequestInput, *ValidationError) {
	req.TemplateID = strings.TrimSpace(req.TemplateID)
	req.NodeID = strings.TrimSpace(req.NodeID)
	req.PoolID = strings.TrimSpace(req.PoolID)
	req.SchedulingMode = strings.ToLower(strings.TrimSpace(req.SchedulingMode))
	if req.Parameters == nil {
		req.Parameters = map[string]any{}
	}
	if req.SchedulingMode == "" {
		if req.PoolID != "" && req.NodeID == "" {
			req.SchedulingMode = "pool"
		} else {
			req.SchedulingMode = "node"
		}
	}
	if req.TemplateID == "" {
		return req, deployValidationError("template_id is required")
	}
	switch req.SchedulingMode {
	case "node":
		req.PoolID = ""
		if req.NodeID == "" {
			return req, deployValidationError("node_id is required for node deployment")
		}
	case "pool":
		req.NodeID = ""
		if req.PoolID == "" {
			return req, deployValidationError("pool_id is required for pool deployment")
		}
	default:
		return req, deployValidationError("invalid scheduling_mode")
	}
	return req, nil
}

func deployValidationError(message string) *ValidationError {
	return &ValidationError{Code: "VALIDATION_ERROR", Message: message}
}
