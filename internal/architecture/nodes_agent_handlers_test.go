package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCmdDoesNotOwnAgentK3sJoinConfigHTTPHandler(t *testing.T) {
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
			"func (a *app) handleAgentK3sJoinConfig(",
			`"/api/agent/v1/k3s-join-config", a.handleAgentK3sJoinConfig`,
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns agent k3s join config HTTP handler concern %q; move it to internal/server/nodes", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
