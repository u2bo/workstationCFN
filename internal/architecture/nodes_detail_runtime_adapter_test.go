package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesDetailReadAdapterDoesNotOwnRuntimeOrMetricHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_detail_read_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) nodeDetail(",
		"func (a *app) deleteNode(",
		"func nodeFromListRow(",
		"func nodeFromComputePoolRecord(",
		"func (a *app) nodeAccelerators(",
		"func (a *app) nodeDiagnostics(",
		"func (a *app) latestNodeMetric(",
		"func nodeMetricMap(",
		"func nodeAcceleratorRecordMap(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node detail runtime/metric helper %q; move it to dedicated adapters or shared mappers", path, forbidden)
		}
	}
}

func TestNodesDetailRuntimeAdapterDoesNotOwnDeleteWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_detail_runtime_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servernodes.GetNode(",
		"servernodes.IsControlPlaneRole(",
		"servernodes.DeleteNodeData(",
		`code: "CONTROL_PLANE_PROTECTED"`,
		`code: "NODE_HAS_SERVICES"`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns delete workflow concern %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}
