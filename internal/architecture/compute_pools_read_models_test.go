package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComputePoolsDoNotOwnReadModelAssemblers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (a *app) computePoolDetail(",
		"func (a *app) computePoolActiveReservations(",
		"func (a *app) computePoolRecentTasks(",
		"func (a *app) computePoolNodes(",
		"func nodeFromComputePoolNodeStoreRow(",
		"func nodeFromComputePoolNodeRow(",
		"func (a *app) computePoolResourceSummary(",
		"func computeTaskReservationFromStore(",
		"func computeTaskRecordFromStore(",
		"func computePoolTimePtr(",
		"func computePoolNullIntPtr(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool read-model assembler %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
