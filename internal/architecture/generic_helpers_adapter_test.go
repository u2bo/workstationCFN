package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGenericHelpersAdapterDoesNotOwnMergedHelperBuckets(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "generic_helpers_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func contextBackground(",
		"func mustID(",
		"func iso(",
		"func isoPtr(",
		"func isoMillisPtr(",
		"func nullInt(",
		"func nullFloat(",
		"func mapScan(",
		"type scannerFunc ",
		"func (fn scannerFunc) Scan(",
		"func percentAny(",
		"func avgFloatFromMaps(",
		"func round1(",
		"func int64PtrValue(",
		"func float64PtrValue(",
		"func firstFloat(",
		"func toFloat(",
		"func intValue(",
		"func numberValue(",
		"func stringValue(",
		"func stringDefault(",
		"func firstNonNil(",
		"func firstNonEmpty(",
		"func serviceContainerPort(",
		"func serviceHostPort(",
		"func mergeMaps(",
		"func mapValue(",
		"func checkMap(",
		"func imageVersion(",
		"func safeName(",
		"func renderManifest(",
		"func sortedMapKeys(",
		"func yamlScalar(",
		"func needsGPU(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged generic helper concern %q; split it into focused adapter files", path, forbidden)
		}
	}
}
