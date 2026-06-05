package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeSchedulePreviewBridgeAdapterDoesNotOwnPoolResolutionDefaults(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_schedule_preview_bridge_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"ResolvePool: func",
		"ResolveCandidatePool: func",
		"servercompute.GetComputePool(",
		"servercompute.ListComputePoolNodes(",
		"servercompute.GetComputePoolForNode(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns schedule preview pool resolution concern %q; move DB-backed defaults to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeSchedulePreviewBridgeAdapterDoesNotOwnNodeSchedulingInterpretation(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_schedule_preview_bridge_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servernodes.IsControlPlaneRole(",
		"nodeSchedulerReadyForWorkloads(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node scheduling interpretation concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
