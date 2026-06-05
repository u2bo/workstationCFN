package nodes

import "testing"

func TestOnboardingForCandidate(t *testing.T) {
	tests := []struct {
		name      string
		candidate CandidateOnboardingInput
		report    *InstallReportSummary
		wantStage string
		wantKey   string
	}{
		{
			name:      "discovered candidate waits for install command",
			candidate: CandidateOnboardingInput{},
			wantStage: "discovered",
			wantKey:   "generate an install command",
		},
		{
			name:      "invited candidate waits for command execution",
			candidate: CandidateOnboardingInput{Status: "invited", LastJoinTokenID: "join_1"},
			wantStage: "invited",
			wantKey:   "run the generated install command",
		},
		{
			name:      "running report means installing",
			candidate: CandidateOnboardingInput{Status: "invited", LastJoinTokenID: "join_1"},
			report:    &InstallReportSummary{ID: "rep_1", Status: "running", Summary: "installing"},
			wantStage: "installing",
			wantKey:   "wait for install report completion",
		},
		{
			name:      "failed report means install failed",
			candidate: CandidateOnboardingInput{Status: "invited", LastJoinTokenID: "join_1"},
			report:    &InstallReportSummary{ID: "rep_1", Status: "failure", Summary: "failed"},
			wantStage: "install_failed",
			wantKey:   "review the install report",
		},
		{
			name:      "successful report waits for registration",
			candidate: CandidateOnboardingInput{Status: "invited", LastJoinTokenID: "join_1"},
			report:    &InstallReportSummary{ID: "rep_1", Status: "complete", Summary: "done"},
			wantStage: "installed",
			wantKey:   "wait for agent registration",
		},
		{
			name:      "registered candidate wins over report state",
			candidate: CandidateOnboardingInput{Status: "registered", RegisteredNodeID: "node_1", LastJoinTokenID: "join_1"},
			report:    &InstallReportSummary{ID: "rep_1", Status: "failure", Summary: "old failure"},
			wantStage: "registered",
			wantKey:   "open the node detail page",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := OnboardingForCandidate(tt.candidate, tt.report)
			assertOnboarding(t, got, tt.wantStage, tt.wantKey)
			if tt.report != nil {
				if got.LastReportID != tt.report.ID || got.LastReportStatus != tt.report.Status || got.LastReportSummary != tt.report.Summary {
					t.Fatalf("expected report fields to be preserved, got %+v", got)
				}
			}
		})
	}
}

func TestOnboardingForNode(t *testing.T) {
	tests := []struct {
		name      string
		node      NodeOnboardingInput
		reports   []InstallReportSummary
		wantStage string
		wantKey   string
	}{
		{
			name:      "control plane is platform managed",
			node:      NodeOnboardingInput{Role: "control-plane", Status: "online", AgentOnline: true, OS: "linux", SchedulerReady: true},
			wantStage: "control_plane",
			wantKey:   "control-plane node is managed",
		},
		{
			name:      "offline node asks to check agent",
			node:      NodeOnboardingInput{Role: "worker", Status: "offline", AgentOnline: true, OS: "linux"},
			wantStage: "agent_offline",
			wantKey:   "check agent service status",
		},
		{
			name:      "not reporting agent is offline",
			node:      NodeOnboardingInput{Role: "worker", Status: "online", AgentOnline: false, OS: "linux"},
			wantStage: "agent_offline",
			wantKey:   "check agent service status",
		},
		{
			name:      "isolated node asks to restore scheduling",
			node:      NodeOnboardingInput{Role: "worker", Status: "online", AgentOnline: true, OS: "linux", SchedulingState: "isolated"},
			wantStage: "isolated",
			wantKey:   "restore scheduling",
		},
		{
			name:      "windows online node supports basic collection",
			node:      NodeOnboardingInput{Role: "worker", Status: "online", AgentOnline: true, OS: "windows Microsoft Windows"},
			wantStage: "basic_collection",
			wantKey:   "Windows node is available for basic collection",
		},
		{
			name:      "linux worker ready is schedulable",
			node:      NodeOnboardingInput{Role: "worker", Status: "online", AgentOnline: true, OS: "linux", SchedulerReady: true},
			wantStage: "schedulable",
			wantKey:   "node is ready for service deployment",
		},
		{
			name:      "scheduler dry run is schedulable",
			node:      NodeOnboardingInput{Role: "worker", Status: "online", AgentOnline: true, OS: "linux", SchedulerStatus: "dry_run"},
			wantStage: "schedulable",
			wantKey:   "node is ready for service deployment",
		},
		{
			name:      "linux worker not ready asks to verify k3s",
			node:      NodeOnboardingInput{Role: "worker", Status: "online", AgentOnline: true, OS: "linux", SchedulerStatus: "not_ready"},
			wantStage: "scheduler_not_ready",
			wantKey:   "verify k3s-agent service",
		},
		{
			name:      "latest report fields are included",
			node:      NodeOnboardingInput{Role: "worker", Status: "online", AgentOnline: true, OS: "linux", SchedulerReady: true},
			reports:   []InstallReportSummary{{ID: "rep_1", Status: "failed", Summary: "k3s failed"}},
			wantStage: "schedulable",
			wantKey:   "node is ready for service deployment",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := OnboardingForNode(tt.node, tt.reports)
			assertOnboarding(t, got, tt.wantStage, tt.wantKey)
			if len(tt.reports) > 0 {
				report := tt.reports[0]
				if got.LastReportID != report.ID || got.LastReportStatus != report.Status || got.LastReportSummary != report.Summary {
					t.Fatalf("expected latest report fields to be preserved, got %+v", got)
				}
			}
		})
	}
}

func TestInstallReportSummaryPtrFromRecord(t *testing.T) {
	if got := InstallReportSummaryPtrFromRecord(nil); got != nil {
		t.Fatalf("expected nil summary for nil record, got %+v", got)
	}

	record := &AgentInstallReportRecord{ID: "rep_1", Status: "failed", Summary: "k3s failed"}
	got := InstallReportSummaryPtrFromRecord(record)
	if got == nil {
		t.Fatal("expected summary for non-nil record")
	}
	if got.ID != record.ID || got.Status != record.Status || got.Summary != record.Summary {
		t.Fatalf("unexpected summary %+v from record %+v", got, record)
	}
}

func TestInstallReportSummariesFromRecords(t *testing.T) {
	records := []AgentInstallReportRecord{
		{ID: "rep_1", Status: "running", Summary: "installing"},
		{ID: "rep_2", Status: "failed", Summary: "k3s failed"},
	}

	got := InstallReportSummariesFromRecords(records)
	if len(got) != len(records) {
		t.Fatalf("summary count=%d, want %d", len(got), len(records))
	}
	for i, record := range records {
		if got[i].ID != record.ID || got[i].Status != record.Status || got[i].Summary != record.Summary {
			t.Fatalf("summary[%d]=%+v, want record %+v", i, got[i], record)
		}
	}
}

func assertOnboarding(t *testing.T, got OnboardingStage, wantStage, wantKey string) {
	t.Helper()
	if got.Stage != wantStage {
		t.Fatalf("stage=%q, want %q; got %+v", got.Stage, wantStage, got)
	}
	if !containsString(got.NextAction, wantKey) {
		t.Fatalf("next_action=%q, expected it to contain %q", got.NextAction, wantKey)
	}
}

func containsString(value, want string) bool {
	return len(want) == 0 || (len(value) >= len(want) && containsAt(value, want))
}

func containsAt(value, want string) bool {
	for i := 0; i+len(want) <= len(value); i++ {
		if value[i:i+len(want)] == want {
			return true
		}
	}
	return false
}
