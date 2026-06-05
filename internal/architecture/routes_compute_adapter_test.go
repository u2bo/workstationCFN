package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRoutesComputeAdapterStaysAtRouteBindingLayer(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "routes_compute_adapter.go")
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
		"CreateCompute",
		"UpdateCompute",
		"DeleteCompute",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s owns non-route compute concern %q; keep business logic in internal/server/compute", path, forbidden)
		}
	}
}
