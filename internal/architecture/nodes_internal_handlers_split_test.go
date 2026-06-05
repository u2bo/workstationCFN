package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNodesHandlersDoesNotOwnMergedJoinInstallAndDiscoveryHandlers(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "server", "nodes", "handlers.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (h Handlers) HandleJoinToken(",
		"func (h Handlers) HandleJoinRecords(",
		"func (h Handlers) HandleAgentK3sJoinConfig(",
		"func (h Handlers) HandleNodeInstallReports(",
		"func (h Handlers) HandleCandidateInstallReports(",
		"func (h Handlers) HandleDiscoveryScan(",
		"func (h Handlers) HandleDiscoveryJobs(",
		"func (h Handlers) HandleDiscoveryJobRoute(",
		"func (h Handlers) HandleDiscoveryCandidates(",
		"func (h Handlers) HandleDiscoveryCandidateRoute(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged node join/install/discovery concern %q; move it to focused node handler modules", path, forbidden)
		}
	}
}
