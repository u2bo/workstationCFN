package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestResourceTopologyAdapterDoesNotOwnLoaderOrObjectMappingHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "resource_topology_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) loadResourceTopologyData(",
		"func topologyTimePtr(",
		"func objectMaps[",
		"func objectMap(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns resource topology loader/object mapping helper %q; move it to internal/server/topology", path, forbidden)
		}
	}
}
