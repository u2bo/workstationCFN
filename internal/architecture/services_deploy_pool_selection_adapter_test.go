package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesDeployPoolSelectionAdapterDoesNotOwnWrappersOrReachabilityHelper(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_pool_selection_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func serviceDeployDeviceType(",
		"func serviceDeployNodeSummary(",
		"func (a *app) activeReservationCountForNode(",
		"func canReach(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service deploy pool-selection wrapper/helper %q; move it to internal/server/services or inline the direct call", path, forbidden)
		}
	}
}

func TestServicesDeployPoolSelectionAdapterDoesNotOwnCandidateAssemblyOrSorting(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_pool_selection_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"type serviceDeployPoolCandidate struct",
		"sort.SliceStable(",
		`item["pool_id"] =`,
		`item["pool_name"] =`,
		`item["feasible"] =`,
		`item["reason"] =`,
		`item["service_count"] =`,
		`item["active_reservation_count"] =`,
		`item["device_type_required"] =`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service deploy candidate assembly/sorting concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestServicesDeployPoolSelectionAdapterDoesNotOwnRawPoolReadOrSelectorAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "services_deploy_pool_selection_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.GetComputePool(",
		"servercompute.ListComputePoolNodes(",
		"serverservices.ServicePoolSelector{",
		"serverservices.ServiceDeployPoolNode{",
		"nodesByID :=",
		"func (a *app) serviceDeployDeviceMatches(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns raw pool read or selector assembly concern %q; move it to internal/server/services planner or focused bridge helper", path, forbidden)
		}
	}
}
