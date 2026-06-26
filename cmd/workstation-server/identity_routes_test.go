package main

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestIdentityProviderRoutesAreRegistered(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	noToken := request(t, handler, "/api/v1/identity-providers", http.MethodGet, "", nil)
	if noToken.Code != http.StatusUnauthorized {
		t.Fatalf("expected identity providers to require auth, got %d body=%s", noToken.Code, noToken.Body.String())
	}

	adminToken := bootstrapAdmin(t, handler)
	authenticated := request(t, handler, "/api/v1/identity-providers", http.MethodGet, adminToken, nil)
	if authenticated.Code != http.StatusOK {
		t.Fatalf("expected admin to list identity providers, got %d body=%s", authenticated.Code, authenticated.Body.String())
	}

	public := request(t, handler, "/api/v1/auth/idp/missing/authorize-url", http.MethodGet, "", nil)
	if public.Code == http.StatusOK || public.Code == http.StatusUnauthorized {
		t.Fatalf("expected public identity authorize route to be registered and reject provider, got %d body=%s", public.Code, public.Body.String())
	}
}
