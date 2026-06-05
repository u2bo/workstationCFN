package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQuotasDoNotOwnManagementLifecycleHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) createComputeQuota(",
		"func (a *app) updateComputeQuota(",
		"func (a *app) deleteComputeQuota(",
		"func (a *app) validateComputeQuotaRequest(",
		"func computeQuotaRequestToDomain(",
		"func computeQuotaRequestFromDomain(",
		"func computeRequestValidationHTTPError(",
		"func (a *app) ensureComputeQuotaNoConflict(",
		"func mergeComputeQuotaRequest(",
		"func computeQuotaHTTPError(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute quota management helper %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
