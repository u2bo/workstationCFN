package app

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestUpMigrationSQLKeepsOnlyGooseUpStatements(t *testing.T) {
	raw := `-- +goose Up
CREATE TABLE example (
  id TEXT PRIMARY KEY
);
-- +goose StatementBegin
CREATE INDEX example_id_idx ON example(id);
-- +goose StatementEnd
-- +goose Down
DROP TABLE example;
`

	got := UpMigrationSQL(raw)
	if contains(got, "-- +goose") {
		t.Fatalf("expected goose directives to be removed, got:\n%s", got)
	}
	if !contains(got, "CREATE TABLE example") || !contains(got, "CREATE INDEX example_id_idx") {
		t.Fatalf("expected Up SQL to be preserved, got:\n%s", got)
	}
	if contains(got, "DROP TABLE example") {
		t.Fatalf("expected Down SQL to be removed, got:\n%s", got)
	}
}

func TestRunMigrationsAppliesFilesOnceAndRecordsThem(t *testing.T) {
	root := t.TempDir()
	migrationsDir := filepath.Join(root, "migrations")
	if err := os.Mkdir(migrationsDir, 0o755); err != nil {
		t.Fatalf("mkdir migrations: %v", err)
	}
	if err := os.WriteFile(filepath.Join(migrationsDir, "0001_test.sql"), []byte(`-- +goose Up
CREATE TABLE example (id TEXT PRIMARY KEY);
INSERT INTO example (id) VALUES ('one');
-- +goose Down
DROP TABLE example;
`), 0o644); err != nil {
		t.Fatalf("write migration: %v", err)
	}
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := RunMigrations(db, root); err != nil {
		t.Fatalf("run migrations first time: %v", err)
	}
	if err := RunMigrations(db, root); err != nil {
		t.Fatalf("run migrations second time: %v", err)
	}

	var rows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM example`).Scan(&rows); err != nil {
		t.Fatalf("query example: %v", err)
	}
	if rows != 1 {
		t.Fatalf("example rows=%d, want 1", rows)
	}
	var applied int
	if err := db.QueryRow(`SELECT COUNT(*) FROM _runtime_schema_migrations WHERE filename = '0001_test.sql'`).Scan(&applied); err != nil {
		t.Fatalf("query migration record: %v", err)
	}
	if applied != 1 {
		t.Fatalf("applied records=%d, want 1", applied)
	}
}

func contains(value, part string) bool {
	return len(part) == 0 || len(value) >= len(part) && containsAt(value, part)
}

func containsAt(value, part string) bool {
	for i := 0; i+len(part) <= len(value); i++ {
		if value[i:i+len(part)] == part {
			return true
		}
	}
	return false
}
