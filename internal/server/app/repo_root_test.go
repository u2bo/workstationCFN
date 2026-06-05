package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindRepoRootFromWalksParentsUntilMigrationsExist(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "a", "b", "c")
	if err := os.MkdirAll(filepath.Join(root, "migrations"), 0o755); err != nil {
		t.Fatalf("mkdir migrations: %v", err)
	}
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir nested: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "migrations", "0001_init_schema.sql"), []byte("-- test"), 0o644); err != nil {
		t.Fatalf("write marker: %v", err)
	}

	got, err := FindRepoRootFrom(nested)
	if err != nil {
		t.Fatalf("find repo root: %v", err)
	}
	if got != root {
		t.Fatalf("repo root=%q, want %q", got, root)
	}
}

func TestFindRepoRootFromReportsMissingMarker(t *testing.T) {
	start := t.TempDir()
	if _, err := FindRepoRootFrom(start); err == nil {
		t.Fatal("expected missing repo marker to return an error")
	}
}
