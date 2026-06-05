package compute

import "testing"

func TestRunStatus(t *testing.T) {
	tests := []struct {
		name     string
		result   RunResult
		fallback string
		want     string
	}{
		{name: "explicit status wins", result: RunResult{Status: " pulling "}, fallback: "running", want: "pulling"},
		{name: "terminal ok succeeds", result: RunResult{OK: true, Terminal: true}, want: "succeeded"},
		{name: "terminal not ok fails", result: RunResult{Terminal: true}, want: "failed"},
		{name: "fallback used", fallback: "scheduling", want: "scheduling"},
		{name: "default running", want: "running"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RunStatus(tt.result, tt.fallback); got != tt.want {
				t.Fatalf("status=%q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunProgress(t *testing.T) {
	tests := map[string]int64{
		"succeeded":  100,
		"failed":     100,
		"canceled":   100,
		"pulling":    45,
		"running":    60,
		"scheduling": 25,
		"queued":     30,
	}
	for status, want := range tests {
		if got := RunProgress(RunResult{}, status); got != want {
			t.Fatalf("RunProgress(%q)=%d, want %d", status, got, want)
		}
	}
	if got := RunProgress(RunResult{Progress: 7}, "running"); got != 7 {
		t.Fatalf("explicit progress=%d, want 7", got)
	}
}

func TestRunStep(t *testing.T) {
	tests := map[string]string{
		"succeeded":  "completed",
		"failed":     "failed",
		"canceled":   "canceled",
		"pulling":    "pulling image",
		"scheduling": "waiting for scheduler",
		"running":    "running",
		"queued":     "queued",
	}
	for status, want := range tests {
		if got := RunStep(RunResult{}, status); got != want {
			t.Fatalf("RunStep(%q)=%q, want %q", status, got, want)
		}
	}
	if got := RunStep(RunResult{CurrentStep: " custom step "}, "running"); got != "custom step" {
		t.Fatalf("explicit step=%q, want custom step", got)
	}
}

func TestTaskStatusTerminal(t *testing.T) {
	for _, status := range []string{"succeeded", "failed", "canceled"} {
		if !TaskStatusTerminal(status) {
			t.Fatalf("%q should be terminal", status)
		}
	}
	for _, status := range []string{"", "queued", "running", "scheduling"} {
		if TaskStatusTerminal(status) {
			t.Fatalf("%q should not be terminal", status)
		}
	}
}

func TestRunRefreshable(t *testing.T) {
	for _, status := range []string{"scheduling", "pulling", "running"} {
		if !RunRefreshable(status) {
			t.Fatalf("%q should be refreshable", status)
		}
	}
	for _, status := range []string{"", "queued", "succeeded", "failed", "canceled"} {
		if RunRefreshable(status) {
			t.Fatalf("%q should not be refreshable", status)
		}
	}
}

func TestNormalizeRunOutcomeMapsTerminalSuccessAndFailureEvents(t *testing.T) {
	success := NormalizeRunOutcome(RunResult{OK: true, Terminal: true}, "running")
	if success.Status != "succeeded" || success.Progress != 100 || success.Step != "completed" || !success.Terminal {
		t.Fatalf("unexpected success outcome: %+v", success)
	}
	if success.EventSeverity != "info" || success.EventReason != "succeeded" || success.EventMessage != "compute task completed" {
		t.Fatalf("unexpected success event: %+v", success)
	}

	failure := NormalizeRunOutcome(RunResult{OK: false, Terminal: true, ErrorMessage: "image pull failed"}, "running")
	if failure.Status != "failed" || failure.Step != "failed" || failure.Progress != 100 || !failure.Terminal {
		t.Fatalf("unexpected failure outcome: %+v", failure)
	}
	if failure.EventSeverity != "error" || failure.EventReason != "failed" || failure.EventMessage != "image pull failed" {
		t.Fatalf("unexpected failure event: %+v", failure)
	}
}

func TestNormalizeRunOutcomeKeepsNonTerminalProgressState(t *testing.T) {
	outcome := NormalizeRunOutcome(RunResult{OK: true, Status: "pulling"}, "running")
	if outcome.Status != "pulling" || outcome.Progress != 45 || outcome.Step != "pulling image" || outcome.Terminal {
		t.Fatalf("unexpected pulling outcome: %+v", outcome)
	}
	if outcome.EventSeverity != "info" || outcome.EventReason != "submitted" || outcome.EventMessage != "compute task submitted" {
		t.Fatalf("unexpected pulling event: %+v", outcome)
	}
}
