package services

import (
	"net/http"
	"time"
)

type ServiceDeployNodeSummaryInput struct {
	ID              string
	Name            string
	IP              string
	NodeType        string
	NodeRole        string
	Status          string
	SchedulingState string
	K8sReady        bool
	SchedulerStatus map[string]any
}

func ServiceDeployNodeSummary(input ServiceDeployNodeSummaryInput) map[string]any {
	return map[string]any{
		"id":               input.ID,
		"name":             input.Name,
		"ip":               input.IP,
		"node_type":        input.NodeType,
		"node_role":        input.NodeRole,
		"status":           input.Status,
		"scheduling_state": input.SchedulingState,
		"k8s_ready":        input.K8sReady,
		"scheduler_status": input.SchedulerStatus,
	}
}

func ReachableURL(target string) bool {
	client := http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode < 500
}
