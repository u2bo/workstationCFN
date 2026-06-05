package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServerDoesNotOwnRoutesAdapterMethod(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "func (a *app) routes(") {
		t.Fatalf("%s still owns routes adapter method; move the thin routing bridge out of server.go", path)
	}
}
