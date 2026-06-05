package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIAMRoleHandlersDoesNotOwnHelperBucket(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "server", "iam", "role_handlers.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (h RoleHandlers) managedRolePayloadByID(",
		"func (h RoleHandlers) replaceRolePermissions(",
		"func (h RoleHandlers) now(",
		"func (h RoleHandlers) randomID(",
		"func validatePermissionCodes(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns IAM role helper concern %q; move it to a focused IAM helper module", path, forbidden)
		}
	}
}
