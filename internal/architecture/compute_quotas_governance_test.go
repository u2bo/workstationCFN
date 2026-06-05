package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQuotasDoNotOwnQuotaGovernanceChecks(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"type computeQuotaUsage =",
		"type computeQuotaCheckResult struct",
		"func (a *app) computeQuotaAvailabilityForTask(",
		"func computeQuotaPolicyCheck(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute quota governance concern %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
