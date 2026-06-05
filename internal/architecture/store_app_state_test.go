package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreDoesNotOwnAppStructOrExpandedRuntimeState(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "store.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"type app struct {",
		"sqlDB              *sql.DB",
		"queries            *dbq.Queries",
		"publicDir          string",
		"deployer           deployer",
		"dryRun             bool",
		"k3sChecker         func() k3sCheckResult",
		"runtimeCollector   func(apiService) (runtimeSnapshot, bool)",
		"discoveryScanner   func(discoveryScanRequest) ([]discoveryCandidate, error)",
		"computeRunner    servercompute.JobRunner",
		"computeScheduler   *computeSchedulerConfig",
		"deployAsync        bool",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns app state concern %q; move app state into dedicated state files", path, forbidden)
		}
	}
}
