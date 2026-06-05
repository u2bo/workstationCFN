package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPermissionsGoStaysAtPermissionRuntimeBridgeLayer(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "permissions.go")
	source, ok := optionalSource(t, path)
	if !ok {
		t.Fatalf("%s is missing; permission runtime bridge should stay consolidated at module level", path)
	}
	for _, forbidden := range []string{
		"required := permTasksView",
		"rest := strings.TrimPrefix(r.URL.Path",
		"strings.HasSuffix(r.URL.Path",
		"strings.HasSuffix(rest",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s owns route-permission resolution detail %q; keep path rules in internal/server/iam", path, forbidden)
		}
	}
}
