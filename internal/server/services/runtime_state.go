package services

import "strings"

type DeployResult struct {
	OK      bool
	Code    string
	Message string
}

type RuntimeSnapshot struct {
	Ready   bool
	Phase   string
	Reason  string
	Message string
}

func DeployResultMayStillBeProgressing(result DeployResult) bool {
	if result.OK || result.Code != "KUBE_ROLLOUT_FAILED" {
		return false
	}
	message := strings.ToLower(result.Message)
	return strings.Contains(message, "timed out waiting") || strings.Contains(message, "rollout to finish")
}

func RuntimeSnapshotInProgress(snapshot RuntimeSnapshot) bool {
	if snapshot.Ready {
		return false
	}
	reason := strings.ToLower(strings.TrimSpace(snapshot.Reason))
	phase := strings.ToLower(strings.TrimSpace(snapshot.Phase))
	switch reason {
	case "", "containercreating", "podinitializing", "containersnotready":
		return phase == "pending" || phase == "containercreating" || phase == "running" || phase == ""
	case "imagepullbackoff", "errimagepull":
		return !MessageLooksTerminalImagePullFailure(snapshot.Message)
	default:
		return false
	}
}

func RuntimeSnapshotFailed(snapshot RuntimeSnapshot) bool {
	if snapshot.Ready {
		return false
	}
	reason := strings.ToLower(strings.TrimSpace(snapshot.Reason))
	switch reason {
	case "crashloopbackoff", "createcontainerconfigerror", "createcontainererror", "invalidimagename", "runcontainererror":
		return true
	case "imagepullbackoff", "errimagepull":
		return MessageLooksTerminalImagePullFailure(snapshot.Message)
	default:
		return false
	}
}

func MessageLooksTerminalImagePullFailure(message string) bool {
	text := strings.ToLower(message)
	for _, marker := range []string{"pull access denied", "authentication required", "unauthorized", "not found", "manifest unknown", "invalid reference format"} {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

func DeploymentProgressMessage(snapshot RuntimeSnapshot, fallback string) string {
	reason := firstNonEmpty(snapshot.Reason, snapshot.Phase, "deploying")
	message := strings.TrimSpace(snapshot.Message)
	if message == "" {
		message = strings.TrimSpace(fallback)
	}
	if message == "" {
		return reason
	}
	return reason + ": " + message
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}
