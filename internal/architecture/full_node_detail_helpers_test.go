package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnNodeDetailHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) nodeDetail(",
		"func (a *app) deleteNode(",
		"func nodeFromListRow(",
		"func nodeFromComputePoolRecord(",
		"func (a *app) enrichNode(",
		"func schedulerStatusForNode(",
		"func nodeSchedulerReadyForWorkloads(",
		"func (a *app) nodeAccelerators(",
		"func (a *app) nodeDiagnostics(",
		"func (a *app) latestNodeMetric(",
		"func nodeMetricMap(",
		"func nodeAcceleratorRecordMap(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node detail concern %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
