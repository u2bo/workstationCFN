package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQuotasValidationAdapterDoesNotOwnQuotaValidationFlow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas_validation_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) validateComputeQuotaRequest(",
		"func computeQuotaRequestToDomain(",
		"func computeQuotaRequestFromDomain(",
		"func computeRequestValidationHTTPError(",
		"func mergeComputeQuotaRequest(",
		"func computeQuotaHTTPError(",
		"func computeQuotaPolicyStoreRecord(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns quota validation concern %q; split it into focused adapter files", path, forbidden)
		}
	}
}
