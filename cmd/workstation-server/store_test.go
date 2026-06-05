package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSQLiteConnectionConfiguredForConcurrentAPIUse(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	if got := app.sqlDB.Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("expected sqlite max open connections to be 1, got %d", got)
	}

	var busyTimeout int
	if err := app.sqlDB.QueryRow(`PRAGMA busy_timeout`).Scan(&busyTimeout); err != nil {
		t.Fatalf("query busy timeout: %v", err)
	}
	if busyTimeout < 5000 {
		t.Fatalf("expected sqlite busy timeout >= 5000ms, got %d", busyTimeout)
	}

	var journalMode string
	if err := app.sqlDB.QueryRow(`PRAGMA journal_mode`).Scan(&journalMode); err != nil {
		t.Fatalf("query journal mode: %v", err)
	}
	if strings.ToLower(journalMode) != "wal" {
		t.Fatalf("expected sqlite journal mode WAL, got %q", journalMode)
	}
}
