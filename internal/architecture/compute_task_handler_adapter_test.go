package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeAdapterDoesNotOwnTaskHandlerBridge(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (a *app) computeTaskHandlers(",
		"func (a *app) computeTasksOverview(",
		"func (a *app) validateComputeTask(",
		"func (a *app) listComputeTasks(",
		"func (a *app) computeSchedulerPolicyHandlers(",
		"func (a *app) computeQueueHandlers(",
		"func (a *app) computeReservationHandlers(",
		"func (a *app) computePoolHandlers(",
		"func (a *app) computeQuotaHandlers(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute task handler bridge concern %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
