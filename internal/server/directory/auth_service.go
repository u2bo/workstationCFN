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
	ErrDirectoryUnavailable = errors.New("directory unavailable")
	ErrInvalidCredentials   = errors.New("invalid directory credentials")
	ErrAccessDenied         = errors.New("directory access denied")
	ErrShadowUserDisabled   = errors.New("directory shadow user disabled")
)

type AuthService struct {
	Store     *Store
	DB        *sql.DB
	Client    Client
	NowMillis func(context.Context) int64
	RandomID  func(prefix string) (string, error)
}

type LoginRequest struct {
	Username string
	Password string
}

type LoginResult struct {
	UserID           string
	Username         string
	DisplayName      string
	Email            string
	ExternalID       string
	UserDN           string
	Groups           []GroupEntry
	RoleID           string
	RoleCode         string
	MatchedMappingID string
}

type directoryRole struct {
	ID     string
	Code   string
	Status string
}

func (s AuthService) Authenticate(ctx context.Context, req LoginRequest) (LoginResult, error) {
	if s.Store == nil || s.db() == nil || s.Client == nil {
		return LoginResult{}, ErrDirectoryUnavailable
	}
	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		return LoginResult{}, ErrInvalidCredentials
	}

	settings, err := s.Store.GetSettings(ctx)
	if err != nil {
		return LoginResult{}, err
	}
	if !settings.Enabled {
		return LoginResult{}, ErrDirectoryUnavailable
	}
	bindPassword, err := s.Store.DecodeBindPassword(ctx)
	if err != nil {
		return LoginResult{}, err
	}
	settings.BindPassword = bindPassword

	entry, err := s.Client.SearchUser(ctx, settings, req.Username)
	if err != nil {
		return LoginResult{}, mapLDAPCredentialError(err)
	}
	entry = normalizeUserEntry(entry, req.Username)
	if entry.ExternalID == "" || entry.DN == "" {
		return LoginResult{}, ErrInvalidCredentials
	}
	if err := s.Client.AuthenticateUser(ctx, settings, entry.DN, req.Password); err != nil {
		return LoginResult{}, mapLDAPCredentialError(err)
	}
	groups, err := s.Client.ListGroups(ctx, settings, entry.DN)
	if err != nil {
		return LoginResult{}, fmt.Errorf("%w: list groups: %v", ErrDirectoryUnavailable, err)
	}

	role, mappingID, err := s.resolveRole(ctx, settings, groups)
	if err != nil {
		return LoginResult{}, err
	}
	userID, err := s.upsertShadowUser(ctx, entry, role)
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		UserID:           userID,
		Username:         entry.Username,
		DisplayName:      entry.DisplayName,
		Email:            entry.Email,
		ExternalID:       entry.ExternalID,
		UserDN:           entry.DN,
		Groups:           groups,
		RoleID:           role.ID,
		RoleCode:         role.Code,
		MatchedMappingID: mappingID,
	}, nil
}

func (s AuthService) resolveRole(ctx context.Context, settings Settings, groups []GroupEntry) (directoryRole, string, error) {
	mappings, err := s.Store.ListEnabledRoleMappings(ctx)
	if err != nil {
		return directoryRole{}, "", err
	}
	for _, mapping := range mappings {
		if !directoryMappingMatches(mapping, groups) {
			continue
		}
		role, err := s.getActiveRole(ctx, mapping.RoleID)
		if err != nil {
			return directoryRole{}, "", err
		}
		if role.ID == "" {
			return directoryRole{}, "", ErrAccessDenied
		}
		return role, mapping.ID, nil
	}
	if settings.DefaultRoleID == "" {
		return directoryRole{}, "", ErrAccessDenied
	}
	role, err := s.getActiveRole(ctx, settings.DefaultRoleID)
	if err != nil {
		return directoryRole{}, "", err
	}
	if role.ID == "" {
		return directoryRole{}, "", ErrAccessDenied
	}
	return role, "", nil
}

func (s AuthService) upsertShadowUser(ctx context.Context, entry UserEntry, role directoryRole) (string, error) {
	queries := db.New(s.db())
	nowMillis := s.now(ctx)
	existing, err := queries.GetUserByExternalIdentity(ctx, entry.ExternalID)
	if err == nil {
		if existing.Status != "active" {
			return "", ErrShadowUserDisabled
		}
		if err := queries.UpdateDirectoryUserFromLogin(ctx, db.UpdateDirectoryUserFromLoginParams{
			Username:             entry.Username,
			DisplayName:          nullableString(entry.DisplayName),
			Role:                 role.Code,
			RoleID:               nullableString(role.ID),
			ExternalDn:           entry.DN,
			ExternalUsername:     entry.Username,
			Email:                entry.Email,
			LastLoginAt:          nullableInt64(nowMillis),
			LastDirectoryLoginAt: nowMillis,
			UpdatedAt:            nowMillis,
			ExternalID:           entry.ExternalID,
		}); err != nil {
			return "", err
		}
		return existing.ID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	userID, err := s.randomID("usr")
	if err != nil {
		return "", err
	}
	if err := queries.CreateDirectoryUser(ctx, db.CreateDirectoryUserParams{
		ID:                   userID,
		Username:             entry.Username,
		PasswordHash:         "directory-managed",
		Role:                 role.Code,
		DisplayName:          nullableString(entry.DisplayName),
		Description:          nullableString(""),
		RoleID:               nullableString(role.ID),
		IsSystem:             0,
		Status:               "active",
		TokenVersion:         1,
		PasswordChangedAt:    sql.NullInt64{},
		CreatedAt:            nowMillis,
		UpdatedAt:            nowMillis,
		LastLoginAt:          nullableInt64(nowMillis),
		ExternalID:           entry.ExternalID,
		ExternalDn:           entry.DN,
		ExternalUsername:     entry.Username,
		Email:                entry.Email,
		LastDirectoryLoginAt: nowMillis,
	}); err != nil {
		return "", err
	}
	return userID, nil
}

func (s AuthService) getActiveRole(ctx context.Context, roleID string) (directoryRole, error) {
	var role directoryRole
	err := s.db().QueryRowContext(ctx, `SELECT id, code, status FROM roles WHERE id = ?`, roleID).Scan(&role.ID, &role.Code, &role.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return directoryRole{}, nil
	}
	if err != nil {
		return directoryRole{}, err
	}
	if role.Status != "active" {
		return directoryRole{}, nil
	}
	return role, nil
}

func (s AuthService) db() *sql.DB {
	if s.DB != nil {
		return s.DB
	}
	if s.Store != nil {
		return s.Store.sqlDB
	}
	return nil
}

func (s AuthService) now(ctx context.Context) int64 {
	if s.NowMillis != nil {
		return s.NowMillis(ctx)
	}
	return 0
}

func (s AuthService) randomID(prefix string) (string, error) {
	if s.RandomID != nil {
		return s.RandomID(prefix)
	}
	return prefix + "_directory_user", nil
}

func mapLDAPCredentialError(err error) error {
	switch {
	case errors.Is(err, ErrLDAPUserNotFound), errors.Is(err, ErrLDAPMultipleUsers), errors.Is(err, ErrInvalidCredentials):
		return ErrInvalidCredentials
	default:
		return fmt.Errorf("%w: %v", ErrDirectoryUnavailable, err)
	}
}

func normalizeUserEntry(entry UserEntry, fallbackUsername string) UserEntry {
	entry.Username = strings.TrimSpace(entry.Username)
	if entry.Username == "" {
		entry.Username = strings.TrimSpace(fallbackUsername)
	}
	entry.DN = strings.TrimSpace(entry.DN)
	entry.ExternalID = strings.TrimSpace(entry.ExternalID)
	if entry.ExternalID == "" {
		entry.ExternalID = entry.DN
	}
	entry.DisplayName = strings.TrimSpace(entry.DisplayName)
	if entry.DisplayName == "" {
		entry.DisplayName = entry.Username
	}
	entry.Email = strings.TrimSpace(entry.Email)
	return entry
}

func directoryMappingMatches(mapping RoleMapping, groups []GroupEntry) bool {
	for _, group := range groups {
		switch mapping.GroupMatchType {
		case "dn":
			if strings.EqualFold(strings.TrimSpace(group.DN), mapping.GroupValue) {
				return true
			}
		case "name":
			if strings.EqualFold(strings.TrimSpace(group.Name), mapping.GroupValue) {
				return true
			}
		}
	}
	return false
}

func nullableString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func nullableInt64(value int64) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: true}
}
