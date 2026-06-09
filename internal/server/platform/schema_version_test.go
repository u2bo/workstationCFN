package platform

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestCurrentRuntimeSchemaVersionReadsHighestMigrationPrefix(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "schema-version.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE _runtime_schema_migrations (filename TEXT PRIMARY KEY, applied_at INTEGER NOT NULL)`); err != nil {
		t.Fatalf("create migration table: %v", err)
	}
	for _, filename := range []string{"0001_init_schema.sql", "0021_backup_restore.sql", "not-a-version.sql"} {
		if _, err := sqlDB.Exec(`INSERT INTO _runtime_schema_migrations (filename, applied_at) VALUES (?, 1)`, filename); err != nil {
			t.Fatalf("insert migration %s: %v", filename, err)
		}
	}

	got, err := CurrentRuntimeSchemaVersion(context.Background(), sqlDB)
	if err != nil {
		t.Fatalf("current schema version: %v", err)
	}
	if got != 21 {
		t.Fatalf("schema version=%d, want 21", got)
	}
}
