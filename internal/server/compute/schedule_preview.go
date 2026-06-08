package compute

import (
	"strings"

	serverShared "workstation-cfn/internal/server/shared"
)

type SchedulePreview struct {
	Feasible      bool                 `json:"feasible"`
	Reason        string               `json:"reason,omitempty"`
	SelectedNode  map[string]any       `json:"selected_node,omitempty"`
	Pool          map[string]any       `json:"pool,omitempty"`
	PoolAdmission *PoolAdmissionResult `json:"pool_admission,omitempty"`
	Candidates    []map[string]any     `json:"candidates"`
	Checks        []map[string]any     `json:"checks"`
}

type SchedulePreviewRequest struct {
	SchedulingMode        string
	NodeID                string
	RequestedNodeExists   bool
	TemplateEnabled       bool
	RequiredParamsPresent bool
	Pool                  map[string]any
	PoolAdmission         *PoolAdmissionResult
}

type SchedulePreviewCandidate struct {
	ID                         string
	Name                       string
	NodeType                   string
	NodeRole                   string
	Status                     string
	SchedulingState            string
	K8sReady                   bool
	SchedulerStatus            map[string]any
	PoolID                     string
	PoolName                   string
	InTargetPool               bool
	IsControlPlane             bool
	SchedulerReady             bool
	MissingRequiredAccelerator bool
	ResourceAvailable          bool
	ResourceCheck              map[string]any
}

type SchedulePreviewRuntime struct {
	IsControlPlane bool
	SchedulerReady bool
}

func BuildSchedulePreview(req SchedulePreviewRequest, candidates []SchedulePreviewCandidate) SchedulePreview {
	preview := SchedulePreview{
		Pool:          req.Pool,
		PoolAdmission: req.PoolAdmission,
		Candidates:    make([]map[string]any, 0, len(candidates)),
		Checks:        []map[string]any{},
	}
	for _, candidate := range candidates {
		item, feasible, _ := buildSchedulePreviewCandidate(req, candidate)
		preview.Candidates = append(preview.Candidates, item)
		if feasible && preview.SelectedNode == nil {
			preview.SelectedNode = item
		}
	}
	preview.Feasible = preview.SelectedNode != nil
	if req.PoolAdmission != nil && !req.PoolAdmission.Allowed {
		preview.Feasible = false
		preview.SelectedNode = nil
		preview.Reason = poolAdmissionReason(*req.PoolAdmission)
		preview.Checks = append(preview.Checks, schedulePreviewCheck("pool.admission", false, "compute pool admission passed", req.PoolAdmission.Message))
		return preview
	}
	if preview.Feasible {
		preview.Reason = "matched selected node"
		if req.PoolAdmission != nil {
			preview.Checks = append(preview.Checks, schedulePreviewCheck("pool.admission", true, "compute pool admission passed", req.PoolAdmission.Message))
		}
		preview.Checks = append(preview.Checks,
			schedulePreviewCheck("template.enabled", req.TemplateEnabled, "template is enabled", "template disabled"),
			schedulePreviewCheck("node.available", true, "node can run the task", "node unavailable"),
			schedulePreviewCheck("parameters.valid", req.RequiredParamsPresent, "required parameters are present", "required parameters missing"),
		)
		return preview
	}
	if strings.TrimSpace(req.NodeID) != "" && !req.RequestedNodeExists {
		preview.Reason = "requested node not found"
		preview.Checks = append(preview.Checks, schedulePreviewCheck("node.exists", false, "node exists", "node not found"))
		return preview
	}
	preview.Reason = "no feasible node"
	preview.Checks = append(preview.Checks, schedulePreviewCheck("node.available", false, "node can run the task", "no feasible node"))
	return preview
}

func EvaluateSchedulePreviewCandidate(req SchedulePreviewRequest, candidate SchedulePreviewCandidate) (bool, string) {
	if req.SchedulingMode == "pool" && req.PoolAdmission != nil && !req.PoolAdmission.Allowed {
		return false, poolAdmissionReason(*req.PoolAdmission)
	}
	if req.SchedulingMode == "pool" && !candidate.InTargetPool {
		return false, "not in target compute pool"
	}
	if strings.TrimSpace(req.NodeID) != "" && candidate.ID != req.NodeID {
		return false, "not requested node"
	}
	if candidate.IsControlPlane || schedulePreviewIsControlPlaneRole(candidate.NodeRole) {
		return false, "control-plane node cannot run compute tasks"
	}
	if candidate.Status != "online" {
		return false, "node is not online"
	}
	if candidate.SchedulingState != "active" {
		return false, "node scheduling is disabled"
	}
	if !schedulePreviewSchedulerReady(candidate) {
		return false, "node is not ready in k3s"
	}
	if candidate.MissingRequiredAccelerator {
		return false, "required accelerator not found"
	}
	return true, "available"
}

func poolAdmissionReason(result PoolAdmissionResult) string {
	if strings.TrimSpace(result.ReasonCode) != "" {
		return result.ReasonCode
	}
	if strings.TrimSpace(result.Message) != "" {
		return result.Message
	}
	return "compute pool admission failed"
}

func buildSchedulePreviewCandidate(req SchedulePreviewRequest, candidate SchedulePreviewCandidate) (map[string]any, bool, string) {
	feasible, reason := EvaluateSchedulePreviewCandidate(req, candidate)
	item := map[string]any{
		"id":               candidate.ID,
		"name":             candidate.Name,
		"node_type":        candidate.NodeType,
		"node_role":        candidate.NodeRole,
		"status":           candidate.Status,
		"scheduling_state": candidate.SchedulingState,
		"k8s_ready":        candidate.K8sReady,
		"scheduler_status": candidate.SchedulerStatus,
		"feasible":         feasible,
		"reason":           reason,
	}
	if candidate.PoolID != "" {
		item["pool_id"] = candidate.PoolID
	}
	if candidate.PoolName != "" {
		item["pool_name"] = candidate.PoolName
	}
	if req.SchedulingMode == "pool" {
		item["in_target_pool"] = candidate.InTargetPool
	}
	if len(candidate.ResourceCheck) > 0 {
		item["resource_request"] = resourceMap(candidate.ResourceCheck["request"])
		item["capacity"] = resourceMap(candidate.ResourceCheck["capacity"])
		item["reserved"] = resourceMap(candidate.ResourceCheck["reserved"])
		item["available_after"] = AvailableAfter(candidate.ResourceCheck)
		item["resource_available"] = candidate.ResourceAvailable
		item["resource_reason"] = stringDefault(candidate.ResourceCheck["reason"], "")
		if !candidate.ResourceAvailable {
			item["resource_blocked_by"] = "INSUFFICIENT_RESOURCES"
		}
	}
	return item, feasible, reason
}

func schedulePreviewCheck(key string, ok bool, passMessage, failMessage string) map[string]any {
	status := "passing"
	message := passMessage
	if !ok {
		status = "failing"
		message = failMessage
	}
	return map[string]any{
		"key":     key,
		"status":  status,
		"message": message,
	}
}

func schedulePreviewIsControlPlaneRole(role string) bool {
	return serverShared.IsControlPlaneRole(role)
}

func schedulePreviewSchedulerReady(candidate SchedulePreviewCandidate) bool {
	if candidate.SchedulerReady {
		return true
	}
	return serverShared.SchedulerReadyForWorkloads(candidate.K8sReady, serverShared.StringValue(resourceMap(candidate.SchedulerStatus)["status"]))
}

func DeriveSchedulePreviewRuntime(nodeRole string, k8sReady bool, schedulerStatus map[string]any) SchedulePreviewRuntime {
	return SchedulePreviewRuntime{
		IsControlPlane: serverShared.IsControlPlaneRole(nodeRole),
		SchedulerReady: serverShared.SchedulerReadyForWorkloads(k8sReady, serverShared.StringValue(resourceMap(schedulerStatus)["status"])),
	}
}
