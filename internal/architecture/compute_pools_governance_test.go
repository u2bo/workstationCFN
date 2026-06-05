package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComputePoolsDoNotOwnMembershipOrGovernanceAdapters(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (a *app) replaceComputePoolNodes(",
		"func (a *app) addNodeToComputePool(",
		"func (a *app) removeNodeFromComputePool(",
		"func (a *app) validateComputePoolNodeMove(",
		"func (a *app) nodeHasActiveComputeReservation(",
		"func (a *app) countActiveComputeTasksByPool(",
		"func (a *app) computePoolGovernanceAvailability(",
		"func (a *app) ensureNodeInDefaultComputePool(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool membership/governance adapter %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
