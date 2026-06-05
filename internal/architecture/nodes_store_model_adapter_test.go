package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServerStoreModelsAdapterDoesNotOwnNodeModelTransforms(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server_store_models_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func nodeRecordFromDB(",
		"func nodeRecordToDB(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node model transform helper %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}
