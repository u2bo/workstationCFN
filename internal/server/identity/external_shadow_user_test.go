package identity

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestStoreUpsertsExternalShadowUserForOIDCAndSAML(t *testing.T) {
	ctx := context.Background()
	sqlDB := newIdentityHandlerFullDB(t)
	store := NewStore(sqlDB, NewAESGCMSecretCodec("identity-secret"), func(context.Context) int64 { return 1_000 })
	randomIDs := sequentialIDs("usr_oidc", "usr_saml")

	oidcID, err := store.UpsertExternalShadowUser(ctx, ExternalShadowUser{
		ProviderID:      "idp_oidc",
		ProviderType:    ProviderTypeOIDC,
		ExternalSubject: "oidc-sub",
		Username:        "alice",
		DisplayName:     "Alice",
		Email:           "alice@example.com",
		RoleID:          "role_viewer",
		RoleCode:        "viewer",
	}, randomIDs)
	if err != nil {
		t.Fatalf("upsert oidc user: %v", err)
	}
	samlID, err := store.UpsertExternalShadowUser(ctx, ExternalShadowUser{
		ProviderID:      "idp_saml",
		ProviderType:    ProviderTypeSAML,
		ExternalSubject: "saml-sub",
		Username:        "bob",
		DisplayName:     "Bob",
		Email:           "bob@example.com",
		RoleID:          "role_viewer",
		RoleCode:        "viewer",
	}, randomIDs)
	if err != nil {
		t.Fatalf("upsert saml user: %v", err)
	}
	if source := queryUserSource(t, sqlDB, oidcID); source != "oidc:idp_oidc" {
		t.Fatalf("oidc source=%q", source)
	}
	if source := queryUserSource(t, sqlDB, samlID); source != "saml:idp_saml" {
		t.Fatalf("saml source=%q", source)
	}
}

func TestStoreExternalShadowUserDoesNotOverwriteLocalAdmin(t *testing.T) {
	ctx := context.Background()
	sqlDB := newIdentityHandlerFullDB(t)
	store := NewStore(sqlDB, NewAESGCMSecretCodec("identity-secret"), func(context.Context) int64 { return 1_000 })
	if err := seedLocalIdentityUsername(t, sqlDB, "usr_admin_local", "admin"); err != nil {
		t.Fatalf("seed local admin: %v", err)
	}

	userID, err := store.UpsertExternalShadowUser(ctx, ExternalShadowUser{
		ProviderID:      "idp_saml",
		ProviderType:    ProviderTypeSAML,
		ExternalSubject: "saml-admin",
		Username:        "admin",
		DisplayName:     "External Admin",
		Email:           "admin@example.com",
		RoleID:          "role_viewer",
		RoleCode:        "viewer",
	}, func(prefix string) (string, error) { return "usr_saml_admin", nil })
	if err != nil {
		t.Fatalf("upsert saml admin collision: %v", err)
	}
	if username := queryUsername(t, sqlDB, userID); username != "admin@idp_saml" {
		t.Fatalf("username=%q", username)
	}
}

func TestStoreExternalShadowUserRejectsDisabledShadowUser(t *testing.T) {
	ctx := context.Background()
	sqlDB := newIdentityHandlerFullDB(t)
	store := NewStore(sqlDB, NewAESGCMSecretCodec("identity-secret"), func(context.Context) int64 { return 1_000 })
	user := ExternalShadowUser{
		ProviderID:      "idp_saml",
		ProviderType:    ProviderTypeSAML,
		ExternalSubject: "saml-sub",
		Username:        "alice",
		DisplayName:     "Alice",
		Email:           "alice@example.com",
		RoleID:          "role_viewer",
		RoleCode:        "viewer",
	}
	if _, err := store.UpsertExternalShadowUser(ctx, user, func(prefix string) (string, error) { return "usr_saml", nil }); err != nil {
		t.Fatalf("initial upsert: %v", err)
	}
	if _, err := sqlDB.Exec(`UPDATE users SET status = 'disabled' WHERE id = ?`, "usr_saml"); err != nil {
		t.Fatalf("disable shadow user: %v", err)
	}
	if _, err := store.UpsertExternalShadowUser(ctx, user, func(prefix string) (string, error) { return "usr_unused", nil }); !errors.Is(err, ErrShadowUserLocked) {
		t.Fatalf("err=%v, want ErrShadowUserLocked", err)
	}
}

func sequentialIDs(values ...string) func(string) (string, error) {
	index := 0
	return func(string) (string, error) {
		if index >= len(values) {
			return values[len(values)-1], nil
		}
		value := values[index]
		index++
		return value, nil
	}
}

func queryUserSource(t *testing.T, sqlDB *sql.DB, userID string) string {
	t.Helper()
	var source string
	if err := sqlDB.QueryRow(`SELECT source FROM users WHERE id = ?`, userID).Scan(&source); err != nil {
		t.Fatalf("query source for %s: %v", userID, err)
	}
	return source
}

func queryUsername(t *testing.T, sqlDB *sql.DB, userID string) string {
	t.Helper()
	var username string
	if err := sqlDB.QueryRow(`SELECT username FROM users WHERE id = ?`, userID).Scan(&username); err != nil {
		t.Fatalf("query username for %s: %v", userID, err)
	}
	return username
}

func seedLocalIdentityUsername(t *testing.T, sqlDB *sql.DB, userID, username string) error {
	t.Helper()
	_, err := sqlDB.Exec(`
INSERT INTO users (
  id, username, password_hash, role, display_name, description, role_id,
  is_system, status, token_version, created_at, updated_at, source
) VALUES (?, ?, 'local-password', 'admin', ?, '', 'role_admin', 0, 'active', 1, 1, 1, 'local')`,
		userID,
		username,
		username,
	)
	return err
}
