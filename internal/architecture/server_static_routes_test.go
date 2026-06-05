package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnStaticFileHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func fileHandler(",
		"func workspaceFile(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns static helper %q; move it to internal/server/app", path, forbidden)
		}
	}
}

func TestServerDoesNotOwnStaticRouteRegistration(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		`"/install-control-plane.sh"`,
		`"/install-agent.sh"`,
		`"/agent/workstation-agent-linux-amd64"`,
		`"/assets/k3s/"`,
		"spaHandler(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns static route registration concern %q; move it to internal/server/app", path, forbidden)
		}
	}
}
