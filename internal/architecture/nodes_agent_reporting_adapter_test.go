package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesAgentReportingAdapterDoesNotOwnAgentReportEntryPoints(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_agent_reporting_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) recordAgentHeartbeat(",
		"func (a *app) recordAgentMetrics(",
		"func (a *app) recordAgentAccelerators(",
		"func (a *app) recordAgentDiagnostics(",
		"func (a *app) agentAuthorizedToken(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns agent reporting entrypoint %q; split it into focused adapter files", path, forbidden)
		}
	}
}
