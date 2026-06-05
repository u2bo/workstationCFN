package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesPoolSelectionAdapterDoesNotOwnCandidateAssemblyOrFeasibility(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_pool_selection_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) serviceDeployNodeFeasibility(",
		"ServiceDeployPoolCandidate{",
		"BuildServiceDeployPoolCandidateResults(",
		"ServiceDeployNodeFeasibility(",
		"DeviceTypeRequired: serverservices.ServiceDeployDeviceType(params)",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns pool candidate assembly or feasibility concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}
