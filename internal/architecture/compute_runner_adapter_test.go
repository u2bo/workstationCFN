package architecture

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyComputeRunnerBridgeFileRemoved(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_runner.go")
	if _, err := os.Stat(path); err == nil {
		t.Fatalf("%s should be removed once compute runtime callers reference internal/server/compute directly", path)
	} else if !os.IsNotExist(err) {
		t.Fatalf("stat %s: %v", path, err)
	}
}
