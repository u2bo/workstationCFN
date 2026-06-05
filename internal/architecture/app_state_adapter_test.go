package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppStateDoesNotOwnStoreQueryInitializationHelper(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "app_state.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func newAppStoreState(",
		"dbq.New(runtime.DB)",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns store query initialization concern %q; move it to internal/server/app runtime bootstrap", path, forbidden)
		}
	}
}
