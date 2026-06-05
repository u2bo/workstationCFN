package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegacyNodeDiscoveryBridgeFileRemoved(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "node_discovery.go")
	if _, err := os.Stat(path); err == nil {
		t.Fatalf("%s should be removed once discovery manager, scheduling bridge, and candidate helpers live in dedicated adapters/internal packages", path)
	} else if !os.IsNotExist(err) {
		t.Fatalf("stat %s: %v", path, err)
	}
}

func TestNodesAdapterDoesNotOwnNodeHandlerBridge(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) nodeHandlers(",
		"func nodesAPIError(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node handler bridge concern %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
