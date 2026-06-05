package main

import (
	servercompute "workstation-cfn/internal/server/compute"
	servernodes "workstation-cfn/internal/server/nodes"
)

type deployContext struct {
	Service    apiService
	Node       apiNode
	Template   apiTemplate
	Parameters map[string]any
}

type deployResult struct {
	OK      bool   `json:"ok"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
	Output  string `json:"output,omitempty"`
}

type deployer interface {
	Deploy(deployContext) deployResult
	Action(string, apiService) deployResult
	Logs(apiService, int) []apiLogLine
}

type k3sJoinInfo struct {
	ServerURL string
	Token     string
}

const placeholderK3sToken = "replace-with-k3s-node-token"
const minK3sNodePort int64 = 30000
const maxK3sNodePort int64 = 32767
const serviceRuntimeReadinessMaxAgeMillis int64 = 2 * 60 * 1000

type k3sCheckResult struct {
	OK      bool
	Status  string
	Message string
	Nodes   map[string]servernodes.K3sNodeStatus
}

type runtimeSnapshot = servercompute.PodSnapshot

type kubectlDeployer struct {
	dryRun bool
}

type deployRequest struct {
	TemplateID     string         `json:"template_id"`
	NodeID         string         `json:"node_id"`
	PoolID         string         `json:"pool_id"`
	SchedulingMode string         `json:"scheduling_mode"`
	Parameters     map[string]any `json:"parameters"`
}
