package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppFactoryDoesNotOwnBaseRuntimeBootstrappingOrAuthResolution(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "app_factory.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"serverapp.OpenBootstrappedRuntime(",
		"serverapp.ResolveAuthRuntime(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns base runtime concern %q; move it to internal/server/app", path, forbidden)
		}
	}
}
