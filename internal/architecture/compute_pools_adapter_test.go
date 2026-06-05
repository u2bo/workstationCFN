package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComputePoolsAdapterDoesNotOwnMergedListModelOrRequestHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"type computePoolRequest struct {",
		"func (a *app) listComputePools(",
		"func computePoolFromStoreRow(",
		"func computePoolFromRow(",
		"func computePoolRequestToDomain(",
		"func computePoolRequestFromDomain(",
		"func intPtrValue(",
		"func computePoolHealth(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged compute pool list/model concern %q; split it into focused files", path, forbidden)
		}
	}
}
