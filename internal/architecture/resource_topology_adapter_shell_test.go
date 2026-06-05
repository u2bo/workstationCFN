package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestResourceTopologyAdapterStaysAtTopologyBridgeLayer(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "resource_topology_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		t.Fatalf("%s is missing; topology bridge should stay consolidated at module level", path)
	}
	for _, forbidden := range []string{
		"func (a *app) loadResourceTopologyData(",
		"servercompute.ListComputePools(a.sqlDB)",
		"servercompute.ListComputeQueues(a.sqlDB)",
		"serverservices.ListServiceIDs(a.sqlDB)",
		"serverobservability.ListUnresolvedAlerts(a.sqlDB)",
		"func topologyTimePtr(",
		"func objectMaps[",
		"func objectMap(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s owns topology read/model concern %q; keep topology loading in internal/server/topology", path, forbidden)
		}
	}
}
