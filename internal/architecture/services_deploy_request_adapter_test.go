package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesDeployRequestAdapterDoesNotOwnPoolLookupOrHTTPMapping(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_request_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.GetComputePool(",
		`httpError{status: http.StatusBadRequest`,
		`httpError{status: http.StatusNotFound`,
		"errors.Is(err, sql.ErrNoRows)",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns deploy-request pool lookup or HTTP mapping concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}
