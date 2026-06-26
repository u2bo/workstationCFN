package identity

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestStoreCreatesUpdatesAndListsOIDCProviders(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)

	created, err := store.CreateProvider(ctx, Provider{
		ID:            "idp_team_ai",
		Name:          "Team AI",
		Type:          ProviderTypeOIDC,
		Enabled:       true,
		LoginLabel:    "使用 Team AI 登录",
		DefaultLogin:  true,
		DefaultRoleID: "role_viewer",
		OIDC: OIDCConfig{
			IssuerURL:     "https://team-ai.example.com",
			ClientID:      "workstation-cfn",
			UsernameClaim: "preferred_username",
			GroupsClaim:   "groups",
		},
		ClientSecret: "first-secret",
		UpdatedBy:    "admin",
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}
	if created.ClientSecret != "" || !created.ClientSecretSet {
		t.Fatalf("client secret should be hidden and marked set: %+v", created)
	}
	if created.OIDC.SubjectClaim != "sub" {
		t.Fatalf("subject claim default=%q, want sub", created.OIDC.SubjectClaim)
	}

	loaded, err := store.GetProvider(ctx, "idp_team_ai")
	if err != nil {
		t.Fatalf("get provider: %v", err)
	}
	if loaded.ClientSecret != "" || !loaded.ClientSecretSet {
		t.Fatalf("loaded provider should not expose secret: %+v", loaded)
	}
	if loaded.OIDC.IssuerURL != "https://team-ai.example.com" {
		t.Fatalf("issuer=%q", loaded.OIDC.IssuerURL)
	}

	loaded.Name = "Team AI SSO"
	loaded.ClientSecret = "rotated-secret"
	updated, err := store.UpdateProvider(ctx, loaded)
	if err != nil {
		t.Fatalf("update provider: %v", err)
	}
	if updated.Name != "Team AI SSO" || updated.ClientSecret != "" || !updated.ClientSecretSet {
		t.Fatalf("unexpected updated provider: %+v", updated)
	}

	list, err := store.ListProviders(ctx)
	if err != nil {
		t.Fatalf("list providers: %v", err)
	}
	if len(list) != 1 || list[0].ID != "idp_team_ai" {
		t.Fatalf("providers=%+v", list)
	}
}

func TestStoreKeepsOnlyOneDefaultLoginProvider(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)

	if _, err := store.CreateProvider(ctx, Provider{ID: "idp_1", Name: "One", Type: ProviderTypeOIDC, LoginLabel: "One", DefaultLogin: true, OIDC: minimalOIDCConfig()}); err != nil {
		t.Fatalf("create first: %v", err)
	}
	if _, err := store.CreateProvider(ctx, Provider{ID: "idp_2", Name: "Two", Type: ProviderTypeOIDC, LoginLabel: "Two", DefaultLogin: true, OIDC: minimalOIDCConfig()}); err != nil {
		t.Fatalf("create second: %v", err)
	}
	first, err := store.GetProvider(ctx, "idp_1")
	if err != nil {
		t.Fatalf("get first: %v", err)
	}
	second, err := store.GetProvider(ctx, "idp_2")
	if err != nil {
		t.Fatalf("get second: %v", err)
	}
	if first.DefaultLogin || !second.DefaultLogin {
		t.Fatalf("default login uniqueness failed first=%v second=%v", first.DefaultLogin, second.DefaultLogin)
	}
}

func TestStoreCreatesAndLoadsSAMLProvider(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	created, err := store.CreateProvider(ctx, Provider{
		ID:            "idp_saml_team_ai",
		Name:          "Team AI SAML",
		Type:          ProviderTypeSAML,
		Enabled:       true,
		LoginLabel:    "Team AI SAML 登录",
		DefaultRoleID: "role_viewer",
		SAML: SAMLConfig{
			IDPMetadataXML:         sampleSAMLMetadataXML(),
			UsernameAttribute:      "uid",
			GroupsAttribute:        "groups",
			RequireSignedAssertion: true,
		},
	})
	if err != nil {
		t.Fatalf("create saml provider: %v", err)
	}
	loaded, err := store.GetProvider(ctx, created.ID)
	if err != nil {
		t.Fatalf("load saml provider: %v", err)
	}
	if loaded.Type != ProviderTypeSAML || loaded.SAML.UsernameAttribute != "uid" || !loaded.SAML.RequireSignedAssertion {
		t.Fatalf("unexpected saml provider: %+v", loaded)
	}
	if loaded.SAML.GroupsAttribute != "groups" || loaded.SAML.NameIDFormat == "" || loaded.SAML.ClockSkewSeconds != 120 {
		t.Fatalf("unexpected normalized saml config: %+v", loaded.SAML)
	}
}

func TestStoreListsMappingsByPriority(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{ID: "idp_1", Name: "One", Type: ProviderTypeOIDC, LoginLabel: "One", OIDC: minimalOIDCConfig()}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	for _, mapping := range []RoleMapping{
		{ID: "map_late", ProviderID: "idp_1", MappingType: "group", SourceKey: "groups", MatchType: "equals", MatchValue: "ops", RoleID: "role_operator", Priority: 20, Enabled: true},
		{ID: "map_early", ProviderID: "idp_1", MappingType: "group", SourceKey: "groups", MatchType: "equals", MatchValue: "admins", RoleID: "role_admin", Priority: 10, Enabled: true},
	} {
		if err := store.CreateMapping(ctx, mapping); err != nil {
			t.Fatalf("create mapping %s: %v", mapping.ID, err)
		}
	}
	mappings, err := store.ListMappings(ctx, "idp_1")
	if err != nil {
		t.Fatalf("list mappings: %v", err)
	}
	if len(mappings) != 2 || mappings[0].ID != "map_early" || mappings[1].ID != "map_late" {
		t.Fatalf("mappings not ordered by priority: %+v", mappings)
	}
}

func minimalOIDCConfig() OIDCConfig {
	return OIDCConfig{IssuerURL: "https://issuer.example.com", ClientID: "workstation-cfn"}
}

func sampleSAMLMetadataXML() string {
	return `<EntityDescriptor entityID="https://idp.example.com/metadata" xmlns="urn:oasis:names:tc:SAML:2.0:metadata">
  <IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
    <KeyDescriptor use="signing">
      <KeyInfo xmlns="http://www.w3.org/2000/09/xmldsig#">
        <X509Data><X509Certificate>MIIB</X509Certificate></X509Data>
      </KeyInfo>
    </KeyDescriptor>
    <SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect" Location="https://idp.example.com/sso"/>
  </IDPSSODescriptor>
</EntityDescriptor>`
}

func newIdentityTestStore(t *testing.T) *Store {
	t.Helper()
	sqlDB := newIdentityTestDB(t)
	return NewStore(sqlDB, NewAESGCMSecretCodec("test-secret"), func(context.Context) int64 { return 1000 })
}

func newIdentityTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`
CREATE TABLE roles (
  id TEXT PRIMARY KEY,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'active'
);
INSERT INTO roles (id, code, name, status) VALUES
  ('role_admin', 'admin', '管理员', 'active'),
  ('role_operator', 'operator', '运维', 'active'),
  ('role_viewer', 'viewer', '只读', 'active'),
  ('role_disabled', 'disabled', '禁用', 'disabled');
CREATE TABLE users (
  id TEXT PRIMARY KEY,
  source TEXT NOT NULL DEFAULT 'local',
  external_id TEXT NOT NULL DEFAULT '',
  username TEXT NOT NULL DEFAULT ''
);
`); err != nil {
		t.Fatalf("create base schema: %v", err)
	}
	migrationPath := filepath.Join("..", "..", "..", "migrations", "0023_identity_providers.sql")
	migration, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if _, err := sqlDB.Exec(string(migration)); err != nil {
		t.Fatalf("apply migration: %v", err)
	}
	return sqlDB
}
