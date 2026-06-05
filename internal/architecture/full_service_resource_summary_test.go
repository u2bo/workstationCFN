package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnServiceResourceSummaryWrapper(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "func (a *app) serviceResourceSummary(") {
		t.Fatalf("%s still owns service resource summary wrapper; move it to a dedicated service adapter/module", path)
	}
}
