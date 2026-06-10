package main

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestDirectoryRoutesAreRegistered(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	res := request(t, handler, "/api/v1/auth/login-options", http.MethodGet, "", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected public login options route, got %d body=%s", res.Code, res.Body.String())
	}

	noToken := request(t, handler, "/api/v1/directory/settings", http.MethodGet, "", nil)
	if noToken.Code != http.StatusUnauthorized {
		t.Fatalf("expected settings to require auth, got %d body=%s", noToken.Code, noToken.Body.String())
	}

	adminToken := bootstrapAdmin(t, handler)
	authenticated := request(t, handler, "/api/v1/directory/settings", http.MethodGet, adminToken, nil)
	if authenticated.Code != http.StatusOK {
		t.Fatalf("expected admin to read settings, got %d body=%s", authenticated.Code, authenticated.Body.String())
	}
}
