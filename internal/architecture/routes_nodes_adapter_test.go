package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRoutesNodesAdapterStaysAtRouteBindingLayer(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "routes_nodes_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"database/sql",
		".DB",
		"Query(",
		"QueryContext(",
		"Exec(",
		"ExecContext(",
		"CreateNode",
		"UpdateNode",
		"DeleteNode",
		"Upsert",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s owns non-route node concern %q; keep business logic in internal/server/nodes", path, forbidden)
		}
	}
}
