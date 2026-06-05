package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnServiceDeployValidationHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) validateDeploy(",
		"func (a *app) validatePoolDeploy(",
		"func (a *app) selectServiceDeployNodeFromPool(",
		"func (a *app) serviceDeployNodeFeasibility(",
		"func (a *app) serviceDeployDeviceMatches(",
		"func (a *app) activeReservationCountForNode(",
		"func canReach(",
		"func serviceDeployDeviceType(",
		"func serviceDeployNodeSummary(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service deploy validation concern %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
