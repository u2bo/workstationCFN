package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServerStoreModelsAdapterDoesNotOwnRemainingGenericHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server_store_models_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func isoMillisPtrValue(",
		"func sqlNullIntPtrValue(",
		"func nullableInt64Ptr(",
		"func nodeStatuses(",
		"func nullString(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns generic helper %q; move it to internal/server/shared or eliminate the bridge", path, forbidden)
		}
	}
}
