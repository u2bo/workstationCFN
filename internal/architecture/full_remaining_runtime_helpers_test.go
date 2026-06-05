package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnRemainingRuntimeHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func newKubectlCommand(",
		"func newKubectlCommandContext(",
		"func kubectlKubeconfigFallbackPath(",
		"func kubectlKubeconfigCandidates(",
		"func fileExists(",
		"func envWithValue(",
		"func (d kubectlDeployer) Deploy(",
		"func (d kubectlDeployer) Action(",
		"func (d kubectlDeployer) Logs(",
		"func (a *app) normalizeDeployRequest(",
		"func (a *app) dashboardIncidents(",
		"func (a *app) portInUse(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns remaining runtime concern %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
