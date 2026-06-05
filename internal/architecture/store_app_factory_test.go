package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreDoesNotOwnAppFactoryConcerns(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "store.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"type appConfig struct {",
		"func newApp(config appConfig) (*app, error) {",
		"serverapp.OpenBootstrappedRuntime(",
		"serverapp.ResolveAuthRuntime(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns app factory concern %q; move app construction into a dedicated factory file", path, forbidden)
		}
	}
}
