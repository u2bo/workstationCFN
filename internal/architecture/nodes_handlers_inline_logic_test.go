package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesHandlersAdapterDoesNotOwnInlineJoinOrDiscoveryLogic(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_handlers_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		`randomToken("join")`,
		"CreateAgentRegistrationToken(",
		"validateRegistrationToken(",
		"CreateDiscoveryScanJob(",
		"FinishDiscoveryScanJob(",
		"CancelDiscoveryScanJob(",
		"ListDiscoveryScanJobs(",
		"UpsertDiscoveryCandidate(",
		"MarkDiscoveryCandidateInvited(",
		"discoveryCandidateByID(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns inline node join/discovery bridge logic %q; move it to dedicated adapter helpers", path, forbidden)
		}
	}
}
