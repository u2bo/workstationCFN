package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreDoesNotOwnAuthRuntimeDefaultResolution(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "store.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		`jwtSecret := config.JWTSecret`,
		`jwtIssuer := config.JWTIssuer`,
		`accessTokenTTL := config.AccessTokenTTL`,
		`refreshTokenTTL := config.RefreshTokenTTL`,
		`sameSite := config.AuthCookieSameSite`,
		`"workstation-cfn-dev-secret"`,
		`15 * time.Minute`,
		`7 * 24 * time.Hour`,
		`http.SameSiteLaxMode`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns auth runtime default concern %q; move it to internal/server/app", path, forbidden)
		}
	}
}
