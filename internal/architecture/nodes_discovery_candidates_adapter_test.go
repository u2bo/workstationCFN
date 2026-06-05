package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesDiscoveryCandidatesAdapterDoesNotOwnRecordAndInviteBridgesTogether(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_discovery_candidates_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) upsertDiscoveryCandidateRecord(",
		"func (a *app) getDiscoveryCandidateRecord(",
		"func (a *app) listDiscoveryCandidateRecords(",
		"func (a *app) issueDiscoveryCandidateJoinToken(",
		"func timeNowMillis() int64",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged discovery candidate record/invite bridge %q; split it by responsibility", path, forbidden)
		}
	}
}
