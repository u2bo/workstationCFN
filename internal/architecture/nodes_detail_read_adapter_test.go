package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesDetailAdapterStaysAtDetailBridgeLayer(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_detail_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		t.Fatalf("%s is missing; node detail bridge should stay consolidated at module level", path)
	}
	for _, forbidden := range []string{
		"func nodeFromListRow(",
		"func nodeFromComputePoolRecord(",
		"func nodeMetricMap(",
		"func nodeAcceleratorRecordMap(",
		"servernodes.IsControlPlaneRole(",
		"servernodes.DeleteNodeData(",
		`code: "CONTROL_PLANE_PROTECTED"`,
		`code: "NODE_HAS_SERVICES"`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s owns node detail business concern %q; keep response and delete workflow rules in internal/server/nodes", path, forbidden)
		}
	}
}
