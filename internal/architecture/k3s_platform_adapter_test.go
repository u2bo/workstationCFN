package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestK3sPlatformAdapterDoesNotOwnK3sOrPlatformHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "k3s_platform_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) k3sStatus(",
		"func defaultK3sChecker(",
		"func runKubectlCombinedOutputWithTimeout(",
		"func combinedCommandOutput(",
		"func kubectlStatusTimeout(",
		"func defaultRuntimeCollector(",
		"func parseKubectlPodJSON(",
		"func mergeTopMetrics(",
		"func (a *app) k3sJoinInfo(",
		"func publicK3sServerURL(",
		"func deriveK3sServerURL(",
		"func endpointHost(",
		"func isLoopbackHost(",
		"func joinCommand(",
		"func shellQuote(",
		"func powerShellQuote(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns k3s/platform helper concern %q; split it into focused adapter files", path, forbidden)
		}
	}
}
