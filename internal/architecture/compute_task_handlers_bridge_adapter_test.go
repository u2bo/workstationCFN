package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeTaskHandlersAdapterDoesNotOwnMergedTaskHelperBuckets(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_task_handlers_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) computeTaskHandlers(",
		"func (a *app) computeTasksOverview(",
		"func (a *app) validateComputeTask(",
		"func (a *app) listComputeTasks(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged compute task helper concern %q; split it into focused adapter files", path, forbidden)
		}
	}
}
