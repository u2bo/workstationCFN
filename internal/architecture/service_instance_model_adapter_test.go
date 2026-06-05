package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceInstanceModelAdapterDoesNotOwnServiceAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "service_instance_model_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (a *app) serviceFromStore(",
		"json.Unmarshal(",
		"NodeSummaryByID(",
		"GetComputePool(",
		"serviceResourceSummary(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service response assembly concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}
