package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputePoolGovernanceAdapterDoesNotOwnGovernanceStoreWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pool_governance_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.ComputePoolDeleteReferences(",
		"servercompute.CountActiveTasksForPool(",
		"servercompute.GetComputePool(",
		"servercompute.GetComputeNode(",
		"servercompute.GetComputePoolForNode(",
		"servercompute.UpsertComputePoolNode(",
		"servernodes.IsControlPlaneRole(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool governance store workflow concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
