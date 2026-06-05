package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnServiceRuntimeWrapperHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func deployResultMayStillBeProgressing(",
		"func runtimeSnapshotInProgress(",
		"func runtimeSnapshotFailed(",
		"func messageLooksTerminalImagePullFailure(",
		"func deploymentProgressMessage(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service runtime wrapper helper %q; call internal/server/services directly", path, forbidden)
		}
	}
}
