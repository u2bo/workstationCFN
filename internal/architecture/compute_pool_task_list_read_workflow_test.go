package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputePoolsListAdapterDoesNotOwnPoolListReadWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools_list_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.ListComputePools(a.sqlDB)",
		"a.computePoolResourceSummary(ctx, row.ID)",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns pool list read workflow %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputePoolsReadAdapterDoesNotOwnPoolDetailReadWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools_read_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.GetComputePool(a.sqlDB, poolID)",
		"servercompute.ListActiveReservationsForPool(a.sqlDB, poolID)",
		"servercompute.ListRecentTasksForPool(a.sqlDB, poolID, limit)",
		"servercompute.ListComputePoolNodes(a.sqlDB, poolID)",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns pool detail read workflow %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeTaskListAdapterDoesNotOwnTaskListReadWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_task_list_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.ListComputeTasks(a.sqlDB",
		"a.computeTaskFromRow(row, false)",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns task list read workflow %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
