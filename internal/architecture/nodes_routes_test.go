package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCmdDoesNotOwnNodeRouteHTTPHandler(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleNodeDetailOrLabels(",
			`"/api/v1/nodes/", a.withNodesAccess(a.handleNodeDetailOrLabels)`,
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns node route HTTP handler concern %q; move it to internal/server/nodes", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
