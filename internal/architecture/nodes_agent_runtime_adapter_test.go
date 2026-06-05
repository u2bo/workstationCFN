package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesAgentAdapterDoesNotOwnRuntimeLifecycleHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_agent_install_registration_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) uploadAgentInstallReport(",
		"func (a *app) registerAgent(",
		"func (a *app) recordAgentHeartbeat(",
		"func (a *app) recordAgentMetrics(",
		"func (a *app) recordAgentAccelerators(",
		"func (a *app) recordAgentDiagnostics(",
		"func (a *app) agentAuthorizedToken(",
		"func (a *app) validateRegistrationToken(",
		"func (a *app) resolveRegistrationTokenID(",
		"func (a *app) discoveryCandidateIDForJoinToken(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns agent runtime lifecycle helper %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
