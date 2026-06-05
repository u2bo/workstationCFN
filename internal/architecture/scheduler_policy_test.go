package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCmdDoesNotOwnComputeSchedulerPolicyHTTPHandler(t *testing.T) {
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
			"func (a *app) handleComputeSchedulerPolicy(",
			`"/api/v1/compute-scheduler/policy", auth.WithAuth(a.handleComputeSchedulerPolicy)`,
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns compute scheduler policy HTTP handler concern %q; move it to internal/server/compute", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
