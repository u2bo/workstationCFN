package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoutesAdapterDoesNotOwnNodeOrComputeBindingBlocks(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "routes_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"nodes.HandleJoinToken(",
		"nodes.HandleJoinRecords(",
		"nodes.HandleDiscoveryScan(",
		"nodes.HandleDiscoveryJobs(",
		"nodes.HandleDiscoveryJobRoute(",
		"nodes.HandleDiscoveryCandidates(",
		"nodes.HandleDiscoveryCandidateRoute(",
		"platform.HandleDeployOptions(",
		"platform.HandleDeployPlan(",
		"nodes.HandleNodes(",
		"strings.TrimPrefix(r.URL.Path, \"/api/v1/nodes/\")",
		"computeTasks.HandleTemplates(",
		"computePolicies.HandlePolicy(",
		"computeReservations.HandleReservations(",
		"computePools.HandlePools(",
		"computePools.HandlePoolRoute(",
		"computeQueues.HandleQueues(",
		"computeQueues.HandleQueueRoute(",
		"computeQuotas.HandleQuotas(",
		"computeQuotas.HandleQuotaRoute(",
		"computeTasks.HandleOverview(",
		"computeTasks.HandleValidate(",
		"computeTasks.HandleTasks(",
		"computeTasks.HandleTaskRoute(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns bulky route binding %q; move node/compute binding groups to dedicated adapters", path, forbidden)
		}
	}
}

func TestRoutesAdapterDoesNotOwnServiceOpsOrAccessBindingBlocks(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "routes_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"observability.HandleDashboardOverview",
		"topology.HandleResourceTopology(",
		"observability.HandleAlerts",
		"observability.HandleAlertRoute",
		"observability.HandlePlatformLogs",
		"observability.HandlePlatformLogsSummary",
		"observability.HandleOpsWorkbench",
		"services.HandleTemplates(",
		"services.HandleTemplateDetail(",
		"services.HandleDeployValidate(",
		"services.HandleServices(",
		"services.HandleServiceRoute(",
		"services.HandleDeployTasks(",
		"services.HandleDeployTaskDetail(",
		"users.HandleUsers",
		"users.HandleUserRoute",
		"roles.HandleRoles",
		"roles.HandleRoleRoute",
		"roles.HandlePermissionCatalog",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service/ops/access route binding %q; move these binding groups to dedicated adapters", path, forbidden)
		}
	}
}

func TestRoutesAdapterDoesNotOwnFlatControlPlaneRouteLiteral(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "routes_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if strings.Contains(string(data), "serverapp.ControlPlaneRoutes{") {
		t.Fatalf("%s still owns flat control-plane route literal; use grouped route sets in internal/server/app instead", path)
	}
}

func TestRoutesAdapterDoesNotOwnControlPlaneRouteSetAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "routes_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if strings.Contains(string(data), "serverapp.ControlPlaneRouteSet{") {
		t.Fatalf("%s still assembles ControlPlaneRouteSet directly; move the route-set assembly into internal/server/app", path)
	}
}

func TestRoutesAdapterDoesNotOwnGroupedRouteLiterals(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "routes_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"serverapp.ControlPlaneServiceRoutes{",
		"serverapp.ControlPlaneObservabilityRoutes{",
		"serverapp.ControlPlaneNodeRoutes{",
		"serverapp.ControlPlanePlatformRoutes{",
		"serverapp.ControlPlaneComputeRoutes{",
		"serverapp.ControlPlaneAccessRoutes{",
		"serverapp.ControlPlaneAgentRoutes{",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns grouped route literal %q; convert route binding structs into app route groups outside routes_adapter.go", path, forbidden)
		}
	}
}
