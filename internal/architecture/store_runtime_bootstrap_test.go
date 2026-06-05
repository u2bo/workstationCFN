package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreDoesNotOwnRuntimeBootstrapSequence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "store.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		`os.MkdirAll(filepath.Dir(dbPath), 0o755)`,
		`sql.Open("sqlite", dbPath)`,
		`serverapp.ConfigureSQLite(sqlDB)`,
		`serverapp.RunRepoMigrations(sqlDB)`,
		`serveriam.SeedBuiltinRoles(sqlDB, serveriam.BuiltinRoles())`,
		`serverservices.SeedServiceTemplates(sqlDB)`,
		`serverapp.BootstrapControlPlaneNode(sqlDB, config.DryRun, runKubectlCombinedOutputWithTimeout)`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns runtime bootstrap concern %q; move it to internal/server/app", path, forbidden)
		}
	}
}
