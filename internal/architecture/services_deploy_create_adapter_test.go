package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesDeployExecutionAdapterDoesNotOwnDeploymentRequestAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_execution_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"containerPort := serviceContainerPort(",
		"hostPort := serviceHostPort(",
		`name := stringDefault(params["name"]`,
		`image := stringDefault(params["image"]`,
		"workloadName := safeName(",
		`accessURL = fmt.Sprintf("http://%s:%d"`,
		"env := envForTemplate(",
		"volumes := volumesForTemplate(",
		"CreateServiceDeploymentRequest{",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns deployment request assembly %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestServicesCreateAdapterDoesNotOwnCreateFlowAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_create_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"a.normalizeDeployRequest(",
		"a.validateDeploy(",
		"serverservices.GetServiceTemplate(",
		"a.selectServiceDeployNodeFromPool(",
		"a.nodeDetail(",
		"serverservices.BuildCreateServiceDeploymentRequest(",
		"serverservices.CreateServiceDeployment(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service create flow concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}
