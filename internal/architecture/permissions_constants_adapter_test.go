package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPermissionsGoDoesNotOwnMergedPermissionConstantBucket(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "permissions.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"permDashboardView",
		"permNodesView",
		"permServicesView",
		"permTasksView",
		"permQueuesView",
		"permComputeQuotasView",
		"permComputePoolsView",
		"permAlertsView",
		"permUsersView",
		"permRolesView",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged permission constant bucket entry %q; move constants to focused permission alias files", path, forbidden)
		}
	}
}
