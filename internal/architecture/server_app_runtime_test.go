package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnSSEOrHealthLoopHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) handleSSE(",
		"func (a *app) startHealthLoop(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns SSE or health-loop helper %q; move it to internal/server/app", path, forbidden)
		}
	}
}
