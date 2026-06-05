package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesDetailReadAdapterDoesNotOwnNodeViewResponseAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_detail_read_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func nodeViewToAPI(",
		"node := apiNode{",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node response assembly concern %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}
