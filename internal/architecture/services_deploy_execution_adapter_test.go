package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesDeployExecutionAdapterDoesNotOwnDeploymentOrActionCompletion(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_execution_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"FinishServiceDeploymentSucceeded(",
		"FinishServiceDeploymentProgressing(",
		"FinishServiceDeploymentFailed(",
		"FinishServiceActionDelete(",
		"FinishServiceActionSuccess(",
		"FinishServiceActionFailed(",
		`if action == "delete"`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns deploy/action completion branch %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestServicesDeployExecutionAdapterDoesNotOwnCreateOrActionEntryPoints(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_execution_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) createService(",
		"func (a *app) serviceAction(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns high-level service deploy entrypoint %q; split orchestration into focused adapter files", path, forbidden)
		}
	}
}
