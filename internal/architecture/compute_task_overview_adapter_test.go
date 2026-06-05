package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeTaskOverviewAdapterDoesNotOwnOverviewAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_task_overview_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"ComputeTaskStatusSummary(",
		"ListComputeTasks(",
		"ListActiveReservations(",
		"ComputeTaskWaitingReasonSummary(",
		`"reservation_summary":`,
		`"waiting_reason_summary":`,
		`"scheduler_config":`,
		`"recent_tasks":`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute task overview assembly concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
