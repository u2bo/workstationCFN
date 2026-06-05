package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesDeployPoolValidationAdapterDoesNotOwnValidationAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_pool_validation_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"RequiredParameterChecks(",
		"ExternalModelReachabilityChecks(",
		"InternalOllamaAvailabilityChecks(",
		"ServiceDeployNodeSummary(",
		"BuildPoolDeployValidation(",
		`stringValue(pool["status"]) == "active"`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns pool deploy validation assembly concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}
