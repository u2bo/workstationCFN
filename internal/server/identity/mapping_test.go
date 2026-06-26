package identity

import (
	"context"
	"errors"
	"testing"
)

func TestResolveRoleUsesGroupMappingsByPriority(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{ID: "idp_1", Name: "Team AI", Type: ProviderTypeOIDC, LoginLabel: "Team AI", OIDC: minimalOIDCConfig()}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	mappings := []RoleMapping{
		{ID: "map_operator", ProviderID: "idp_1", MappingType: "group", SourceKey: "groups", MatchType: "equals", MatchValue: "gpu-ops", RoleID: "role_operator", Priority: 20, Enabled: true},
		{ID: "map_admin", ProviderID: "idp_1", MappingType: "group", SourceKey: "groups", MatchType: "contains", MatchValue: "team-ai-admin", RoleID: "role_admin", Priority: 10, Enabled: true},
	}
	for _, mapping := range mappings {
		if err := store.CreateMapping(ctx, mapping); err != nil {
			t.Fatalf("create mapping %s: %v", mapping.ID, err)
		}
	}

	role, err := ResolveRole(ctx, store, "idp_1", ExternalIdentityClaims{
		Subject:  "sub-1",
		Username: "zhangsan",
		Groups:   []string{"team-ai-admins", "gpu-ops"},
	}, "role_viewer")
	if err != nil {
		t.Fatalf("resolve role: %v", err)
	}
	if role.ID != "role_admin" || role.Code != "admin" || role.MappingID != "map_admin" {
		t.Fatalf("role=%+v, want admin from map_admin", role)
	}
}

func TestResolveRoleFallsBackToDefaultRole(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{ID: "idp_1", Name: "Team AI", Type: ProviderTypeOIDC, LoginLabel: "Team AI", OIDC: minimalOIDCConfig()}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	role, err := ResolveRole(ctx, store, "idp_1", ExternalIdentityClaims{Subject: "sub-1"}, "role_viewer")
	if err != nil {
		t.Fatalf("resolve default role: %v", err)
	}
	if role.ID != "role_viewer" || role.MappingID != "" {
		t.Fatalf("role=%+v, want default viewer", role)
	}
}

func TestResolveRoleRejectsMissingOrDisabledRole(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{ID: "idp_1", Name: "Team AI", Type: ProviderTypeOIDC, LoginLabel: "Team AI", OIDC: minimalOIDCConfig()}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	if _, err := ResolveRole(ctx, store, "idp_1", ExternalIdentityClaims{Subject: "sub-1"}, ""); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("missing default role error=%v, want ErrAccessDenied", err)
	}
	if _, err := ResolveRole(ctx, store, "idp_1", ExternalIdentityClaims{Subject: "sub-1"}, "role_disabled"); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("disabled default role error=%v, want ErrAccessDenied", err)
	}
}
