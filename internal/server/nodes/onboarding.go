package nodes

import (
	"strings"
)

type InstallReportSummary struct {
	ID      string
	Status  string
	Summary string
}

func InstallReportSummaryFromRecord(record AgentInstallReportRecord) InstallReportSummary {
	return InstallReportSummary{
		ID:      record.ID,
		Status:  record.Status,
		Summary: record.Summary,
	}
}

func InstallReportSummaryPtrFromRecord(record *AgentInstallReportRecord) *InstallReportSummary {
	if record == nil {
		return nil
	}
	summary := InstallReportSummaryFromRecord(*record)
	return &summary
}

func InstallReportSummariesFromRecords(records []AgentInstallReportRecord) []InstallReportSummary {
	summaries := make([]InstallReportSummary, 0, len(records))
	for _, record := range records {
		summaries = append(summaries, InstallReportSummaryFromRecord(record))
	}
	return summaries
}

type CandidateOnboardingInput struct {
	Status           string
	RegisteredNodeID string
	LastJoinTokenID  string
}

type NodeOnboardingInput struct {
	Role            string
	Status          string
	AgentOnline     bool
	OS              string
	SchedulingState string
	SchedulerReady  bool
	SchedulerStatus string
}

type OnboardingStage struct {
	Stage             string
	NextAction        string
	LastReportID      string
	LastReportStatus  string
	LastReportSummary string
}

func (s OnboardingStage) Map() map[string]any {
	result := map[string]any{
		"stage":       s.Stage,
		"next_action": s.NextAction,
	}
	if s.LastReportID != "" {
		result["last_report_id"] = s.LastReportID
		result["last_report_status"] = s.LastReportStatus
		result["last_report_summary"] = s.LastReportSummary
	}
	return result
}

func OnboardingForCandidate(candidate CandidateOnboardingInput, report *InstallReportSummary) OnboardingStage {
	stage := OnboardingStage{
		Stage:      "discovered",
		NextAction: "generate an install command for this candidate",
	}
	if strings.TrimSpace(candidate.RegisteredNodeID) != "" || equalFoldTrim(candidate.Status, "registered") {
		stage.Stage = "registered"
		stage.NextAction = "open the node detail page and verify scheduler readiness"
	} else if report != nil {
		switch strings.ToLower(strings.TrimSpace(report.Status)) {
		case "failed", "failure", "error":
			stage.Stage = "install_failed"
			stage.NextAction = "review the install report and rerun the install command"
		case "succeeded", "success", "completed", "complete":
			stage.Stage = "installed"
			stage.NextAction = "wait for agent registration and heartbeat"
		default:
			stage.Stage = "installing"
			stage.NextAction = "wait for install report completion or agent registration"
		}
	} else if strings.TrimSpace(candidate.LastJoinTokenID) != "" || equalFoldTrim(candidate.Status, "invited") {
		stage.Stage = "invited"
		stage.NextAction = "run the generated install command on the target node"
	}
	stage.attachReport(report)
	return stage
}

func OnboardingForNode(node NodeOnboardingInput, reports []InstallReportSummary) OnboardingStage {
	var latest *InstallReportSummary
	if len(reports) > 0 {
		latest = &reports[0]
	}

	stage := OnboardingStage{
		Stage:      "agent_online",
		NextAction: "review node metrics and diagnostics",
	}
	osType := strings.ToLower(strings.TrimSpace(node.OS))
	if IsControlPlaneRole(node.Role) {
		stage.Stage = "control_plane"
		stage.NextAction = "control-plane node is managed by the platform"
	} else if equalFoldTrim(node.Status, "offline") || !node.AgentOnline {
		stage.Stage = "agent_offline"
		stage.NextAction = "check agent service status and recent install reports"
	} else if equalFoldTrim(node.SchedulingState, "isolated") {
		stage.Stage = "isolated"
		stage.NextAction = "restore scheduling before deploying workloads"
	} else if strings.Contains(osType, "windows") {
		stage.Stage = "basic_collection"
		stage.NextAction = "Windows node is available for basic collection; use Linux workers for k3s workloads"
	} else if node.SchedulerReady || equalFoldTrim(node.SchedulerStatus, "ready") || equalFoldTrim(node.SchedulerStatus, "dry_run") {
		stage.Stage = "schedulable"
		stage.NextAction = "node is ready for service deployment"
	} else {
		stage.Stage = "scheduler_not_ready"
		stage.NextAction = "verify k3s-agent service and node readiness"
	}
	stage.attachReport(latest)
	return stage
}

func (s *OnboardingStage) attachReport(report *InstallReportSummary) {
	if report == nil {
		return
	}
	s.LastReportID = report.ID
	s.LastReportStatus = report.Status
	s.LastReportSummary = report.Summary
}

func equalFoldTrim(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), b)
}
