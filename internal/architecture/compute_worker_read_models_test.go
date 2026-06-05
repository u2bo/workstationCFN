package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeWorkerDoesNotOwnReadModelAssemblers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_worker.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) computeTaskEvents(",
		"func (a *app) computeTaskRuns(",
		"func (a *app) computeTaskLogs(",
		"func computeTaskRunRecordFromStore(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute worker read-model assembler %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
