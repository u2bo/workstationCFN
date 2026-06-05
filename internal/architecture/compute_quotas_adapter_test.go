package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQuotasAdapterDoesNotOwnQuotaRequestModel(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"type computeQuotaRequest struct {",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute quota request model %q; move it to a focused model file", path, forbidden)
		}
	}
}
