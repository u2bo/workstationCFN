package app

import (
	"database/sql"
	"path/filepath"
	"testing"

	serveriam "workstation-cfn/internal/server/iam"
	servernodes "workstation-cfn/internal/server/nodes"
	serverservices "workstation-cfn/internal/server/services"

	_ "modernc.org/sqlite"
)

func TestOpenBootstrappedRuntimeSeedsCoreRuntimeState(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "nested", "workstation.db")

	runtime, err := OpenBootstrappedRuntime(RuntimeBootstrapConfig{
		DBPath:               dbPath,
		PublicDir:            "",
		DryRun:               true,
		SeedBuiltinRoles:     func(db *sql.DB) error { return serveriam.SeedBuiltinRoles(db, serveriam.BuiltinRoles()) },
		SeedServiceTemplates: serverservices.SeedServiceTemplates,
	}, nil)
	if err != nil {
		t.Fatalf("open bootstrapped runtime: %v", err)
	}
	t.Cleanup(func() { _ = runtime.DB.Close() })

	if runtime.PublicDir != filepath.Join("frontend", "dist") {
		t.Fatalf("public dir=%q, want frontend/dist", runtime.PublicDir)
	}
	if runtime.DBPath != dbPath {
		t.Fatalf("db path=%q, want %q", runtime.DBPath, dbPath)
	}
	if runtime.Queries == nil {
		t.Fatal("expected bootstrapped runtime queries to be initialized")
	}

	assertCount(t, runtime.DB, `SELECT COUNT(*) FROM roles WHERE is_builtin = 1`, 3)
	assertCount(t, runtime.DB, `SELECT COUNT(*) FROM service_templates`, 4)
	assertCount(t, runtime.DB, `SELECT COUNT(*) FROM nodes WHERE id = ?`, 1, servernodes.ControlPlaneNodeID)

	var k3sReady int64
	if err := runtime.DB.QueryRow(`SELECT k8s_ready FROM nodes WHERE id = ?`, servernodes.ControlPlaneNodeID).Scan(&k3sReady); err != nil {
		t.Fatalf("query control-plane ready state: %v", err)
	}
	if k3sReady != 1 {
		t.Fatalf("control-plane k3s_ready=%d, want 1", k3sReady)
	}
}

func assertCount(t *testing.T, db *sql.DB, query string, want int, args ...any) {
	t.Helper()
	var got int
	if err := db.QueryRow(query, args...).Scan(&got); err != nil {
		t.Fatalf("query count %q: %v", query, err)
	}
	if got != want {
		t.Fatalf("count for %q = %d, want %d", query, got, want)
	}
}
