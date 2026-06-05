package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesHandlersAdapterDoesNotOwnNodeMutationWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_handlers_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"servernodes.UpdateNodeLabels(",
		"a.discoveryManager().SetSchedulingState(",
		"servernodes.NodeSchedulingStateAPIError(",
		"func nodesAPIError(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node mutation workflow concern %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}
