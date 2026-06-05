package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputePoolsGovernanceAdapterDoesNotOwnMembershipAndGovernanceTogether(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools_governance_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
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
			t.Fatalf("%s still owns merged pool membership/governance concern %q; split it by responsibility", path, forbidden)
		}
	}
}
