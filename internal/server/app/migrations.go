package app

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func ConfigureSQLite(db *sql.DB) error {
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	for _, pragma := range []string{
		"PRAGMA busy_timeout = 5000",
		"PRAGMA journal_mode = WAL",
		"PRAGMA synchronous = NORMAL",
		"PRAGMA foreign_keys = ON",
	} {
		if _, err := db.Exec(pragma); err != nil {
			return fmt.Errorf("configure sqlite %q: %w", pragma, err)
		}
	}
	return nil
}

func RunRepoMigrations(db *sql.DB) error {
	root, err := FindRepoRoot()
	if err != nil {
		return err
	}
	return RunMigrations(db, root)
}

func RunMigrations(db *sql.DB, repoRoot string) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS _runtime_schema_migrations (
  filename TEXT PRIMARY KEY,
  applied_at INTEGER NOT NULL
)`); err != nil {
		return err
	}
	matches, err := filepath.Glob(filepath.Join(repoRoot, "migrations", "*.sql"))
	if err != nil {
		return err
	}
	sort.Strings(matches)
	for _, match := range matches {
		filename := filepath.Base(match)
		applied, err := migrationApplied(db, filename)
		if err != nil {
			return err
		}
		if applied {
			continue
		}
		raw, err := os.ReadFile(match)
		if err != nil {
			return err
		}
		if _, err := db.Exec(UpMigrationSQL(string(raw))); err != nil {
			return fmt.Errorf("apply migration %s: %w", filename, err)
		}
		if _, err := db.Exec(`INSERT INTO _runtime_schema_migrations (filename, applied_at) VALUES (?, ?)`, filename, time.Now().UnixMilli()); err != nil {
			return fmt.Errorf("record migration %s: %w", filename, err)
		}
	}
	return nil
}

func UpMigrationSQL(raw string) string {
	downMarker := "-- +goose Down"
	if index := strings.Index(raw, downMarker); index >= 0 {
		raw = raw[:index]
	}
	lines := strings.Split(raw, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "-- +goose") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func migrationApplied(db *sql.DB, filename string) (bool, error) {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM _runtime_schema_migrations WHERE filename = ?`, filename).Scan(&count)
	return count > 0, err
}
