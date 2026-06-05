package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQuotasDoNotOwnReadModelAssemblers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) listComputeQuotas(",
		"func (a *app) computeQuotaDetail(",
		"func (a *app) computeQuotaFromRow(",
		"func (a *app) computeQuotaUsageForPolicy(",
		"func (a *app) computeQuotaBlockedTasks(",
		"func computeQuotaPolicyRecordFromStore(",
		"func computeQuotaLimits(",
		"func computeQuotaPolicyFromRow(",
		"func computeQuotaRequestFromPolicyRow(",
		"func computeQuotaUsageMap(",
		"func computeQuotaRemainingMap(",
		"func computeQuotaRemaining(",
		"func computeQuotaScopeIDs(",
		"func sqlNullIntPtr(",
		"func intPtrFromNull(",
		"func nullableInt(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute quota read-model assembler %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
