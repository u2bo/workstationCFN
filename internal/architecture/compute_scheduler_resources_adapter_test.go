package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeSchedulerResourcesAdapterDoesNotOwnNodeRecordBridge(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_scheduler_resources_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func computeNodeRecordFromStore(",
		"dbq.Node{",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool node bridge %q; move it to internal/server/compute or consume node domain records directly", path, forbidden)
		}
	}
}
