package compute

import (
	"encoding/json"
	"strings"
)

type JobSnapshot struct {
	Complete bool
	Failed   bool
	Reason   string
	Message  string
}

func PodWaitingTaskState(reason string) (string, string, int64) {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "containercreating", "podinitializing", "imagepullbackoff", "errimagepull", "imageinspecterror":
		return "pulling", "pulling image: " + reason, 45
	case "unschedulable":
		return "scheduling", "waiting for scheduler: " + reason, 25
	default:
		return "running", "waiting: " + reason, 55
	}
}

func ParseJobJSON(raw []byte) JobSnapshot {
	var payload struct {
		Status struct {
			Succeeded  int64 `json:"succeeded"`
			Failed     int64 `json:"failed"`
			Conditions []struct {
				Type    string `json:"type"`
				Status  string `json:"status"`
				Reason  string `json:"reason"`
				Message string `json:"message"`
			} `json:"conditions"`
		} `json:"status"`
	}
	if json.Unmarshal(raw, &payload) != nil {
		return JobSnapshot{}
	}
	snapshot := JobSnapshot{Complete: payload.Status.Succeeded > 0, Failed: payload.Status.Failed > 0}
	for _, condition := range payload.Status.Conditions {
		if !strings.EqualFold(condition.Status, "True") {
			continue
		}
		switch condition.Type {
		case "Complete":
			snapshot.Complete = true
		case "Failed":
			snapshot.Failed = true
		}
		if snapshot.Reason == "" {
			snapshot.Reason = condition.Reason
		}
		if snapshot.Message == "" {
			snapshot.Message = condition.Message
		}
	}
	return snapshot
}

func K3sErrorCode(reason string) string {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "imagepullbackoff", "errimagepull":
		return "IMAGE_PULL_FAILED"
	case "context_canceled":
		return "CONTEXT_CANCELED"
	case "kube_job_status_failed":
		return "KUBE_JOB_STATUS_FAILED"
	default:
		return "TASK_FAILED"
	}
}
