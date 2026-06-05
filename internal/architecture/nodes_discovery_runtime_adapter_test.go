package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesAdapterDoesNotOwnDiscoveryRuntimeProbeHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func defaultDiscoveryScanner(",
		"func probeDiscoveryHost(",
		"func classifyDiscoveryPorts(",
		"func sortedOpenPorts(",
		"func discoveryManagementProtocol(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns discovery runtime helper %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}
