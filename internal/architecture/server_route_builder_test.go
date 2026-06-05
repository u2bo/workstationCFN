package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServerDoesNotOwnControlPlaneRouteTableOrCors(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		`"/api/v1/service-templates"`,
		`"/api/v1/dashboard/overview"`,
		`"/api/v1/nodes/join-token"`,
		`"/api/v1/compute-tasks"`,
		`"/api/agent/v1/register"`,
		`"/api/v1/users"`,
		"func cors(",
		"http.NewServeMux()",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns route-table or cors concern %q; move it to internal/server/app", path, forbidden)
		}
	}
}
