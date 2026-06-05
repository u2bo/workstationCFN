package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnServiceDetailAndLifecycleHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) serviceDetail(",
		"func (a *app) refreshRuntimeStatusOnce(",
		"func (a *app) refreshServiceRuntime(",
		"func (a *app) recordServiceRuntime(",
		"func (a *app) refreshServiceHealth(",
		"func (a *app) serviceRuntimeReady(",
		"func (a *app) serviceRuntimeInProgress(",
		"func (a *app) latestRuntimeSnapshot(",
		"func serverServiceRuntimeSnapshot(",
		"func (a *app) probeServiceHealth(",
		"legacyProbeServiceHealthUnused",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service lifecycle helper %q; move it to a dedicated service adapter/module", path, forbidden)
		}
	}
}
