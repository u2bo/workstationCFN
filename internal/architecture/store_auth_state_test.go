package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreDoesNotOwnExpandedAuthStateFields(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "store.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"jwtSecret          []byte",
		"jwtIssuer          string",
		"accessTokenTTL     time.Duration",
		"refreshTokenTTL    time.Duration",
		"authCookieSecure   bool",
		"authCookieSameSite http.SameSite",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns expanded auth state field %q; collapse auth runtime state into a single field", path, forbidden)
		}
	}
}
