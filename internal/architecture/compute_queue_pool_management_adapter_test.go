package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQueuesDoNotOwnQueueMutations(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_queues.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (a *app) createComputeQueue(",
		"func (a *app) updateComputeQueue(",
		"func (a *app) setComputeQueueStatus(",
		"func (a *app) deleteComputeQueue(",
		"func (a *app) validateComputeQueueRequest(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute queue mutation concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputePoolsDoNotOwnPoolMutations(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (a *app) createComputePool(",
		"func (a *app) updateComputePool(",
		"func (a *app) deleteComputePool(",
		"func validateComputePoolRequest(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool mutation concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
