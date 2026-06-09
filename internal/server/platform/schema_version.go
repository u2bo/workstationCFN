package platform

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func CurrentRuntimeSchemaVersion(ctx context.Context, sqlDB *sql.DB) (int64, error) {
	if sqlDB == nil {
		return 0, errors.New("database is required to read current schema version")
	}
	rows, err := sqlDB.QueryContext(ctx, `SELECT filename FROM _runtime_schema_migrations`)
	if err != nil {
		return 0, fmt.Errorf("read runtime schema migrations: %w", err)
	}
	defer rows.Close()

	var current int64
	for rows.Next() {
		var filename string
		if err := rows.Scan(&filename); err != nil {
			return 0, fmt.Errorf("scan runtime schema migration: %w", err)
		}
		version, ok := migrationFilenameVersion(filename)
		if !ok {
			continue
		}
		if version > current {
			current = version
		}
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("iterate runtime schema migrations: %w", err)
	}
	return current, nil
}

func migrationFilenameVersion(filename string) (int64, bool) {
	filename = strings.TrimSpace(filename)
	if filename == "" {
		return 0, false
	}
	prefix := filename
	if index := strings.Index(prefix, "_"); index >= 0 {
		prefix = prefix[:index]
	}
	version, err := strconv.ParseInt(prefix, 10, 64)
	if err != nil || version <= 0 {
		return 0, false
	}
	return version, true
}
