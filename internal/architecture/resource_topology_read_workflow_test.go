package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestResourceTopologyComputeAdapterDoesNotOwnTopologyReadWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "resource_topology_compute_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.ListComputePools(a.sqlDB)",
		"servercompute.ListComputeQueues(a.sqlDB)",
		"servercompute.ListComputeQuotaPolicies(a.sqlDB)",
		"servercompute.ListComputeNodes(a.sqlDB)",
		"a.computePoolDetail(ctx, row.ID)",
		"a.computeQueueDetail(ctx, row.ID)",
		"a.computeQuotaReader().FromDBRow(ctx",
		"a.enrichNode(servercompute.ComputePoolNodeRecordToNodeRecord(row)",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns topology compute read workflow %q; move it to internal/server/topology", path, forbidden)
		}
	}
}

func TestResourceTopologyWorkloadsAdapterDoesNotOwnTopologyReadWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "resource_topology_workloads_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"serverservices.ListServiceIDs(a.sqlDB)",
		"servercompute.ListComputeTasks(a.sqlDB, 500, 0)",
		"a.serviceDetail(serviceID)",
		"a.computeTaskFromRow(row, false)",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns topology workload read workflow %q; move it to internal/server/topology", path, forbidden)
		}
	}
}

func TestResourceTopologyRuntimeAdapterDoesNotOwnTopologyReadWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "resource_topology_runtime_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.ListActiveReservations(a.sqlDB)",
		"serverobservability.ListUnresolvedAlerts(a.sqlDB)",
		"servertopology.TimePtr(record.ReleasedAt)",
		"serverobservability.AlertResponsesFromRecords(records)",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns topology runtime read workflow %q; move it to internal/server/topology", path, forbidden)
		}
	}
}
