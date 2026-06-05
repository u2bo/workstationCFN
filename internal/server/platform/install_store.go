package platform

import (
	"context"
	"database/sql"
	"errors"
)

func EnsureInstallation(ctx context.Context, sqlDB *sql.DB, nowMillis int64) (PlatformInstallation, error) {
	installation, err := getPlatformInstallation(ctx, sqlDB, defaultInstallationID)
	if err == nil {
		return installation, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return PlatformInstallation{}, err
	}

	if _, err := sqlDB.ExecContext(ctx, `
INSERT INTO platform_installation (
  id, status, install_mode, created_at, updated_at
) VALUES (?, ?, ?, ?, ?)`,
		defaultInstallationID,
		string(InstallationUninitialized),
		defaultInstallMode,
		nowMillis,
		nowMillis,
	); err != nil {
		return PlatformInstallation{}, err
	}
	return getPlatformInstallation(ctx, sqlDB, defaultInstallationID)
}

func CompleteInstallation(ctx context.Context, sqlDB *sql.DB, req CompleteInstallationStoreRequest) error {
	installationID := req.InstallationID
	if installationID == "" {
		installationID = defaultInstallationID
	}
	result, err := sqlDB.ExecContext(ctx, `
UPDATE platform_installation
SET status = ?,
    initialized_at = ?,
    initialized_by = ?,
    admin_user_id = ?,
    updated_at = ?
WHERE id = ?`,
		string(InstallationInitialized),
		req.NowMillis,
		nullString(req.ActorID),
		nullString(req.AdminUserID),
		req.NowMillis,
		installationID,
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func SeedDefaultServerConfig(ctx context.Context, sqlDB *sql.DB, items []ServerConfigItem, actor string, nowMillis int64) error {
	for _, item := range items {
		if _, err := sqlDB.ExecContext(ctx, `
INSERT INTO platform_server_config (
  key, value, pending_value, value_type, scope, editable, requires_restart,
  description, updated_at, updated_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(key) DO NOTHING`,
			item.Key,
			item.Value,
			nullString(item.PendingValue),
			item.ValueType,
			item.Scope,
			boolInt64(item.Editable),
			boolInt64(item.RequiresRestart),
			item.Description,
			nowMillis,
			nullString(actor),
		); err != nil {
			return err
		}
	}
	return nil
}

func ListServerConfig(ctx context.Context, sqlDB *sql.DB) ([]ServerConfigItem, error) {
	rows, err := sqlDB.QueryContext(ctx, `
SELECT key, value, pending_value, value_type, scope, editable, requires_restart,
       description, updated_at, updated_by
FROM platform_server_config
ORDER BY scope, key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []ServerConfigItem
	for rows.Next() {
		item, err := scanServerConfigItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func PatchServerConfig(ctx context.Context, sqlDB *sql.DB, patch map[string]string, actor string, nowMillis int64) ([]ServerConfigItem, error) {
	current, err := ListServerConfig(ctx, sqlDB)
	if err != nil {
		return nil, err
	}
	updated, fieldErrors := ValidateServerConfigPatch(current, patch)
	if len(fieldErrors) > 0 {
		return nil, ServerConfigValidationError{Fields: fieldErrors}
	}

	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	patched := make(map[string]struct{}, len(patch))
	for key := range patch {
		patched[key] = struct{}{}
	}
	for _, item := range updated {
		if _, ok := patched[item.Key]; !ok {
			continue
		}
		if _, err = tx.ExecContext(ctx, `
UPDATE platform_server_config
SET value = ?,
    pending_value = ?,
    updated_at = ?,
    updated_by = ?
WHERE key = ?`,
			item.Value,
			nullString(item.PendingValue),
			nowMillis,
			nullString(actor),
			item.Key,
		); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return ListServerConfig(ctx, sqlDB)
}

type ServerConfigValidationError struct {
	Fields []FieldError
}

func (e ServerConfigValidationError) Error() string {
	return "server config validation failed"
}

func getPlatformInstallation(ctx context.Context, sqlDB *sql.DB, id string) (PlatformInstallation, error) {
	row := sqlDB.QueryRowContext(ctx, `
SELECT id, status, initialized_at, initialized_by, install_mode, admin_user_id,
       last_preflight_status, last_preflight_at, created_at, updated_at
FROM platform_installation
WHERE id = ?`, id)

	var (
		record              PlatformInstallation
		initializedAt       sql.NullInt64
		initializedBy       sql.NullString
		adminUserID         sql.NullString
		lastPreflightStatus sql.NullString
		lastPreflightAt     sql.NullInt64
		status              string
	)
	if err := row.Scan(
		&record.ID,
		&status,
		&initializedAt,
		&initializedBy,
		&record.InstallMode,
		&adminUserID,
		&lastPreflightStatus,
		&lastPreflightAt,
		&record.CreatedAtMillis,
		&record.UpdatedAtMillis,
	); err != nil {
		return PlatformInstallation{}, err
	}
	record.Status = InstallationStatus(status)
	record.InitializedAtMillis = int64PtrFromNull(initializedAt)
	record.InitializedBy = initializedBy.String
	record.AdminUserID = adminUserID.String
	record.LastPreflightStatus = lastPreflightStatus.String
	record.LastPreflightAtMillis = int64PtrFromNull(lastPreflightAt)
	return record, nil
}

type serverConfigScanner interface {
	Scan(dest ...any) error
}

func scanServerConfigItem(scanner serverConfigScanner) (ServerConfigItem, error) {
	var (
		item         ServerConfigItem
		pendingValue sql.NullString
		updatedBy    sql.NullString
		editable     int64
		restart      int64
	)
	err := scanner.Scan(
		&item.Key,
		&item.Value,
		&pendingValue,
		&item.ValueType,
		&item.Scope,
		&editable,
		&restart,
		&item.Description,
		&item.UpdatedAtMillis,
		&updatedBy,
	)
	if err != nil {
		return ServerConfigItem{}, err
	}
	item.PendingValue = pendingValue.String
	item.Editable = editable != 0
	item.RequiresRestart = restart != 0
	item.UpdatedBy = updatedBy.String
	return item, nil
}

func int64PtrFromNull(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}

func nullString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func boolInt64(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
