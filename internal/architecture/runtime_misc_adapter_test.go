package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeMiscAdapterDoesNotOwnDeployOrDashboardHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "runtime_misc_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) normalizeDeployRequest(",
		"func (a *app) dashboardIncidents(",
		"func (a *app) portInUse(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns deploy/dashboard helper %q; split it into focused adapter files", path, forbidden)
		}
	}
}
