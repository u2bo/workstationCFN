package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnServiceLogAndListWrappers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) serviceLogs(",
		"func (a *app) servicesForNode(",
		"func (a *app) servicesForTemplate(",
		"lines = append(lines, a.deployer.Logs(service, tail)...",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service read wrapper concern %q; move it to internal/server/services or cmd adapters", path, forbidden)
		}
	}
}
