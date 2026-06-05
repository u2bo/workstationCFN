package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesDeployValidationAdapterDoesNotOwnValidationAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_validation_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"RequiredParameterChecks(",
		"ExternalModelReachabilityChecks(",
		"InternalOllamaAvailabilityChecks(",
		"BuildNodeDeployValidation(",
		"NodeDeployValidationInput{",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node deploy validation assembly concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}
