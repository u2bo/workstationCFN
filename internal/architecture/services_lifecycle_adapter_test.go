package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesLifecycleAdapterDoesNotOwnRuntimeOrHealthHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_lifecycle_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) recordServiceRuntime(",
		"func (a *app) serviceRuntimeReady(",
		"func (a *app) serviceRuntimeInProgress(",
		"func (a *app) latestRuntimeSnapshot(",
		"func serverServiceRuntimeSnapshot(",
		"func (a *app) probeServiceHealth(",
		"func (a *app) serviceDetail(",
		"func (a *app) runHealthChecksOnce(",
		"func (a *app) refreshRuntimeStatusOnce(",
		"func (a *app) refreshServiceRuntime(",
		"func (a *app) refreshServiceHealth(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service runtime/health helper %q; move it to internal/server/services or a thinner cmd adapter", path, forbidden)
		}
	}
}
