package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesDeployDependencyProbeAdapterDoesNotOwnDependencyRules(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_dependency_probe_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"strings.HasPrefix(",
		"serverservices.ReachableURL(",
		"a.serviceDetail(",
		"a.servicesForTemplate(",
		`svc.TemplateType == "ollama"`,
		`svc.Status == "running"`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns dependency probe rule %q; move it to internal/server/services", path, forbidden)
		}
	}
}
