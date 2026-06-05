package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnServiceDeployExecutionHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) createService(",
		"func (a *app) runDeployTask(",
		"func (a *app) finishDeploy(",
		"func (a *app) serviceAction(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service deploy execution concern %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
