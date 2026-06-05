package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesDiscoveryJobsAdapterDoesNotOwnRawScanJobStoreCalls(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_discovery_jobs_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servernodes.CreateDiscoveryScanJob(",
		"servernodes.FinishDiscoveryScanJob(",
		"servernodes.DiscoveryScanJobByID(",
		"servernodes.CancelDiscoveryScanJob(",
		"servernodes.ListDiscoveryScanJobs(",
		"servernodes.DiscoveryScanJobResponseFromRecord(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns raw scan job store call %q; route scan job lifecycle through internal/server/nodes management helpers", path, forbidden)
		}
	}
}
