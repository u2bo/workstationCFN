package directory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	db "workstation-cfn/internal/db"
)

var (
	ErrValidation = errors.New("directory validation failed")
	ErrConflict   = errors.New("directory conflict")
)

type Store struct {
	q     *db.Queries
	sqlDB *sql.DB
	codec SecretCodec
	now   func(context.Context) int64
}

type ValidationError struct {
	Field  string
	Reason string
}

func (e ValidationError) Error() string {
	if e.Field == "" {
		return ErrValidation.Error()
	}
	if e.Reason == "" {
		return fmt.Sprintf("%s: %s", ErrValidation.Error(), e.Field)
	}
	return fmt.Sprintf("%s: %s %s", ErrValidation.Error(), e.Field, e.Reason)
}

func (e ValidationError) Is(target error) bool {
	return target == ErrValidation
}

type ConflictError struct {
	Reason string
}

func (e ConflictError) Error() string {
	if e.Reason == "" {
		return ErrConflict.Error()
	}
	return fmt.Sprintf("%s: %s", ErrConflict.Error(), e.Reason)
}

func (e ConflictError) Is(target error) bool {
	return target == ErrConflict
}

func NewStore(sqlDB *sql.DB, codec SecretCodec, now func(context.Context) int64) *Store {
	if now == nil {
		now = func(context.Context) int64 { return 0 }
	}
	if codec == nil {
		codec = NewAESGCMSecretCodec("")
	}
	return &Store{
		q:     db.New(sqlDB),
		sqlDB: sqlDB,
		codec: codec,
		now:   now,
	}
}

func (s *Store) GetSettings(ctx context.Context) (Settings, error) {
	row, err := s.q.GetDirectorySettings(ctx)
	if err != nil {
		return Settings{}, err
	}
	return settingsFromDB(row), nil
}

func (s *Store) SaveSettings(ctx context.Context, settings Settings) (Settings, error) {
	settings = normalizeSettings(settings)
	if err := s.validateSettings(ctx, settings); err != nil {
		return Settings{}, err
	}

	current, err := s.q.GetDirectorySettings(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Settings{}, err
	}
	bindSecret := current.BindPasswordSecret
	if settings.BindPassword != "" {
		bindSecret, err = s.codec.Encode(settings.BindPassword)
		if err != nil {
			return Settings{}, err
		}
	}
	nowMillis := s.now(ctx)
	if err := s.q.UpsertDirectorySettings(ctx, db.UpsertDirectorySettingsParams{
		Enabled:              boolInt(settings.Enabled),
		LoginLabel:           settings.LoginLabel,
		DefaultLoginMethod:   settings.DefaultLoginMethod,
		ServerUrl:            settings.ServerURL,
		StartTlsEnabled:      boolInt(settings.StartTLSEnabled),
		TlsSkipVerify:        boolInt(settings.TLSSkipVerify),
		BindDn:               settings.BindDN,
		BindPasswordSecret:   bindSecret,
		UserBaseDn:           settings.UserBaseDN,
		UserFilter:           settings.UserFilter,
		UsernameAttribute:    settings.UsernameAttribute,
		DisplayNameAttribute: settings.DisplayNameAttribute,
		EmailAttribute:       settings.EmailAttribute,
		GroupBaseDn:          settings.GroupBaseDN,
		GroupFilter:          settings.GroupFilter,
		GroupNameAttribute:   settings.GroupNameAttribute,
		GroupMemberAttribute: settings.GroupMemberAttribute,
		DefaultRoleID:        settings.DefaultRoleID,
		CreatedAt:            nowMillis,
		UpdatedAt:            nowMillis,
	}); err != nil {
		return Settings{}, err
	}
	return s.GetSettings(ctx)
}

func (s *Store) DecodeBindPassword(ctx context.Context) (string, error) {
	row, err := s.q.GetDirectorySettings(ctx)
	if err != nil {
		return "", err
	}
	return s.codec.Decode(row.BindPasswordSecret)
}

func (s *Store) ListRoleMappings(ctx context.Context) ([]RoleMapping, error) {
	rows, err := s.q.ListDirectoryRoleMappings(ctx)
	if err != nil {
		return nil, err
	}
	mappings := make([]RoleMapping, 0, len(rows))
	for _, row := range rows {
		mappings = append(mappings, roleMappingFromDB(row))
	}
	return mappings, nil
}

func (s *Store) ListEnabledRoleMappings(ctx context.Context) ([]RoleMapping, error) {
	rows, err := s.q.ListEnabledDirectoryRoleMappings(ctx)
	if err != nil {
		return nil, err
	}
	mappings := make([]RoleMapping, 0, len(rows))
	for _, row := range rows {
		mappings = append(mappings, roleMappingFromDB(row))
	}
	return mappings, nil
}

func (s *Store) GetRoleMapping(ctx context.Context, id string) (RoleMapping, error) {
	row, err := s.q.GetDirectoryRoleMapping(ctx, id)
	if err != nil {
		return RoleMapping{}, err
	}
	return roleMappingFromDB(row), nil
}

func (s *Store) CreateRoleMapping(ctx context.Context, mapping RoleMapping) error {
	mapping = normalizeRoleMapping(mapping)
	if err := s.validateRoleMapping(ctx, mapping); err != nil {
		return err
	}
	duplicate, err := s.roleMappingDuplicateExists(ctx, mapping.GroupMatchType, mapping.GroupValue, "")
	if err != nil {
		return err
	}
	if duplicate {
		return ConflictError{Reason: "group mapping already exists"}
	}
	nowMillis := s.now(ctx)
	if err := s.q.CreateDirectoryRoleMapping(ctx, db.CreateDirectoryRoleMappingParams{
		ID:             mapping.ID,
		GroupMatchType: mapping.GroupMatchType,
		GroupValue:     mapping.GroupValue,
		RoleID:         mapping.RoleID,
		Priority:       mapping.Priority,
		Enabled:        boolInt(mapping.Enabled),
		CreatedAt:      nowMillis,
		UpdatedAt:      nowMillis,
	}); err != nil {
		return mapStoreDBError(err)
	}
	return nil
}

func (s *Store) UpdateRoleMapping(ctx context.Context, mapping RoleMapping) error {
	mapping = normalizeRoleMapping(mapping)
	if err := s.validateRoleMapping(ctx, mapping); err != nil {
		return err
	}
	duplicate, err := s.roleMappingDuplicateExists(ctx, mapping.GroupMatchType, mapping.GroupValue, mapping.ID)
	if err != nil {
		return err
	}
	if duplicate {
		return ConflictError{Reason: "group mapping already exists"}
	}
	if err := s.q.UpdateDirectoryRoleMapping(ctx, db.UpdateDirectoryRoleMappingParams{
		GroupMatchType: mapping.GroupMatchType,
		GroupValue:     mapping.GroupValue,
		RoleID:         mapping.RoleID,
		Priority:       mapping.Priority,
		Enabled:        boolInt(mapping.Enabled),
		UpdatedAt:      s.now(ctx),
		ID:             mapping.ID,
	}); err != nil {
		return mapStoreDBError(err)
	}
	return nil
}

func (s *Store) DeleteRoleMapping(ctx context.Context, id string) error {
	return s.q.DeleteDirectoryRoleMapping(ctx, id)
}

func (s *Store) validateSettings(ctx context.Context, settings Settings) error {
	switch settings.DefaultLoginMethod {
	case "local", "ldap":
	default:
		return ValidationError{Field: "default_login_method", Reason: "must be local or ldap"}
	}
	if settings.DefaultRoleID != "" {
		active, err := s.activeRoleExists(ctx, settings.DefaultRoleID)
		if err != nil {
			return err
		}
		if !active {
			return ValidationError{Field: "default_role_id", Reason: "must reference an active role"}
		}
	}
	if !settings.Enabled {
		return nil
	}
	for _, required := range []struct {
		field string
		value string
	}{
		{"server_url", settings.ServerURL},
		{"bind_dn", settings.BindDN},
		{"user_base_dn", settings.UserBaseDN},
		{"user_filter", settings.UserFilter},
	} {
		if strings.TrimSpace(required.value) == "" {
			return ValidationError{Field: required.field, Reason: "is required when LDAP is enabled"}
		}
	}
	return nil
}

func (s *Store) validateRoleMapping(ctx context.Context, mapping RoleMapping) error {
	if strings.TrimSpace(mapping.ID) == "" {
		return ValidationError{Field: "id", Reason: "is required"}
	}
	switch mapping.GroupMatchType {
	case "dn", "name":
	default:
		return ValidationError{Field: "group_match_type", Reason: "must be dn or name"}
	}
	if strings.TrimSpace(mapping.GroupValue) == "" {
		return ValidationError{Field: "group_value", Reason: "is required"}
	}
	if mapping.Priority <= 0 {
		return ValidationError{Field: "priority", Reason: "must be positive"}
	}
	if strings.TrimSpace(mapping.RoleID) == "" {
		return ValidationError{Field: "role_id", Reason: "is required"}
	}
	active, err := s.activeRoleExists(ctx, mapping.RoleID)
	if err != nil {
		return err
	}
	if !active {
		return ValidationError{Field: "role_id", Reason: "must reference an active role"}
	}
	return nil
}

func (s *Store) activeRoleExists(ctx context.Context, roleID string) (bool, error) {
	var count int64
	if err := s.sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM roles WHERE id = ? AND status = 'active'`, roleID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Store) roleMappingDuplicateExists(ctx context.Context, matchType, groupValue, excludeID string) (bool, error) {
	var count int64
	err := s.sqlDB.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM directory_role_mappings
WHERE group_match_type = ?
  AND group_value = ?
  AND id != ?`,
		matchType,
		groupValue,
		excludeID,
	).Scan(&count)
	return count > 0, err
}

func normalizeSettings(settings Settings) Settings {
	settings.LoginLabel = defaultString(settings.LoginLabel, "\u4f01\u4e1a\u8d26\u53f7\u767b\u5f55")
	settings.DefaultLoginMethod = defaultString(settings.DefaultLoginMethod, "local")
	settings.UserFilter = defaultString(settings.UserFilter, "(&(objectClass=user)(sAMAccountName={username}))")
	settings.UsernameAttribute = defaultString(settings.UsernameAttribute, "sAMAccountName")
	settings.DisplayNameAttribute = defaultString(settings.DisplayNameAttribute, "displayName")
	settings.EmailAttribute = defaultString(settings.EmailAttribute, "mail")
	settings.GroupFilter = defaultString(settings.GroupFilter, "(&(objectClass=group)(member={user_dn}))")
	settings.GroupNameAttribute = defaultString(settings.GroupNameAttribute, "cn")
	settings.GroupMemberAttribute = defaultString(settings.GroupMemberAttribute, "member")
	settings.LoginLabel = strings.TrimSpace(settings.LoginLabel)
	settings.DefaultLoginMethod = strings.TrimSpace(settings.DefaultLoginMethod)
	settings.ServerURL = strings.TrimSpace(settings.ServerURL)
	settings.BindDN = strings.TrimSpace(settings.BindDN)
	settings.UserBaseDN = strings.TrimSpace(settings.UserBaseDN)
	settings.UsernameAttribute = strings.TrimSpace(settings.UsernameAttribute)
	settings.DisplayNameAttribute = strings.TrimSpace(settings.DisplayNameAttribute)
	settings.EmailAttribute = strings.TrimSpace(settings.EmailAttribute)
	settings.GroupBaseDN = strings.TrimSpace(settings.GroupBaseDN)
	settings.GroupNameAttribute = strings.TrimSpace(settings.GroupNameAttribute)
	settings.GroupMemberAttribute = strings.TrimSpace(settings.GroupMemberAttribute)
	settings.DefaultRoleID = strings.TrimSpace(settings.DefaultRoleID)
	return settings
}

func normalizeRoleMapping(mapping RoleMapping) RoleMapping {
	mapping.ID = strings.TrimSpace(mapping.ID)
	mapping.GroupMatchType = strings.TrimSpace(mapping.GroupMatchType)
	mapping.GroupValue = strings.TrimSpace(mapping.GroupValue)
	mapping.RoleID = strings.TrimSpace(mapping.RoleID)
	return mapping
}

func settingsFromDB(row db.DirectorySetting) Settings {
	return Settings{
		Enabled:              row.Enabled != 0,
		LoginLabel:           row.LoginLabel,
		DefaultLoginMethod:   row.DefaultLoginMethod,
		ServerURL:            row.ServerUrl,
		StartTLSEnabled:      row.StartTlsEnabled != 0,
		TLSSkipVerify:        row.TlsSkipVerify != 0,
		BindDN:               row.BindDn,
		BindPassword:         "",
		BindPasswordSet:      row.BindPasswordSecret != "",
		UserBaseDN:           row.UserBaseDn,
		UserFilter:           row.UserFilter,
		UsernameAttribute:    row.UsernameAttribute,
		DisplayNameAttribute: row.DisplayNameAttribute,
		EmailAttribute:       row.EmailAttribute,
		GroupBaseDN:          row.GroupBaseDn,
		GroupFilter:          row.GroupFilter,
		GroupNameAttribute:   row.GroupNameAttribute,
		GroupMemberAttribute: row.GroupMemberAttribute,
		DefaultRoleID:        row.DefaultRoleID,
	}
}

func roleMappingFromDB(row db.DirectoryRoleMapping) RoleMapping {
	return RoleMapping{
		ID:             row.ID,
		GroupMatchType: row.GroupMatchType,
		GroupValue:     row.GroupValue,
		RoleID:         row.RoleID,
		Priority:       row.Priority,
		Enabled:        row.Enabled != 0,
	}
}

func mapStoreDBError(err error) error {
	if err == nil {
		return nil
	}
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "unique") || strings.Contains(message, "constraint failed") {
		return ConflictError{Reason: err.Error()}
	}
	return err
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
