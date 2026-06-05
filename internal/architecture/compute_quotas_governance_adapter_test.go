package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQuotasGovernanceAdapterDoesNotOwnQuotaAvailabilityFlow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas_governance_adapter.go")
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
			t.Fatalf("%s still owns quota governance concern %q; split it into focused adapter files", path, forbidden)
		}
	}
}
