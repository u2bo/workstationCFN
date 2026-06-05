package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIAMUserHandlersDoesNotOwnHelperAndGuardBucket(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "server", "iam", "user_handlers.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (h UserHandlers) managedUserPayloadByID(",
		"func (h UserHandlers) ensureLastAdminSafe(",
		"func (h UserHandlers) now(",
		"func (h UserHandlers) randomID(",
		"func (h UserHandlers) passwordHashValue(",
		"func ensureSystemUserMutable(",
		"func valueOrEmpty(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns IAM helper/guard concern %q; move it to a focused IAM helper module", path, forbidden)
		}
	}
}
