package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeSchedulePreviewAdapterDoesNotOwnRawPlannerConfigOrPoolReads(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_schedule_preview_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.SchedulePreviewPlannerConfig{",
		"BuildCandidate: func",
		"ResolvePool: func",
		"ResolveCandidatePool: func",
		"servercompute.GetComputePool(",
		"servercompute.ListComputePoolNodes(",
		"servercompute.GetComputePoolForNode(",
		"servercompute.SchedulePreviewCandidate{",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns raw preview planner assembly concern %q; move planner config and pool resolution into focused bridge helpers", path, forbidden)
		}
	}
}
