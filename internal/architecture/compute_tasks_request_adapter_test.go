package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeTasksAdapterDoesNotOwnMergedRequestModelsOrPreparationHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_tasks.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"type computeTaskRequest struct {",
		"type computeTaskRetryRequest struct {",
		"type computeTaskPriorityRequest struct {",
		"func (a *app) prepareComputeTaskRequest(",
		"func (a *app) normalizeComputeTaskRequest(",
		"func (a *app) computeQueueForRequest(",
		"func computeTaskRequestAPIError(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged compute task request concern %q; split it into focused files", path, forbidden)
		}
	}
}
