package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesDeployValidationAdapterDoesNotOwnSelectionHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_validation_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) selectServiceDeployNodeFromPool(",
		"func (a *app) serviceDeployNodeFeasibility(",
		"func (a *app) serviceDeployDeviceMatches(",
		"func serviceDeployDeviceType(",
		"func serviceDeployNodeSummary(",
		"func (a *app) activeReservationCountForNode(",
		"func canReach(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service deploy selection helper %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}

func TestServicesDeployValidationAdapterDoesNotOwnValidationRuleAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_validation_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		`checkMap("node.role"`,
		`checkMap("node.online"`,
		`checkMap("node.scheduler"`,
		`checkMap("pool.active"`,
		`checkMap("port.node_port_range"`,
		`field["required"] != true`,
		`template.Type == "openwebui"`,
		`"blocking_errors": blocking`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns deploy validation rule assembly %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestServicesDeployValidationAdapterDoesNotOwnPoolOrDependencyChecks(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_validation_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) validatePoolDeploy(",
		"type serviceDeployPoolCandidate struct",
		"func serviceExternalModelURLReachable(",
		"func (a *app) openWebUIInternalOllamaAvailable(",
		"GetServiceTemplate(a.sqlDB",
		"a.nodeDetail(",
		"a.k3sChecker()",
		"BuildNodeDeployValidationResult(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns pool validation or dependency probe concern %q; split it into focused adapter files", path, forbidden)
		}
	}
}

func TestServicesCreatorAdapterDoesNotOwnNodeSelectionOrTemplateConversion(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_creator_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		`if req.SchedulingMode == "pool"`,
		"func serviceCreateTemplateFromAPI(",
		"func apiTemplateFromCreateTemplate(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service create orchestration concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestServicesCreatorAdapterDoesNotOwnTemplateStoreOrDeploymentPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_creator_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"serverservices.GetServiceTemplate(a.sqlDB",
		"serverservices.CreateServiceDeployment(a.sqlDB",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns creator template/deployment persistence concern %q; move DB defaults to internal/server/services", path, forbidden)
		}
	}
}

func TestServicesValidatorAdapterDoesNotOwnNodeSchedulingInterpretation(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_validator_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servernodes.IsControlPlaneRole(",
		"nodeSchedulerReadyForWorkloads(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node scheduling interpretation concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestServicesValidatorAdapterDoesNotOwnTemplateStoreLookup(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_validator_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"serverservices.GetServiceTemplate(a.sqlDB",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns deploy validator template store lookup concern %q; move DB defaults to internal/server/services", path, forbidden)
		}
	}
}

func TestServicesPoolPlannerAdapterDoesNotOwnNodeSchedulingInterpretation(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_pool_planner_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"nodeSchedulerReadyForWorkloads(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns pool-planner scheduling interpretation concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestServicesPoolPlannerAdapterDoesNotOwnReservationCountStoreLookup(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_pool_planner_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.CountActiveReservationsForNode(a.sqlDB",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns pool planner reservation count store lookup concern %q; move DB defaults to internal/server/services", path, forbidden)
		}
	}
}
