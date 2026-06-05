package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKubectlDeployerAdapterDoesNotOwnExecutorConstruction(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "kubectl_deployer_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func newKubectlExecutor(",
		"serverplatform.KubectlExecutor{",
		"newKubectlExecutor(d).Deploy(",
		"newKubectlExecutor(d).Action(",
		"newKubectlExecutor(d).Logs(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns kubectl executor construction/runtime concern %q; move it to internal/server/platform", path, forbidden)
		}
	}
}
