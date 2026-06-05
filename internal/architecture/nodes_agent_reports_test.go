package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCmdDoesNotOwnAgentLifecycleHTTPHandlers(t *testing.T) {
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
			"func (a *app) handleAgentInstallReports(",
			"func (a *app) handleAgentRegister(",
			"func (a *app) handleAgentHeartbeat(",
			"func (a *app) handleAgentMetrics(",
			"func (a *app) handleAgentAccelerators(",
			"func (a *app) handleAgentDiagnostics(",
			`"/api/agent/v1/install-reports", a.handleAgentInstallReports`,
			`"/api/agent/v1/register", a.handleAgentRegister`,
			`"/api/agent/v1/heartbeat", a.handleAgentHeartbeat`,
			`"/api/agent/v1/metrics", a.handleAgentMetrics`,
			`"/api/agent/v1/accelerators", a.handleAgentAccelerators`,
			`"/api/agent/v1/diagnostics", a.handleAgentDiagnostics`,
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns agent lifecycle HTTP handler concern %q; move it to internal/server/nodes", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
