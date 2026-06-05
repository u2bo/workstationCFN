package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeWorkerDoesNotOwnTaskMutationOrPersistenceHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_worker.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) retryComputeTask(",
		"func (a *app) cancelComputeTask(",
		"func (a *app) insertComputeTaskEvent(",
		"func (a *app) insertComputeTaskLog(",
		"func (a *app) updateComputeTaskState(",
		"func (a *app) completeComputeTaskRun(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute task mutation or persistence helper %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
