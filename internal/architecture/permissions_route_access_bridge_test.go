package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPermissionsAccessAdapterDoesNotOwnRoutePermissionResolution(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "permissions_access_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"required := permTasksView",
		"rest := strings.TrimPrefix(r.URL.Path, \"/api/v1/compute-tasks/\")",
		"rest := strings.TrimPrefix(r.URL.Path, \"/api/v1/nodes/\")",
		"rest := strings.TrimPrefix(r.URL.Path, \"/api/v1/users/\")",
		"rest := strings.TrimPrefix(r.URL.Path, \"/api/v1/roles/\")",
		"strings.HasSuffix(r.URL.Path, \"/logs\")",
		"strings.HasSuffix(r.URL.Path, \"/start\")",
		"strings.HasSuffix(r.URL.Path, \"/stop\")",
		"strings.HasSuffix(r.URL.Path, \"/restart\")",
		"strings.HasSuffix(rest, \"/reset-password\")",
		"strings.HasSuffix(rest, \"/clone\")",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns route-permission resolution detail %q; move it to internal/server/iam", path, forbidden)
		}
	}
}
