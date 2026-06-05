package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenericValueAdapterDoesNotOwnValueConversionLogic(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "generic_value_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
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
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns generic value helper logic %q; move it to internal/server/shared", path, forbidden)
		}
	}
}
