package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQuotasModelAdapterDoesNotOwnQuotaModelTransforms(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas_model_adapter.go")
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
			t.Fatalf("%s still owns quota model transform helper %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
