package architecture

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesJoinDiscoveryBridgeAdapterDoesNotOwnJoinOrDiscoveryBridges(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "nodes_join_discovery_bridge_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return
		}
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (a *app) issueNodeJoinToken(",
		"func (a *app) resolveNodeK3sJoinConfig(",
		"func (a *app) scanDiscoverySubnet(",
		"func (a *app) createDiscoveryScanJobRecord(",
		"func (a *app) finishDiscoveryScanJobRecord(",
		"func (a *app) getDiscoveryScanJobRecord(",
		"func (a *app) cancelDiscoveryScanJobRecord(",
		"func (a *app) listDiscoveryScanJobRecords(",
		"func (a *app) upsertDiscoveryCandidateRecord(",
		"func (a *app) getDiscoveryCandidateRecord(",
		"func (a *app) listDiscoveryCandidateRecords(",
		"func (a *app) issueDiscoveryCandidateJoinToken(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns join/discovery bridge %q; split it into focused adapters", path, forbidden)
		}
	}
}
