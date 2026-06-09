package architecture

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func cmdServerFilesMatching(t *testing.T, pattern string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join("..", "..", "cmd", "workstation-server", pattern))
	if err != nil {
		t.Fatalf("glob %s: %v", pattern, err)
	}
	files := make([]string, 0, len(matches))
	for _, path := range matches {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", path, err)
		}
		if info.IsDir() {
			continue
		}
		files = append(files, path)
	}
	if len(files) == 0 {
		t.Fatalf("no cmd/workstation-server files matched pattern %q", pattern)
	}
	return files
}

func TestCmdWorkstationServerAdapterCountDoesNotRegress(t *testing.T) {
	files := cmdServerFilesMatching(t, "*adapter*.go")
	const maxAdapters = 120
	if len(files) > maxAdapters {
		t.Fatalf("cmd/workstation-server has %d adapter files, exceeds consolidation baseline %d", len(files), maxAdapters)
	}
}

func TestCmdWorkstationServerHasNoEmptyAdapterShells(t *testing.T) {
	for _, path := range cmdServerFilesMatching(t, "*adapter*.go") {
		source, ok := optionalSource(t, path)
		if !ok {
			continue
		}
		if strings.TrimSpace(source) == "package main" {
			t.Fatalf("%s is an empty adapter shell; delete it instead", path)
		}
	}
}

func TestCmdWorkstationServerDoesNotOwnDirectSQLAccess(t *testing.T) {
	for _, path := range cmdServerFilesMatching(t, "*.go") {
		source, ok := optionalSource(t, path)
		if !ok {
			continue
		}
		for _, forbidden := range []string{
			".DB.Query",
			".DB.Exec",
			"QueryContext(",
			"ExecContext(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s owns direct SQL access %q; keep persistence logic in internal/server/*", path, forbidden)
			}
		}
	}
}

func TestCmdWorkstationServerDoesNotOwnBackupRestorePersistenceSQL(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"backup_jobs",
			"restore_jobs",
			"backup_policies",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s owns backup/restore table SQL %q; keep persistence logic in internal/server/platform", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdWorkstationServerDoesNotOwnBackupPackagingOrChecksums(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			`"archive/zip"`,
			"zip.NewWriter",
			"zip.OpenReader",
			"sha256.New",
			"checksums.json",
			"manifest.json",
			"func ValidateBackupPackage(",
			"func SnapshotSQLite(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s owns backup package/checksum implementation %q; keep it in internal/server/platform", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBackupRestoreBusinessLogicLivesInPlatformPackage(t *testing.T) {
	required := []string{
		filepath.Join("..", "..", "internal", "server", "platform", "backup_store.go"),
		filepath.Join("..", "..", "internal", "server", "platform", "backup_package.go"),
		filepath.Join("..", "..", "internal", "server", "platform", "backup_service.go"),
		filepath.Join("..", "..", "internal", "server", "platform", "backup_policy.go"),
		filepath.Join("..", "..", "internal", "server", "platform", "restore_precheck.go"),
		filepath.Join("..", "..", "internal", "server", "platform", "restore_service.go"),
		filepath.Join("..", "..", "internal", "server", "platform", "backup_handlers.go"),
	}
	for _, path := range required {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("required backup/restore platform file missing %s: %v", path, err)
		}
		if info.IsDir() {
			t.Fatalf("required backup/restore platform file is a directory: %s", path)
		}
	}

	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) createBackup",
			"func (a *app) createManualBackup",
			"func (a *app) validateRestore",
			"func (a *app) dryRunRestore",
			"func (a *app) executeCurrentRestore",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s owns backup/restore business workflow %q; keep it in internal/server/platform", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdPackagesStayThin(t *testing.T) {
	thresholds := map[string]int64{
		filepath.Join("cmd", "workstation-agent", "main.go"):                                       6000,
		filepath.Join("cmd", "workstation-server", "app_factory.go"):                               2500,
		filepath.Join("cmd", "workstation-server", "api_node_model.go"):                            2600,
		filepath.Join("cmd", "workstation-server", "api_service_model.go"):                         3000,
		filepath.Join("cmd", "workstation-server", "api_log_model.go"):                             400,
		filepath.Join("cmd", "workstation-server", "api_template_model.go"):                        1200,
		filepath.Join("cmd", "workstation-server", "api_models.go"):                                500,
		filepath.Join("cmd", "workstation-server", "auth_user_alias.go"):                           400,
		filepath.Join("cmd", "workstation-server", "auth_tokens.go"):                               2000,
		filepath.Join("cmd", "workstation-server", "compute_adapter.go"):                           1500,
		filepath.Join("cmd", "workstation-server", "compute_scheduler_policy_adapter.go"):          1000,
		filepath.Join("cmd", "workstation-server", "compute_queue_adapter.go"):                     5000,
		filepath.Join("cmd", "workstation-server", "compute_queue_detail_adapter.go"):              1600,
		filepath.Join("cmd", "workstation-server", "compute_queue_read_model_adapter.go"):          2200,
		filepath.Join("cmd", "workstation-server", "compute_queue_task_read_adapter.go"):           1400,
		filepath.Join("cmd", "workstation-server", "compute_queues_read_adapter.go"):               500,
		filepath.Join("cmd", "workstation-server", "compute_reservation_adapter.go"):               1000,
		filepath.Join("cmd", "workstation-server", "compute_pool_request_models.go"):               500,
		filepath.Join("cmd", "workstation-server", "compute_pools_list_adapter.go"):                1400,
		filepath.Join("cmd", "workstation-server", "compute_pool_model_adapter.go"):                2400,
		filepath.Join("cmd", "workstation-server", "compute_pools_summary_adapter.go"):             500,
		filepath.Join("cmd", "workstation-server", "compute_pool_resource_summary_adapter.go"):     2600,
		filepath.Join("cmd", "workstation-server", "compute_task_store_model_adapter.go"):          2500,
		filepath.Join("cmd", "workstation-server", "compute_pool_membership_adapter.go"):           2600,
		filepath.Join("cmd", "workstation-server", "compute_pool_governance_adapter.go"):           1700,
		filepath.Join("cmd", "workstation-server", "compute_pool_adapter.go"):                      15000,
		filepath.Join("cmd", "workstation-server", "compute_quota_availability_adapter.go"):        4000,
		filepath.Join("cmd", "workstation-server", "compute_quota_error_adapter.go"):               1500,
		filepath.Join("cmd", "workstation-server", "compute_quota_request_models.go"):              900,
		filepath.Join("cmd", "workstation-server", "compute_quota_policy_check_adapter.go"):        1400,
		filepath.Join("cmd", "workstation-server", "compute_quota_request_model_adapter.go"):       3600,
		filepath.Join("cmd", "workstation-server", "compute_quota_request_validation_adapter.go"):  2200,
		filepath.Join("cmd", "workstation-server", "compute_quota_adapter.go"):                     12000,
		filepath.Join("cmd", "workstation-server", "compute_pools.go"):                             1200,
		filepath.Join("cmd", "workstation-server", "compute_pools_read_adapter.go"):                3000,
		filepath.Join("cmd", "workstation-server", "compute_quotas.go"):                            500,
		filepath.Join("cmd", "workstation-server", "compute_quotas_governance_adapter.go"):         500,
		filepath.Join("cmd", "workstation-server", "compute_quotas_model_adapter.go"):              500,
		filepath.Join("cmd", "workstation-server", "compute_quota_detail_adapter.go"):              1200,
		filepath.Join("cmd", "workstation-server", "compute_quota_read_model_adapter.go"):          2800,
		filepath.Join("cmd", "workstation-server", "compute_quota_usage_read_adapter.go"):          1400,
		filepath.Join("cmd", "workstation-server", "compute_quotas_read_adapter.go"):               500,
		filepath.Join("cmd", "workstation-server", "compute_quotas_validation_adapter.go"):         500,
		filepath.Join("cmd", "workstation-server", "compute_scheduler.go"):                         500,
		filepath.Join("cmd", "workstation-server", "compute_scheduler_models.go"):                  500,
		filepath.Join("cmd", "workstation-server", "compute_schedule_preview_adapter.go"):          3200,
		filepath.Join("cmd", "workstation-server", "compute_task_adapter.go"):                      16000,
		filepath.Join("cmd", "workstation-server", "compute_task_handlers_adapter.go"):             500,
		filepath.Join("cmd", "workstation-server", "compute_task_bridge_adapter.go"):               2400,
		filepath.Join("cmd", "workstation-server", "compute_task_overview_adapter.go"):             3200,
		filepath.Join("cmd", "workstation-server", "compute_task_submission_adapter.go"):           3000,
		filepath.Join("cmd", "workstation-server", "compute_task_request_models.go"):               1200,
		filepath.Join("cmd", "workstation-server", "compute_task_request_adapter.go"):              2200,
		filepath.Join("cmd", "workstation-server", "compute_task_validation_adapter.go"):           800,
		filepath.Join("cmd", "workstation-server", "compute_task_list_adapter.go"):                 800,
		filepath.Join("cmd", "workstation-server", "compute_tasks_model_adapter.go"):               500,
		filepath.Join("cmd", "workstation-server", "compute_tasks.go"):                             500,
		filepath.Join("cmd", "workstation-server", "compute_task_detail_adapter.go"):               600,
		filepath.Join("cmd", "workstation-server", "compute_task_read_model_adapter.go"):           3800,
		filepath.Join("cmd", "workstation-server", "compute_task_queue_reservation_adapter.go"):    500,
		filepath.Join("cmd", "workstation-server", "compute_tasks_read_adapter.go"):                500,
		filepath.Join("cmd", "workstation-server", "main.go"):                                      2500,
		filepath.Join("cmd", "workstation-server", "compute_worker.go"):                            7000,
		filepath.Join("cmd", "workstation-server", "compute_worker_adapter.go"):                    18000,
		filepath.Join("cmd", "workstation-server", "compute_worker_lifecycle_adapter.go"):          2200,
		filepath.Join("cmd", "workstation-server", "compute_worker_processor_adapter.go"):          3600,
		filepath.Join("cmd", "workstation-server", "compute_worker_persistence_adapter.go"):        1200,
		filepath.Join("cmd", "workstation-server", "generic_helpers_adapter.go"):                   500,
		filepath.Join("cmd", "workstation-server", "generic_runtime_adapter.go"):                   400,
		filepath.Join("cmd", "workstation-server", "generic_value_adapter.go"):                     800,
		filepath.Join("cmd", "workstation-server", "generic_service_adapter.go"):                   2500,
		filepath.Join("cmd", "workstation-server", "k3s_status_adapter.go"):                        500,
		filepath.Join("cmd", "workstation-server", "k3s_checker_adapter.go"):                       1800,
		filepath.Join("cmd", "workstation-server", "k3s_runtime_collector_adapter.go"):             1400,
		filepath.Join("cmd", "workstation-server", "kubectl_deployer_adapter.go"):                  3400,
		filepath.Join("cmd", "workstation-server", "k3s_join_platform_adapter.go"):                 1600,
		filepath.Join("cmd", "workstation-server", "k3s_platform_adapter.go"):                      500,
		filepath.Join("cmd", "workstation-server", "nodes_adapter.go"):                             3000,
		filepath.Join("cmd", "workstation-server", "nodes_agent_install_registration_adapter.go"):  500,
		filepath.Join("cmd", "workstation-server", "nodes_agent_auth_adapter.go"):                  800,
		filepath.Join("cmd", "workstation-server", "nodes_agent_heartbeat_adapter.go"):             1300,
		filepath.Join("cmd", "workstation-server", "nodes_agent_metrics_adapter.go"):               1200,
		filepath.Join("cmd", "workstation-server", "nodes_agent_accelerators_adapter.go"):          1800,
		filepath.Join("cmd", "workstation-server", "nodes_agent_diagnostics_adapter.go"):           1200,
		filepath.Join("cmd", "workstation-server", "nodes_agent_reporting_adapter.go"):             500,
		filepath.Join("cmd", "workstation-server", "nodes_agent_runtime_bridge_adapter.go"):        2500,
		filepath.Join("cmd", "workstation-server", "nodes_discovery_candidates_adapter.go"):        500,
		filepath.Join("cmd", "workstation-server", "nodes_discovery_candidate_records_adapter.go"): 2200,
		filepath.Join("cmd", "workstation-server", "nodes_discovery_candidate_invite_adapter.go"):  2200,
		filepath.Join("cmd", "workstation-server", "nodes_detail_read_adapter.go"):                 3800,
		filepath.Join("cmd", "workstation-server", "nodes_detail_adapter.go"):                      6000,
		filepath.Join("cmd", "workstation-server", "nodes_detail_runtime_adapter.go"):              1400,
		filepath.Join("cmd", "workstation-server", "nodes_handlers_adapter.go"):                    3000,
		filepath.Join("cmd", "workstation-server", "routes_nodes_adapter.go"):                      5000,
		filepath.Join("cmd", "workstation-server", "routes_nodes_discovery_adapter.go"):            2200,
		filepath.Join("cmd", "workstation-server", "routes_nodes_runtime_adapter.go"):              1800,
		filepath.Join("cmd", "workstation-server", "permissions.go"):                               3500,
		filepath.Join("cmd", "workstation-server", "permissions_dashboard_adapter.go"):             300,
		filepath.Join("cmd", "workstation-server", "permissions_nodes_services_adapter.go"):        900,
		filepath.Join("cmd", "workstation-server", "permissions_compute_adapter.go"):               1800,
		filepath.Join("cmd", "workstation-server", "permissions_ops_access_adapter.go"):            1200,
		filepath.Join("cmd", "workstation-server", "permissions_access_adapter.go"):                2500,
		filepath.Join("cmd", "workstation-server", "full.go"):                                      1000,
		filepath.Join("cmd", "workstation-server", "routes_adapter.go"):                            5000,
		filepath.Join("cmd", "workstation-server", "routes_observability_adapter.go"):              1500,
		filepath.Join("cmd", "workstation-server", "routes_compute_adapter.go"):                    6000,
		filepath.Join("cmd", "workstation-server", "routes_compute_scheduler_adapter.go"):          1200,
		filepath.Join("cmd", "workstation-server", "routes_compute_resources_adapter.go"):          2200,
		filepath.Join("cmd", "workstation-server", "routes_compute_tasks_adapter.go"):              1600,
		filepath.Join("cmd", "workstation-server", "routes_services_adapter.go"):                   1900,
		filepath.Join("cmd", "workstation-server", "routes_access_adapter.go"):                     1000,
		filepath.Join("cmd", "workstation-server", "resource_topology_factory_adapter.go"):         900,
		filepath.Join("cmd", "workstation-server", "resource_topology_compute_adapter.go"):         2200,
		filepath.Join("cmd", "workstation-server", "resource_topology_workloads_adapter.go"):       1300,
		filepath.Join("cmd", "workstation-server", "resource_topology_runtime_adapter.go"):         1800,
		filepath.Join("cmd", "workstation-server", "resource_topology_adapter.go"):                 5000,
		filepath.Join("cmd", "workstation-server", "services_deploy_request_adapter.go"):           1600,
		filepath.Join("cmd", "workstation-server", "services_port_adapter.go"):                     500,
		filepath.Join("cmd", "workstation-server", "runtime_misc_adapter.go"):                      500,
		filepath.Join("cmd", "workstation-server", "server.go"):                                    500,
		filepath.Join("cmd", "workstation-server", "server_db_adapter.go"):                         200,
		filepath.Join("cmd", "workstation-server", "server_error_model.go"):                        400,
		filepath.Join("cmd", "workstation-server", "server_response_model.go"):                     500,
		filepath.Join("cmd", "workstation-server", "service_template_model_adapter.go"):            1800,
		filepath.Join("cmd", "workstation-server", "service_instance_model_adapter.go"):            2600,
		filepath.Join("cmd", "workstation-server", "server_service_models_adapter.go"):             500,
		filepath.Join("cmd", "workstation-server", "services_action_adapter.go"):                   1500,
		filepath.Join("cmd", "workstation-server", "services_create_adapter.go"):                   3200,
		filepath.Join("cmd", "workstation-server", "services_deploy_dependency_probe_adapter.go"):  1000,
		filepath.Join("cmd", "workstation-server", "services_deploy_execution_adapter.go"):         1800,
		filepath.Join("cmd", "workstation-server", "services_deploy_pool_selection_adapter.go"):    2800,
		filepath.Join("cmd", "workstation-server", "services_deploy_pool_validation_adapter.go"):   2200,
		filepath.Join("cmd", "workstation-server", "services_deploy_validation_adapter.go"):        2300,
		filepath.Join("cmd", "workstation-server", "services_detail_adapter.go"):                   1600,
		filepath.Join("cmd", "workstation-server", "services_health_loop_adapter.go"):              2600,
		filepath.Join("cmd", "workstation-server", "services_lifecycle_adapter.go"):                500,
		filepath.Join("cmd", "workstation-server", "services_runtime_refresh_adapter.go"):          2600,
		filepath.Join("cmd", "workstation-server", "store.go"):                                     600,
	}
	for path, maxBytes := range thresholds {
		if _, err := os.Stat(filepath.Join("..", "..", path)); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			t.Fatalf("stat %s: %v", path, err)
		}
		size, err := normalizedSourceSize(filepath.Join("..", "..", path))
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if size > maxBytes {
			t.Fatalf("%s is %d bytes, exceeds migration baseline %d", path, size, maxBytes)
		}
	}
}

func normalizedSourceSize(path string) (int64, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return int64(len(bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n")))), nil
}

func TestExpectedInternalPackagesExist(t *testing.T) {
	required := []string{
		filepath.Join("internal", "agent", "app"),
		filepath.Join("internal", "agent", "client"),
		filepath.Join("internal", "agent", "collector"),
		filepath.Join("internal", "agent", "diagnostics"),
		filepath.Join("internal", "agent", "logging"),
		filepath.Join("internal", "agent", "service"),
		filepath.Join("internal", "server", "app"),
		filepath.Join("internal", "server", "compute"),
		filepath.Join("internal", "server", "httpapi"),
		filepath.Join("internal", "server", "iam"),
		filepath.Join("internal", "server", "nodes"),
		filepath.Join("internal", "server", "observability"),
		filepath.Join("internal", "server", "platform"),
		filepath.Join("internal", "server", "shared"),
		filepath.Join("internal", "server", "services"),
		filepath.Join("internal", "server", "topology"),
	}
	for _, path := range required {
		info, err := os.Stat(filepath.Join("..", "..", path))
		if err != nil {
			t.Fatalf("required package directory %s missing: %v", path, err)
		}
		if !info.IsDir() {
			t.Fatalf("required package path %s is not a directory", path)
		}
	}
}

func TestComputeRunnerDoesNotOwnBatchCommandTemplates(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_runner.go")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, legacyFunc := range []string{
		"func llmBatchCommand(",
		"func bgeEmbeddingBatchCommand(",
		"func bgeRerankBatchCommand(",
		"func paddleOCRBatchCommand(",
	} {
		if strings.Contains(source, legacyFunc) {
			t.Fatalf("%s still owns legacy batch command template %q; move it to internal/server/compute", path, legacyFunc)
		}
	}
}

func TestStoreDoesNotOwnBuiltinRoleSeeding(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "store.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func seedBuiltinRoles(",
		"func listRolePermissionCodes(",
		"INSERT INTO roles",
		"role_permissions",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns builtin role seed logic %q; move it to internal/server/iam", path, forbidden)
		}
	}
}

func TestStoreDoesNotOwnControlPlaneNodePersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "store.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"INSERT INTO nodes",
		"node_control_plane",
		"labels_json",
		"k8s_node_name",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns control-plane node persistence %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}

func TestStoreDoesNotOwnGenericRuntimeHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "store.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"crypto/rand",
		"crypto/sha256",
		"encoding/hex",
		"func mustJSON(",
		"func randomToken(",
		"func randomID(",
		"func hash(",
		"func passwordHash(",
		"func contextNow(",
		"type nowContextKey struct{}",
		"func sqlNullString(",
		"func sqlNullInt(",
		"func wrapErr(",
		"func getenv(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns generic runtime helper %q; move it to internal/server/shared or internal/server/app", path, forbidden)
		}
	}
}

func TestCmdDoesNotOwnAuthTokenOrRefreshCookiePrimitives(t *testing.T) {
	paths := []string{
		filepath.Join("..", "..", "cmd", "workstation-server", "auth_tokens.go"),
		filepath.Join("..", "..", "cmd", "workstation-server", "auth_cookie.go"),
	}
	for _, path := range paths {
		source, ok := optionalSource(t, path)
		if !ok {
			return
		}
		for _, forbidden := range []string{
			"crypto/hmac",
			"crypto/sha256",
			"encoding/base64",
			"jwt signature mismatch",
			"func clientIP(",
			"http.SetCookie(",
			`Name:     refreshCookieName`,
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns auth helper primitive %q; move it to internal/server/iam", path, forbidden)
			}
		}
	}
}

func TestServerDoesNotOwnAuthHTTPHandlersOrMiddleware(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) handleBootstrap(",
		"func (a *app) handleLogin(",
		"func (a *app) handleRefresh(",
		"func (a *app) handleLogout(",
		"func (a *app) handleLogoutAll(",
		"func (a *app) handleMe(",
		"func (a *app) createUserAndSession(",
		"func (a *app) withAuth(",
		`"/api/v1/auth/bootstrap"`,
		`"/api/v1/auth/login"`,
		`"/api/v1/auth/refresh"`,
		`"/api/v1/auth/logout"`,
		`"/api/v1/auth/logout-all"`,
		`"/api/v1/auth/me"`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns auth HTTP handler or middleware concern %q; move it to internal/server/iam or internal/server/app", path, forbidden)
		}
	}
}

func TestServerDoesNotOwnDashboardOverviewHandlersOrSummaries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) handleDashboard(",
		"func (a *app) dashboardResourceSummary(",
		"func (a *app) dashboardAcceleratorSummary(",
		"func opsNodesFromNodeRecords(",
		"func opsServicesFromServiceRecords(",
		"func opsTasksFromDeployTaskRecords(",
		"func dashboardIncidentsFromOpsSnapshot(",
		"func nodeStatusesFromStore(",
		"func serviceStatuses(",
		"func statusCounts(",
		`"/api/v1/dashboard/overview", a.withPermission(permDashboardView, a.handleDashboard)`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns dashboard overview handler or summary helper %q; move dashboard overview into internal/server/observability", path, forbidden)
		}
	}
}

func TestPermissionsDoesNotOwnBuiltinRoleSeedsOrCatalog(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "permissions.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func permissionCatalog(",
		"func builtinRoles(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns permission catalog or builtin role seeds %q; move them to internal/server/iam", path, forbidden)
		}
	}
}

func TestCmdDoesNotOwnRoleHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handlePermissionCatalog(",
			"func (a *app) handleRoles(",
			"func (a *app) handleRoleRoute(",
			"func (a *app) handleRoleClone(",
			"func (a *app) handleRolePatch(",
			"func (a *app) handleRoleDelete(",
			"func (a *app) managedRolePayloadByID(",
			"func (a *app) replaceRolePermissions(",
			"func validatePermissionCodes(",
			"func sameStringSet(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns IAM role HTTP handler concern %q; move it to internal/server/iam", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnUserHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleUsers(",
			"func (a *app) handleUserRoute(",
			"func (a *app) handleUserPatch(",
			"func (a *app) handleUserResetPassword(",
			"func (a *app) handleUserStatusAction(",
			"func (a *app) handleUserDelete(",
			"func (a *app) handleUserLogoutAll(",
			"func (a *app) managedUserPayloadByID(",
			"func (a *app) ensureLastAdminSafe(",
			"func ensureSystemUserMutable(",
			"func valueOrEmpty(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns IAM user HTTP handler concern %q; move it to internal/server/iam", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnObservabilityHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleAlerts(",
			"func (a *app) handleAlertRoute(",
			"func (a *app) handlePlatformLogs(",
			"func (a *app) handlePlatformLogsSummary(",
			"func (a *app) handleOpsWorkbench(",
			"func (a *app) upsertAlert(",
			"func (a *app) alertByID(",
			"func (a *app) listAlertsByStatus(",
			"func (a *app) updateAlertStatus(",
			"func (a *app) syncPlatformLogsSnapshot(",
			"type platformAlert struct {",
			"type platformLogRecord struct {",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns observability HTTP handler concern %q; move it to internal/server/observability", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestNodeDiscoveryDoesNotOwnCandidateUpsertPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "node_discovery.go")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"node_discovery_candidates",
		"INSERT INTO node_discovery_candidates",
		"SET scan_job_id = ?",
		"func discoveryCandidateRowByIP(",
		"SET status = 'registered'",
		"SET status = 'invited'",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns discovery candidate upsert persistence %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}

func TestNodeDiscoveryDoesNotOwnScanJobPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "node_discovery.go")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"INSERT INTO discovery_scan_jobs",
		"UPDATE discovery_scan_jobs SET",
		"SELECT id FROM discovery_scan_jobs",
		"SELECT id, subnet, node_type, status, candidate_count, scanned_count, failed_count",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns discovery scan job persistence %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}

func TestNodeDiscoveryDoesNotOwnNodeSchedulingPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "node_discovery.go")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"UPDATE nodes",
		"scheduling_state = ?",
		"isolation_reason = ?",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node scheduling persistence %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}

func TestNodeDiscoveryDoesNotOwnPersistenceOrReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "node_discovery.go")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read %s: %v", path, err)
	}
	if strings.Contains(string(data), "a.queries.") {
		t.Fatalf("%s still owns node discovery persistence/read queries; move them to internal/server/nodes", path)
	}
}

func TestNodeDiscoveryDoesNotOwnStaleDiscoveryWrapperHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "node_discovery.go")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (a *app) upsertDiscoveryCandidate(",
		"func (a *app) finishDiscoveryScanJob(",
		"func (a *app) discoveryScanJobByID(",
		"func (a *app) cancelDiscoveryScanJob(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns stale discovery wrapper helper %q; remove transitional wrappers after nodes adapter migration", path, forbidden)
		}
	}
}

func TestCmdDoesNotOwnRegistrationTokenPersistence(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"agent_registration_tokens",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns registration token persistence %q; move it to internal/server/nodes", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnDiscoveryCandidatePersistence(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(data), "node_discovery_candidates") {
			t.Fatalf("%s still owns discovery candidate persistence; move it to internal/server/nodes", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestFullDoesNotOwnAgentReportPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"INSERT INTO node_heartbeats",
		"INSERT INTO node_metrics",
		"INSERT INTO accelerators",
		"INSERT INTO accelerator_metrics",
		"INSERT INTO node_diagnostics (id, node_id, check_key",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns agent report persistence %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnK3sNodeWrapperConversions(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"type k3sNodeStatus struct {",
		"func k3sNodeStatusForRow(",
		"func k3sNodeCompatibleWithRow(",
		"func serverK3sNodeStatuses(",
		"func parseKubectlNodeJSON(",
		"Nodes   map[string]k3sNodeStatus",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns k3s node wrapper conversion %q; keep the single source of truth in internal/server/nodes", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnSimpleNodesDelegationWrappers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func nodeAcceleratorSummary(",
		"func isControlPlaneRole(",
		"func runtimeSummary(",
		"func normalizeOSType(",
		"func normalizeNodeType(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns simple nodes delegation wrapper %q; call internal/server/nodes directly from the remaining cmd orchestration", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnOnboardingSummaryWrappers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) latestAgentInstallReportForCandidate(",
		"func onboardingStageForCandidate(",
		"func onboardingStageForNode(",
		"func installReportSummaryPtr(",
		"func installReportSummaries(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns onboarding/install-report summary wrapper %q; keep onboarding summary assembly inside internal/server/nodes", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnUnusedInstallReportReadWrappers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) agentInstallReportByID(",
		"func (a *app) listAgentInstallReportsByNode(",
		"func (a *app) listAgentInstallReportsByCandidate(",
		"func agentInstallReportsFromRecords(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns unused install-report read wrapper %q; remove transitional wrappers once call sites use internal/server/nodes directly", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnInstallReportResponseModelWrappers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"type agentInstallReport struct {",
		"func (a *app) createAgentInstallReport(",
		"func agentInstallReportFromRecord(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns install-report response model wrapper %q; reuse internal/server/nodes response shaping directly", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnAgentInstallReportPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"agent_install_reports",
		"scanAgentInstallReport",
		"agentInstallReportRow",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns agent install report persistence %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnAgentTokenHashPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "agent_token_hash") {
		t.Fatalf("%s still owns agent token hash persistence; move it to internal/server/nodes", path)
	}
}

func TestFullDoesNotOwnNodeDeletionPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"DELETE FROM node_heartbeats",
		"DELETE FROM node_metrics",
		"DELETE FROM accelerator_metrics",
		"DELETE FROM accelerators",
		"DELETE FROM node_diagnostics",
		"DELETE FROM system_events WHERE object_type = 'node'",
		"DELETE FROM compute_pool_nodes",
		"WithTx(tx).DeleteNode",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node deletion persistence %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnServiceDeploymentCreationPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"INSERT INTO service_instances",
		"submitting to k3s",
		"deployment task created",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service deployment creation persistence %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnDeployProgressPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "deployment still in progress:") {
		t.Fatalf("%s still owns deploy progress persistence; move it to internal/server/services", path)
	}
}

func TestFullDoesNotOwnServiceActionPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"INSERT INTO deploy_tasks",
		"delete recorded after cleanup warning",
		"delete recorded; cleanup warning",
		"action+\" complete\"",
		"action+\" failed\"",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service action persistence %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnServiceRuntimeStatusWrites(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "INSERT INTO service_runtime_status") {
		t.Fatalf("%s still owns service runtime status writes; move it to internal/server/services", path)
	}
}

func TestFullDoesNotOwnServiceRuntimeAndHealthTransitionPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"UPDATE service_instances SET status='deploying'",
		"UPDATE deploy_tasks SET status='running', progress_percent=70",
		"UPDATE service_instances SET status='running', health_status='passing'",
		"UPDATE service_instances SET status='abnormal', health_status='failing'",
		"INSERT INTO service_logs (id, service_id, source, message, created_at)",
		"INSERT INTO service_events (id, service_id, node_id, severity, reason, message, source",
		"SERVICE_HEALTHCHECK_FAILED",
		"health check failed:",
		"runtime failed:",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service runtime/health transition persistence %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnRunnableServiceListQuery(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	forbidden := "desired_status='running' AND status IN ('running', 'deploying', 'abnormal')"
	if strings.Contains(source, forbidden) {
		t.Fatalf("%s still owns runnable service list query; move it to internal/server/services", path)
	}
}

func TestFullDoesNotOwnServiceDetailReadPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"service_events WHERE service_id",
		"service_runtime_status WHERE service_id",
		"service_logs WHERE service_id",
		"SELECT source, message, created_at FROM service_logs",
		"SELECT pod_name, phase, ready, restart_count",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service detail read persistence %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnNodeDetailReadPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"accelerator_metrics am",
		"node_diagnostics WHERE node_id",
		"SELECT a.id, a.type, a.vendor, a.model",
		"SELECT check_key, status, severity, message",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node detail read persistence %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnNodeLabelPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "UPDATE nodes SET labels_json") {
		t.Fatalf("%s still owns node label persistence; use db query/store outside cmd handler code", path)
	}
}

func TestFullDoesNotOwnServiceRelationshipListQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"SELECT id FROM service_instances WHERE node_id=? AND deleted_at IS NULL ORDER BY created_at DESC",
		"SELECT id FROM service_instances WHERE template_type=? AND deleted_at IS NULL ORDER BY created_at DESC",
		"collectStringColumn(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service relationship list query %q; move it to internal/server/services", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnNodeAndServiceReadModelQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"node_metrics WHERE node_id",
		"SELECT id, name, status, ip FROM nodes WHERE id",
		"SELECT COUNT(*) FROM service_instances WHERE node_id",
		"SELECT status FROM service_instances WHERE id",
		"SELECT COUNT(*) FROM compute_task_reservations WHERE node_id",
		"ports_json LIKE",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node/service read model query %q; move it to internal/server/nodes or internal/server/services", path, forbidden)
		}
	}
}

func TestFullDoesNotOwnPersistenceOrReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "a.queries.") {
		t.Fatalf("%s still owns persistence/read queries; move them to internal server stores", path)
	}
}

func TestServerDoesNotOwnPersistenceOrReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "a.queries.") {
		t.Fatalf("%s still owns persistence/read queries; move them to internal server stores", path)
	}
}

func TestCmdDoesNotOwnPlatformLogReadQueries(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"SELECT COUNT(*) FROM platform_logs",
			"FROM platform_logs WHERE",
			"GROUP BY severity",
			"ORDER BY log_time DESC LIMIT",
			"scanPlatformLog(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns platform log read query %q; move it to internal/server/observability", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnAlertReadModelQueries(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"FROM alerts WHERE id = ?",
			"FROM alerts WHERE status = ?",
			"WHERE status != 'resolved'",
			"scanAlert(",
			"ORDER BY CASE status WHEN 'open' THEN 0 WHEN 'acknowledged' THEN 1 ELSE 2 END, last_seen_at DESC",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns alert read model query %q; move it to internal/server/observability", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnAlertPersistence(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"SELECT id, dedupe_key, status FROM alerts",
			"SELECT id, status, occurrence_count FROM alerts",
			"UPDATE alerts SET",
			"INSERT INTO alerts",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns alert persistence %q; move it to internal/server/observability", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnPlatformLogSnapshotPersistence(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"DELETE FROM platform_logs",
			"SELECT id, service_id, source, message, created_at FROM service_logs",
			"SELECT id, service_id, node_id, severity, reason, message, source, occurred_at FROM service_events",
			"SELECT id, node_id, check_key, status, severity, message, checked_at FROM node_diagnostics",
			"INSERT OR IGNORE INTO platform_logs",
			"backfillServiceLogs(",
			"insertPlatformLog(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns platform log snapshot persistence %q; move it to internal/server/observability", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnPlatformDeploymentHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handlePlatformDeployOptions(",
			"func (a *app) handlePlatformDeployPlan(",
			"func (a *app) buildControlPlanePlan(",
			"func (a *app) buildAgentPlan(",
			"func (a *app) issueJoinTokenForPlan(",
			"type platformDeployPlanRequest struct {",
			"type platformDeployPlanResponse struct {",
			"type platformDeployTargetOption struct {",
			"type platformDeployCommand struct {",
			"type platformDeployStep struct {",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns platform deployment HTTP concern %q; move it to internal/server/platform", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestResourceTopologyDoesNotOwnReservationReadQueries(t *testing.T) {
	for _, path := range cmdServerFilesMatching(t, "resource_topology*.go") {
		source, ok := optionalSource(t, path)
		if !ok {
			return
		}
		for _, forbidden := range []string{
			"compute_task_reservations",
			"rows.Scan(&id, &taskID",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns reservation read query %q; move it to internal/server/compute", path, forbidden)
			}
		}
	}
}

func TestResourceTopologyDoesNotOwnPersistenceOrReadQueries(t *testing.T) {
	for _, path := range cmdServerFilesMatching(t, "resource_topology*.go") {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if strings.Contains(string(data), "a.queries.") {
			t.Fatalf("%s still owns resource topology persistence/read queries; move them to internal server stores", path)
		}
	}
}

func TestCmdDoesNotOwnResourceTopologyHTTPHandlersOrModels(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleResourceTopology(",
			"type resourceTopologyResponse struct {",
			"type resourceTopologySummary struct {",
			"type resourceTopologyEdge struct {",
			"func buildResourceTopologyEdges(",
			"func summarizeResourceTopology(",
			"func topologyGraphInput(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns resource topology HTTP/model concern %q; move it to internal/server/topology", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnServiceTemplateHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleTemplates(",
			"func (a *app) handleTemplateDetail(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns service template HTTP handler concern %q; move it to internal/server/services", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnDeployTaskReadHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleTasks(",
			"func (a *app) handleTaskDetail(",
			"func taskFromStore(",
			`"/api/v1/tasks", a.withPermission(permTasksView, a.handleTasks)`,
			`"/api/v1/tasks/", a.withPermission(permTasksView, a.handleTaskDetail)`,
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns deploy task read HTTP concern %q; move it to internal/server/services", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnNodeListHTTPHandler(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleNodes(",
			`"/api/v1/nodes", a.withPermission(permNodesView, a.handleNodes)`,
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns node list HTTP concern %q; move it to internal/server/nodes", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnServicesListCreateHTTPHandler(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleServices(",
			`"/api/v1/services", a.withServicesAccess(a.handleServices)`,
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns services list/create HTTP concern %q; move it to internal/server/services", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnServiceDeployValidateHTTPHandler(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleDeployValidate(",
			`"/api/v1/services/deploy/validate", a.withPermission(permServicesDeploy, a.handleDeployValidate)`,
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns service deploy validate HTTP concern %q; move it to internal/server/services", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnServiceRouteHTTPHandler(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleServiceRoute(",
			`"/api/v1/services/", a.withServiceRouteAccess(a.handleServiceRoute)`,
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns service route HTTP concern %q; move it to internal/server/services", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnNodeJoinHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleJoinToken(",
			"func (a *app) handleJoinRecords(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns node join HTTP handler concern %q; move it to internal/server/nodes", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnNodeInstallReportHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleNodeInstallReports(",
			"func (a *app) handleCandidateInstallReports(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns node install-report HTTP handler concern %q; move it to internal/server/nodes", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnNodeDiscoveryHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleNodeDiscoveryScan(",
			"func (a *app) handleNodeDiscoveryJobs(",
			"func (a *app) handleNodeDiscoveryJobRoute(",
			"func (a *app) handleNodeDiscoveryCandidates(",
			"func (a *app) handleNodeDiscoveryCandidateRoute(",
			"func (a *app) handleNodeDiscoveryInvite(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns node discovery HTTP handler concern %q; move it to internal/server/nodes", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnComputeTaskHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleComputeTaskTemplates(",
			"func (a *app) handleComputeTasksOverview(",
			"func (a *app) handleComputeTaskValidate(",
			"func (a *app) handleComputeTasks(",
			"func (a *app) handleComputeTaskRoute(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns compute task HTTP handler concern %q; move it to internal/server/compute", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnComputeQueueHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleComputeQueues(",
			"func (a *app) handleComputeQueueRoute(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns compute queue HTTP handler concern %q; move it to internal/server/compute", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnComputeReservationHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleComputeReservations(",
			"func (a *app) handleNodeComputeReservations(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns compute reservation HTTP handler concern %q; move it to internal/server/compute", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnComputePoolHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleComputePools(",
			"func (a *app) handleComputePoolRoute(",
			"func (a *app) handleComputePoolNodes(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns compute pool HTTP handler concern %q; move it to internal/server/compute", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCmdDoesNotOwnComputeQuotaHTTPHandlers(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"func (a *app) handleComputeQuotas(",
			"func (a *app) handleComputeQuotaRoute(",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns compute quota HTTP handler concern %q; move it to internal/server/compute", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestServerDoesNotOwnDashboardNodeMetricAggregation(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"FROM node_metrics metric",
		"SELECT id FROM node_metrics",
		"cpu_usage_percent, memory_total_bytes",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns dashboard node metric aggregation %q; move it to internal/server/nodes", path, forbidden)
		}
	}
}

func TestComputePoolsDoesNotOwnReadModelQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"SELECT COUNT(*) FROM compute_queues WHERE compute_pool_id",
		"SELECT COUNT(*) FROM service_instances WHERE pool_id",
		"SELECT COUNT(*) FROM compute_tasks WHERE pool_id",
		"compute_task_reservations r",
		"FROM compute_tasks",
		"rows.Scan(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool read model query %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputePoolsDoNotOwnPersistenceOrReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if strings.Contains(string(data), "a.queries.") {
		t.Fatalf("%s still owns compute pool persistence/read queries; move them to internal/server/compute", path)
	}
}

func TestComputeQueuesDoNotOwnPersistenceOrReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_queues.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if strings.Contains(string(data), "a.queries.") {
		t.Fatalf("%s still owns compute queue persistence/read queries; move them to internal/server/compute", path)
	}
}

func TestUserHandlersDoNotOwnIAMPersistence(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"BeginTx",
			"UPDATE users",
			"UPDATE sessions",
			"DELETE FROM sessions",
			"DELETE FROM users",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns IAM persistence %q; move it to internal/server/iam", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUserHandlersDoNotOwnPersistenceOrReadQueries(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(data), "a.queries.") {
			t.Fatalf("%s still owns IAM persistence/read queries; move them to internal/server/iam", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRoleHandlersDoNotOwnRolePersistence(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		source := string(data)
		for _, forbidden := range []string{
			"BeginTx",
			"UPDATE roles",
			"DELETE FROM roles",
			"DeleteRolePermissions",
			"InsertRolePermission",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns role persistence %q; move it to internal/server/iam", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRoleHandlersDoNotOwnPersistenceOrReadQueries(t *testing.T) {
	root := filepath.Join("..", "..", "cmd", "workstation-server")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(data), "a.queries.") {
			t.Fatalf("%s still owns role persistence/read queries; move them to internal/server/iam", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAuthTokensDoNotOwnSessionRevocationPersistence(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "auth_tokens.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"BeginTx",
		"RevokeAllSessionsByUserID",
		"UPDATE users SET token_version",
		"UPDATE sessions SET revoked_at",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns session revocation persistence %q; move it to internal/server/iam", path, forbidden)
		}
	}
}

func TestAuthTokensDoNotOwnPersistenceOrReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "auth_tokens.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if strings.Contains(string(data), "a.queries.") {
		t.Fatalf("%s still owns auth token persistence/read queries; move them to internal/server/iam", path)
	}
}

func TestComputeTasksDoNotOwnOverviewReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_tasks.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"SELECT status, COUNT(*) FROM compute_tasks",
		"COALESCE(error_code, 'UNKNOWN')",
		"GROUP BY status",
		"GROUP BY COALESCE(error_code",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute task overview query %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeTasksDoNotOwnPersistenceOrReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_tasks.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "a.queries.") {
		t.Fatalf("%s still owns compute task persistence/read queries; move them to internal/server/compute", path)
	}
}

func TestComputeSchedulerDoesNotOwnNodeResourceReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_scheduler.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"FROM accelerators",
		"FROM node_metrics",
		"memory_total_bytes FROM node_metrics",
		"SELECT type, COUNT(*) FROM accelerators",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns node resource read query %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeSchedulerDoesNotOwnPersistenceOrReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_scheduler.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "a.queries.") {
		t.Fatalf("%s still owns compute scheduler persistence/read queries; move them to internal/server/compute", path)
	}
}

func TestComputeSchedulerDoesNotOwnGovernanceOrReservationDecisionLogic(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_scheduler.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"global active task limit reached",
		"node active task limit reached",
		"queue active task limit reached",
		"queue is paused",
		"concurrency slot available",
		"queue slot available",
		"insufficient memory",
		"insufficient gpu",
		"insufficient npu",
		"capacity_unknown",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute governance or reservation decision logic %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeSchedulerDoesNotOwnSchedulePreviewDecisionLogic(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_scheduler.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"not in target compute pool",
		"not requested node",
		"control-plane node cannot run compute tasks",
		"node is not online",
		"node scheduling is disabled",
		"node is not ready in k3s",
		"required accelerator not found",
		"requested node not found",
		"matched selected node",
		"no feasible node",
		"template.enabled",
		"parameters.valid",
		"node.exists",
		"node.available",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute schedule preview decision logic %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeTasksDoNotOwnTaskRequestNormalizationOrTemplatePreparation(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_tasks.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"default compute queue is missing",
		"compute queue not found",
		"task compute pool conflicts with selected queue",
		"selected node is outside the queue compute pool",
		"compute pool is not active",
		"invalid scheduling_mode",
		"node_id is required for node scheduling",
		"pool_id is required for pool scheduling",
		"compute task template not found",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns task request normalization/template preparation concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeQuotasDoNotOwnConflictReadQuery(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"FROM compute_quota_policies",
		"id <> ?",
		"query +=",
		"QueryRowContext(ctx, query",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns quota conflict read query %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeQuotasDoNotOwnPersistenceOrReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quotas.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "a.queries.") {
		t.Fatalf("%s still owns compute quota persistence/read queries; move them to internal/server/compute", path)
	}
}

func TestComputeWorkerDoesNotOwnTaskStartTransaction(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_worker.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"BeginTx",
		"WithTx(tx)",
		"CreateComputeTaskReservation",
		"CreateComputeTaskRun",
		"qtx.UpdateComputeTaskState",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute task start transaction %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeWorkerDoesNotOwnPersistenceOrReadQueries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_worker.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	if strings.Contains(source, "a.queries.") {
		t.Fatalf("%s still owns compute worker persistence/read queries; move them to internal/server/compute", path)
	}
}

func TestComputeWorkerDoesNotOwnWorkerLifecycleOrTimeoutOrchestration(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_worker.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) refreshComputeTasksOnce(",
		"func (a *app) scheduleQueuedComputeTasksOnce(",
		"func (a *app) releaseTerminalComputeTaskReservations(",
		"func (a *app) releaseComputeTaskReservations(",
		"func (a *app) recoverTimedOutComputeTasks(",
		"func (a *app) markQueuedComputeTaskTimedOut(",
		"func (a *app) failTimedOutComputeTask(",
		"func (a *app) releaseOrphanComputeTaskReservations(",
		"func (a *app) refreshComputeTask(",
		"func (a *app) latestActiveComputeTaskRun(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute worker lifecycle orchestration %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeWorkerDoesNotOwnTaskProcessingOrchestration(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_worker.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"StartQueuedComputeTaskRun(",
		".Submit(ctx, computeRunSpec{",
		"computeQueueGovernanceAvailability(",
		"computeQuotaAvailabilityForTask(",
		"computeGovernanceAvailability(",
		"computePoolGovernanceAvailability(",
		"computeReservationAvailability(",
		"func computeRunOutcome(",
		"func serverComputeRunResult(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute task processing orchestration %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeWorkerDoesNotOwnProcessorBridgeOrNodeSelectorHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_worker.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) processComputeTaskNow(",
		"func (a *app) computeTaskNodeSelector(",
		"func (a *app) processComputeTaskNowOnly(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute processor bridge helper %q; move it to the dedicated compute worker processor adapter", path, forbidden)
		}
	}
}

func TestComputeRunnerDoesNotOwnK3sRunnerRuntime(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_runner.go")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"type k3sComputeJobRunner struct",
		"type fakeComputeJobRunner struct",
		"func (r k3sComputeJobRunner) Submit",
		"func (r k3sComputeJobRunner) Refresh",
		"func (r k3sComputeJobRunner) Run",
		"func (r k3sComputeJobRunner) Cancel",
		"func (r k3sComputeJobRunner) waitForJob",
		"func (r k3sComputeJobRunner) podSnapshot",
		"func (r k3sComputeJobRunner) podSnapshotForJob",
		"func (r k3sComputeJobRunner) jobLogs",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute runner runtime %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputePoolsDoNotOwnNodeReplacementTransaction(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"BeginTx",
		"WithTx(tx)",
		"RemoveAllComputePoolNodes",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool node replacement transaction %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputePoolsDoNotOwnPoolGuardDecisionLogic(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pools.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		`code: "POOL_NOT_ACTIVE"`,
		`code: "CONTROL_PLANE_PROTECTED"`,
		`code: "NODE_HAS_ACTIVE_RESERVATION"`,
		"compute pool active task limit reached",
		"compute pool slot available",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute pool guard or governance decision logic %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputePoolsUseInternalDeletionGuardEvaluation(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_pool_management_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	start := strings.Index(source, "func (a *app) deleteComputePool(")
	if start < 0 {
		t.Fatalf("%s missing deleteComputePool", path)
	}
	rest := source[start:]
	end := strings.Index(rest, "\nfunc computePoolHTTPError")
	if end < 0 {
		t.Fatalf("%s missing computePoolDeleteReferences delimiter after deleteComputePool", path)
	}
	deleteSource := rest[:end]
	if strings.Contains(deleteSource, "if id == defaultComputePoolID") {
		t.Fatalf("%s still owns inline default-pool deletion branching; use internal/server/compute deletion guard", path)
	}
	if strings.Contains(deleteSource, "if count > 0") {
		t.Fatalf("%s still owns inline pool-empty deletion branching; use internal/server/compute deletion guard", path)
	}
}

func TestNodeDiscoveryUsesInternalSchedulingDecisionEvaluation(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "node_discovery.go")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	start := strings.Index(source, "func (a *app) setNodeSchedulingState(")
	if start < 0 {
		t.Fatalf("%s missing setNodeSchedulingState", path)
	}
	rest := source[start:]
	end := strings.Index(rest, "\nfunc nodeSchedulingStateDecisionError")
	if end < 0 {
		t.Fatalf("%s missing nodeSchedulingStateDecisionError delimiter after setNodeSchedulingState", path)
	}
	setStateSource := rest[:end]
	if strings.Contains(setStateSource, "if !ok {") {
		t.Fatalf("%s still owns inline missing-node scheduling branching; use internal/server/nodes scheduling decision helper", path)
	}
	if strings.Contains(setStateSource, "if isolate && isControlPlaneRole(nodeRole)") {
		t.Fatalf("%s still owns inline control-plane scheduling branching; use internal/server/nodes scheduling decision helper", path)
	}
}

func TestNodeDiscoveryAndAdapterDoNotOwnDiscoveryErrorMapping(t *testing.T) {
	paths := []string{
		filepath.Join("..", "..", "cmd", "workstation-server", "node_discovery.go"),
		filepath.Join("..", "..", "cmd", "workstation-server", "nodes_adapter.go"),
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			t.Fatalf("read %s: %v", path, err)
		}
		source := string(data)
		for _, forbidden := range []string{
			`Code: "INVALID_IP"`,
			`code: "INVALID_IP"`,
			"scan job not found",
		} {
			if strings.Contains(source, forbidden) {
				t.Fatalf("%s still owns discovery error mapping %q; move it to internal/server/nodes", path, forbidden)
			}
		}
	}
}

func TestInternalPackagesDoNotImportCmd(t *testing.T) {
	root := filepath.Join("..", "..", "internal")
	forbiddenImport := `"workstation-cfn/` + `cmd/`
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(data), forbiddenImport) {
			t.Fatalf("internal package imports cmd package: %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
