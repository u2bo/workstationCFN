package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQuotasReadAdapterDoesNotOwnStoreOrModelHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas_read_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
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
			t.Fatalf("%s still owns compute quota store/model helper %q; move it to dedicated adapters", path, forbidden)
		}
	}
}

func TestComputeQuotasReadAdapterDoesNotOwnReadEntryAssemblerOrBlockedTaskExpansion(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas_read_adapter.go")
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
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns quota read entry/assembler concern %q; move it to focused quota read adapters", path, forbidden)
		}
	}
}
