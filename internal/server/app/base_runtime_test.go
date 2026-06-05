package app

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	serveriam "workstation-cfn/internal/server/iam"
	serverservices "workstation-cfn/internal/server/services"
)

func TestOpenBaseRuntimeBuildsBootstrappedAndAuthRuntime(t *testing.T) {
	base, err := OpenBaseRuntime(BaseRuntimeConfig{
		DBPath:               filepath.Join(t.TempDir(), "workstation.db"),
		PublicDir:            "frontend/custom",
		DryRun:               true,
		SeedBuiltinRoles:     func(db *sql.DB) error { return serveriam.SeedBuiltinRoles(db, serveriam.BuiltinRoles()) },
		SeedServiceTemplates: serverservices.SeedServiceTemplates,
		Auth: AuthRuntimeConfig{
			JWTSecret:      "secret-1",
			JWTIssuer:      "issuer-1",
			AccessTokenTTL: 30 * time.Minute,
		},
	})
	if err != nil {
		t.Fatalf("open base runtime: %v", err)
	}
	t.Cleanup(func() { _ = base.Bootstrapped.DB.Close() })

	if base.Bootstrapped.PublicDir != "frontend/custom" {
		t.Fatalf("public dir=%q", base.Bootstrapped.PublicDir)
	}
	if base.Auth.JWTSecret != "secret-1" || base.Auth.JWTIssuer != "issuer-1" {
		t.Fatalf("unexpected auth runtime: %+v", base.Auth)
	}
	if base.Auth.AccessTokenTTL != 30*time.Minute {
		t.Fatalf("access token ttl=%v", base.Auth.AccessTokenTTL)
	}
}
