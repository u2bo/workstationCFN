package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnServiceTemplateHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) resolveServiceParameters(",
		"func serviceClusterURL(",
		"func envForTemplate(",
		"func volumesForTemplate(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service template helper %q; move it to a dedicated service adapter/module", path, forbidden)
		}
	}
}
