package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputePoolsReadAdapterDoesNotOwnSummaryOrStoreHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools_read_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func nodeFromComputePoolNodeStoreRow(",
		"func nodeFromComputePoolNodeRow(",
		"func (a *app) computePoolResourceSummary(",
		"func computeTaskReservationFromStore(",
		"func computeTaskRecordFromStore(",
		"func computePoolTimePtr(",
		"func computePoolNullIntPtr(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool summary/store helper %q; move it to dedicated adapters", path, forbidden)
		}
	}
}

func TestComputePoolsSummaryAdapterDoesNotOwnSummaryAndTaskStoreConvertersTogether(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools_summary_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) computePoolResourceSummary(",
		"func computeTaskReservationFromStore(",
		"func computeTaskRecordFromStore(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns pool summary/task store concern %q; move it to focused adapters", path, forbidden)
		}
	}
}
