package compute

import "strings"

type RunResult struct {
	OK           bool
	Status       string
	Progress     int64
	CurrentStep  string
	Terminal     bool
	ErrorMessage string
}

type RunOutcome struct {
	Status        string
	Progress      int64
	Step          string
	Terminal      bool
	EventSeverity string
	EventReason   string
	EventMessage  string
}

func RunStatus(result RunResult, fallback string) string {
	status := strings.TrimSpace(result.Status)
	if status != "" {
		return status
	}
	if result.Terminal {
		if result.OK {
			return "succeeded"
		}
		return "failed"
	}
	if fallback != "" {
		return fallback
	}
	return "running"
}

func RunProgress(result RunResult, status string) int64 {
	if result.Progress > 0 {
		return result.Progress
	}
	switch status {
	case "succeeded":
		return 100
	case "failed", "canceled":
		return 100
	case "pulling":
		return 45
	case "running":
		return 60
	case "scheduling":
		return 25
	default:
		return 30
	}
}

func RunStep(result RunResult, status string) string {
	if strings.TrimSpace(result.CurrentStep) != "" {
		return strings.TrimSpace(result.CurrentStep)
	}
	switch status {
	case "succeeded":
		return "completed"
	case "failed":
		return "failed"
	case "canceled":
		return "canceled"
	case "pulling":
		return "pulling image"
	case "scheduling":
		return "waiting for scheduler"
	case "running":
		return "running"
	default:
		return status
	}
}

func TaskStatusTerminal(status string) bool {
	switch status {
	case "succeeded", "failed", "canceled":
		return true
	default:
		return false
	}
}

func RunRefreshable(status string) bool {
	switch status {
	case "scheduling", "pulling", "running":
		return true
	default:
		return false
	}
}

func NormalizeRunOutcome(result RunResult, fallbackStatus string) RunOutcome {
	status := RunStatus(result, fallbackStatus)
	outcome := RunOutcome{
		Status:        status,
		Progress:      RunProgress(result, status),
		Step:          RunStep(result, status),
		Terminal:      result.Terminal || TaskStatusTerminal(status),
		EventSeverity: "info",
		EventReason:   "submitted",
		EventMessage:  "compute task submitted",
	}
	if outcome.Terminal && result.OK {
		outcome.EventReason = "succeeded"
		outcome.EventMessage = "compute task completed"
	}
	if !result.OK && outcome.Terminal {
		outcome.Status = "failed"
		outcome.Step = "failed"
		outcome.Progress = 100
		outcome.EventSeverity = "error"
		outcome.EventReason = "failed"
		outcome.EventMessage = strings.TrimSpace(result.ErrorMessage)
		if outcome.EventMessage == "" {
			outcome.EventMessage = "compute task failed"
		}
	}
	return outcome
}
