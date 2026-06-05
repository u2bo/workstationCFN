package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenericRuntimeAdapterDoesNotOwnContextOrTimeHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "generic_runtime_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func contextBackground(",
		"func mustID(",
		"func iso(",
		"func isoPtr(",
		"func isoMillisPtr(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns runtime helper %q; move it to internal/server/shared", path, forbidden)
		}
	}
}
