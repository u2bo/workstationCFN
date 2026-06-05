# Go Layered Architecture Migration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Migrate the Go server and agent from large `package main` implementations into clear internal packages without changing product behavior, API contracts, install scripts, or deployment outputs.

**Architecture:** Keep `cmd/*` as thin entrypoints and move behavior into `internal/agent/*` and `internal/server/*` packages. Migrate incrementally, starting with Agent because it has the clearest boundaries and lowest dependency risk, then introduce server app/httpapi foundations, followed by nodes, compute, services, observability, topology, and platform domains.

**Tech Stack:** Go 1.25, `net/http`, SQLite/sqlc/goose, existing `internal/db`, React/Ant Design frontend contracts, PowerShell/Bash install scripts, `node:test` static tests.

---

## Progress Notes

- 2026-06-04: Continued the node route binding split for discovery/platform onboarding vs. node runtime/agent routes.
  - Added `internal/architecture/routes_nodes_adapter_test.go`, making `cmd/workstation-server/routes_nodes_adapter.go` forbidden from continuing to own discovery, platform onboarding, node detail, and agent runtime bindings in one file.
  - Added `cmd/workstation-server/routes_nodes_discovery_adapter.go` and `routes_nodes_runtime_adapter.go`, then reduced `routes_nodes_adapter.go` to a thin binding coordinator.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new node route adapter files and a smaller ceiling for `routes_nodes_adapter.go`.
  - Verified with `go test ./internal/architecture -run 'TestRoutesNodesAdapterDoesNotOwnMergedDiscoveryNodeAndAgentBindings|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestRoutes|TestNodeDiscovery|TestJoinToken|TestNode|TestComputeQueue|TestComputePool' -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute pool governance split by membership changes vs. governance/default-pool rules.
  - Added `internal/architecture/compute_pools_membership_adapter_test.go`, making `cmd/workstation-server/compute_pools_governance_adapter.go` forbidden from continuing to own node-membership mutations together with pool governance/default-pool helpers.
  - Added `cmd/workstation-server/compute_pool_membership_adapter.go` and `compute_pool_governance_adapter.go`, then reduced `compute_pools_governance_adapter.go` to a minimal compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new pool membership/governance files.
  - Verified with `go test ./internal/architecture -run 'TestComputePoolsGovernanceAdapterDoesNotOwnMembershipAndGovernanceTogether|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestComputePool|TestComputeTask|TestComputeQueue|TestComputeQuota|TestRoutes' -count=1 -timeout=60s`.

- 2026-06-04: Continued the permission constant split by domain-alias groups.
  - Added `internal/architecture/permissions_constants_adapter_test.go`, making `cmd/workstation-server/permissions.go` forbidden from continuing to own the merged permission constant bucket.
  - Added `cmd/workstation-server/permissions_dashboard_adapter.go`, `permissions_nodes_services_adapter.go`, `permissions_compute_adapter.go`, and `permissions_ops_access_adapter.go`, then reduced `permissions.go` to a minimal compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new permission alias files and a 500-byte ceiling for `permissions.go`.
  - Verified with `go test ./internal/architecture -run 'TestPermissionsGoDoesNotOwnMergedPermissionConstantBucket|TestPermissionsGoDoesNotOwnRuntimeOrAccessMiddleware|TestPermissionsDoesNotOwnBuiltinRoleSeedsOrCatalog|TestCmdPackagesStayThin' -count=1 -timeout=60s` and the targeted server permission/route suite below before the full verification run.

- 2026-06-04: Continued the compute route binding split for scheduler, resource-management, and task route groups.
  - Added `internal/architecture/routes_compute_adapter_test.go`, making `cmd/workstation-server/routes_compute_adapter.go` forbidden from continuing to own the merged scheduler-policy, reservation, pool, queue, quota, and task route binding blocks.
  - Added `cmd/workstation-server/routes_compute_scheduler_adapter.go`, `routes_compute_resources_adapter.go`, and `routes_compute_tasks_adapter.go`, then reduced `routes_compute_adapter.go` to a thin binding coordinator.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new compute route adapter files and a smaller ceiling for `routes_compute_adapter.go`.
  - Verified with `go test ./internal/architecture -run 'TestRoutesComputeAdapterDoesNotOwnMergedSchedulerResourceAndTaskBindings|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestRoutes|TestComputeTask|TestComputeQueue|TestComputeQuota|TestComputePool' -count=1 -timeout=60s`.

- 2026-06-04: Continued the service model adapter split for template mapping and service-instance assembly.
  - Extended `internal/architecture/server_remaining_helpers_test.go`, making `cmd/workstation-server/server_service_models_adapter.go` forbidden from continuing to own service template mapping together with service-instance response assembly.
  - Added `cmd/workstation-server/service_template_model_adapter.go` and `service_instance_model_adapter.go`, then reduced `server_service_models_adapter.go` to a minimal compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new service model files and a 500-byte ceiling for `server_service_models_adapter.go`.
  - Verified with `go test ./internal/architecture -run 'TestServerServiceModelsAdapterDoesNotOwnTemplateAndServiceAssemblyTogether|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestService|TestP0Service|TestGoControlPlaneAuthTemplatesAndEmptyState|TestRoutes' -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute pool summary split for pool resource aggregation and task/reservation store converters.
  - Extended `internal/architecture/compute_pools_summary_helpers_test.go`, making `cmd/workstation-server/compute_pools_summary_adapter.go` forbidden from continuing to own pool resource-summary aggregation together with task/reservation store conversion helpers.
  - Added `cmd/workstation-server/compute_pool_resource_summary_adapter.go` and `compute_task_store_model_adapter.go`, then reduced `compute_pools_summary_adapter.go` to a minimal compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new pool summary files and a 500-byte ceiling for `compute_pools_summary_adapter.go`.
  - Verified with `go test ./internal/architecture -run 'TestComputePoolsSummaryAdapterDoesNotOwnSummaryAndTaskStoreConvertersTogether|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestComputePool|TestComputeTask|TestComputeQueue|TestResourceTopology' -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute queue read-adapter split for list/detail entrypoints, queue read-model assembly, and queue task-read helpers.
  - Extended `internal/architecture/compute_queues_read_models_test.go`, making `cmd/workstation-server/compute_queues_read_adapter.go` forbidden from continuing to own queue list/detail entrypoints, queue summary/read-model assembly, and queue task-read helpers.
  - Added `cmd/workstation-server/compute_queue_detail_adapter.go`, `compute_queue_read_model_adapter.go`, and `compute_queue_task_read_adapter.go`, then reduced `compute_queues_read_adapter.go` to a minimal compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new queue read files and a 500-byte ceiling for `compute_queues_read_adapter.go`.
  - Verified with `go test ./internal/architecture -run 'TestComputeQueuesReadAdapterDoesNotOwnDetailSummaryOrTaskReadHelpers|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestComputeQueue|TestComputeTask|TestComputeQuota|TestComputePool|TestResourceTopology' -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute quota read-adapter split for list/detail entrypoints, quota read-model assembly, and usage/blocked-task expansion.
  - Extended `internal/architecture/compute_quotas_model_helpers_test.go`, making `cmd/workstation-server/compute_quotas_read_adapter.go` forbidden from continuing to own quota list/detail entrypoints, quota read-model assembly, usage lookup, and blocked-task expansion.
  - Added `cmd/workstation-server/compute_quota_detail_adapter.go`, `compute_quota_read_model_adapter.go`, and `compute_quota_usage_read_adapter.go`, then reduced `compute_quotas_read_adapter.go` to a minimal compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new quota read files and reduced the `compute_quotas_read_adapter.go` ceiling from 4500 bytes to 500 bytes.
  - Verified with `go test ./internal/architecture -run 'TestComputeQuotasReadAdapterDoesNotOwnStoreOrModelHelpers|TestComputeQuotasReadAdapterDoesNotOwnReadEntryAssemblerOrBlockedTaskExpansion|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestComputeQuota|TestComputeTask|TestComputeQueue|TestComputePool|TestResourceTopology' -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute task read-adapter split for detail entrypoints, task read models, and queue/reservation reads.
  - Extended `internal/architecture/compute_tasks_model_helpers_test.go`, making `cmd/workstation-server/compute_tasks_read_adapter.go` forbidden from continuing to own the task detail entrypoint, shared task read-model assembler, queue-position/wait helpers, and reservation-read helpers.
  - Added `cmd/workstation-server/compute_task_detail_adapter.go`, `compute_task_read_model_adapter.go`, and `compute_task_queue_reservation_adapter.go`, then reduced `compute_tasks_read_adapter.go` to a minimal compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new task read files and reduced the `compute_tasks_read_adapter.go` ceiling from 5500 bytes to 500 bytes.
  - Verified with `go test ./internal/architecture -run 'TestComputeTasksReadAdapterDoesNotOwnModelOrJSONHelpers|TestComputeTasksReadAdapterDoesNotOwnDetailAssemblerOrQueueReservationReads|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestComputeTask|TestComputeQueue|TestComputeQuota|TestComputePool|TestSchedulerPolicy' -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute scheduler split for preview flow and shared scheduler models.
  - Extended `internal/architecture/compute_scheduler_helpers_test.go`, making `cmd/workstation-server/compute_scheduler.go` forbidden from continuing to own the scheduler preview entrypoint plus the shared resource-request, node-capacity, reservation-usage, scheduler-config, and preview model bucket.
  - Added `cmd/workstation-server/compute_scheduler_models.go` and `compute_schedule_preview_adapter.go`, then reduced `compute_scheduler.go` to a minimal compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new scheduler files and reduced the `compute_scheduler.go` ceiling from 5000 bytes to 500 bytes.
  - Verified with `go test ./internal/architecture -run 'TestComputeSchedulerDoesNotOwnConfigurationResourceOrMappingHelpers|TestComputeSchedulerDoesNotOwnPreviewFlowOrSharedSchedulerModels|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestComputeTask|TestComputeQueue|TestComputeQuota|TestComputePool|TestSchedulerPolicy' -count=1 -timeout=60s`.

- 2026-06-04: Continued the service lifecycle adapter split for detail assembly, runtime refresh, and health loop coordination.
  - Extended `internal/architecture/services_lifecycle_adapter_test.go`, making `cmd/workstation-server/services_lifecycle_adapter.go` forbidden from continuing to own service detail assembly, health-loop orchestration, runtime refresh iteration, runtime state transition, and health transition helpers.
  - Added `cmd/workstation-server/services_detail_adapter.go`, `services_runtime_refresh_adapter.go`, and `services_health_loop_adapter.go`, then reduced `services_lifecycle_adapter.go` to a minimal compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new lifecycle-focused adapter files and a 500-byte ceiling for `services_lifecycle_adapter.go`.
  - Verified with `go test ./internal/architecture -run 'TestServicesLifecycleAdapterDoesNotOwnRuntimeOrHealthHelpers|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestService|TestP0Service|TestGoControlPlaneAuthTemplatesAndEmptyState' -count=1 -timeout=60s`.

- 2026-06-04: Continued the final `server.go` shared-type bucket cleanup.
  - Added `internal/architecture/server_remaining_helpers_test.go` coverage that now forbids `cmd/workstation-server/server.go` from continuing to own the merged auth-user alias, template model, envelope/error response structs, HTTP error type, and SQL scanner interface bucket.
  - Added `cmd/workstation-server/auth_user_alias.go`, `api_template_model.go`, `server_response_model.go`, `server_error_model.go`, and `server_db_adapter.go`, then reduced `server.go` to a minimal compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new focused files and reduced the `server.go` ceiling from 18000 bytes to 500 bytes.
  - Verified with `go test ./internal/architecture -run 'TestServerDoesNotOwnSharedTypeBuckets|TestServerDoesNotOwnRemainingHTTPOrModelHelpers|TestCmdPackagesStayThin' -count=1 -timeout=60s` and `go test ./cmd/workstation-server -run 'TestLogin|TestRoutes|TestService|TestUser|TestRole|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType' -count=1 -timeout=60s`.

- 2026-06-04: Finished shrinking the remaining compute quota shell by moving the quota request model out of `compute_quotas.go`.
  - Added `internal/architecture/compute_quotas_adapter_test.go`, making `cmd/workstation-server/compute_quotas.go` forbidden from continuing to own the quota request model.
  - Added `cmd/workstation-server/compute_quota_request_models.go`, then reduced `compute_quotas.go` from 667 bytes to 13 bytes.
  - Tightened `internal/architecture/architecture_test.go` with a size ceiling for the new quota request model file and reduced the `compute_quotas.go` ceiling from 10000 bytes to 500 bytes.
  - Verified with `go test ./internal/architecture -run 'TestComputeQuotasAdapterDoesNotOwnQuotaRequestModel|TestComputeQuotasDoNotOwnManagementLifecycleHelpers|TestComputeQuotasDoNotOwnQuotaGovernanceChecks' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeQuota|TestComputeTask|TestComputePool|TestSchedulerPolicy' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the compute pools split for request models, list assembly, and pool model helpers.
  - Added `internal/architecture/compute_pools_adapter_test.go`, making `cmd/workstation-server/compute_pools.go` forbidden from continuing to own the merged pool request model, list handler assembly, store/DB model mapping, request/domain mapping, and display helper concerns.
  - Added `cmd/workstation-server/compute_pool_request_models.go`, `compute_pools_list_adapter.go`, and `compute_pool_model_adapter.go`, then reduced `compute_pools.go` from 3947 bytes to 802 bytes.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new compute pool files and reduced the `compute_pools.go` ceiling from 9000 bytes to 1200 bytes.
  - Verified with `go test ./internal/architecture -run 'TestComputePoolsAdapterDoesNotOwnMergedListModelOrRequestHelpers|TestComputePoolsDoNotOwnMembershipOrGovernanceAdapters|TestComputePoolsDoNotOwnPoolMutations|TestComputePoolsDoNotOwnNodeReplacementTransaction|TestComputePoolsDoNotOwnPoolGuardDecisionLogic' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputePool|TestComputeTask|TestComputeQuota|TestSchedulerPolicy|TestResourceTopology' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the compute tasks split for request models and task-request preparation helpers.
  - Added `internal/architecture/compute_tasks_request_adapter_test.go`, making `cmd/workstation-server/compute_tasks.go` forbidden from continuing to own the merged task request models plus request preparation, normalization, queue resolution, and request-validation error mapping helpers.
  - Added `cmd/workstation-server/compute_task_request_models.go` and `compute_task_request_adapter.go`, then reduced `compute_tasks.go` from 2671 bytes to 13 bytes.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new compute task request files and a 500-byte ceiling for the old compatibility shell.
  - Verified with `go test ./internal/architecture -run 'TestComputeTasksAdapterDoesNotOwnMergedRequestModelsOrPreparationHelpers|TestComputeTasksDoNotOwnTaskRequestNormalizationOrTemplatePreparation|TestComputeTasksDoNotOwnReadModelAssemblers|TestComputeTasksDoNotOwnTaskSubmissionMutations' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeTask|TestComputeQueue|TestComputePool|TestComputeQuota|TestSchedulerPolicy' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the control-plane routes adapter split for observability, service, and access binding groups.
  - Extended `internal/architecture/routes_adapter_bindings_test.go`, making `cmd/workstation-server/routes_adapter.go` forbidden from continuing to own the observability/topology, service/task, and users/roles permission-wrapped route binding blocks.
  - Added `cmd/workstation-server/routes_observability_adapter.go`, `routes_services_adapter.go`, and `routes_access_adapter.go`, then reduced `routes_adapter.go` from 4574 bytes to 3457 bytes so it now focuses on thin control-plane assembly.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new route binding adapter files.
  - Verified with `go test ./internal/architecture -run 'TestRoutesAdapterDoesNotOwnNodeOrComputeBindingBlocks|TestRoutesAdapterDoesNotOwnServiceOpsOrAccessBindingBlocks|TestServerDoesNotOwnRoutesAdapterMethod' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestRoutes|TestService|TestRole|TestUser|TestLogin|TestNodeDiscovery|TestComputeTask' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the API models split for node, service, and log response models.
  - Added `internal/architecture/api_models_adapter_test.go`, making `cmd/workstation-server/api_models.go` forbidden from continuing to own the merged node, service, and log API model definitions in one file.
  - Added `cmd/workstation-server/api_node_model.go`, `api_service_model.go`, and `api_log_model.go`, then reduced `api_models.go` from 4705 bytes to 13 bytes.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new API model files and a 500-byte ceiling for the old compatibility shell.
  - Verified with `go test ./internal/architecture -run 'TestAPIModelsAdapterDoesNotOwnMergedNodeServiceLogModels' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestNode|TestService|TestGoControlPlaneAgentNodeAndServiceLifecycle|TestResourceTopology' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the runtime misc adapter split for deploy-request normalization and host-port checks.
  - Added `internal/architecture/runtime_misc_adapter_test.go`, making `cmd/workstation-server/runtime_misc_adapter.go` forbidden from continuing to own deploy-request normalization, dashboard incident residue, and host-port availability helpers.
  - Added `cmd/workstation-server/services_deploy_request_adapter.go` and `services_port_adapter.go`, then reduced `runtime_misc_adapter.go` from 3461 bytes to 13 bytes while deleting the now-unused `dashboardIncidents` dead code.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new service deploy request/port adapter files and a 500-byte ceiling for the old compatibility shell.
  - Verified with `go test ./internal/architecture -run 'TestRuntimeMiscAdapterDoesNotOwnDeployOrDashboardHelpers|TestFullDoesNotOwnRemainingRuntimeHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestService|TestP0Service|TestGoControlPlaneAuthTemplatesAndEmptyState|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the resource topology adapter split for loader construction and domain snapshots.
  - Added `internal/architecture/resource_topology_adapter_shell_test.go`, making `cmd/workstation-server/resource_topology_adapter.go` forbidden from continuing to own the topology handler/loader factory and the pools, queues, quota, nodes, services, tasks, reservations, and alerts loader functions.
  - Added `cmd/workstation-server/resource_topology_factory_adapter.go`, `resource_topology_compute_adapter.go`, `resource_topology_workloads_adapter.go`, and `resource_topology_runtime_adapter.go`, then reduced `resource_topology_adapter.go` from 4521 bytes to 13 bytes.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new resource topology adapter files and a 500-byte ceiling for the old compatibility shell.
  - Verified with `go test ./internal/architecture -run 'TestResourceTopologyAdapterDoesNotOwnTopologyLoaderOrDomainLoaders|TestResourceTopologyAdapterDoesNotOwnLoaderOrObjectMappingHelpers|TestResourceTopologyDoesNotOwnReservationReadQueries|TestResourceTopologyDoesNotOwnPersistenceOrReadQueries|TestCmdDoesNotOwnResourceTopologyHTTPHandlersOrModels' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestResourceTopology|TestGoControlPlaneAgentNodeAndServiceLifecycle|TestComputePool|TestComputeQuota|TestComputeTask' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the k3s/platform adapter split for status checks, runtime collection, and join-command bridges.
  - Added `internal/architecture/k3s_platform_adapter_test.go`, making `cmd/workstation-server/k3s_platform_adapter.go` forbidden from continuing to own k3s status, kubectl timeout execution, runtime snapshot collection, and join/platform helper concerns.
  - Added `cmd/workstation-server/k3s_status_adapter.go`, `k3s_checker_adapter.go`, `k3s_runtime_collector_adapter.go`, and `k3s_join_platform_adapter.go`, then reduced `k3s_platform_adapter.go` from 4771 bytes to 13 bytes.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new k3s/platform adapter files and a 500-byte ceiling for the old compatibility shell.
  - Verified with `go test ./internal/architecture -run 'TestK3sPlatformAdapterDoesNotOwnK3sOrPlatformHelpers|TestFullDoesNotOwnK3sPlatformHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestDefaultK3sCheckerTimesOutHungKubectl|TestJoinCommandGeneratesSafeCommandsForAllSupportedNodeTypes|TestAgentK3sJoinConfigIsFetchedViaPlatformJoinToken|TestParseKubectlPodJSONCapturesWaitingReasonAndMessage|TestParseKubectlPodJSONCapturesReadyConditionReasonWhenContainerIsRunning|TestSchedulerStatusUsesLiveK3sNodeSnapshot|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType|TestGoControlPlaneAgentNodeAndServiceLifecycle' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the agent-reporting adapter split for auth, heartbeat, metrics, accelerator, and diagnostics bridges.
  - Added `internal/architecture/nodes_agent_reporting_adapter_test.go`, making `cmd/workstation-server/nodes_agent_reporting_adapter.go` forbidden from continuing to own the agent heartbeat, metrics, accelerator, diagnostics, and token-auth entrypoints.
  - Added `cmd/workstation-server/nodes_agent_auth_adapter.go`, `nodes_agent_heartbeat_adapter.go`, `nodes_agent_metrics_adapter.go`, `nodes_agent_accelerators_adapter.go`, and `nodes_agent_diagnostics_adapter.go`, then reduced `nodes_agent_reporting_adapter.go` from 4517 bytes to 13 bytes.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new node agent reporting adapter files and a 500-byte ceiling for the old compatibility shell.
  - Verified with `go test ./internal/architecture -run 'TestNodesAgentReportingAdapterDoesNotOwnAgentReportEntryPoints|TestNodesAgentAdapterDoesNotOwnRuntimeLifecycleHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestNode|TestAgent|TestJoinToken|TestControlPlaneNodeCannotBeDeleted|TestGoControlPlaneAgentNodeAndServiceLifecycle' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the compute quota adapter split for validation flow and task-governance availability.
  - Added `internal/architecture/compute_quotas_validation_adapter_test.go` and `compute_quotas_governance_adapter_test.go`, making `cmd/workstation-server/compute_quotas_validation_adapter.go` and `compute_quotas_governance_adapter.go` forbidden from continuing to own quota validation, request/domain mapping, error translation, quota availability evaluation, and policy-check mapping logic.
  - Added `cmd/workstation-server/compute_quota_request_validation_adapter.go`, `compute_quota_request_model_adapter.go`, `compute_quota_error_adapter.go`, `compute_quota_availability_adapter.go`, and `compute_quota_policy_check_adapter.go`, then reduced `compute_quotas_validation_adapter.go` from 5888 bytes to 13 bytes and `compute_quotas_governance_adapter.go` from 5262 bytes to 13 bytes.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new compute quota adapter files and 500-byte ceilings for the old compatibility shells.
  - Verified with `go test ./internal/architecture -run 'TestComputeQuotasValidationAdapterDoesNotOwnQuotaValidationFlow|TestComputeQuotasGovernanceAdapterDoesNotOwnQuotaAvailabilityFlow|TestComputeQuotasDoNotOwnManagementLifecycleHelpers|TestComputeQuotasDoNotOwnQuotaGovernanceChecks' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeQuota|TestComputeTask|TestRole|TestUser|TestResourceTopology' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the service deploy adapter split for validation probes and execution entrypoints.
  - Extended `internal/architecture/services_deploy_validation_helpers_test.go`, making `cmd/workstation-server/services_deploy_validation_adapter.go` forbidden from re-owning pool validation, external model reachability probing, internal Ollama availability probing, and the stale local pool-candidate type.
  - Extended `internal/architecture/services_deploy_execution_adapter_test.go`, making `cmd/workstation-server/services_deploy_execution_adapter.go` forbidden from re-owning the high-level `createService` and `serviceAction` orchestration entrypoints.
  - Added `cmd/workstation-server/services_deploy_pool_validation_adapter.go`, `services_deploy_dependency_probe_adapter.go`, `services_create_adapter.go`, and `services_action_adapter.go`, then reduced `services_deploy_validation_adapter.go` from 5014 bytes to 2164 bytes and `services_deploy_execution_adapter.go` from 4959 bytes to 1319 bytes.
  - Tightened `internal/architecture/architecture_test.go` with size ceilings for the new service deploy adapter files so the split cannot silently regress.
  - Verified with `go test ./internal/architecture -run 'TestServicesDeployValidationAdapterDoesNotOwnPoolOrDependencyChecks|TestServicesDeployExecutionAdapterDoesNotOwnCreateOrActionEntryPoints|TestServicesDeployValidationAdapterDoesNotOwnSelectionHelpers|TestServicesDeployValidationAdapterDoesNotOwnValidationRuleAssembly|TestServicesDeployExecutionAdapterDoesNotOwnDeploymentOrActionCompletion|TestServicesDeployExecutionAdapterDoesNotOwnDeploymentRequestAssembly' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestService|TestP0Service|TestGoControlPlaneAuthTemplatesAndEmptyState|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Reduced `full.go` to a final compatibility shell.
  - Tightened `internal/architecture/architecture_test.go` so `cmd/workstation-server/full.go` must now stay under a 1000-byte migration ceiling.
  - Added `cmd/workstation-server/api_models.go` and `cmd/workstation-server/deploy_runtime_types.go`, moving the remaining shared API structs, deploy/runtime interfaces, request types, and k3s/runtime constants out of `full.go`.
  - Reduced `cmd/workstation-server/full.go` from 5404 bytes to a minimal `package main` shell, while preserving all existing references through the new focused files.
  - Verified with `go test ./internal/architecture -run 'TestCmdPackagesStayThin' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestNode|TestService|TestComputeTask|TestComputePool|TestComputeQuota|TestResourceTopology|TestRoutes' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the compute quota store/model helper cleanup out of `compute_quotas_read_adapter.go`.
  - Added `internal/architecture/compute_quotas_model_helpers_test.go`, making quota policy store adapters, quota model conversion helpers, and shared nullable/int helper functions forbidden inside `cmd/workstation-server/compute_quotas_read_adapter.go`.
  - Added `cmd/workstation-server/compute_quotas_model_adapter.go`, moving quota policy store/model helpers out of `compute_quotas_read_adapter.go`.
  - Reduced `cmd/workstation-server/compute_quotas_read_adapter.go` from 7482 bytes to 4110 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_quotas_read_adapter.go` must now stay under a 4500-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputeQuotasReadAdapterDoesNotOwnStoreOrModelHelpers|TestComputeQuotasDoNotOwnReadModelAssemblers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeQuotaPolicyCRUD|TestComputeQuotaPolicyValidation|TestComputeQuotaKeepsTaskQueuedWhenUserGPUQuotaIsFull|TestComputeQuotaBlocksTaskWhenRequestExceedsUserGPUQuota|TestComputeQuotaUsesQueueAndPoolScopes|TestComputeTask|TestResourceTopology|TestRole|TestUser' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the control-plane route binding cleanup out of `routes_adapter.go`.
  - Added `internal/architecture/routes_adapter_bindings_test.go`, making inline node-route and compute-route binding logic forbidden inside `cmd/workstation-server/routes_adapter.go`.
  - Added `cmd/workstation-server/routes_nodes_adapter.go` and `cmd/workstation-server/routes_compute_adapter.go`, moving the bulky node/platform/agent and compute route binding groups out of `routes_adapter.go`.
  - Reduced `cmd/workstation-server/routes_adapter.go` from 8154 bytes to 4574 bytes, and tightened `internal/architecture/architecture_test.go` so `routes_adapter.go` must now stay under a 5000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestRoutesAdapterDoesNotOwnNodeOrComputeBindingBlocks|TestServerDoesNotOwnRoutesAdapterMethod' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestRoutes|TestLogin|TestNodeDiscovery|TestJoinToken|TestComputeTask|TestComputeQueue|TestComputeQuota|TestComputePool|TestRole|TestUser' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Split the node join/discovery bridge adapter into focused route-support adapters.
  - Added `internal/architecture/nodes_join_discovery_bridge_adapter_test.go`, making `cmd/workstation-server/nodes_join_discovery_bridge_adapter.go` forbidden from continuing to own join-token, k3s join-config, discovery job, and discovery candidate bridge logic; the guard treats the file being deleted as success.
  - Added `cmd/workstation-server/nodes_join_token_adapter.go`, `cmd/workstation-server/nodes_discovery_jobs_adapter.go`, and `cmd/workstation-server/nodes_discovery_candidates_adapter.go`, then deleted `cmd/workstation-server/nodes_join_discovery_bridge_adapter.go`.
  - Verified with `go test ./internal/architecture -run 'TestNodesJoinDiscoveryBridgeAdapterDoesNotOwnJoinOrDiscoveryBridges|TestNodesHandlersAdapterDoesNotOwnInlineJoinOrDiscoveryLogic' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType|TestAgentK3sJoinConfigIsFetchedViaPlatformJoinToken|TestDiscoveryCandidatesListPagination|TestDiscoveryCandidatesListDefaultsToLatestScanPlusManualCandidates|TestNodeDiscoveryScan|TestNodeDiscoveryInvite|TestNodeDiscoveryCancelScanJob' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the compute task model/json helper cleanup out of `compute_tasks_read_adapter.go`.
  - Added `internal/architecture/compute_tasks_model_helpers_test.go`, making task reservation/template read-model helpers and shared JSON helpers forbidden inside `cmd/workstation-server/compute_tasks_read_adapter.go`.
  - Added `cmd/workstation-server/compute_tasks_model_adapter.go`, moving task reservation/template adapters plus shared JSON helpers out of `compute_tasks_read_adapter.go`.
  - Reduced `cmd/workstation-server/compute_tasks_read_adapter.go` from 8550 bytes to 4942 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_tasks_read_adapter.go` must now stay under a 5500-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputeTasksReadAdapterDoesNotOwnModelOrJSONHelpers|TestComputeTasksDoNotOwnReadModelAssemblers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeTask|TestComputeQueue|TestComputeQuota|TestPoolConcurrencyLimitKeepsSecondTaskQueued|TestComputePoolDetailIncludesReservationsAndRecentTasks' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the compute pool summary/store-helper cleanup out of `compute_pools_read_adapter.go`.
  - Added `internal/architecture/compute_pools_summary_helpers_test.go`, making pool resource-summary assembly, duplicate pool-node mappers, reservation/task store adapters, and pool-specific time/null helpers forbidden inside `cmd/workstation-server/compute_pools_read_adapter.go`.
  - Added `cmd/workstation-server/compute_pools_summary_adapter.go`, moving pool resource-summary assembly plus reservation/task store mapping out of `compute_pools_read_adapter.go`.
  - Rewired `cmd/workstation-server/compute_pools_read_adapter.go` and `cmd/workstation-server/compute_pools_governance_adapter.go` to reuse the shared `computeNodeRecordFromStore` mapper instead of keeping duplicate pool-node mapping helpers.
  - Updated `cmd/workstation-server/compute_worker_read_adapter.go`, `cmd/workstation-server/compute_tasks_read_adapter.go`, and `cmd/workstation-server/compute_scheduler_resources_adapter.go` to reuse the shared `sqlNullIntPtrValue` / `isoMillisPtrValue` helpers after removing pool-local duplicates.
  - Reduced `cmd/workstation-server/compute_pools_read_adapter.go` from 8795 bytes to 2185 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_pools_read_adapter.go` must now stay under a 3000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputePoolsReadAdapterDoesNotOwnSummaryOrStoreHelpers|TestComputePoolsDoNotOwnReadModelAssemblers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputePoolCRUDProtectsDefaultPool|TestComputePoolDeleteRejectsPoolReferences|TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode|TestPoolConcurrencyLimitKeepsSecondTaskQueued|TestComputePoolDetailIncludesReservationsAndRecentTasks|TestWorkerNodeRegistersIntoDefaultComputePool|TestComputeTask|TestSchedulerStatusUsesLiveK3sNodeSnapshot' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the permission middleware cleanup out of `permissions.go`.
  - Added `internal/architecture/permissions_access_adapter_test.go`, making permission runtime helpers and route-access middleware forbidden inside `cmd/workstation-server/permissions.go`.
  - Added `cmd/workstation-server/permissions_runtime_adapter.go` and `cmd/workstation-server/permissions_access_adapter.go`, moving permission checks plus nodes/services/tasks/users/roles access middleware out of `permissions.go`.
  - Reduced `cmd/workstation-server/permissions.go` from 8835 bytes to 2507 bytes, and tightened `internal/architecture/architecture_test.go` so `permissions.go` must now stay under a 3000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestPermissionsGoDoesNotOwnRuntimeOrAccessMiddleware|TestPermissionsDoesNotOwnBuiltinRoleSeedsOrCatalog' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestLogin|TestRole|TestUser|TestAuth|TestComputeQueue|TestComputeQuota|TestComputePool|TestComputeTask|TestControlPlaneNodeCannotBeDeleted' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the route-permission resolution migration out of `permissions_access_adapter.go`.
  - Added `internal/server/iam/codes.go` and `internal/server/iam/route_permissions.go`, making the IAM package the source of truth for permission codes used by route-access decisions and for the route-to-permission resolver functions themselves.
  - Added `internal/server/iam/route_permissions_test.go` and `internal/architecture/permissions_route_access_bridge_test.go`, so route-permission resolution now has both behavior coverage and a static guard preventing those suffix/path rules from moving back into `cmd/workstation-server/permissions_access_adapter.go`.
  - Rewired `cmd/workstation-server/permissions.go` to alias the IAM permission constants instead of owning literal codes, and reduced `cmd/workstation-server/permissions_access_adapter.go` from 5499 bytes to 1711 bytes by replacing inline suffix/path branching with thin resolver delegation.
  - Tightened `internal/architecture/architecture_test.go` so `permissions_access_adapter.go` must now stay under a 2500-byte migration ceiling, and recalibrated the `permissions.go` ceiling to 3600 bytes to reflect its remaining compatibility role as a constant-alias shim.
  - Verified with `go test ./internal/server/iam -run 'Test.*Permission' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestPermissions.*|TestPermissionsAccessAdapterDoesNotOwnRoutePermissionResolution' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestRole|TestUser|TestComputeTask|TestNodeComputeReservationsAPIReturnsActiveReservationSummary|TestService|TestRoutes' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute scheduler helper cleanup out of `compute_scheduler.go`.
  - Added `internal/architecture/compute_scheduler_helpers_test.go`, making scheduler config loading, governance availability wrappers, resource parsing, reservation availability helpers, and node-record compatibility mapping forbidden inside `cmd/workstation-server/compute_scheduler.go`.
  - Added `cmd/workstation-server/compute_scheduler_governance_adapter.go` and `cmd/workstation-server/compute_scheduler_resources_adapter.go`, moving scheduler policy/config loading, queue/node governance availability wrappers, resource parsing/capacity helpers, reservation availability wrappers, and compute-node store mapping out of `compute_scheduler.go`.
  - Reduced `cmd/workstation-server/compute_scheduler.go` from 9321 bytes to 4138 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_scheduler.go` must now stay under a 5000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputeSchedulerDoesNotOwnConfigurationResourceOrMappingHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeScheduler|TestComputeTasks' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the node detail runtime/metric cleanup out of `nodes_detail_read_adapter.go`.
  - Added `internal/architecture/nodes_detail_runtime_adapter_test.go`, making node detail loading, node deletion, duplicate node-row mapping, and node metric/diagnostic/accelerator helpers forbidden inside `cmd/workstation-server/nodes_detail_read_adapter.go`.
  - Added `cmd/workstation-server/nodes_detail_runtime_adapter.go` and `cmd/workstation-server/nodes_detail_metrics_adapter.go`, moving node detail/delete flows and node metric/diagnostic/accelerator loaders out of `nodes_detail_read_adapter.go`.
  - Rewired `cmd/workstation-server/services_deploy_pool_selection_adapter.go` to reuse the shared `computeNodeRecordFromStore` mapper instead of keeping a duplicate `nodeFromComputePoolRecord` helper in the node-detail adapter.
  - Reduced `cmd/workstation-server/nodes_detail_read_adapter.go` from 9065 bytes to 3554 bytes, and tightened `internal/architecture/architecture_test.go` so `nodes_detail_read_adapter.go` must now stay under a 4000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestNodesDetailReadAdapterDoesNotOwnRuntimeOrMetricHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestControlPlaneNodeCannotBeDeleted|TestNodeResponsesIncludeComputePool|TestComputeTaskPreviewExposesNodeStateAndRejectsControlPlane|TestNodeDetailExposesSchedulableOnboardingStage|TestSchedulerStatusUsesLiveK3sNodeSnapshot|TestServiceDeploySelectNodeFromPool' -count=1 -timeout=60s`, and the full verification suite listed below.

- 2026-06-04: Continued the compute pool membership/governance cleanup out of `compute_pools.go`.
  - Added `internal/architecture/compute_pools_governance_test.go`, making compute-pool membership mutation, node-move validation, reservation checks, pool governance availability, and default-pool attachment helpers forbidden inside `cmd/workstation-server/compute_pools.go`.
  - Added `cmd/workstation-server/compute_pools_governance_adapter.go`, moving node replacement/add/remove flows, pool governance availability, default-pool attachment, and pool delete-reference loading out of `compute_pools.go`.
  - Reduced `cmd/workstation-server/compute_pools.go` from 12396 bytes to 8395 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_pools.go` must now stay under a 9000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputePoolsDoNotOwnMembershipOrGovernanceAdapters' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputePoolCRUDProtectsDefaultPool|TestComputePoolDeleteRejectsPoolReferences|TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode|TestPoolConcurrencyLimitKeepsSecondTaskQueued|TestComputePoolDetailIncludesReservationsAndRecentTasks|TestWorkerNodeRegistersIntoDefaultComputePool' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute quota governance cleanup out of `compute_quotas.go`.
  - Added `internal/architecture/compute_quotas_governance_test.go`, making quota governance types plus task quota availability / policy-check logic forbidden inside `cmd/workstation-server/compute_quotas.go`.
  - Added `cmd/workstation-server/compute_quotas_governance_adapter.go`, moving task quota availability evaluation and quota policy check assembly out of `compute_quotas.go`.
  - Reduced `cmd/workstation-server/compute_quotas.go` from 14827 bytes to 9754 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_quotas.go` must now stay under a 10000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputeQuotasDoNotOwnQuotaGovernanceChecks' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeQuotaPolicyCRUD|TestComputeQuotaPolicyValidation|TestComputeQuotaKeepsTaskQueuedWhenUserGPUQuotaIsFull|TestComputeQuotaBlocksTaskWhenRequestExceedsUserGPUQuota|TestComputeQuotaUsesQueueAndPoolScopes' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the inline node join/discovery bridge cleanup out of `nodes_handlers_adapter.go`.
  - Added `internal/architecture/nodes_handlers_inline_logic_test.go`, making node join-token issuance, k3s join-config resolution, discovery scan-job mutation, discovery candidate upsert, and candidate invite logic forbidden inline inside `cmd/workstation-server/nodes_handlers_adapter.go`.
  - Added `cmd/workstation-server/nodes_join_discovery_bridge_adapter.go`, moving join-token issuance, k3s join-config resolution, discovery scan/job/candidate persistence bridge, and discovery candidate invite bridge out of `nodes_handlers_adapter.go`.
  - Reduced `cmd/workstation-server/nodes_handlers_adapter.go` from 10029 bytes to 2494 bytes, and tightened `internal/architecture/architecture_test.go` so `nodes_handlers_adapter.go` must now stay under a 3000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestNodesHandlersAdapterDoesNotOwnInlineJoinOrDiscoveryLogic' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType|TestAgentK3sJoinConfigIsFetchedViaPlatformJoinToken|TestDiscoveryCandidatesListPagination|TestDiscoveryCandidatesListDefaultsToLatestScanPlusManualCandidates|TestNodeDiscoveryScan' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the node detail read/delete helper cleanup out of `nodes_detail_adapter.go`.
  - Added `internal/architecture/nodes_detail_read_adapter_test.go`, making node detail lookup, delete flow, node-row compatibility mapping, and node metrics/accelerator/diagnostics read helpers forbidden inside `cmd/workstation-server/nodes_detail_adapter.go`.
  - Added `cmd/workstation-server/nodes_detail_read_adapter.go`, moving node detail/delete flow, list/pool row mappers, node read-model loading, and `enrichNode` resource/detail assembly out of `nodes_detail_adapter.go`.
  - Reduced `cmd/workstation-server/nodes_detail_adapter.go` from 11296 bytes to 2353 bytes, and tightened `internal/architecture/architecture_test.go` so `nodes_detail_adapter.go` must now stay under a 3000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestNodesDetailAdapterDoesNotOwnReadOrDeleteHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestControlPlaneNodeCannotBeDeleted|TestNodeResponsesIncludeComputePool|TestComputeTaskPreviewExposesNodeStateAndRejectsControlPlane|TestNodeDetailExposesSchedulableOnboardingStage|TestSchedulerStatusUsesLiveK3sNodeSnapshot' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the node handler-bridge cleanup out of `nodes_adapter.go`.
  - Added `internal/architecture/nodes_handler_adapter_test.go`, making the node handler bridge plus node API error adapter forbidden inside `cmd/workstation-server/nodes_adapter.go`.
  - Added `cmd/workstation-server/nodes_handlers_adapter.go`, moving node handler wiring, join-token issuance bridge, agent report/metrics bridge, discovery scan/job/candidate bridge, and node API error conversion out of `nodes_adapter.go`.
  - Reduced `cmd/workstation-server/nodes_adapter.go` from 12244 bytes to 2309 bytes, and tightened `internal/architecture/architecture_test.go` so `nodes_adapter.go` must now stay under a 3000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestNodesAdapterDoesNotOwnNodeHandlerBridge' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType|TestDiscoveryCandidatesListPagination|TestDiscoveryCandidatesListDefaultsToLatestScanPlusManualCandidates|TestControlPlaneNodeCannotBeDeleted|TestNodeResponsesIncludeComputePool' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the node agent install/register runtime cleanup out of `nodes_agent_install_registration_adapter.go`.
  - Updated `internal/architecture/nodes_agent_runtime_adapter_test.go` so it now guards the real `cmd/workstation-server/nodes_agent_install_registration_adapter.go` file instead of the already-removed legacy adapter path, and added size ceilings for both `nodes_agent_install_registration_adapter.go` and the new runtime bridge file in `internal/architecture/architecture_test.go`.
  - Added `internal/server/nodes/agent_runtime.go` and `internal/server/nodes/agent_runtime_test.go`, moving agent install-report upload and agent registration orchestration into the internal nodes package with coverage for join-token resolution, candidate backfill, unauthorized node-scoped uploads, node creation, token consumption, and discovery-candidate registration.
  - Added `cmd/workstation-server/nodes_agent_runtime_bridge_adapter.go`, moving the remaining runtime bridge, token-validation wrappers, and thin delegation hooks out of `nodes_agent_install_registration_adapter.go`, and reduced `nodes_agent_install_registration_adapter.go` itself to a 13-byte compatibility shell.
  - Verified with `go test ./internal/server/nodes -run 'TestAgentRuntime|TestHandleAgentInstallReports|TestHandleAgentRegister|TestValidateAgentRegistrationToken|TestResolveAgentRegistrationTokenID|TestDiscoveryCandidateIDForJoinToken' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestNodesAgentAdapterDoesNotOwnRuntimeLifecycleHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestJoinToken|TestHandleAgent|TestNodeDiscovery|TestNodeResponsesIncludeComputePool|TestControlPlaneNodeCannotBeDeleted' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute task handler-bridge cleanup out of `compute_adapter.go`.
  - Added `internal/architecture/compute_task_handler_adapter_test.go`, making the compute task handler bridge plus overview/validation/list assembly forbidden inside `cmd/workstation-server/compute_adapter.go`.
  - Added `cmd/workstation-server/compute_task_handlers_adapter.go`, moving task template listing, task overview assembly, validation bridge, task listing, and task CRUD bridge wiring out of `compute_adapter.go`.
  - Reduced `cmd/workstation-server/compute_adapter.go` from 12650 bytes to 7159 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_adapter.go` must now stay under an 8000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputeAdapterDoesNotOwnTaskHandlerBridge' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeTaskLifecycleAndLogs|TestComputeTaskValidationIncludesResourcePreview|TestComputeTaskRetryAndPermissions' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute management-bridge cleanup out of `compute_adapter.go`.
  - Extended `internal/architecture/compute_task_handler_adapter_test.go`, so `compute_adapter.go` can no longer own scheduler-policy, queue, reservation, pool, or quota handler-bridge functions either.
  - Added `cmd/workstation-server/compute_scheduler_policy_adapter.go`, `compute_queue_adapter.go`, `compute_reservation_adapter.go`, `compute_pool_adapter.go`, and `compute_quota_adapter.go`, splitting the remaining compute management handler wiring into focused bridge files.
  - Reduced `cmd/workstation-server/compute_adapter.go` from 7159 bytes to 1036 bytes so it now only carries the shared compute HTTP-error conversion helpers, and tightened `internal/architecture/architecture_test.go` with new size ceilings for the split adapter files plus a new 1500-byte ceiling for `compute_adapter.go`.
  - Verified with `go test ./internal/architecture -run 'TestComputeAdapterDoesNotOwnTaskHandlerBridge' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeTask|TestComputeQueue|TestComputeQuota|TestComputePool|TestSchedulerPolicy|TestNodeComputeReservationsAPIReturnsActiveReservationSummary|TestRoutes' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute-worker read-model assembly cleanup out of `compute_worker.go`.
  - Added `internal/architecture/compute_worker_read_models_test.go`, making the compute-worker event/run/log read-model assembler chain forbidden inside `cmd/workstation-server/compute_worker.go`.
  - Added `cmd/workstation-server/compute_worker_read_adapter.go`, moving task event assembly, run assembly, task-log response shaping, and run record compatibility mapping out of `compute_worker.go`.
  - Reduced `cmd/workstation-server/compute_worker.go` from 8911 bytes to 6106 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_worker.go` must now stay under a 7000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputeWorkerDoesNotOwnReadModelAssemblers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeTaskLifecycleAndLogs|TestCancelRunningComputeTaskCancelsExternalJobAndActiveRun|TestComputeTaskRetryAndPermissions' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute-worker lifecycle/processor bridge cleanup out of `compute_worker_adapter.go`.
  - Added `internal/architecture/compute_worker_adapter_bridge_test.go`, so `compute_worker_adapter.go` can no longer own worker lifecycle, task processor/mutation, reservation release/recovery, persistence bridge, or internal resource-request conversion helpers.
  - Added `cmd/workstation-server/compute_worker_lifecycle_adapter.go`, `compute_worker_processor_adapter.go`, and `compute_worker_persistence_adapter.go`, splitting the remaining worker bridge into focused lifecycle, processor, and persistence adapter files.
  - Reduced `cmd/workstation-server/compute_worker_adapter.go` from 6559 bytes to a 13-byte compatibility shell, and tightened `internal/architecture/architecture_test.go` with a 500-byte ceiling for `compute_worker_adapter.go` plus size ceilings for each new split worker adapter file.
  - Verified with `go test ./internal/architecture -run 'TestComputeWorkerAdapterDoesNotOwnLifecycleProcessorOrPersistenceBridges|TestComputeWorkerDoesNotOwnTaskMutationOrPersistenceHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeTask|TestComputeQueue|TestComputeQuota|TestComputePool|TestQueuedComputeTasksReserveResourcesAndWaitForRelease|TestPoolConcurrencyLimitKeepsSecondTaskQueued|TestComputeTaskRetryAndPermissions|TestComputeTaskLifecycleAndLogs' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute-task read-model assembly cleanup out of `compute_tasks.go`.
  - Added `internal/architecture/compute_tasks_read_models_test.go`, making the compute-task detail/read-model/queue-position/reservation/template/json assembler chain forbidden inside `cmd/workstation-server/compute_tasks.go`.
  - Added `cmd/workstation-server/compute_tasks_read_adapter.go`, moving task detail assembly, queued wait/position calculations, reservation read helpers, template response mapping, and shared JSON compatibility helpers out of `compute_tasks.go`.
  - Reduced `cmd/workstation-server/compute_tasks.go` from 14278 bytes to 5857 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_tasks.go` must now stay under a 7000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputeTasksDoNotOwnReadModelAssemblers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeTask|TestQueuedTaskWaitsWhenUserQuotaReached|TestComputeTaskValidationFiltersCandidatesByPool|TestNodeComputeReservationsAPIReturnsActiveReservationSummary' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute task helper-bucket split out of `compute_task_handlers_adapter.go`.
  - Added `internal/architecture/compute_task_handlers_bridge_adapter_test.go`, so `compute_task_handlers_adapter.go` can no longer own the merged task-handler bridge, overview assembly, validation bridge, and task-list bridge in one file.
  - Added `cmd/workstation-server/compute_task_bridge_adapter.go`, `compute_task_overview_adapter.go`, `compute_task_validation_adapter.go`, and `compute_task_list_adapter.go`, splitting the former task-handler helper bucket into focused bridge files.
  - Reduced `cmd/workstation-server/compute_task_handlers_adapter.go` from 5585 bytes to a 13-byte compatibility shell, and tightened `internal/architecture/architecture_test.go` with size ceilings for each new split task-helper file plus a 500-byte ceiling for `compute_task_handlers_adapter.go`.
  - Verified with `go test ./internal/architecture -run 'TestComputeTaskHandlersAdapterDoesNotOwnMergedTaskHelperBuckets' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeTask|TestComputeQueue|TestComputeQuota|TestComputePool|TestSchedulerPolicy|TestNodeComputeReservationsAPIReturnsActiveReservationSummary' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute-quota read-model assembly cleanup out of `compute_quotas.go`.
  - Added `internal/architecture/compute_quotas_read_models_test.go`, making the compute-quota list/detail/read-model/usage/blocked-task assembler chain forbidden inside `cmd/workstation-server/compute_quotas.go`.
  - Added `cmd/workstation-server/compute_quotas_read_adapter.go`, moving quota list/detail assembly, usage lookup, blocked-task expansion, and row-to-domain compatibility mappers out of `compute_quotas.go`.
  - Reduced `cmd/workstation-server/compute_quotas.go` from 18858 bytes to 14827 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_quotas.go` must now stay under a 15000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputeQuotasDoNotOwnReadModelAssemblers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeQuota|TestComputeQuotaBlockedTaskVisibility|TestQueuedTaskWaitsWhenUserQuotaReached|TestComputeQuotaConflictExists' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the compute-pool read-model assembly cleanup out of `compute_pools.go`.
  - Added `internal/architecture/compute_pools_read_models_test.go`, making the compute-pool detail/resource-summary/node/reservation/task read-model assembler chain forbidden inside `cmd/workstation-server/compute_pools.go`.
  - Added `cmd/workstation-server/compute_pools_read_adapter.go`, moving `computePoolDetail`, `computePoolActiveReservations`, `computePoolRecentTasks`, `computePoolNodes`, pool-node compatibility mappers, and pool resource-summary assembly out of `compute_pools.go`.
  - Reduced `cmd/workstation-server/compute_pools.go` from 20993 bytes to 12396 bytes, and tightened `internal/architecture/architecture_test.go` so `compute_pools.go` must now stay under a 15000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestComputePoolsDoNotOwnReadModelAssemblers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputePoolCRUDProtectsDefaultPool|TestComputePoolDetailIncludesReservationsAndRecentTasks|TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode|TestNodeResponsesIncludeComputePool' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the final runtime/request/incident cleanup out of `full.go`.
  - Added `internal/architecture/full_remaining_runtime_helpers_test.go`, making the remaining kubectl deployer helpers, deploy-request normalization, dashboard incident assembly, and host-port availability wrapper forbidden inside `cmd/workstation-server/full.go`.
  - Added `cmd/workstation-server/kubectl_deployer_adapter.go` and `cmd/workstation-server/runtime_misc_adapter.go`, moving the last runtime/deployer/request/incident helpers out of `full.go`.
  - Reduced `cmd/workstation-server/full.go` from 13137 bytes to 5404 bytes, leaving it as a thin compatibility file that only holds shared API/runtime types and constants.
  - Tightened `internal/architecture/architecture_test.go` so `full.go` must now stay under a 7000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnRemainingRuntimeHelpers|TestFullDoesNotOwnGenericHelpers|TestFullDoesNotOwnK3sPlatformHelpers|TestFullDoesNotOwnNodeDetailHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestJoinCommandGeneratesSafeCommandsForAllSupportedNodeTypes|TestGoControlPlaneAgentNodeAndServiceLifecycle|TestP0ServiceHealthRefreshAndRuntimeResourceSummary|TestComputePoolCRUDProtectsDefaultPool|TestDefaultK3sCheckerTimesOutHungKubectl' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the remaining generic helper cleanup out of `full.go`.
  - Added `internal/architecture/full_generic_helpers_test.go`, making the remaining generic context/time/value/manifest helper chain forbidden inside `cmd/workstation-server/full.go`.
  - Added `cmd/workstation-server/generic_helpers_adapter.go`, moving context helpers, ID/time helpers, map/value conversion helpers, manifest shaping helpers, and other generic formatting helpers out of `full.go`.
  - Reduced `cmd/workstation-server/full.go` from 18818 bytes to 13137 bytes, and tightened `internal/architecture/architecture_test.go` so `full.go` must now stay under a 16000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnGenericHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestJoinCommandGeneratesSafeCommandsForAllSupportedNodeTypes|TestGoControlPlaneAgentNodeAndServiceLifecycle|TestP0ServiceHealthRefreshAndRuntimeResourceSummary|TestComputePoolCRUDProtectsDefaultPool' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the generic helper bucket split out of `generic_helpers_adapter.go`.
  - Added `internal/architecture/generic_helpers_adapter_test.go`, so `generic_helpers_adapter.go` can no longer own the merged runtime/time helpers, value-conversion helpers, and service helper wrappers in a single file.
  - Added `cmd/workstation-server/generic_runtime_adapter.go`, `generic_value_adapter.go`, and `generic_service_adapter.go`, splitting the former generic helper bundle into focused runtime/time, scalar/map conversion, and service-manifest helper files.
  - Reduced `cmd/workstation-server/generic_helpers_adapter.go` from 5552 bytes to a 13-byte compatibility shell, and tightened `internal/architecture/architecture_test.go` with size ceilings for each new generic helper file plus a 500-byte ceiling for `generic_helpers_adapter.go`.
  - Verified with `go test ./internal/architecture -run 'TestGenericHelpersAdapterDoesNotOwnMergedHelperBuckets|TestFullDoesNotOwnGenericHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeTask|TestComputePool|TestComputeQueue|TestComputeQuota|TestJoinToken|TestNodeDiscovery|TestService|TestResourceTopology|TestSchedulerPolicy' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the remaining k3s/platform/runtime helper cleanup out of `full.go`.
  - Added `internal/architecture/full_k3s_platform_helpers_test.go`, making the remaining k3s status, kubectl timeout/runtime collector, join-command, and platform quoting helper chain forbidden inside `cmd/workstation-server/full.go`.
  - Added `cmd/workstation-server/k3s_platform_adapter.go`, moving `k3sStatus`, `defaultK3sChecker`, kubectl timeout/output helpers, runtime snapshot collector wrappers, `k3sJoinInfo`, and the platform join/quote helpers out of `full.go`.
  - Reduced `cmd/workstation-server/full.go` from 23507 bytes to 18818 bytes, and tightened `internal/architecture/architecture_test.go` so `full.go` must now stay under a 22000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnK3sPlatformHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestDefaultK3sCheckerTimesOutHungKubectl|TestJoinCommandGeneratesSafeCommandsForAllSupportedNodeTypes|TestAgentK3sJoinConfigIsFetchedViaPlatformJoinToken|TestParseKubectlPodJSONCapturesWaitingReasonAndMessage|TestParseKubectlPodJSONCapturesReadyConditionReasonWhenContainerIsRunning|TestSchedulerStatusUsesLiveK3sNodeSnapshot|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType|TestGoControlPlaneAgentNodeAndServiceLifecycle' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the remaining node-detail/runtime response cleanup out of `full.go`.
  - Added `internal/architecture/full_node_detail_helpers_test.go`, making the remaining node detail/delete/enrich/scheduler/resource helper chain forbidden inside `cmd/workstation-server/full.go`.
  - Added `cmd/workstation-server/nodes_detail_adapter.go`, moving `nodeDetail`, `deleteNode`, node-row compatibility mappers, node enrichment, scheduler status shaping, diagnostics/accelerator loading, and node metric mapping out of `full.go`.
  - Reduced `cmd/workstation-server/full.go` from 34817 bytes to 23507 bytes, and tightened `internal/architecture/architecture_test.go` so `full.go` must now stay under a 30000-byte migration ceiling.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnNodeDetailHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestControlPlaneNodeCannotBeDeleted|TestNodeResponsesIncludeComputePool|TestComputeTaskPreviewExposesNodeStateAndRejectsControlPlane|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the service deploy-validation split out of `full.go`.
  - Added `internal/architecture/full_service_deploy_validation_test.go`, making the service deploy validation chain forbidden inside `cmd/workstation-server/full.go`.
  - Added `cmd/workstation-server/services_deploy_validation_adapter.go`, moving `validateDeploy`, `validatePoolDeploy`, pool candidate ranking/selection, deploy-node feasibility checks, device matching, reservation counting, and external reachability probing out of `full.go`.
  - Kept behavior and route contracts unchanged by preserving the existing `package main` API surface and reusing the same `apiNode` / `apiTemplate` / `deployRequest` types.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnServiceDeployValidationHelpers|TestFullDoesNotOwnServiceResourceSummaryWrapper|TestFullDoesNotOwnServiceDetailAndLifecycleHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestGoControlPlaneAuthTemplatesAndEmptyState|TestP0ServiceHealthRefreshAndRuntimeResourceSummary|TestP0ServiceResourceSummaryFallsBackToNodeMetrics|TestP0ServiceEventsExposeHealthFailures|TestP0OpenWebUIUsesInternalClusterEndpointWhenOllamaSelected|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Removed the last lifecycle dead-code residue and stabilized `full.go` after the service-lifecycle split.
  - Added a stricter guard to `internal/architecture/full_service_lifecycle_helpers_test.go` so `legacyProbeServiceHealthUnused` cannot remain in `cmd/workstation-server/full.go`.
  - Deleted the final `legacyProbeServiceHealthUnused` residue from `full.go`, then repaired the affected validation/incident strings back to stable source text so the package remained compilable after the cleanup.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnServiceDetailAndLifecycleHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestP0ServiceHealthRefreshAndRuntimeResourceSummary|TestP0ServiceResourceSummaryFallsBackToNodeMetrics|TestP0ServiceEventsExposeHealthFailures|TestGoControlPlaneAuthTemplatesAndEmptyState' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued shrinking `full.go` by moving the service resource-summary wrapper into a dedicated adapter.
  - Added `internal/architecture/full_service_resource_summary_test.go`, making `func (a *app) serviceResourceSummary(...)` forbidden inside `cmd/workstation-server/full.go`.
  - Added `cmd/workstation-server/services_summary_adapter.go`, moving the resource-summary wrapper out of `full.go` while keeping the runtime-snapshot and estimated-node-metric behavior unchanged.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnServiceResourceSummaryWrapper|TestFullDoesNotOwnServiceDetailAndLifecycleHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestP0ServiceHealthRefreshAndRuntimeResourceSummary|TestP0ServiceResourceSummaryFallsBackToNodeMetrics|TestP0ServiceEventsExposeHealthFailures|TestGoControlPlaneAuthTemplatesAndEmptyState' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the service detail + runtime/health lifecycle cleanup out of `full.go`.
  - Added `runHealthChecksOnce` to `cmd/workstation-server/services_lifecycle_adapter.go`, completing the move of service detail, runtime refresh, runtime snapshot persistence, health refresh, runtime readiness/in-progress checks, latest runtime snapshot translation, and probe logic into the dedicated lifecycle adapter.
  - Removed the corresponding lifecycle helper ownership from `cmd/workstation-server/full.go`, so the oversized file no longer owns `serviceDetail`, runtime/health lifecycle methods, or `serverServiceRuntimeSnapshot`; the new architecture guard in `internal/architecture/full_service_lifecycle_helpers_test.go` now passes.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnServiceDetailAndLifecycleHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestP0ServiceHealthRefreshAndRuntimeResourceSummary|TestP0ServiceResourceSummaryFallsBackToNodeMetrics|TestP0ServiceEventsExposeHealthFailures|TestGoControlPlaneAuthTemplatesAndEmptyState' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.

- 2026-06-04: Continued the remaining service read-wrapper cleanup out of `full.go`.
  - Added `ServiceLogResponse` mapping helpers to `internal/server/services/models.go` plus `internal/server/services/logs.go`, so persisted service-log response shaping now lives in the services domain.
  - Added `cmd/workstation-server/services_read_adapter.go`, moving `serviceLogs`, `servicesForNode`, and `servicesForTemplate` out of `cmd/workstation-server/full.go` into a dedicated adapter file that still bridges deployer live logs and `apiService` detail assembly.
  - Removed the corresponding read-wrapper methods from `full.go` and added `internal/architecture/full_service_read_wrappers_test.go` so those wrappers cannot drift back into the oversized file.
  - Verified with `go test ./internal/server/services -run 'TestServiceLogResponsesFromRecords|TestHandleServiceRouteReturnsDetailLogsAndEvents' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestFullDoesNotOwnServiceLogAndListWrappers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestGoControlPlaneAuthTemplatesAndEmptyState|TestP0ServiceEventsExposeHealthFailures|TestP0OpenWebUIUsesInternalClusterEndpointWhenOllamaSelected' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the service detail/event/resource-summary cleanup out of `full.go`.
  - Added `internal/server/services/events.go` plus `ServiceEventResponse` helpers in `models.go`, so service-event response shaping and `/api/v1/services/:id/events` callback wiring now use internal services responses instead of `cmd/workstation-server/full.go`.
  - Removed `func (a *app) serviceEvents(...)` from `cmd/workstation-server/full.go`, updated service detail enrichment to read event responses directly from `internal/server/services`, and added architecture guards in `internal/architecture/full_service_events_test.go`.
  - Added `internal/server/services/resource_summary.go`, moving runtime resource-summary shaping and estimated node-metric fallback formulas into `internal/server/services`.
  - Reduced `cmd/workstation-server/full.go` so `serviceResourceSummary` is now a thin adapter over internal services helpers, and deleted `estimatedServiceResourceSummary` from `cmd`.
  - Tightened `internal/architecture/architecture_test.go` again by lowering the `cmd/workstation-server/full.go` size threshold from `70000` to `65000` bytes after the shrinkage.
  - Verified with `go test ./internal/server/services -run 'TestServiceEventResponsesFromRecords|TestHandleServiceRouteReturnsDetailLogsAndEvents|TestServiceResourceSummaryFromRuntimeSnapshot|TestEstimatedServiceResourceSummary' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestFullDoesNotOwnServiceEventsResponseHelper|TestFullDoesNotOwnEstimatedServiceResourceSummaryFormula' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestP0ServiceHealthRefreshAndRuntimeResourceSummary|TestP0ServiceResourceSummaryFallsBackToNodeMetrics|TestP0ServiceEventsExposeHealthFailures' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the `full.go` service-runtime wrapper cleanup.
  - Added `internal/architecture/full_service_runtime_wrappers_test.go`, forbidding `cmd/workstation-server/full.go` from re-owning service runtime wrapper helpers that only forwarded into `internal/server/services`.
  - Removed the transitional wrapper helpers `deployResultMayStillBeProgressing`, `runtimeSnapshotInProgress`, `runtimeSnapshotFailed`, `messageLooksTerminalImagePullFailure`, and `deploymentProgressMessage` from `cmd/workstation-server/full.go`.
  - Updated the affected deploy/runtime call sites and `cmd/workstation-server/main_test.go` to call `internal/server/services` directly through the existing `serverServiceRuntimeSnapshot(...)` adapter.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnServiceRuntimeWrapperHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestRuntimeSnapshotClearFailureDoesNotBecomeProgressState|TestGoControlPlaneAuthTemplatesAndEmptyState|TestP0DashboardIncidentsSummarizeNodeServiceAndTaskFailures' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the server app-factory extraction out of store.
  - Added `cmd/workstation-server/app_factory.go`, moving `appConfig` plus `newApp(...)` out of `cmd/workstation-server/store.go` so store ownership is reduced to generic helpers and DB-backed utility functions.
  - Added `internal/architecture/store_app_factory_test.go` to prevent `store.go` from re-owning app-construction concerns such as `appConfig`, `newApp`, runtime bootstrap delegation, and auth-runtime resolution.
  - Tightened `internal/architecture/architecture_test.go` so `cmd/workstation-server/store.go` and the new `app_factory.go` both stay under thin-file thresholds.
  - Verified with `go test ./internal/architecture -run 'TestStoreDoesNotOwnAppFactoryConcerns' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestStoreDetect|TestGoControlPlaneAuthTemplatesAndEmptyState|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the auth runtime-state migration out of store.
  - Added `internal/server/app/auth_runtime.go` plus `auth_runtime_test.go`, moving JWT/cookie runtime default resolution out of `cmd/workstation-server/store.go`.
  - Reduced `cmd/workstation-server/store.go` so `newApp` now resolves auth defaults through `internal/server/app.ResolveAuthRuntime` instead of inlining JWT secret/issuer, TTL, and SameSite policy defaults.
  - Collapsed the `cmd/workstation-server/app` auth state from six scattered fields into one `authRuntime` field, and updated `auth_tokens.go` plus `auth_cookie.go` to consume the shared runtime state.
  - Added architecture guards so `store.go` can no longer own auth-runtime default branches or expanded auth state fields.
  - Verified with `go test ./internal/server/app -run 'TestResolveAuthRuntimeDefaults|TestResolveAuthRuntimePreservesExplicitValues' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestStoreDoesNotOwnExpandedAuthStateFields|TestStoreDoesNotOwnAuthRuntimeDefaultResolution' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestGoControlPlaneAuthTemplatesAndEmptyState|TestGoControlPlaneRefreshAndLogoutAll|TestRoleSeedsIncludeQueuePermissionsAndRefreshExistingDatabases|TestAuthBootstrapCookieConfigFollowsEnv' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the cmd routes-adapter cleanup.
  - Added `cmd/workstation-server/routes_adapter.go` so the thin control-plane handler bridge now lives in a dedicated adapter file instead of `server.go`, while still delegating route-table construction to `internal/server/app.BuildControlPlaneMux`.
  - Updated `cmd/workstation-server/runtime_adapter.go` and all `cmd/workstation-server/*_test.go` route entrypoints to use `controlPlaneHandler(app)` instead of the old `app.routes()` method.
  - Removed `func (a *app) routes()` from `cmd/workstation-server/server.go`, leaving `server.go` focused on response shaping helpers and compatibility mappers rather than the runtime entry bridge.
  - Added architecture guards so `server.go` can no longer own the `routes()` adapter method.
  - Verified with `go test ./internal/architecture -run 'TestServerDoesNotOwnRoutesAdapterMethod' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestGoControlPlaneAuthTemplatesAndEmptyState|TestComputePoolCRUDProtectsDefaultPool|TestComputeQueueCRUD|TestSPAIndexDisablesBrowserCache|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the control-plane route-table migration into app.
  - Added `internal/server/app/route_builder.go` plus `route_builder_test.go`, moving control-plane mux construction, API path registration, `/healthz`, and CORS handling out of `cmd/workstation-server/server.go`.
  - Kept `internal/server/app` free of IAM and domain-package cycles by accepting already-wrapped `http.Handler` route fields plus an auth-route registration callback, so `cmd` now only assembles handlers and delegates the full route table to `internal/server/app.BuildControlPlaneMux`.
  - Reduced `cmd/workstation-server/server.go` so it no longer owns API path strings, `http.NewServeMux`, or the `cors` helper; route registration is now a semantic handler wiring step instead of in-place mux construction.
  - Added architecture guards so `server.go` can no longer own the control-plane route table or CORS concern, and tightened cmd file-size thresholds for `server.go`, `store.go`, and `full.go` to lock in the shrinkage.
  - Verified with `go test ./internal/server/app -run 'TestBuildControlPlaneMuxRegistersCoreRoutes' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestServerDoesNotOwnControlPlaneRouteTableOrCors' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestGoControlPlaneAuthTemplatesAndEmptyState|TestJoinTokenSupportsWindowsCommandsAndSelectedNodeType|TestSPAIndexDisablesBrowserCache|TestP0DashboardIncidentsSummarizeNodeServiceAndTaskFailures' -count=1 -timeout=60s`, `go test ./internal/architecture -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the server static-route migration into app.
  - Added `internal/server/app/static_routes.go` plus `static_routes_test.go`, moving static file helpers (`FileHandler`, `WorkspaceFile`, `SPAHandler`) and workstation static route registration out of `cmd/workstation-server`.
  - Reduced `cmd/workstation-server/server.go` so script installers, agent binaries, k3s asset directory, and SPA fallback are now registered through `internal/server/app.RegisterStaticRoutes`.
  - Removed the legacy static helpers from `cmd/workstation-server/full.go` and updated `cmd/workstation-server/static_cache_test.go` to exercise the internal SPA handler directly.
  - Added architecture guards so `full.go` can no longer own static file helpers and `server.go` can no longer own the workstation static route mapping.
  - Verified with `go test ./internal/server/app -run 'TestFileHandlerServesConfiguredContentType|TestWorkspaceFilePrefersExistingCandidate|TestSPAHandlerDisablesBrowserCacheForIndex' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestFullDoesNotOwnStaticFileHelpers|TestServerDoesNotOwnStaticRouteRegistration' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestSPAIndexDisablesBrowserCache|TestInstallScriptsServed|TestGoControlPlaneAgentNodeAndServiceLifecycle' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the server runtime-bootstrap migration into app.
  - Added `internal/server/app/bootstrap.go` plus `bootstrap_test.go`, moving runtime database open/configure/migrate/bootstrap sequencing out of `cmd/workstation-server/store.go`.
  - Kept `internal/server/app` free of IAM/service import cycles by injecting builtin-role and service-template seed callbacks through `RuntimeBootstrapConfig`, with thin cmd adapters in `cmd/workstation-server/bootstrap_adapter.go`.
  - Reduced `cmd/workstation-server/store.go` so `newApp` now delegates database bootstrap and default public-dir resolution to `internal/server/app.OpenBootstrappedRuntime`.
  - Added architecture guards so `store.go` can no longer own sqlite open/configure/migration/bootstrap sequencing inline.
  - Verified with `go test ./internal/server/app -run 'TestOpenBootstrappedRuntimeSeedsCoreRuntimeState' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestStoreDoesNotOwnRuntimeBootstrapSequence' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestGoControlPlaneAuthTemplatesAndEmptyState|TestComputePoolCRUDProtectsDefaultPool|TestComputeQueueCRUD|TestStoreDetect|TestSeededControlPlaneNodeUsesResolvedK3sName' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the server app runtime-helper migration.
  - Added `internal/server/app/events.go` plus `events_test.go`, moving the SSE connected-event response helper out of `cmd/workstation-server/full.go`.
  - Added `internal/server/app/health_loop.go` plus `health_loop_test.go`, moving the generic periodic health-loop runner out of `cmd/workstation-server/full.go` and making the returned stop function idempotent.
  - Reduced `cmd/workstation-server/server.go` and `runtime_adapter.go` so the runtime now uses `internal/server/app.ConnectedEventStreamHandler` and `internal/server/app.StartHealthLoop`, then removed the legacy `handleSSE` and `startHealthLoop` helpers from `cmd/workstation-server/full.go`.
  - Added architecture guards so `full.go` can no longer own SSE or health-loop helper concerns.
  - Verified with `go test ./internal/server/app -run 'TestConnectedEventStreamHandlerWritesConnectedEvent|TestStartHealthLoopRunsUntilStopped' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestFullDoesNotOwnSSEOrHealthLoopHelpers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestGoControlPlaneAuthTemplatesAndEmptyState|TestP0DashboardIncidentsSummarizeNodeServiceAndTaskFailures|TestAgentInstallReportUploadAndList' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the dashboard overview migration into observability.
  - Added `internal/server/observability/dashboard.go` plus focused `handlers_dashboard_test.go`, moving dashboard overview summary assembly for control-plane status, node/service health counts, resource averages, accelerator aggregates, incidents, and recent tasks into the observability domain.
  - Extended `internal/server/observability.Handlers` with `HandleDashboardOverview` and a `K3sStatus` callback so `/api/v1/dashboard/overview` now routes through `internal/server/observability` instead of `cmd/workstation-server/server.go`.
  - Removed `server.go` dashboard-specific helpers `handleDashboard`, `dashboardResourceSummary`, `dashboardAcceleratorSummary`, `opsNodesFromNodeRecords`, `opsServicesFromServiceRecords`, `opsTasksFromDeployTaskRecords`, `dashboardIncidentsFromOpsSnapshot`, `nodeStatusesFromStore`, `serviceStatuses`, and `statusCounts`.
  - Added architecture guards so `cmd/workstation-server/server.go` can no longer own dashboard overview handlers or summary helpers.
  - Verified with `go test ./internal/server/observability -run 'TestHandleDashboardOverviewBuildsOperationalSummary' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestServerDoesNotOwnDashboardOverviewHandlersOrSummaries' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestGoControlPlaneAuthTemplatesAndEmptyState|TestP0DashboardIncidentsSummarizeNodeServiceAndTaskFailures' -count=1 -timeout=60s`, `go test ./internal/server/observability ./cmd/workstation-server ./internal/architecture -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the onboarding/install-report summary wrapper cleanup.
  - Extended `internal/server/nodes/onboarding.go` with `InstallReportSummaryFromRecord`, `InstallReportSummaryPtrFromRecord`, and `InstallReportSummariesFromRecords` so install-report summary shaping used by onboarding now lives with the onboarding domain logic instead of `cmd/workstation-server`.
  - Reduced `cmd/workstation-server/full.go` and `cmd/workstation-server/node_discovery.go` so node and discovery candidate onboarding now call `internal/server/nodes.OnboardingForNode` / `OnboardingForCandidate` directly, using internal install-report summary helpers instead of local wrapper functions.
  - Removed the `full.go` wrappers `latestAgentInstallReportForCandidate`, `onboardingStageForCandidate`, `onboardingStageForNode`, `installReportSummaryPtr`, and `installReportSummaries`.
  - Added architecture guards and focused nodes unit coverage so those onboarding/install-report summary wrappers cannot be reintroduced into `cmd/workstation-server`.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnOnboardingSummaryWrappers' -count=1 -timeout=60s`, `go test ./internal/server/nodes -run 'TestInstallReportSummaryPtrFromRecord|TestInstallReportSummariesFromRecords|TestOnboardingForCandidate|TestOnboardingForNode' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestDiscoveryCandidatesListPagination|TestDiscoveryCandidatesListDefaultsToLatestScanPlusManualCandidates|TestNodeDetailExposesSchedulableOnboardingStage|TestSchedulerStatusUsesLiveK3sNodeSnapshot|TestAgentInstallReportUploadAndList' -count=1 -timeout=60s`, `go test ./internal/server/nodes ./cmd/workstation-server ./internal/architecture -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Removed stale install-report read wrappers from `full.go`.
  - Deleted the unused `cmd/workstation-server/full.go` transitional wrappers `agentInstallReportByID`, `listAgentInstallReportsByNode`, `listAgentInstallReportsByCandidate`, and `agentInstallReportsFromRecords` after onboarding and install-report read paths were already using `internal/server/nodes` directly.
  - Added architecture guards so those dead install-report read wrappers cannot be reintroduced into `cmd/workstation-server`.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnUnusedInstallReportReadWrappers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestAgentInstallReportUploadAndList|TestNodeDetailExposesSchedulableOnboardingStage|TestDiscoveryCandidatesListDefaultsToLatestScanPlusManualCandidates' -count=1 -timeout=60s`, `go test ./internal/server/nodes ./cmd/workstation-server ./internal/architecture -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the install-report response model cleanup.
  - Reused `internal/server/nodes.InstallReportResponseFromRecord` for agent install-report upload responses, so `cmd/workstation-server/full.go` no longer needs its own `agentInstallReport` response model or record-to-response mapper.
  - Removed the `full.go` local `agentInstallReport` type plus the transitional wrappers `createAgentInstallReport` and `agentInstallReportFromRecord`, while keeping upload behavior and response shape compatible through the internal nodes response mapper.
  - Added architecture guards and internal nodes response tests so those install-report response model wrappers cannot be reintroduced into `cmd/workstation-server`.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnInstallReportResponseModelWrappers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestAgentInstallReportUploadAndList|TestDiscoveryCandidateExposesOnboardingStage' -count=1 -timeout=60s`, `go test ./internal/server/nodes -run 'TestInstallReportResponseFromRecord' -count=1 -timeout=60s`, `go test ./internal/server/nodes ./cmd/workstation-server ./internal/architecture -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the `full.go` k3s node-wrapper cleanup migration.
  - Changed `cmd/workstation-server/full.go` so `k3sCheckResult.Nodes` now uses `internal/server/nodes.K3sNodeStatus` directly instead of a duplicate `cmd`-local mirror type.
  - Removed the thin `full.go` wrapper helpers `k3sNodeStatusForRow`, `k3sNodeCompatibleWithRow`, `serverK3sNodeStatuses`, and `parseKubectlNodeJSON`, and delegated scheduler live-node matching plus kubectl node parsing straight to `internal/server/nodes`.
  - Updated the affected black-box server tests to build `k3sCheckResult` with the internal nodes status type, preserving existing scheduler/onboarding behavior while shrinking `full.go`.
  - Added architecture guards so those `full.go` k3s node wrapper conversions cannot be reintroduced into `cmd/workstation-server`.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnK3sNodeWrapperConversions' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestSchedulerStatusUsesLiveK3sNodeSnapshot|TestNodeDetailExposesSchedulableOnboardingStage' -count=1 -timeout=60s`, `go test ./internal/server/nodes ./cmd/workstation-server ./internal/architecture -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the `full.go` simple nodes-delegation wrapper cleanup.
  - Removed the remaining one-line `cmd/workstation-server/full.go` delegation wrappers `nodeAcceleratorSummary`, `isControlPlaneRole`, `runtimeSummary`, `normalizeOSType`, and `normalizeNodeType`.
  - Updated `full.go`, `compute_pools.go`, and `compute_scheduler.go` call sites to invoke `internal/server/nodes` directly for control-plane checks, accelerator summaries, runtime summaries, and node/OS normalization.
  - Added architecture guards so those simple `full.go` nodes delegation wrappers cannot be reintroduced into `cmd/workstation-server`.
  - Verified with `go test ./internal/architecture -run 'TestFullDoesNotOwnSimpleNodesDelegationWrappers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode|TestComputeTaskPreviewExposesNodeStateAndRejectsControlPlane|TestSchedulerStatusUsesLiveK3sNodeSnapshot|TestNodeDetailExposesSchedulableOnboardingStage' -count=1 -timeout=60s`, `go test ./internal/server/nodes ./internal/server/compute ./cmd/workstation-server ./internal/architecture -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Continued the node-discovery wrapper cleanup.
  - Removed stale transitional discovery wrapper helpers from `cmd/workstation-server/node_discovery.go` after their responsibilities were already taken over by `cmd/workstation-server/nodes_adapter.go` and internal nodes services.
  - Kept the remaining `node_discovery.go` surface focused on candidate read enrichment, pagination parsing, onboarding refresh, scheduling-state mutation, and agent registration side-effects.
  - Added architecture guards so those deleted wrapper helpers cannot be reintroduced into `cmd/workstation-server/node_discovery.go`.
  - Verified with `go test ./internal/architecture -run 'TestNodeDiscovery' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestDiscoveryCandidatesListPagination|TestDiscoveryCandidatesListDefaultsToLatestScanPlusManualCandidates|TestNodeIsolationBlocksDeployUntilCleared|TestNodeDiscoveryScan' -count=1 -timeout=60s`, and `go test ./internal/server/nodes -run 'TestDiscoveryCandidateUpsertAPIError|TestDiscoveryScanJobMutationAPIError|TestEvaluateSchedulingStateChange' -count=1 -timeout=60s`.
- 2026-06-04: Continued the discovery error-mapping and compute-pool cleanup migration.
  - Removed the stale duplicate delete-guard branches from `cmd/workstation-server/compute_pools.go`, so the delete path now relies on `internal/server/compute.EvaluatePoolDeletionGuard` instead of re-checking queue/service/task references in `cmd`.
  - Extended `internal/server/nodes/discovery.go` with shared API error helpers for invalid discovery candidate IP input and missing scan-job mutations.
  - Reduced `cmd/workstation-server/node_discovery.go` and `cmd/workstation-server/nodes_adapter.go` so discovery candidate upsert and scan-job cancel paths now reuse internal nodes error mapping instead of duplicating `INVALID_IP` / `scan job not found` handling in `cmd`.
  - Added architecture guards so `node_discovery.go` and `nodes_adapter.go` can no longer own those discovery error mappings, and `compute_pools.go` no longer carries the old delete-path duplicate branches.
  - Verified with `go test ./internal/server/nodes -run 'TestDiscoveryCandidateUpsertAPIError|TestDiscoveryScanJobMutationAPIError|TestEvaluateSchedulingStateChange' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputePoolCRUDProtectsDefaultPool|TestComputePoolDeleteRejectsPoolReferences|TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode|TestPoolConcurrencyLimitKeepsSecondTaskQueued|TestComputePoolDetailIncludesReservationsAndRecentTasks|TestDiscoveryCandidatesListPagination|TestDiscoveryCandidatesListDefaultsToLatestScanPlusManualCandidates|TestNodeIsolationBlocksDeployUntilCleared' -count=1 -timeout=60s`, and `go test ./internal/architecture -run 'TestComputePools|TestNodeDiscovery|TestNodeDiscoveryAndAdapterDoNotOwnDiscoveryErrorMapping' -count=1 -timeout=60s`.
- 2026-06-04: Continued the node-discovery scheduling-state migration.
  - Extended `internal/server/nodes/scheduling.go` with `EvaluateSchedulingStateChange` so missing-node and control-plane isolation protection now live in the internal nodes package instead of `cmd`.
  - Added focused unit coverage in `internal/server/nodes/scheduling_test.go` for missing-node rejection, control-plane isolation protection, and allowed worker/control-plane restore paths.
  - Reduced `cmd/workstation-server/node_discovery.go` so node scheduling-state updates now delegate decision logic to `internal/server/nodes`, while keeping HTTP status/message mapping and node detail refresh in `cmd`.
  - Added architecture guards so `node_discovery.go` can no longer own inline missing-node/control-plane scheduling branch logic inside `setNodeSchedulingState`.
  - Verified with `go test ./internal/server/nodes -run 'TestEvaluateSchedulingStateChange|TestSchedulerReadyForWorkloads|TestIsControlPlaneRole' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestNodeDiscovery|TestNodeDiscoveryUsesInternalSchedulingDecisionEvaluation' -count=1 -timeout=60s`, and `go test ./cmd/workstation-server -run 'TestNodeIsolationBlocksDeployUntilCleared|TestControlPlaneNodeCannotBeDeleted' -count=1 -timeout=60s`.
- 2026-06-04: Continued the compute-pool rule migration.
  - Extended `internal/server/compute/pools.go` with shared compute-pool guard and governance helpers for default-pool identity, node-move/removal checks, and pool concurrency-limit result shaping.
  - Added focused unit coverage in `internal/server/compute/pools_test.go` for deletion guard priority, node move/removal guard ordering, and pool governance limit behavior.
  - Reduced `cmd/workstation-server/compute_pools.go` so node membership validation and pool governance result assembly now delegate to `internal/server/compute`, while preserving existing HTTP status/message mapping in `cmd`.
  - Added architecture guards so `compute_pools.go` can no longer own the moved node-move error codes or pool governance reason strings.
  - Verified with `go test ./internal/server/compute -run 'TestPoolHealth|TestEvaluatePoolDeletionGuard|TestEvaluatePoolNodeMoveGuard|TestEvaluatePoolNodeRemovalGuard|TestPoolGovernanceAvailabilityUsesPoolLimit' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestComputePools' -count=1 -timeout=60s`, and `go test ./cmd/workstation-server -run 'TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode|TestPoolConcurrencyLimitKeepsSecondTaskQueued|TestComputePoolCRUDProtectsDefaultPool|TestComputePoolDeleteRejectsPoolReferences' -count=1 -timeout=60s`.
- 2026-06-04: Completed the compute schedule-preview assembly migration.
  - Added `internal/server/compute/schedule_preview.go` so candidate feasibility priority, preview reason strings, selected-node/check assembly, and resource diagnostic shaping now live inside `internal/server/compute`.
  - Reduced `cmd/workstation-server/compute_scheduler.go` so preview scheduling now only loads nodes/pools, enriches node runtime state, performs DB-backed accelerator/resource lookups, and delegates candidate/preview decision logic to the internal compute package.
  - Preserved the current preview compatibility behavior where resource insufficiency remains visible through `resource_available/resource_blocked_by`, but does not by itself flip preview feasibility.
  - Added architecture guards so `compute_scheduler.go` can no longer own the moved preview reason/check strings.
  - Verified with `go test ./internal/server/compute -run 'TestBuildSchedulePreview' -count=1 -timeout=60s`, `go test ./internal/architecture -run 'TestComputeSchedulerDoesNotOwn' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeTaskPreviewExposesNodeStateAndRejectsControlPlane|TestComputeTaskValidationFiltersCandidatesByPool' -count=1 -timeout=60s`, `go test ./internal/server/compute ./cmd/workstation-server ./internal/architecture -count=1 -timeout=60s`, `go test ./... -count=1 -timeout=60s`, `node --test frontend/src/pages/*.test.cjs frontend/frontend-architecture.test.cjs`, and `npm run build --prefix frontend`.
- 2026-06-03: Completed the service-template HTTP slice migration.
  - Added `internal/server/services/handlers.go` and `internal/server/services/models.go`.
  - Moved `/api/v1/service-templates` and `/api/v1/service-templates/:id` HTTP handling out of `cmd/workstation-server`.
  - Added `cmd/workstation-server/services_adapter.go` so `cmd` only wires `sql.DB` into the internal handler.
  - Kept `templateFromStore` in `cmd` only as a compatibility mapper for still-unmigrated service deployment/read paths, while moving template response shaping into `internal/server/services`.
  - Added architecture guards so `cmd/workstation-server` no longer owns service-template HTTP handlers.
  - Verified with targeted service-template tests, `go test ./... -count=1 -timeout=60s`, and `npm test`.
- 2026-06-03: Completed the node join-token HTTP slice migration.
  - Added `internal/server/nodes/handlers.go` with join-token issue and join-record list handlers.
  - Added `cmd/workstation-server/nodes_adapter.go` so token issuance, hashing, and k3s-aware join-command generation stay in a thin adapter.
  - Moved `/api/v1/nodes/join-token` and `/api/v1/nodes/join-records` HTTP handling out of `cmd/workstation-server`.
  - Added architecture guards so `cmd/workstation-server` no longer owns node join HTTP handlers.
  - Verified with targeted join-route tests, `go test ./... -count=1 -timeout=60s`, and `npm test`.
- 2026-06-03: Completed the node install-report read HTTP slice migration.
  - Extended `internal/server/nodes/handlers.go` with node and candidate install-report list handlers plus response shaping.
  - Moved `/api/v1/nodes/:id/install-reports` and `/api/v1/nodes/discovery/candidates/:id/install-reports` HTTP handling out of `cmd/workstation-server`.
  - Kept install-report persistence and onboarding consumption paths behavior-compatible while removing the read handlers from `cmd`.
  - Added architecture guards so `cmd/workstation-server` no longer owns node install-report HTTP handlers.
  - Verified with targeted onboarding/install-report tests, `go test ./... -count=1 -timeout=60s`, and `npm test`.
- 2026-06-03: Completed the observability HTTP slice migration.
  - Added `internal/server/observability/handlers.go` and `internal/server/observability/models.go`.
  - Moved alert center, platform log center, ops workbench, alert sync, and alert/log response shaping out of `cmd/workstation-server`.
  - Added architecture guards so `cmd/workstation-server` no longer owns observability HTTP handlers or observability SQL concerns.
  - Updated resource topology to consume observability alert responses from the internal package.
  - Verified with targeted observability tests, `go test ./... -count=1 -timeout=60s`, and `npm test`.
- 2026-06-03: Completed the platform deployment wizard HTTP slice migration.
  - Added `internal/server/platform/handlers.go` and `internal/server/platform/models.go`.
  - Moved deployment wizard request/response models, options handler, plan handler, control-plane plan construction, and agent plan construction out of `cmd/workstation-server`.
  - Replaced the old `app.issueJoinTokenForPlan` path with a thin `cmd/workstation-server/platform_adapter.go` callback that only issues persisted join tokens and returns the install command.
  - Added architecture guards so `cmd/workstation-server` no longer owns platform deployment HTTP handlers or plan payload types.
  - Resolved an `internal/server/iam` test import cycle by making the internal platform package accept `actorID` instead of depending on IAM types.
  - Verified with targeted platform deployment tests and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Completed the compute-task HTTP slice migration.
  - Added `internal/server/compute/handlers.go` and `cmd/workstation-server/compute_adapter.go`.
  - Moved `/api/v1/compute-task-templates`, `/api/v1/compute-tasks/overview`, `/api/v1/compute-tasks/validate`, `/api/v1/compute-tasks`, and `/api/v1/compute-tasks/:id*` HTTP handling out of `cmd/workstation-server`.
  - Kept task scheduling, validation, runner, and detail enrichment behavior-compatible by wiring the new internal handler back into existing `app` methods through a thin adapter.
  - Added architecture guards so `cmd/workstation-server` no longer owns compute task HTTP handlers.
  - Verified with targeted compute task tests, `go test ./internal/architecture -count=1 -timeout=60s`, `go test ./... -count=1 -timeout=60s`, and `npm test`.
- 2026-06-04: Completed the compute-queue HTTP slice migration.
  - Extended `internal/server/compute/handlers.go` and `cmd/workstation-server/compute_adapter.go` with compute queue request routing and adapter wiring.
  - Moved `/api/v1/compute-queues` and `/api/v1/compute-queues/:id*` HTTP handling out of `cmd/workstation-server`.
  - Fixed queue JSON payload decoding by adding request field tags in `internal/server/compute/request_validation.go`, and normalized queue route errors to `httpapi.HTTPError` so protected/default queue and pool-binding responses preserve their intended status codes.
  - Added architecture guards so `cmd/workstation-server` no longer owns compute queue HTTP handlers.
  - Verified with targeted queue and pool regression tests, `go test ./internal/architecture -count=1 -timeout=60s`, `go test ./... -count=1 -timeout=60s`, and `npm test`.
- 2026-06-04: Completed the compute-reservation HTTP slice migration.
  - Extended `internal/server/compute/handlers.go` with `ReservationHandlers`, reservation response shaping, and shared reservation summary helpers.
  - Extended `cmd/workstation-server/compute_adapter.go` with reservation adapter wiring and moved `/api/v1/compute-scheduler/reservations` plus `/api/v1/nodes/:id/compute-reservations` HTTP handling out of `cmd/workstation-server`.
  - Rewired `cmd/workstation-server/server.go` and `cmd/workstation-server/full.go` to call the internal reservation handlers, then deleted the legacy `cmd/workstation-server/compute_reservations.go` handler file.
  - Updated queue detail reservation summary shaping to reuse the internal compute reservation summary helper instead of a `cmd`-local copy.
  - Added architecture guards and internal handler tests so `cmd/workstation-server` no longer owns compute reservation HTTP handlers.
  - Verified with targeted reservation tests, `go test ./internal/server/compute ./internal/architecture -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestNodeComputeReservationsAPIReturnsActiveReservationSummary|TestComputeReservationsAPIRequiresReservationViewPermission' -count=1 -timeout=60s`, `go test ./... -count=1 -timeout=60s`, `npm test`, and `npm run frontend:build`.
- 2026-06-04: Completed the compute-pool HTTP slice migration.
  - Extended `internal/server/compute/handlers.go` with `PoolHandlers`, pool-route/node-route dispatch, and internal handler tests covering pool payload decoding and node action routing.
  - Added JSON field tags to `internal/server/compute/request_validation.go` for `PoolRequest` so pool HTTP decoding remains correct after moving request parsing into the internal package.
  - Extended `cmd/workstation-server/compute_adapter.go` with pool adapter wiring and normalized pool route errors through `httpapi.HTTPError`.
  - Rewired `cmd/workstation-server/server.go` to route `/api/v1/compute-pools` and `/api/v1/compute-pools/:id*` through the internal pool handlers, and removed the legacy `handleComputePools`, `handleComputePoolRoute`, and `handleComputePoolNodes` HTTP handlers from `cmd/workstation-server/compute_pools.go`.
  - Preserved existing business behavior by keeping pool detail/resource/member orchestration in `cmd` for now, while shrinking `cmd` to permission wrappers plus adapter callbacks.
  - Added architecture guards so `cmd/workstation-server` no longer owns compute pool HTTP handlers.
  - Verified with targeted pool tests, `go test ./internal/server/compute ./internal/architecture ./cmd/workstation-server -run 'TestPoolHandlers|TestCmdDoesNotOwnComputePoolHTTPHandlers|TestComputePoolCRUDProtectsDefaultPool|TestComputePoolUpdateRequiresPermission|TestComputePoolDetailIncludesReservationsAndRecentTasks|TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputePool|TestPoolConcurrencyLimitKeepsSecondTaskQueued|TestComputeTaskValidationFiltersCandidatesByPool|TestNodeResponsesIncludeComputePool|TestWorkerNodeRegistersIntoDefaultComputePool' -count=1 -timeout=60s`, `go test ./... -count=1 -timeout=60s`, `npm test`, and `npm run frontend:build`.
- 2026-06-04: Completed the compute-quota HTTP slice migration.
  - Extended `internal/server/compute/handlers.go` with `QuotaHandlers` and route parsing for `/api/v1/compute-quotas` plus `/api/v1/compute-quotas/:id`.
  - Added quota request JSON tags in `internal/server/compute/request_validation.go` so snake_case payloads continue decoding correctly after moving request parsing into the internal package.
  - Extended `cmd/workstation-server/compute_adapter.go` with quota adapter wiring and normalized quota route errors through `httpapi.HTTPError`.
  - Rewired `cmd/workstation-server/server.go` to route quota endpoints through the internal handlers and removed the legacy `handleComputeQuotas` / `handleComputeQuotaRoute` HTTP handlers from `cmd/workstation-server/compute_quotas.go`.
  - Added architecture guards and internal handler tests so `cmd/workstation-server` no longer owns compute quota HTTP handlers.
  - Verified with `go test ./internal/server/compute ./internal/architecture -run 'TestQuotaHandlers|TestCmdDoesNotOwnComputeQuotaHTTPHandlers' -count=1 -timeout=60s`, `go test ./cmd/workstation-server -run 'TestComputeQuota' -count=1 -timeout=60s`, and `go test ./... -count=1 -timeout=60s`.
- 2026-06-04: Completed the compute-runner runtime migration.
  - Added `internal/server/compute/runner.go` to own `RunSpec`, `RunnerResult`, `JobRunner`, `K3sJobRunner`, and `FakeJobRunner`, moving k3s job submission/refresh/cancel/wait logic and fake runner semantics out of `cmd/workstation-server`.
  - Kept `cmd/workstation-server/compute_runner.go` as a thin compatibility bridge that re-exports internal compute runner types and helper functions while removing runtime ownership from `cmd`.
  - Added architecture guards so `cmd/workstation-server` no longer owns k3s compute runner runtime helpers, and added internal runner tests covering k3s fake-kubectl execution plus fake runner terminal semantics.
  - Verified with `go test ./internal/server/compute ./internal/architecture ./cmd/workstation-server -run 'TestK3sJobRunner|TestComputeRunnerDoesNotOwnK3sRunnerRuntime|TestRenderComputeJobManifestIncludesSchedulingAndResources|TestFakeJobRunnerSubmitReturnsTerminalOutcome' -count=1 -timeout=60s`, `go test ./cmd/workstation-server ./internal/server/compute -run 'TestCompute|TestScheduler|TestReservation|TestQueue|TestQuota|TestPool|TestK3sComputeJobRunner|TestRenderComputeJobManifestIncludesSchedulingAndResources|TestFakeJobRunnerSubmitReturnsTerminalOutcome' -count=1 -timeout=60s`, `go test ./... -count=1 -timeout=60s`, `node --test frontend/src/pages/*.test.cjs frontend/frontend-architecture.test.cjs`, and `npm run build --prefix frontend`.
- 2026-06-04: Completed the compute-worker task processing orchestration migration.
  - Added `internal/server/compute/processor.go` so queued task processing now lives in `internal/server/compute.TaskProcessor` instead of `cmd/workstation-server/compute_worker.go`.
  - Added `internal/server/compute/processor_test.go` covering the blocked-by-schedule path and the successful terminal run path, including run creation, reservation release, and event/log persistence.
  - Extended `cmd/workstation-server/compute_worker_adapter.go` with a thin task-processor adapter that only performs type adaptation and callback wiring back into still-unmigrated scheduler/quota/detail helpers.
  - Reduced `cmd/workstation-server/compute_worker.go` so `processComputeTaskNow` is now a one-line delegation to the internal processor, while preserving retry/cancel/detail helpers for later migration steps.
  - Tightened `internal/architecture/architecture_test.go` so `compute_worker.go` can no longer own queued-task start orchestration, inline runner submission, or the old run-outcome helpers.
  - Verified with `go test ./internal/server/compute ./cmd/workstation-server ./internal/architecture -count=1 -timeout=60s`.
- 2026-06-04: Completed the compute scheduler availability-rule migration.
  - Extended `internal/server/compute/availability.go` with `GovernanceAvailability`, `QueueGovernanceAvailability`, and `ReservationAvailability` so concurrency-slot and reservation-fit decisions now live in the internal compute package.
  - Added unit coverage in `internal/server/compute/availability_test.go` for global/node concurrency blocking, paused/limited queue blocking, and GPU reservation shortage diagnostics.
  - Reduced `cmd/workstation-server/compute_scheduler.go` so governance and reservation wrappers now only gather runtime inputs from the database and delegate the actual decision logic to `internal/server/compute`.
  - Tightened `internal/architecture/architecture_test.go` so `compute_scheduler.go` can no longer own the moved governance/reason strings or reservation decision payload assembly.
  - Verified with `go test ./internal/server/compute ./cmd/workstation-server ./internal/architecture -run 'TestGovernanceAvailability|TestQueueGovernanceAvailability|TestReservationAvailability|TestQueuedTaskWaitsWhenNodeConcurrencyLimitReached|TestQueuedComputeTasksReserveResourcesAndWaitForRelease|TestCmdPackagesStayThin' -count=1 -timeout=60s`.
- 2026-06-04: Completed the compute task-request normalization and template-preparation migration.
  - Added `internal/server/compute/task_requests.go` so default queue resolution, queue/pool/node scheduling normalization, queue-bound pool checks, active-pool checks, and template default merge logic now live inside `internal/server/compute`.
  - Extended `internal/server/compute/request_validation.go` with `AsRequestValidationError`, and added focused coverage in `internal/server/compute/task_request_test.go` for default-queue pool binding, out-of-pool node rejection, inactive pool rejection, and template default merge behavior.
  - Reduced `cmd/workstation-server/compute_tasks.go` so request normalization and template preparation are now thin wrappers around the internal compute package, while preserving the existing HTTP status mapping through a single `computeTaskRequestAPIError` adapter.
  - Reintroduced `computeQueueForRequest` in `cmd` only as a compatibility wrapper over `internal/server/compute.ResolveTaskQueue`, so `compute_scheduler.go` and `compute_tasks.go` now share one queue-resolution implementation instead of duplicating lookup rules.
  - Tightened `internal/architecture/architecture_test.go` so `compute_tasks.go` can no longer own the moved request-normalization reason strings or template-preparation messages.
  - Verified with `go test ./internal/server/compute ./cmd/workstation-server ./internal/architecture -count=1 -timeout=60s`, `go test ./... -count=1 -timeout=60s`, `node --test frontend/src/pages/*.test.cjs frontend/frontend-architecture.test.cjs`, and `npm run build --prefix frontend`.

## File Structure

### Create

- `internal/architecture/architecture_test.go`
  Static package-boundary tests for thin `cmd` entrypoints, package layout, and forbidden reverse dependencies.
- `internal/agent/config/config.go`
  Agent config type, default config/log paths, read/write helpers, and node type normalization.
- `internal/agent/logging/logger.go`
  Agent logger construction and rotating file writer.
- `internal/agent/logging/operation_logger.go`
  Heartbeat/resource/report operation logging and redaction.
- `internal/agent/client/client.go`
  Server URL normalization, request/response envelope handling, HTTP post helper.
- `internal/agent/client/register.go`
  Agent registration request/response and registration method.
- `internal/agent/client/reports.go`
  Heartbeat and resource report methods.
- `internal/agent/diagnostics/commands.go`
  Injectable command runner and command output helpers.
- `internal/agent/diagnostics/docker.go`
  Docker/runtime diagnostics for Linux and Windows.
- `internal/agent/diagnostics/k3s.go`
  k3s-agent diagnostics.
- `internal/agent/diagnostics/windows.go`
  Windows Docker Desktop and OS-specific diagnostic helpers.
- `internal/agent/collector/payload.go`
  Resource payload assembly.
- `internal/agent/collector/resources.go`
  CPU, memory, disk, IP, OS helpers.
- `internal/agent/collector/accelerators.go`
  Accelerator aggregation.
- `internal/agent/collector/nvidia.go`
  NVIDIA `nvidia-smi` parsing and collection.
- `internal/agent/collector/ascend.go`
  Ascend NPU parsing and collection.
- `internal/agent/collector/windows.go`
  Windows metrics parsing helpers.
- `internal/agent/app/app.go`
  Agent runtime orchestration for once mode and daemon/service mode.
- `internal/agent/service/service_stub.go`
  Non-Windows service shim.
- `internal/agent/service/service_windows.go`
  Windows Service wrapper.
- `internal/server/app/app.go`
  Server app struct, lifecycle, dependency wiring.
- `internal/server/app/config.go`
  Server config type and environment/default helpers.
- `internal/server/app/routes.go`
  Route registration entrypoint.
- `internal/server/httpapi/response.go`
  JSON response and error response helpers.
- `internal/server/httpapi/request.go`
  JSON request decode and pagination helpers.
- `internal/server/httpapi/errors.go`
  Shared API error definitions.
- `internal/server/nodes/service.go`
  Node application service boundary.
- `internal/server/nodes/handlers.go`
  Node HTTP handlers.
- `internal/server/nodes/onboarding.go`
  Node and candidate onboarding stage derivation.
- `internal/server/nodes/discovery.go`
  Discovery jobs/candidates APIs and scan progress.
- `internal/server/nodes/install_reports.go`
  Agent install report upload/list APIs.
- `internal/server/nodes/models.go`
  Node-domain response/request models.
- `internal/server/compute/service.go`
  Compute domain service boundary.
- `internal/server/compute/handlers.go`
  Compute task, queue, pool, quota handlers.
- `internal/server/services/service.go`
  Service deployment domain boundary.
- `internal/server/observability/service.go`
  Alerts, logs, and ops workbench domain boundary.
- `internal/server/topology/service.go`
  Resource topology domain boundary.
- `internal/server/platform/service.go`
  Platform deployment/settings domain boundary.

### Modify

- `cmd/workstation-agent/main.go`
  Reduce to flag parsing handoff and `agent/app` execution.
- `cmd/workstation-agent/main_test.go`
  Move package-specific tests into the matching `internal/agent/*` packages.
- `cmd/workstation-agent/service_stub.go`
  Move to `internal/agent/service/service_stub.go` or leave as tiny wrapper until Windows build tags are stable.
- `cmd/workstation-agent/service_windows.go`
  Move to `internal/agent/service/service_windows.go` or leave as tiny wrapper until Windows build tags are stable.
- `cmd/workstation-server/main.go`
  Reduce to server config loading and HTTP server start.
- `cmd/workstation-server/server.go`
  Gradually reduce route wiring and middleware into `internal/server/app`.
- `cmd/workstation-server/full.go`
  Gradually move node, service, auth-adjacent, and shared response logic into internal packages until it can be deleted or kept as a small compatibility bridge.
- `cmd/workstation-server/node_discovery.go`
  Move discovery and onboarding logic into `internal/server/nodes`.
- `cmd/workstation-server/compute_*.go`
  Move compute domain logic into `internal/server/compute`.
- `cmd/workstation-server/observability.go`
  Move observability logic into `internal/server/observability`.
- `cmd/workstation-server/resource_topology.go`
  Move topology logic into `internal/server/topology`.
- `cmd/workstation-server/platform_deployment.go`
  Move platform deployment/settings logic into `internal/server/platform`.
- `cmd/workstation-server/*_test.go`
  Keep black-box API tests under `cmd/workstation-server` during migration; add package-level unit tests in new internal packages where useful.
- `go.mod`
  No new dependencies expected. Only change if `go mod tidy` genuinely removes unused dependencies after migration.

### Do Not Modify Unless Required

- `migrations/*`
- `internal/db/*`
- `scripts/install-agent.sh`
- `scripts/install-agent.ps1`
- `frontend/*`
- `docker-compose*.yml`
- `Dockerfile*`

These should remain behavior-compatible. If a migration forces changes here, stop and document why before editing.

---

## Task 0: Establish Architecture Safety Baseline

**Files:**
- Create: `internal/architecture/architecture_test.go`
- Test: `internal/architecture/architecture_test.go`

- [ ] **Step 1: Write static architecture tests**

Create `internal/architecture/architecture_test.go`:

```go
package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCmdPackagesStayThin(t *testing.T) {
	thresholds := map[string]int64{
		filepath.Join("cmd", "workstation-agent", "main.go"):  45000,
		filepath.Join("cmd", "workstation-server", "full.go"): 140000,
	}
	for path, maxBytes := range thresholds {
		info, err := os.Stat(filepath.Join("..", "..", path))
		if err != nil {
			t.Fatalf("stat %s: %v", path, err)
		}
		if info.Size() > maxBytes {
			t.Fatalf("%s is %d bytes, exceeds migration baseline %d", path, info.Size(), maxBytes)
		}
	}
}

func TestInternalPackagesDoNotImportCmd(t *testing.T) {
	root := filepath.Join("..", "..", "internal")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(data), `"workstation-cfn/cmd/`) {
			t.Fatalf("internal package imports cmd package: %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
```

- [ ] **Step 2: Run the architecture baseline test**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/architecture -count=1 -timeout=60s
```

Expected: PASS. This test starts as a loose baseline and will be tightened as packages shrink.

- [ ] **Step 3: Run current Go baseline**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server ./cmd/workstation-agent -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 4: Commit checkpoint when repository baseline exists**

If the repository has an initial commit and the user wants commits:

```powershell
git add internal/architecture/architecture_test.go
git commit -m "test: add Go architecture migration baseline"
```

If the repository still has no initial commit, do not commit; record the changed file in the final summary.

---

## Task 1: Extract Agent Config and Logging

**Files:**
- Create: `internal/agent/config/config.go`
- Create: `internal/agent/logging/logger.go`
- Create: `internal/agent/logging/operation_logger.go`
- Modify: `cmd/workstation-agent/main.go`
- Modify: `cmd/workstation-agent/main_test.go`
- Test: `internal/agent/config/config_test.go`
- Test: `internal/agent/logging/logging_test.go`

- [ ] **Step 1: Add config package tests**

Create `internal/agent/config/config_test.go` with tests copied from current agent behavior:

```go
package config

import "testing"

func TestNormalizeNodeType(t *testing.T) {
	cases := map[string]string{
		"": "cpu",
		"cpu": "cpu",
		"GPU": "gpu",
		"npu": "npu",
		"unknown": "cpu",
	}
	for input, expected := range cases {
		if got := NormalizeNodeType(input); got != expected {
			t.Fatalf("NormalizeNodeType(%q)=%q, want %q", input, got, expected)
		}
	}
}
```

- [ ] **Step 2: Run config test to verify it fails**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/agent/config -count=1 -timeout=60s
```

Expected: FAIL because the package does not exist or `NormalizeNodeType` is undefined.

- [ ] **Step 3: Move config helpers**

Create `internal/agent/config/config.go` and move these responsibilities from `cmd/workstation-agent/main.go`:

- `agentConfig` -> exported `Config`
- `readConfig`
- `writeConfig`
- `defaultConfigPath`
- `defaultLogPath`
- `normalizeNodeType` -> `NormalizeNodeType`
- `getenv`
- `trimSlash` only if still config-specific; otherwise leave until client extraction.

Keep JSON field names unchanged.

- [ ] **Step 4: Add logging package tests**

Create `internal/agent/logging/logging_test.go` covering existing behavior:

```go
package logging

import "testing"

func TestRedactSecrets(t *testing.T) {
	got := RedactSecrets("token=abc123 server ok", []string{"abc123"})
	if got != "token=*** server ok" {
		t.Fatalf("unexpected redaction: %q", got)
	}
}
```

- [ ] **Step 5: Run logging test to verify it fails**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/agent/logging -count=1 -timeout=60s
```

Expected: FAIL because logging package or `RedactSecrets` is undefined.

- [ ] **Step 6: Move logging helpers**

Move these responsibilities into `internal/agent/logging`:

- `openAgentLogger`
- `rotatingFileWriter`
- `newRotatingFileWriter`
- `agentLogMaxBytes`
- `agentLogMaxFiles`
- `agentOperationLogger` -> exported or package-local `OperationLogger`
- `newAgentOperationLogger`
- `redactSecrets` -> `RedactSecrets`
- formatting helpers used only by operation logging.

Keep log content and throttling behavior unchanged.

- [ ] **Step 7: Update `cmd/workstation-agent/main.go` imports and call sites**

Update references from local functions/types to:

```go
agentconfig "workstation-cfn/internal/agent/config"
agentlogging "workstation-cfn/internal/agent/logging"
```

Do not change flags, config paths, log paths, or default intervals.

- [ ] **Step 8: Run Agent tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-agent ./internal/agent/config ./internal/agent/logging -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 9: Run script compatibility checks**

Run:

```powershell
node --test scripts/agent-install-report-script.test.cjs
```

Expected: PASS. Agent config/log path changes must not break install-report script assumptions.

- [ ] **Step 10: Commit checkpoint when repository baseline exists**

```powershell
git add cmd/workstation-agent/main.go cmd/workstation-agent/main_test.go internal/agent/config internal/agent/logging
git commit -m "refactor(agent): extract config and logging packages"
```

Skip commit if the repository has no baseline commit.

---

## Task 2: Extract Agent HTTP Client

**Files:**
- Create: `internal/agent/client/client.go`
- Create: `internal/agent/client/register.go`
- Create: `internal/agent/client/reports.go`
- Modify: `cmd/workstation-agent/main.go`
- Modify: `cmd/workstation-agent/main_test.go`
- Test: `internal/agent/client/client_test.go`

- [ ] **Step 1: Add client registration/report tests**

Create `internal/agent/client/client_test.go` by moving and adapting current tests:

- `TestAgentRegistersWithSelectedNodeType`
- `TestAgentReportPostsHeartbeatMetricsSeparately`
- `TestAgentRunUsesServerFromExistingConfig`

Keep `httptest.Server` based verification. The tests should assert paths:

- `/api/agent/v1/register`
- `/api/agent/v1/heartbeat`
- `/api/agent/v1/resources`

- [ ] **Step 2: Run client tests to verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/agent/client -count=1 -timeout=60s
```

Expected: FAIL because the package does not exist or client methods are undefined.

- [ ] **Step 3: Move client types and HTTP helpers**

Move these from `cmd/workstation-agent/main.go` into `internal/agent/client`:

- `registerRequest`
- `registerResponse`
- `envelope`
- `agentClient` -> exported `Client`
- `newClient` -> `New`
- `register`
- `reportHeartbeat`
- `reportResources`
- `post`
- `trimSlash` if not already moved.

Do not move metrics collection into client. Client should accept payloads built elsewhere.

- [ ] **Step 4: Keep public client surface small**

Expose only:

```go
type Client struct { /* unexported fields */ }
type Registration struct {
	NodeID string
	Token  string
}
func New(server, token, nodeType, version string, httpClient *http.Client) *Client
func (c *Client) Register(ctx context.Context, hostname, ip, osType, osVersion string) (Registration, error)
func (c *Client) ReportHeartbeat(ctx context.Context, nodeID string) error
func (c *Client) ReportResources(ctx context.Context, nodeID string, payload map[string]any) error
```

If method signatures need minor changes to preserve current behavior, document them in code comments.

- [ ] **Step 5: Update agent main call sites**

Replace local client creation and calls in `cmd/workstation-agent/main.go` with `agent/client`.

- [ ] **Step 6: Run Agent and client tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-agent ./internal/agent/client ./internal/agent/config ./internal/agent/logging -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 7: Commit checkpoint when repository baseline exists**

```powershell
git add cmd/workstation-agent/main.go cmd/workstation-agent/main_test.go internal/agent/client
git commit -m "refactor(agent): extract control-plane client"
```

Skip commit if the repository has no baseline commit.

---

## Task 3: Extract Agent Diagnostics

**Files:**
- Create: `internal/agent/diagnostics/commands.go`
- Create: `internal/agent/diagnostics/docker.go`
- Create: `internal/agent/diagnostics/k3s.go`
- Create: `internal/agent/diagnostics/windows.go`
- Modify: `cmd/workstation-agent/main.go`
- Modify: `cmd/workstation-agent/main_test.go`
- Test: `internal/agent/diagnostics/diagnostics_test.go`

- [ ] **Step 1: Add diagnostics tests**

Move and adapt these current tests into `internal/agent/diagnostics/diagnostics_test.go`:

- `TestK3sAgentDiagnosticReportsSchedulerState`
- `TestDockerDiagnosticUsesWindowsDockerDesktopEvidence`
- `TestDockerDiagnosticExplainsWindowsDockerDesktopMissing`

Use injectable command runner:

```go
type CommandRunner func(command string, args ...string) ([]byte, error)
```

- [ ] **Step 2: Run diagnostics tests to verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/agent/diagnostics -count=1 -timeout=60s
```

Expected: FAIL because diagnostics package does not exist.

- [ ] **Step 3: Move command helpers**

Move:

- `commandRunner`
- `commandCheck`
- `commandCheckWithRunner`
- `runCommand`
- `commandOutputString`
- `runPowerShell`
- `truncateText`

into `internal/agent/diagnostics`.

- [ ] **Step 4: Move Docker diagnostics**

Move:

- `dockerDiagnostic`
- `dockerRuntimeCommands`
- `windowsDockerDesktopProbe`
- `probeWindowsDockerDesktop`

into `internal/agent/diagnostics`.

- [ ] **Step 5: Move k3s diagnostics**

Move:

- `k3sAgentDiagnostic`

into `internal/agent/diagnostics`.

- [ ] **Step 6: Update `cmd/workstation-agent/main.go` diagnostics call sites**

The main package should call a diagnostics package function such as:

```go
diagnostics.Collect(runtime.GOOS, diagnostics.RunCommand)
```

or equivalent. Keep returned JSON shape identical to the current `diagnostics()` payload.

- [ ] **Step 7: Run tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-agent ./internal/agent/diagnostics -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 8: Commit checkpoint when repository baseline exists**

```powershell
git add cmd/workstation-agent/main.go cmd/workstation-agent/main_test.go internal/agent/diagnostics
git commit -m "refactor(agent): extract runtime diagnostics"
```

Skip commit if the repository has no baseline commit.

---

## Task 4: Extract Agent Collector

**Files:**
- Create: `internal/agent/collector/payload.go`
- Create: `internal/agent/collector/resources.go`
- Create: `internal/agent/collector/accelerators.go`
- Create: `internal/agent/collector/nvidia.go`
- Create: `internal/agent/collector/ascend.go`
- Create: `internal/agent/collector/windows.go`
- Modify: `cmd/workstation-agent/main.go`
- Modify: `cmd/workstation-agent/main_test.go`
- Test: `internal/agent/collector/collector_test.go`

- [ ] **Step 1: Add collector tests**

Move and adapt current tests into `internal/agent/collector/collector_test.go`:

- `TestSelectPrimaryIPSkipsVirtualTestNetworks`
- `TestFormatWindowsOSVersionUsesCIMFields`
- `TestParseWindowsResourceMetrics`
- `TestParseAscendNPUInfo`

- [ ] **Step 2: Run collector tests to verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/agent/collector -count=1 -timeout=60s
```

Expected: FAIL because collector package does not exist.

- [ ] **Step 3: Move resource payload assembly**

Move:

- `metricsPayload`
- `cpuUsage`
- `memoryUsage`
- `diskUsage`
- `firstIP`
- `selectPrimaryIP`
- `isUsableHostIPv4`
- `isLikelyVirtualInterface`
- `osVersion`
- `formatWindowsOSVersion`
- `parseWindowsCPU`
- `parseWindowsMemory`
- `parseWindowsDisk`
- `decodeUTF16LE`

into `internal/agent/collector`.

- [ ] **Step 4: Move accelerator collection**

Move:

- `accelerators`
- `acceleratorTypes`
- `nvidiaSmi`
- `ascendNPU`
- `parseAscendNPUInfo`
- `parseRatioMB`
- `ascendPowerAndTemp`
- `safeField`
- `splitCSVLine`
- `parseNumber`
- `parseNumberOK`
- `minFloat`
- `maxInt`

into `internal/agent/collector`.

- [ ] **Step 5: Define a small collector API**

Expose:

```go
func Payload(nodeID string) map[string]any
func DiagnosticsPayload(goos string, run diagnostics.CommandRunner) []map[string]any
```

or keep diagnostics separate and let `cmd`/`agent app` combine:

```go
payload := collector.Payload(nodeID)
payload["diagnostics"] = diagnostics.Collect(runtime.GOOS, diagnostics.RunCommand)
```

Choose the option that avoids circular imports.

- [ ] **Step 6: Update agent main call sites**

Replace local resource collection calls in `cmd/workstation-agent/main.go` with `internal/agent/collector`.

- [ ] **Step 7: Run Agent and collector tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-agent ./internal/agent/collector ./internal/agent/diagnostics -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 8: Commit checkpoint when repository baseline exists**

```powershell
git add cmd/workstation-agent/main.go cmd/workstation-agent/main_test.go internal/agent/collector
git commit -m "refactor(agent): extract resource collector"
```

Skip commit if the repository has no baseline commit.

---

## Task 5: Extract Agent Runtime App and Thin Entrypoint

**Files:**
- Create: `internal/agent/app/app.go`
- Create: `internal/agent/service/service_stub.go`
- Create: `internal/agent/service/service_windows.go`
- Modify: `cmd/workstation-agent/main.go`
- Modify: `cmd/workstation-agent/service_stub.go`
- Modify: `cmd/workstation-agent/service_windows.go`
- Modify: `cmd/workstation-agent/main_test.go`
- Test: `internal/agent/app/app_test.go`

- [ ] **Step 1: Add app runtime tests**

Create `internal/agent/app/app_test.go` covering:

- once mode exits after successful register/report.
- existing config server is reused.
- heartbeat and metrics intervals preserve dual-frequency defaults.

Reuse `httptest.Server` and temp config files from existing tests.

- [ ] **Step 2: Run app tests to verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/agent/app -count=1 -timeout=60s
```

Expected: FAIL because app package does not exist.

- [ ] **Step 3: Move runtime loop**

Move from `cmd/workstation-agent/main.go` into `internal/agent/app`:

- `run`
- interval selection:
  - `heartbeatInterval`
  - `metricsInterval`
- config persistence orchestration.
- once mode and daemon loop behavior.

Expose:

```go
type Options struct {
	ConfigPath string
	LogPath    string
	Server     string
	Token      string
	NodeType   string
	Version    string
	Once       bool
}

func Run(ctx context.Context, options Options) error
```

- [ ] **Step 4: Move Windows service wrapper carefully**

Move service implementation into `internal/agent/service`.

Keep `cmd/workstation-agent/service_windows.go` as a tiny build-tag wrapper if needed:

```go
//go:build windows
package main
```

The wrapper should call `service.RunIfNeeded(...)` and contain no business logic.

- [ ] **Step 5: Reduce `cmd/workstation-agent/main.go`**

After extraction, `main.go` should only:

- define flags.
- build `agentapp.Options`.
- open logger only if required by service wrapper, otherwise let app own it.
- call `agentapp.Run`.
- exit with a clear error message.

- [ ] **Step 6: Tighten architecture test threshold for Agent**

Update `internal/architecture/architecture_test.go` threshold:

```go
filepath.Join("cmd", "workstation-agent", "main.go"): 6000,
```

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/architecture -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 7: Run full Agent verification**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-agent ./internal/agent/... ./internal/architecture -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 8: Run script parse checks**

Run:

```powershell
node --test scripts/agent-install-report-script.test.cjs
& 'D:\AppGallery\Software\Git\bin\bash.exe' -n scripts/install-agent.sh
$tokens=$null; $errors=$null; [System.Management.Automation.Language.Parser]::ParseFile('scripts\install-agent.ps1',[ref]$tokens,[ref]$errors) | Out-Null; if($errors.Count){$errors; exit 1}
```

Expected: all PASS / exit code 0.

- [ ] **Step 9: Commit checkpoint when repository baseline exists**

```powershell
git add cmd/workstation-agent internal/agent internal/architecture/architecture_test.go
git commit -m "refactor(agent): introduce runtime app package"
```

Skip commit if the repository has no baseline commit.

---

## Task 6: Introduce Server App and HTTP API Foundations

**Files:**
- Create: `internal/server/app/app.go`
- Create: `internal/server/app/config.go`
- Create: `internal/server/app/routes.go`
- Create: `internal/server/httpapi/response.go`
- Create: `internal/server/httpapi/request.go`
- Create: `internal/server/httpapi/errors.go`
- Modify: `cmd/workstation-server/main.go`
- Modify: `cmd/workstation-server/server.go`
- Modify: `cmd/workstation-server/main_test.go`
- Test: `internal/server/httpapi/httpapi_test.go`

- [ ] **Step 1: Add HTTP API helper tests**

Create `internal/server/httpapi/httpapi_test.go`:

```go
package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteJSONSetsContentTypeAndStatus(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSON(rec, http.StatusCreated, map[string]string{"ok": "yes"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("missing json content type")
	}
}
```

- [ ] **Step 2: Run helper test to verify it fails**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/server/httpapi -count=1 -timeout=60s
```

Expected: FAIL because package/helper does not exist.

- [ ] **Step 3: Implement HTTP helper package**

Move or wrap existing response helpers from `cmd/workstation-server/full.go`/`server.go` into `internal/server/httpapi`.

Expose only:

```go
func WriteJSON(w http.ResponseWriter, status int, payload any)
func WriteError(w http.ResponseWriter, status int, message string)
func DecodeJSON(r *http.Request, target any) error
func PageParams(r *http.Request, defaultPageSize int) (page int, pageSize int)
```

- [ ] **Step 4: Create server app package shell**

Create `internal/server/app` with:

```go
type Config struct {
	Addr      string
	DBPath    string
	PublicDir string
	DryRun    bool
}

type App struct {
	// initially wraps or aliases the existing cmd app during migration
}

func New(config Config) (*App, error)
func (a *App) Routes() http.Handler
func (a *App) Close() error
```

During the first pass, this can delegate to existing `cmd` code only if import cycles are avoided. If direct delegation would require importing `cmd`, stop and instead move `app` type from `cmd/workstation-server` into `internal/server/app` in the same task.

- [ ] **Step 5: Move server app type if needed**

If import cycles prevent a shell wrapper, move these definitions from `cmd/workstation-server` into `internal/server/app`:

- `appConfig` -> `Config`
- `app` -> `App`
- `newApp` -> `New`
- `Close`
- shared fields and background worker setup.

Update tests to import `server/app` or keep compatibility helpers in `cmd/workstation-server` test files.

- [ ] **Step 6: Update `cmd/workstation-server/main.go`**

Make `main.go` call `server/app.New` and `App.Routes()`.

Do not change:

- env var names.
- default listen address.
- DB path behavior.
- public dir behavior.

- [ ] **Step 7: Run server tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server ./internal/server/app ./internal/server/httpapi -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 8: Commit checkpoint when repository baseline exists**

```powershell
git add cmd/workstation-server internal/server/app internal/server/httpapi
git commit -m "refactor(server): introduce app and http api packages"
```

Skip commit if the repository has no baseline commit.

---

## Task 7: Migrate Server Nodes Domain

**Files:**
- Create: `internal/server/nodes/service.go`
- Create: `internal/server/nodes/handlers.go`
- Create: `internal/server/nodes/onboarding.go`
- Create: `internal/server/nodes/discovery.go`
- Create: `internal/server/nodes/install_reports.go`
- Create: `internal/server/nodes/models.go`
- Modify: `cmd/workstation-server/full.go`
- Modify: `cmd/workstation-server/node_discovery.go`
- Modify: `cmd/workstation-server/server.go` or `internal/server/app/routes.go`
- Modify: `cmd/workstation-server/node_onboarding_test.go`
- Test: `internal/server/nodes/onboarding_test.go`

- [ ] **Step 1: Add nodes package onboarding tests**

Create `internal/server/nodes/onboarding_test.go` with pure unit tests for:

- Windows online node -> `basic_collection`
- Linux online worker with scheduler Ready -> `schedulable`
- Linux online worker with scheduler not ready -> `scheduler_not_ready`
- control-plane -> `control_plane`
- isolated node -> `isolated`

- [ ] **Step 2: Run onboarding unit tests to verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/server/nodes -run TestOnboarding -count=1 -timeout=60s
```

Expected: FAIL because package/function does not exist.

- [ ] **Step 3: Move onboarding derivation**

Move onboarding stage helpers from `cmd/workstation-server/full.go` and/or `node_discovery.go` into `internal/server/nodes/onboarding.go`.

Keep stage names unchanged:

- `control_plane`
- `agent_offline`
- `isolated`
- `basic_collection`
- `schedulable`
- `scheduler_not_ready`
- candidate stages:
  - `discovered`
  - `invited`
  - `installing`
  - `installed`
  - `install_failed`
  - `registered`

- [ ] **Step 4: Move install report API logic**

Move:

- `POST /api/agent/v1/install-reports`
- `GET /api/v1/nodes/{id}/install-reports`
- `GET /api/v1/nodes/discovery/candidates/{id}/install-reports`

into `internal/server/nodes/install_reports.go`.

Keep route paths and JSON fields unchanged.

- [ ] **Step 5: Move discovery job and candidate logic**

Move discovery scan job APIs into `internal/server/nodes/discovery.go`:

- scan start/list/detail
- progress fields
- cancel request
- candidate filtering by `scan_job_id`
- candidate onboarding enrichment.

Preserve the prior SQLite rows-close-before-enrich behavior to avoid deadlocks.

- [ ] **Step 6: Move node handlers incrementally**

Move node list/detail/delete/isolate/tag/join-token handlers into `internal/server/nodes/handlers.go`.

Keep black-box tests under `cmd/workstation-server` passing before deleting old functions.

- [ ] **Step 7: Wire routes through nodes handlers**

In `internal/server/app/routes.go` or current `server.go`, instantiate nodes handlers with dependencies:

- DB handle or query interface.
- auth middleware/permission checker.
- k3s checker interface.
- clock/time helpers if already present.

Avoid importing `cmd/workstation-server` from internal packages.

- [ ] **Step 8: Run node/onboarding server tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server ./internal/server/nodes -run 'TestAgentInstallReportUploadAndList|TestDiscoveryCandidateExposesOnboardingStage|TestNodeDetailExposesSchedulableOnboardingStage|TestDiscoveryScanJobProgressAndFiltering|TestDiscoveryScanJobDetailAndCancel|TestOnboarding' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 9: Run full server tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server ./internal/server/... -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 10: Commit checkpoint when repository baseline exists**

```powershell
git add cmd/workstation-server internal/server/nodes internal/server/app
git commit -m "refactor(server): extract nodes domain"
```

Skip commit if the repository has no baseline commit.

---

## Task 8: Migrate Server Compute Domain

**Files:**
- Create: `internal/server/compute/service.go`
- Create: `internal/server/compute/handlers.go`
- Move logic from:
  - `cmd/workstation-server/compute_tasks.go`
  - `cmd/workstation-server/compute_queues.go`
  - `cmd/workstation-server/compute_pools.go`
  - `cmd/workstation-server/compute_quotas.go`
  - `cmd/workstation-server/compute_reservations.go`
  - `cmd/workstation-server/compute_scheduler.go`
  - `cmd/workstation-server/compute_runner.go`
  - `cmd/workstation-server/compute_worker.go`
- Test: `internal/server/compute/*_test.go`

- [ ] **Step 1: Add compute package state tests**

Create tests in `internal/server/compute` for pure logic that currently has business invariants:

- queued task cannot reserve unavailable resources.
- resource reservation release is idempotent.
- quota only applies to compute tasks.
- scheduling policy timeout/defaults remain unchanged.

- [ ] **Step 2: Run compute package tests to verify they fail**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/server/compute -count=1 -timeout=60s
```

Expected: FAIL because package does not exist or functions are undefined.

- [ ] **Step 3: Move compute service functions before handlers**

Move business functions first:

- queue validation.
- quota validation.
- reservation create/release.
- scheduler policy decision.
- task status transitions.

Do not move HTTP handlers until pure logic compiles and tests pass.

- [ ] **Step 4: Move compute handlers**

Move HTTP handlers into `internal/server/compute/handlers.go`.

Keep API paths unchanged:

- `/api/v1/compute/tasks*`
- `/api/v1/compute/queues*`
- `/api/v1/compute/pools*`
- `/api/v1/compute/quotas*`
- scheduler policy endpoints.

- [ ] **Step 5: Wire compute routes**

Use existing auth/permission middleware. Do not duplicate permission names or role definitions.

- [ ] **Step 6: Run compute target tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server ./internal/server/compute -run 'TestCompute|TestScheduler|TestReservation|TestQueue|TestQuota|TestPool' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 7: Run frontend static tests for compute UI contract**

Run:

```powershell
node --test frontend/src/pages/*.test.cjs frontend/frontend-architecture.test.cjs
```

Expected: PASS.

- [ ] **Step 8: Commit checkpoint when repository baseline exists**

```powershell
git add cmd/workstation-server internal/server/compute
git commit -m "refactor(server): extract compute domain"
```

Skip commit if the repository has no baseline commit.

---

## Task 9: Migrate Services, Observability, Topology, and Platform Domains

**Files:**
- Create: `internal/server/services/service.go`
- Create: `internal/server/services/handlers.go`
- Create: `internal/server/observability/service.go`
- Create: `internal/server/observability/handlers.go`
- Create: `internal/server/topology/service.go`
- Create: `internal/server/topology/handlers.go`
- Create: `internal/server/platform/service.go`
- Create: `internal/server/platform/handlers.go`
- Modify:
  - `cmd/workstation-server/full.go`
  - `cmd/workstation-server/observability.go`
  - `cmd/workstation-server/resource_topology.go`
  - `cmd/workstation-server/platform_deployment.go`
  - `cmd/workstation-server/server.go` or `internal/server/app/routes.go`

- [ ] **Step 1: Move service deployment logic**

Move inference service handlers and helper logic into `internal/server/services`.

Keep existing route paths and service status behavior unchanged.

- [ ] **Step 2: Run service deployment tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server ./internal/server/services -run 'TestService|TestDeployment' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 3: Move observability logic**

Move alert, log, and ops workbench logic into `internal/server/observability`.

- [ ] **Step 4: Run observability tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server ./internal/server/observability -run 'TestP1|TestAlert|TestLog|TestOps' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 5: Move resource topology logic**

Move topology aggregation and handlers into `internal/server/topology`.

- [ ] **Step 6: Run topology tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server ./internal/server/topology -run 'TestResourceTopology|TestTopology' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 7: Move platform deployment/settings logic**

Move platform deployment wizard and k3s/server setup helpers into `internal/server/platform`.

- [ ] **Step 8: Run platform/server tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./cmd/workstation-server ./internal/server/platform -run 'TestPlatform|TestStartup' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 9: Run frontend build and static tests**

Run:

```powershell
node --test frontend/src/pages/*.test.cjs frontend/frontend-architecture.test.cjs
npm run build --prefix frontend
```

Expected: PASS. Vite chunk-size warning is acceptable if unchanged.

- [ ] **Step 10: Commit checkpoint when repository baseline exists**

```powershell
git add cmd/workstation-server internal/server/services internal/server/observability internal/server/topology internal/server/platform
git commit -m "refactor(server): extract remaining platform domains"
```

Skip commit if the repository has no baseline commit.

---

## Task 10: Tighten Architecture Gates and Remove Transitional Code

**Files:**
- Modify: `internal/architecture/architecture_test.go`
- Modify: `cmd/workstation-agent/main.go`
- Modify: `cmd/workstation-server/main.go`
- Modify: `cmd/workstation-server/full.go`
- Modify: `cmd/workstation-server/server.go`
- Possibly delete transitional files after all routes are moved.

- [ ] **Step 1: Tighten `cmd` file-size thresholds**

Update `internal/architecture/architecture_test.go`:

```go
thresholds := map[string]int64{
	filepath.Join("cmd", "workstation-agent", "main.go"):  6000,
	filepath.Join("cmd", "workstation-server", "main.go"): 8000,
	filepath.Join("cmd", "workstation-server", "full.go"): 1000,
}
```

If `full.go` is deleted, the test should allow the file to be absent.

- [ ] **Step 2: Add package existence assertions**

Extend architecture test to require these directories:

```go
[]string{
	"internal/agent/app",
	"internal/agent/client",
	"internal/agent/collector",
	"internal/agent/diagnostics",
	"internal/agent/logging",
	"internal/server/app",
	"internal/server/httpapi",
	"internal/server/nodes",
	"internal/server/compute",
}
```

- [ ] **Step 3: Run architecture tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./internal/architecture -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 4: Remove dead transitional wrappers**

Search for old duplicate helpers:

```powershell
Select-String -Path 'cmd\workstation-server\*.go','cmd\workstation-agent\*.go' -Pattern 'writeJSON|writeError|metricsPayload|diagnostics\(|newClient|onboardingStage'
```

Delete only functions that have been fully replaced and are no longer referenced.

- [ ] **Step 5: Run all Go tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./... -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 6: Run frontend and script verification**

Run:

```powershell
node --test frontend/src/pages/*.test.cjs frontend/frontend-architecture.test.cjs
npm run build --prefix frontend
node --test scripts/agent-install-report-script.test.cjs
& 'D:\AppGallery\Software\Git\bin\bash.exe' -n scripts/install-agent.sh
$tokens=$null; $errors=$null; [System.Management.Automation.Language.Parser]::ParseFile('scripts\install-agent.ps1',[ref]$tokens,[ref]$errors) | Out-Null; if($errors.Count){$errors; exit 1}
```

Expected: PASS / exit code 0.

- [ ] **Step 7: Update architecture documentation**

Update:

- `docs/superpowers/specs/2026-06-02-go-layered-architecture-migration-design.md`
- `docs/architecture/adr-002-use-go-react-sqlc-and-agent-based-k3s-integration.md` only if it currently describes a conflicting package layout.

Do not rewrite unrelated product docs.

- [ ] **Step 8: Commit checkpoint when repository baseline exists**

```powershell
git add cmd internal docs
git commit -m "refactor(go): enforce layered architecture boundaries"
```

Skip commit if the repository has no baseline commit.

---

## Final Verification Checklist

Run these commands before claiming the migration is complete:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.tmp\go-build'
go test ./... -count=1 -timeout=60s
node --test frontend/src/pages/*.test.cjs frontend/frontend-architecture.test.cjs
npm run build --prefix frontend
node --test scripts/agent-install-report-script.test.cjs
& 'D:\AppGallery\Software\Git\bin\bash.exe' -n scripts/install-agent.sh
$tokens=$null; $errors=$null; [System.Management.Automation.Language.Parser]::ParseFile('scripts\install-agent.ps1',[ref]$tokens,[ref]$errors) | Out-Null; if($errors.Count){$errors; exit 1}
```

Expected:

- Go tests pass.
- Frontend static tests pass.
- Frontend build passes. Existing Vite chunk-size warning is acceptable if unchanged.
- Agent install report script tests pass.
- Linux install script syntax check passes.
- Windows install script parser reports no errors.

## Rollback Guidance

This migration should not require destructive rollback commands.

If a task fails repeatedly:

1. Stop at the failing task.
2. Keep the last passing checkpoint.
3. Do not use `git reset --hard`.
4. Revert only the specific files changed in the current failed task, and only after confirming they are not user changes.
5. Re-run the previous task's verification command.

## Execution Recommendation

Start with Task 0 through Task 5 only. That completes Agent modularization and proves the migration approach with the lowest risk.

After Agent passes all verification, continue to Task 6 through Task 7 for server app/httpapi and nodes. Compute and remaining server domains should follow only after nodes migration is stable.
