package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputePoolResourceSummaryAdapterDoesNotOwnSummaryAggregation(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pool_resource_summary_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		`"schedulable_node_count": int64(0)`,
		"servernodes.IsControlPlaneRole(",
		"nodeSchedulerReadyForWorkloads(",
		"a.computeNodeCapacity(",
		"a.activeComputeReservationUsage(",
		"servercompute.CountActiveTasksForPool(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool resource summary aggregation concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputePoolResourceSummaryBridgeAdapterDoesNotOwnNodeSchedulingInterpretation(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pool_resource_summary_bridge_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"nodeSchedulerReadyForWorkloads(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns pool resource summary node scheduling interpretation concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
