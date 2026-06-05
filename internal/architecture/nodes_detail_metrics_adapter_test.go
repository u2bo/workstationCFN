package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesDetailMetricsAdapterDoesNotOwnNodeResponseHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_detail_metrics_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func nodeMetricMap(",
		"func nodeAcceleratorRecordMap(",
		`"checked_at": iso(`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node metric/accelerator/diagnostic response helper %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}
