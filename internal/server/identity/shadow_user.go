package identity

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
)

type ExternalShadowUser struct {
	ProviderID      string
	ProviderType    ProviderType
	ExternalSubject string
	Username        string
	DisplayName     string
	Email           string
	RoleID          string
	RoleCode        string
}

func (s *Store) UpsertExternalShadowUser(ctx context.Context, user ExternalShadowUser, randomID func(prefix string) (string, error)) (string, error) {
	if s == nil || s.sqlDB == nil {
		return "", ErrProviderUnavailable
	}
	user = normalizeExternalShadowUser(user)
	if user.ProviderID == "" {
		return "", ValidationError{Field: "provider_id", Reason: "is required"}
	}
	if user.ProviderType == "" {
		return "", ValidationError{Field: "provider_type", Reason: "is required"}
	}
	if user.ExternalSubject == "" {
		return "", ValidationError{Field: "external_subject", Reason: "is required"}
	}
	if user.RoleID == "" || user.RoleCode == "" {
		return "", ErrAccessDenied
	}
	source := providerUserSourceForType(user.ProviderType, user.ProviderID)
	username, err := s.uniqueShadowUsername(ctx, source, user.ExternalSubject, user.Username, user.ProviderID)
	if err != nil {
		return "", err
	}
	nowMillis := s.now(ctx)
	var existingID, existingStatus string
	err = s.sqlDB.QueryRowContext(ctx, `SELECT id, status FROM users WHERE source = ? AND external_id = ?`, source, user.ExternalSubject).Scan(&existingID, &existingStatus)
	if err == nil {
		if existingStatus != "active" {
			return "", ErrShadowUserLocked
		}
		if _, err := s.sqlDB.ExecContext(ctx, `
UPDATE users
SET username = ?,
    display_name = ?,
    role = ?,
    role_id = ?,
    external_username = ?,
    email = ?,
    last_login_at = ?,
    last_directory_login_at = ?,
    updated_at = ?
WHERE source = ? AND external_id = ?`,
			username,
			nullableShadowString(user.DisplayName),
			user.RoleCode,
			nullableShadowString(user.RoleID),
			username,
			user.Email,
			nullableShadowInt64(nowMillis),
			nowMillis,
			nowMillis,
			source,
			user.ExternalSubject,
		); err != nil {
			return "", err
		}
		return existingID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	userID := ""
	if randomID != nil {
		userID, err = randomID("usr")
	} else {
		userID, err = randomURLSafeString(16)
	}
	if err != nil {
		return "", err
	}
	if _, err := s.sqlDB.ExecContext(ctx, `
INSERT INTO users (
  id,
  username,
  password_hash,
  role,
  display_name,
  description,
  role_id,
  is_system,
  status,
  token_version,
  password_changed_at,
  created_at,
  updated_at,
  last_login_at,
  source,
  external_id,
  external_dn,
  external_username,
  email,
  last_directory_login_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID,
		username,
		"identity-provider-managed",
		user.RoleCode,
		nullableShadowString(user.DisplayName),
		nullableShadowString(""),
		nullableShadowString(user.RoleID),
		0,
		"active",
		1,
		sql.NullInt64{},
		nowMillis,
		nowMillis,
		nullableShadowInt64(nowMillis),
		source,
		user.ExternalSubject,
		"",
		username,
		user.Email,
		nowMillis,
	); err != nil {
		return "", err
	}
	return userID, nil
}

func (s *Store) UpsertOIDCShadowUser(ctx context.Context, user ExternalShadowUser, randomID func(prefix string) (string, error)) (string, error) {
	user.ProviderType = ProviderTypeOIDC
	return s.UpsertExternalShadowUser(ctx, user, randomID)
}

func (s *Store) uniqueShadowUsername(ctx context.Context, source, externalSubject, desired, providerID string) (string, error) {
	base := strings.TrimSpace(desired)
	if base == "" {
		base = strings.TrimSpace(externalSubject)
	}
	if base == "" {
		base = "oidc-user"
	}
	suffix := "@" + strings.TrimSpace(providerID)
	for attempt := 0; attempt < 50; attempt++ {
		candidate := base
		if attempt == 1 {
			candidate = base + suffix
		} else if attempt > 1 {
			candidate = base + suffix + "-" + strconv.Itoa(attempt)
		}
		var foundSource, foundExternalID string
		err := s.sqlDB.QueryRowContext(ctx, `SELECT source, external_id FROM users WHERE username = ?`, candidate).Scan(&foundSource, &foundExternalID)
		if errors.Is(err, sql.ErrNoRows) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
		if foundSource == source && foundExternalID == externalSubject {
			return candidate, nil
		}
	}
	return "", ValidationError{Field: "username", Reason: "cannot allocate unique username"}
}

func normalizeExternalShadowUser(user ExternalShadowUser) ExternalShadowUser {
	user.ProviderID = strings.TrimSpace(user.ProviderID)
	user.ProviderType = ProviderType(strings.TrimSpace(string(user.ProviderType)))
	user.ExternalSubject = strings.TrimSpace(user.ExternalSubject)
	user.Username = strings.TrimSpace(user.Username)
	user.DisplayName = strings.TrimSpace(user.DisplayName)
	user.Email = strings.TrimSpace(user.Email)
	user.RoleID = strings.TrimSpace(user.RoleID)
	user.RoleCode = strings.TrimSpace(user.RoleCode)
	if user.DisplayName == "" {
		user.DisplayName = user.Username
	}
	return user
}

func providerUserSourceForType(providerType ProviderType, providerID string) string {
	return string(providerType) + ":" + strings.TrimSpace(providerID)
}

func nullableShadowString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func nullableShadowInt64(value int64) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: true}
}
