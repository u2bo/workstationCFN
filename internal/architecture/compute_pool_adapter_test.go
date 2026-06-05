package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputePoolAdapterDoesNotOwnMembershipMutationBridge(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pool_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func(ctx context.Context, poolID string, nodeIDs []string) (map[string]any, error) {\r\n\t\t\titem, err := a.replaceComputePoolNodes(",
		"if err := a.addNodeToComputePool(ctx, poolID, nodeID); err != nil {",
		"if err := a.removeNodeFromComputePool(ctx, poolID, nodeID); err != nil {",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool membership mutation bridge concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputePoolMembershipAdapterDoesNotOwnMembershipWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pool_membership_adapter.go")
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
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool membership workflow concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
