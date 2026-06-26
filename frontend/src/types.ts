export type StatusKind =
  | "online"
  | "offline"
  | "joining"
  | "running"
  | "stopped"
  | "abnormal"
  | "deploying"
  | "pulling_image"
  | "starting"
  | "warming_model"
  | "passing"
  | "failing"
  | "failed"
  | "succeeded"
  | "queued"
  | "blocked"
  | "scheduling"
  | "ready"
  | "not_ready"
  | "missing"
  | "unavailable"
  | "dry_run"
  | "canceling"
  | "canceled"
  | "pending"
  | "warning"
  | "unknown"
  | "deleted"
  | "isolated"
  | "active"
  | "maintenance"
  | "healthy"
  | "empty"
  | "discovered"
  | "manual"
  | "invited"
  | "registered"
  | "released";

export interface ApiUser {
  id: string;
  username: string;
  display_name?: string;
  role: string;
  role_id?: string;
  role_code?: string;
  permissions: string[];
  status?: string;
  session_id?: string;
  source?: "local" | "ldap" | string;
  external_dn?: string;
  external_username?: string;
  email?: string;
  last_directory_login_at?: string | number;
}

export interface BootstrapState {
  initialized: boolean;
}

export interface AuthResponse {
  user: ApiUser;
  access_token: string;
  expires_in: number;
}

export interface ManagedUser {
  id: string;
  username: string;
  display_name: string;
  description: string;
  role_id: string;
  role_code: string;
  role_name: string;
  status: string;
  permissions: string[];
  is_system: boolean;
  source?: "local" | "ldap" | string;
  external_dn?: string;
  external_username?: string;
  email?: string;
  last_directory_login_at?: string | number;
}

export interface LoginProviderOption {
  id: string;
  type: "oidc" | "ldap" | "oauth2" | "saml" | string;
  label: string;
  login_mode: "redirect" | "password";
  default?: boolean;
}

export interface LoginOptions {
  local_enabled: boolean;
  ldap_enabled?: boolean;
  ldap_label?: string;
  default_login_method: "local" | "ldap" | "provider";
  providers?: LoginProviderOption[];
}

export interface IdentityProviderOIDCConfig {
  issuer_url: string;
  client_id: string;
  scopes?: string[];
  authorization_url?: string;
  token_url?: string;
  userinfo_url?: string;
  jwks_url?: string;
  subject_claim?: string;
  username_claim?: string;
  display_name_claim?: string;
  email_claim?: string;
  groups_claim?: string;
  allow_unverified_email?: boolean;
}

export interface IdentityProviderSAMLConfig {
  sp_entity_id?: string;
  acs_url?: string;
  idp_metadata_url?: string;
  idp_metadata_xml?: string;
  idp_entity_id?: string;
  idp_sso_url?: string;
  idp_certificate?: string;
  name_id_format?: string;
  subject_attribute?: string;
  username_attribute?: string;
  display_name_attribute?: string;
  email_attribute?: string;
  groups_attribute?: string;
  require_signed_response?: boolean;
  require_signed_assertion?: boolean;
  clock_skew_seconds?: number;
}

export interface IdentityProvider {
  id: string;
  name: string;
  type: "oidc" | "ldap" | "oauth2" | "saml" | string;
  provider_type?: string;
  enabled: boolean;
  login_label: string;
  default_login: boolean;
  default_role_id?: string;
  oidc?: IdentityProviderOIDCConfig;
  saml?: IdentityProviderSAMLConfig;
  client_secret?: string;
  client_secret_set?: boolean;
  last_test_status?: string;
  last_test_message?: string;
  last_test_at?: string | number;
  created_at?: string | number;
  updated_at?: string | number;
  updated_by?: string;
}

export interface IdentityProviderMapping {
  id: string;
  provider_id: string;
  mapping_type: "group" | "claim" | "attribute" | string;
  source_key: string;
  match_type: "equals" | "contains" | "regex" | string;
  match_value: string;
  role_id: string;
  priority: number;
  enabled: boolean;
  created_at?: string | number;
  updated_at?: string | number;
}

export interface DirectorySettings {
  enabled: boolean;
  login_label: string;
  default_login_method: "local" | "ldap";
  server_url: string;
  start_tls_enabled: boolean;
  tls_skip_verify: boolean;
  bind_dn: string;
  bind_password_set: boolean;
  user_base_dn: string;
  user_filter: string;
  username_attribute: string;
  display_name_attribute: string;
  email_attribute: string;
  group_base_dn: string;
  group_filter: string;
  group_name_attribute: string;
  group_member_attribute: string;
  default_role_id: string;
}

export interface DirectoryRoleMapping {
  id: string;
  group_match_type: "dn" | "name";
  group_value: string;
  role_id: string;
  priority: number;
  enabled: boolean;
}

export interface DirectoryGroupEntry {
  DN?: string;
  Name?: string;
  dn?: string;
  name?: string;
}

export interface DirectoryLoginTestResult {
  ok: boolean;
  username: string;
  display_name?: string;
  email?: string;
  user_dn?: string;
  groups?: DirectoryGroupEntry[];
  role_id?: string;
  role_code?: string;
  matched_mapping?: string;
}

export interface ManagedRole {
  id: string;
  code: string;
  name: string;
  description: string;
  is_builtin: boolean;
  status: string;
  permission_version: number;
  permissions: string[];
}

export interface MetricSummary {
  total?: number;
  online?: number;
  offline?: number;
  running?: number;
  stopped?: number;
  abnormal?: number;
  high_load?: number;
  deploying?: number;
  joining?: number;
}

export interface DashboardOverview {
  control_plane?: {
    status?: string;
    k3s_status?: string;
    last_refreshed_at?: string;
  };
  node_health?: MetricSummary;
  service_health?: MetricSummary;
  accelerator_summary?: Record<string, unknown>;
  resource_summary?: Record<string, unknown>;
  incidents?: Incident[];
  recent_tasks?: DeployTask[];
}

export interface Incident {
  level?: string;
  type?: string;
  title?: string;
  message?: string;
  created_at?: string | number;
}

export interface NodeResourceSummary {
  cpu_usage_percent?: number;
  memory_usage_percent?: number;
  disk_usage_percent?: number;
  network_rx_bytes?: number;
  network_tx_bytes?: number;
}

export interface NodeAcceleratorSummary {
  type?: string;
  count?: number;
  gpu_count?: number;
  npu_count?: number;
  utilization_percent?: number;
  memory_used_bytes?: number;
  memory_total_bytes?: number;
  max_temperature_celsius?: number;
  models?: string[];
}

export interface NodeAccelerator {
  id: string;
  type?: string;
  vendor?: string;
  model?: string;
  device_index?: number;
  uuid?: string;
  memory_total_bytes?: number;
  memory_used_bytes?: number;
  pci_bus_id?: string;
  numa_node?: number;
  vbios_version?: string;
  compute_mode?: string;
  mig_mode?: string;
  topology?: Record<string, unknown>;
  utilization_percent?: number;
  temperature_celsius?: number;
  power_watts?: number;
  fan_speed_percent?: number;
  power_limit_watts?: number;
  energy_joules?: number;
  driver_version?: string;
  runtime_version?: string;
}

export interface NodeHardwareTopologySummary {
  status?: string;
  last_collected_at?: string;
  numa_node_count?: number;
  pcie_device_count?: number;
  network_interface_count?: number;
  high_speed_nic_count?: number;
  rdma_capable?: boolean;
  warnings?: string[];
}

export interface NodeNetworkInterface {
  id?: string;
  name: string;
  mac_address?: string;
  ips?: string[];
  status?: string;
  speed_mbps?: number;
  driver?: string;
  pci_bus_id?: string;
  numa_node?: number;
  rx_bytes?: number;
  tx_bytes?: number;
  rdma_capable?: boolean;
}

export interface NodeDeviceLink {
  id?: string;
  source_type?: string;
  source_id?: string;
  target_type?: string;
  target_id?: string;
  relation_type?: string;
  distance_score?: number;
  status?: string;
  evidence?: Record<string, unknown>;
}

export interface NodeDiagnostic {
  key: string;
  name?: string;
  status: StatusKind | string;
  severity?: string;
  message?: string;
  checked_at?: string | number;
  raw?: unknown;
}

export interface NodeSchedulerStatus {
  status?: StatusKind | string;
  message?: string;
  cluster_status?: StatusKind | string;
  cluster_ready?: boolean;
  node_ready?: boolean;
  node_name?: string;
}

export interface NodeOnboardingState {
  stage?: StatusKind | string;
  next_action?: string;
  last_report_id?: string;
  last_report_status?: StatusKind | string;
  last_report_summary?: string;
}

export interface AgentInstallReport {
  id: string;
  node_id?: string;
  candidate_id?: string;
  join_token_id?: string;
  hostname?: string;
  ip?: string;
  os_type?: string;
  node_type?: string;
  phase: string;
  status: StatusKind | string;
  summary?: string;
  checks?: Array<Record<string, unknown>>;
  logs_excerpt?: string;
  remediation?: string;
  started_at?: string | number;
  finished_at?: string | number;
  created_at?: string | number;
}

export interface AgentInstallReportsResponse {
  items: AgentInstallReport[];
}

export interface WorkstationNode {
  id: string;
  name: string;
  hostname?: string;
  ip?: string;
  os?: string;
  os_version?: string;
  arch?: string;
  status: StatusKind | string;
  node_type?: string;
  node_role?: "control-plane" | "worker" | string;
  pool_id?: string;
  pool_name?: string;
  scheduling_state?: string;
  isolation_reason?: string;
  isolated_at?: string | number;
  isolated_by?: string;
  k8s_node_name?: string;
  k8s_ready?: boolean;
  scheduler_status?: NodeSchedulerStatus;
  onboarding?: NodeOnboardingState;
  agent_version?: string;
  last_heartbeat_at?: string | number;
  labels?: Record<string, unknown>;
  resource_summary?: NodeResourceSummary;
  accelerator_summary?: NodeAcceleratorSummary;
  docker_status?: string;
  runtime_info?: string;
  accelerators?: NodeAccelerator[];
  hardware_topology_summary?: NodeHardwareTopologySummary;
  network_interfaces?: NodeNetworkInterface[];
  device_links?: NodeDeviceLink[];
  diagnostics?: NodeDiagnostic[];
  services?: ServiceInstance[];
}

export type ComputePoolStatus = "active" | "disabled" | "maintenance";
export type ComputePoolType = "cpu" | "gpu" | "npu" | "mixed";
export type SchedulingMode = "auto" | "pool" | "node";

export interface ComputePoolAdmissionStatus {
  allowed: boolean;
  reason_code?: string;
  message?: string;
  maintenance_ends_at?: string | number;
  default_queue_id?: string;
  allowed_task_types?: string[];
}

export interface ComputePoolResourceAccelerator {
  type?: string;
  vendor?: string;
  model?: string;
  count?: number;
  memory_bytes?: number;
  runtime_resource_name?: string;
  source?: string;
}

export interface ComputePoolResourceModel {
  cpu_milli?: number;
  cpu_milli_known?: boolean;
  memory_bytes?: number;
  memory_known?: boolean;
  disk_bytes?: number;
  gpu_count?: number;
  gpu_memory_bytes?: number;
  npu_count?: number;
  accelerators?: ComputePoolResourceAccelerator[];
  runtime_resources?: Record<string, number>;
  topology_ready_node_count?: number;
  high_speed_nic_count?: number;
  rdma_capable_node_count?: number;
  network_interface_count?: number;
  pcie_device_count?: number;
  numa_node_count?: number;
  topology_warnings?: string[];
}

export interface ComputePool {
  id: string;
  name: string;
  description?: string;
  pool_type: ComputePoolType | string;
  status: ComputePoolStatus | string;
  max_active_tasks?: number | null;
  labels?: Record<string, unknown>;
  schedulable?: boolean;
  maintenance_enabled?: boolean;
  maintenance_starts_at?: string | number | null;
  maintenance_ends_at?: string | number | null;
  allowed_task_types?: string[];
  default_queue_id?: string | null;
  default_queue_name?: string;
  admission_rules?: Record<string, unknown>;
  resource_mapping?: Record<string, unknown>;
  admission_status?: ComputePoolAdmissionStatus;
  resource_model?: ComputePoolResourceModel;
  node_count?: number;
  online_node_count?: number;
  schedulable_node_count?: number;
  total_gpu_count?: number;
  total_npu_count?: number;
  reserved_cpu_milli?: number;
  reserved_memory_bytes?: number;
  reserved_gpu_count?: number;
  reserved_npu_count?: number;
  active_task_count?: number;
  health?: string;
  nodes?: WorkstationNode[];
  reservations?: ComputeTaskReservation[];
  tasks?: ComputeTask[];
  created_at?: string | number;
  updated_at?: string | number;
}

export interface ComputePoolListResponse {
  items: ComputePool[];
  summary?: Record<string, number>;
}

export interface ComputePoolDetailResponse extends ComputePool {
  nodes?: WorkstationNode[];
  reservations?: ComputeTaskReservation[];
  tasks?: ComputeTask[];
}

export type ComputeQueueStatus = "active" | "paused";

export interface ComputeQueue {
  id: string;
  name: string;
  description?: string;
  status: ComputeQueueStatus | string;
  priority: number;
  max_active_tasks: number;
  compute_pool_id?: string;
  pool_name?: string;
  is_default?: boolean;
  queued_task_count?: number;
  scheduling_task_count?: number;
  pulling_task_count?: number;
  running_task_count?: number;
  active_task_count?: number;
  failed_task_count?: number;
  succeeded_task_count?: number;
  canceled_task_count?: number;
  blocked_task_count?: number;
  reservation_summary?: Record<string, number>;
  waiting_reason_summary?: Record<string, number>;
  queued_tasks?: ComputeTask[];
  active_tasks?: ComputeTask[];
  recent_failed_tasks?: ComputeTask[];
  recent_succeeded_tasks?: ComputeTask[];
  created_at?: string | number;
  updated_at?: string | number;
}

export interface ComputeQueueListResponse {
  items: ComputeQueue[];
  summary?: Record<string, number>;
}

export type ComputeQuotaSubjectType = "user";
export type ComputeQuotaScopeType = "global" | "queue" | "pool";
export type ComputeQuotaStatus = "active" | "disabled";

export interface ComputeQuotaLimits {
  max_active_tasks?: number | null;
  max_queued_tasks?: number | null;
  max_gpu_count?: number | null;
  max_npu_count?: number | null;
  max_cpu_milli?: number | null;
  max_memory_bytes?: number | null;
}

export interface ComputeQuotaUsage {
  active_tasks?: number;
  queued_tasks?: number;
  gpu_count?: number;
  npu_count?: number;
  cpu_milli?: number;
  memory_bytes?: number;
}

export interface ComputeQuotaRemaining {
  active_tasks?: number | null;
  queued_tasks?: number | null;
  gpu_count?: number | null;
  npu_count?: number | null;
  cpu_milli?: number | null;
  memory_bytes?: number | null;
}

export interface ComputeQuotaBlockedTask {
  id: string;
  name: string;
  status: StatusKind | string;
  user_id?: string;
  user_name?: string;
  queue_id?: string;
  queue_name?: string;
  pool_id?: string;
  pool_name?: string;
  blocked_by?: string;
  reason?: string;
  schedule_result?: Record<string, unknown>;
  resource_request?: Record<string, unknown>;
  updated_at?: string | number;
}

export interface ComputeQuotaPolicy extends ComputeQuotaLimits {
  id: string;
  name: string;
  description?: string;
  subject_type: ComputeQuotaSubjectType | string;
  subject_id: string;
  subject_name?: string;
  scope_type: ComputeQuotaScopeType | string;
  queue_id?: string | null;
  queue_name?: string;
  pool_id?: string | null;
  pool_name?: string;
  limits?: ComputeQuotaLimits;
  usage?: ComputeQuotaUsage;
  remaining?: ComputeQuotaRemaining;
  blocked_tasks?: ComputeQuotaBlockedTask[];
  warning?: string;
  status: ComputeQuotaStatus | string;
  created_by?: string;
  created_at?: string | number;
  updated_at?: string | number;
}

export interface ComputeQuotaListResponse {
  items: ComputeQuotaPolicy[];
  summary?: Record<string, number>;
}

export interface NodeDiscoveryCandidate {
  id: string;
  scan_job_id?: string;
  source?: string;
  hostname?: string;
  ip: string;
  os_type: string;
  node_type: string;
  status: StatusKind | string;
  reachability?: string;
  notes?: string;
  last_error?: string;
  last_join_token_id?: string;
  registered_node_id?: string;
  confidence_score?: number;
  management_protocol?: string;
  open_ports?: number[];
  evidence?: Record<string, unknown>;
  metadata?: Record<string, unknown>;
  onboarding?: NodeOnboardingState;
  last_seen_at?: string | number;
  created_at?: string | number;
  updated_at?: string | number;
}

export interface DiscoveryScanJob {
  id: string;
  subnet: string;
  node_type: string;
  status: string;
  candidate_count: number;
  scanned_count?: number;
  failed_count?: number;
  progress_percent?: number;
  error_message?: string;
  cancel_requested_at?: string | number;
  created_at?: string | number;
  finished_at?: string | number;
}

export interface DiscoveryScanJobsResponse {
  items: DiscoveryScanJob[];
}

export interface DiscoveryCandidateListResponse {
  items: NodeDiscoveryCandidate[];
  pagination: {
    page: number;
    page_size: number;
    total: number;
    total_pages: number;
  };
}

export interface DiscoveryScanResult {
  job?: DiscoveryScanJob;
  subnet: string;
  candidates: NodeDiscoveryCandidate[];
}

export interface DiscoveryInviteResponse {
  token: string;
  join_command: string;
  candidate: NodeDiscoveryCandidate;
}

export interface ServiceTemplateParameter {
  key: string;
  label: string;
  type: "string" | "number" | "select" | "url" | "service";
  required?: boolean;
  options?: string[];
}

export interface ServiceTemplate {
  id: string;
  name: string;
  type: string;
  version?: string;
  description?: string;
  default_image?: string;
  default_port?: number;
  enabled?: boolean;
  recommended_device?: Record<string, unknown>;
  parameters_schema?: ServiceTemplateParameter[];
  parameters?: ServiceTemplateParameter[];
  default_values?: Record<string, unknown>;
  healthcheck?: Record<string, unknown>;
}

export interface ServiceInstance {
  id: string;
  name: string;
  template_id?: string;
  template_type?: string;
  status: StatusKind | string;
  health_status?: StatusKind | string;
  node_id?: string;
  node?: WorkstationNode;
  pool_id?: string;
  pool_name?: string;
  pool?: ComputePool;
  scheduling_mode?: SchedulingMode | string;
  image?: string;
  namespace?: string;
  workload_name?: string;
  service_name?: string;
  access_url?: string;
  ports?: Array<Record<string, unknown>>;
  parameters?: Record<string, unknown>;
  env?: Record<string, unknown>;
  resource_summary?: Record<string, unknown>;
  last_error?: string;
  created_at?: string | number;
  updated_at?: string | number;
  events?: ServiceEvent[];
}

export interface ServiceEvent {
  id?: string;
  reason?: string;
  message?: string;
  severity?: string;
  created_at?: string | number;
}

export interface DeployTask {
  id: string;
  name?: string;
  service_id?: string;
  action?: string;
  type?: string;
  target_type?: string;
  target_id?: string;
  status?: StatusKind | string;
  progress_percent?: number;
  current_step?: string;
  error_code?: string;
  error_message?: string;
  created_at?: string | number;
  updated_at?: string | number;
}

export interface ComputeTaskTemplateParameter {
  key: string;
  label: string;
  type: "string" | "number" | "select" | "url" | "service" | "boolean" | "textarea";
  required?: boolean;
  options?: string[];
  help?: string;
  placeholder?: string;
}

export interface ComputeTaskTemplate {
  id: string;
  name: string;
  type: string;
  version?: string;
  description?: string;
  default_image: string;
  parameters_schema?: ComputeTaskTemplateParameter[];
  default_values?: Record<string, unknown>;
  resource_requirements?: Record<string, unknown>;
  enabled?: boolean;
}

export interface ComputeTaskEvent {
  id: string;
  task_id: string;
  run_id?: string;
  severity: string;
  reason: string;
  message: string;
  payload?: Record<string, unknown>;
  created_at?: string | number;
}

export interface ComputeTaskRun {
  id: string;
  task_id: string;
  attempt: number;
  status: StatusKind | string;
  runner_type: string;
  external_job_id?: string;
  node_id?: string;
  started_at?: string | number;
  finished_at?: string | number;
  result?: Record<string, unknown>;
  error_code?: string;
  error_message?: string;
  created_at?: string | number;
}

export interface ComputeTaskLogLine {
  id: string;
  task_id: string;
  run_id?: string;
  source: string;
  message: string;
  created_at?: string | number;
}

export interface ComputeTaskReservation {
  id: string;
  task_id: string;
  run_id?: string;
  node_id: string;
  status: StatusKind | string;
  cpu_milli?: number;
  memory_bytes?: number;
  gpu_count?: number;
  npu_count?: number;
  reason?: string;
  reserved_at?: string | number;
  released_at?: string | number;
  created_at?: string | number;
  updated_at?: string | number;
}

export interface ComputeTaskEta {
  status: "estimated" | "insufficient_data" | "blocked" | "not_applicable" | "unknown" | string;
  queue_position?: number;
  estimated_wait_seconds_min?: number;
  estimated_wait_seconds_max?: number;
  estimated_start_at_min?: string | number;
  estimated_start_at_max?: string | number;
  confidence?: "low" | "medium" | "high" | string;
  basis?: string[];
  blocking_reason?: string;
}

export interface ComputeTask {
  id: string;
  name: string;
  template_id: string;
  template_name?: string;
  task_type: string;
  node_id?: string;
  node?: Pick<WorkstationNode, "id" | "name" | "node_type" | "node_role" | "status">;
  pool_id?: string;
  pool_name?: string;
  pool?: ComputePool;
  queue_id?: string;
  queue_name?: string;
  queue_status?: string;
  queue?: ComputeQueue;
  scheduling_mode?: SchedulingMode | string;
  status: StatusKind | string;
  priority: number;
  image: string;
  command?: string[];
  env?: Record<string, unknown>;
  parameters?: Record<string, unknown>;
  resource_request?: Record<string, unknown>;
  schedule_result?: Record<string, unknown>;
  runner_type?: string;
  external_job_id?: string;
  queue_position?: number;
  queue_wait_seconds?: number;
  eta?: ComputeTaskEta;
  reservation?: ComputeTaskReservation;
  reservation_summary?: Record<string, unknown>;
  progress_percent?: number;
  current_step?: string;
  error_code?: string;
  error_message?: string;
  created_by?: string;
  created_at?: string | number;
  updated_at?: string | number;
  queued_at?: string | number;
  scheduled_at?: string | number;
  started_at?: string | number;
  finished_at?: string | number;
  runs?: ComputeTaskRun[];
  events?: ComputeTaskEvent[];
  reservations?: ComputeTaskReservation[];
}

export interface ComputeTaskPayload {
  name?: string;
  template_id: string;
  queue_id?: string;
  node_id?: string;
  pool_id?: string;
  scheduling_mode?: SchedulingMode;
  priority?: number;
  image?: string;
  command?: string[];
  env?: Record<string, unknown>;
  parameters?: Record<string, unknown>;
  resource_request?: Record<string, unknown>;
}

export interface ComputeTaskValidation {
  feasible: boolean;
  reason?: string;
  selected_node?: Record<string, unknown>;
  pool?: ComputePool;
  pool_admission?: ComputePoolAdmissionStatus;
  candidates: Array<Record<string, unknown>>;
  checks: Array<Record<string, unknown>>;
}

export interface ComputeTaskOverview {
  summary: Record<string, number>;
  reservation_summary?: Record<string, number>;
  waiting_reason_summary?: Record<string, number>;
  scheduler_config?: ComputeSchedulerConfig;
  active_task_summary?: ComputeTaskActiveSummary;
  timeout_summary?: ComputeTaskTimeoutSummary;
  recent_tasks: ComputeTask[];
}

export interface ComputeTaskLogs {
  lines: ComputeTaskLogLine[];
}

export interface ComputeSchedulerConfig {
  max_active_tasks?: number;
  max_active_tasks_per_node?: number;
  queued_timeout_seconds?: number;
  scheduling_timeout_seconds?: number;
  running_timeout_seconds?: number;
  orphan_reservation_grace_seconds?: number;
}

export interface ComputeSchedulerPolicy {
  max_active_tasks: number;
  max_active_tasks_per_node: number;
  queued_timeout_seconds: number;
  scheduling_timeout_seconds: number;
  running_timeout_seconds: number;
  orphan_reservation_grace_seconds: number;
  manual_node_selection_enabled: boolean;
  manual_node_unavailable_policy: string;
}

export interface ComputeSchedulerPolicyResponse {
  policy: ComputeSchedulerPolicy;
  defaults: ComputeSchedulerPolicy;
  effective_policy: ComputeSchedulerPolicy;
  updated_at?: string | number;
}

export interface ComputeReservationListResponse {
  summary: Record<string, number>;
  items: ComputeTaskReservation[];
}

export interface ComputeTaskActiveSummary {
  global_active_count?: number;
}

export interface ComputeTaskTimeoutSummary {
  queued_timeout_count?: number;
  scheduling_timeout_count?: number;
  running_timeout_count?: number;
}

export interface PlatformAlert {
  id: string;
  severity: string;
  category: string;
  source_type: string;
  source_id?: string;
  source_name?: string;
  title: string;
  message: string;
  status: string;
  dedupe_key?: string;
  first_seen_at?: string | number;
  last_seen_at?: string | number;
  acked_at?: string | number;
  acked_by?: string;
  resolved_at?: string | number;
  resolved_by?: string;
  occurrence_count?: number;
  payload?: Record<string, unknown>;
  created_at?: string | number;
  updated_at?: string | number;
}

export interface PlatformLogRecord {
  id: string;
  log_time?: string | number;
  source_type: string;
  source_id?: string;
  source_name?: string;
  node_id?: string;
  service_id?: string;
  severity: string;
  category: string;
  message: string;
  payload?: Record<string, unknown>;
}

export interface PlatformLogsResponse {
  items: PlatformLogRecord[];
  pagination: {
    page: number;
    page_size: number;
    total: number;
    total_pages: number;
  };
}

export interface PlatformLogsSummary {
  total: number;
  by_severity: Record<string, number>;
}

export interface AuditEvent {
  id: string;
  event_time: string;
  actor_user_id?: string;
  actor_username?: string;
  actor_display_name?: string;
  client_type: string;
  client_name: string;
  ip_address?: string;
  module: string;
  action: string;
  object_type: string;
  object_id?: string;
  object_name?: string;
  result: string;
  failure_reason?: string;
  request_id?: string;
}

export interface AuditEventDetail extends AuditEvent {
  actor_role_code?: string;
  user_agent?: string;
  change_summary?: Record<string, unknown>;
  metadata?: Record<string, unknown>;
  created_at?: string;
}

export interface AuditEventsResponse {
  items: AuditEvent[];
  pagination: {
    page: number;
    page_size: number;
    total: number;
    total_pages: number;
  };
}

export type BackupJobType = "manual" | "scheduled" | "pre_restore_snapshot" | string;
export type BackupJobStatus = "pending" | "running" | "succeeded" | "failed" | "canceled" | string;
export type RestoreJobType = "validate" | "dry_run" | "restore_current" | "restore_migration" | string;
export type RestoreJobStatus = "pending" | "running" | "succeeded" | "failed" | "canceled" | string;

export interface BackupManifest {
  format_version: string;
  backup_id: string;
  backup_type: string;
  created_at: string;
  source_control_plane_id?: string;
  source_hostname?: string;
  source_public_base_url?: string;
  app_version?: string;
  git_commit?: string;
  schema_version?: number;
  backup_scope?: string[];
  requires_min_app_version?: string;
  notes?: string;
}

export interface BackupPolicy {
  id: string;
  enabled: boolean;
  schedule_type: string;
  schedule_time: string;
  schedule_weekday: number;
  retention_count: number;
  retention_days: number;
  backup_dir: string;
  capacity_warning_bytes: number;
  last_run_at?: number | null;
  last_status?: string;
  created_at: number;
  updated_at: number;
  updated_by?: string;
}

export interface BackupPolicyPatch {
  enabled?: boolean;
  schedule_type?: string;
  schedule_time?: string;
  schedule_weekday?: number;
  retention_count?: number;
  retention_days?: number;
  backup_dir?: string;
  capacity_warning_bytes?: number;
}

export interface BackupChecksumFile {
  path: string;
  sha256: string;
  size_bytes: number;
}

export interface BackupChecksums {
  files: BackupChecksumFile[];
}

export interface BackupJob {
  id: string;
  job_type: BackupJobType;
  status: BackupJobStatus;
  backup_file_name?: string;
  backup_file_path?: string;
  backup_size_bytes?: number;
  backup_scope?: string[];
  manifest?: BackupManifest;
  checksums?: BackupChecksums;
  failure_reason?: string;
  started_at?: number | null;
  finished_at?: number | null;
  created_by?: string;
  created_at: number;
  updated_at: number;
}

export interface BackupJobList {
  items: BackupJob[];
  total: number;
  page: number;
  page_size: number;
}

export interface BackupOverview {
  policy: BackupPolicy;
  jobs: BackupJobList;
  latest_job?: BackupJob;
}

export interface BackupValidationCheck {
  name: string;
  status: "passed" | "failed" | string;
  message?: string;
}

export interface BackupPackageValidationReport {
  valid: boolean;
  format_version?: string;
  backup_id?: string;
  errors: string[];
  warnings: string[];
  validated_at: number;
  status: "valid" | "invalid" | string;
  checks: BackupValidationCheck[];
  manifest?: BackupManifest;
  failure_reason?: string;
}

export type RestorePrecheckReport = BackupPackageValidationReport;

export interface RestoreImpactSummary {
  backup_id?: string;
  target_control_plane?: string;
  will_restore?: string[];
  will_overwrite?: string[];
  warnings?: string[];
}

export interface RestoreJob {
  id: string;
  job_type: RestoreJobType;
  status: RestoreJobStatus;
  backup_job_id?: string;
  uploaded_file_path?: string;
  manifest?: BackupManifest;
  precheck_report?: RestorePrecheckReport;
  impact_summary?: RestoreImpactSummary;
  failure_reason?: string;
  started_at?: number | null;
  finished_at?: number | null;
  created_by?: string;
  created_at: number;
  updated_at: number;
}

export interface RestoreJobList {
  items: RestoreJob[];
  total: number;
  page: number;
  page_size: number;
}

export interface RestoreUpload {
  upload_id: string;
  uploaded_file_ref: string;
  file_name: string;
  size_bytes: number;
}

export interface RestorePackageRequest {
  upload_id?: string;
  uploaded_file_ref?: string;
  package_path?: string;
}

export interface BackupOverviewResponse {
  overview: BackupOverview;
}

export interface BackupPolicyResponse {
  policy: BackupPolicy;
}

export interface BackupJobResponse {
  job: BackupJob;
}

export interface BackupJobListResponse {
  jobs: BackupJobList;
}

export interface RestoreJobResponse {
  job: RestoreJob;
}

export interface RestoreJobListResponse {
  jobs: RestoreJobList;
}

export interface RestoreUploadResponse {
  upload: RestoreUpload;
}

export interface ResourceTopologySummary {
  pool_count?: number;
  node_count?: number;
  online_node_count?: number;
  schedulable_node_count?: number;
  service_count?: number;
  abnormal_service_count?: number;
  running_task_count?: number;
  queued_task_count?: number;
  blocked_task_count?: number;
  failed_task_count?: number;
  alert_count?: number;
  total_gpu_count?: number;
  reserved_gpu_count?: number;
  reserved_npu_count?: number;
  topology_ready_node_count?: number;
  high_speed_nic_count?: number;
  rdma_capable_node_count?: number;
  topology_warnings?: string[];
}

export interface ResourceTopologyEdge {
  id: string;
  from: string;
  to: string;
  type: string;
  status?: string;
}

export interface ResourceTopologyNode extends WorkstationNode {}

export interface ResourceTopologyTask extends ComputeTask {}

export interface ResourceTopologyService extends ServiceInstance {}

export interface ResourceTopologyPool extends ComputePool {}

export interface ResourceTopologyResponse {
  summary: ResourceTopologySummary;
  pools: ResourceTopologyPool[];
  quota_policies: ComputeQuotaPolicy[];
  queues: ComputeQueue[];
  nodes: ResourceTopologyNode[];
  services: ResourceTopologyService[];
  tasks: ResourceTopologyTask[];
  reservations: ComputeTaskReservation[];
  alerts: PlatformAlert[];
  edges: ResourceTopologyEdge[];
}

export interface OpsWorkbenchSummary {
  open_alert_count?: number;
  unhealthy_node_count?: number;
  unhealthy_service_count?: number;
  recent_failed_task_count?: number;
}

export interface OpsWorkbenchNode {
  id?: string;
  name?: string;
  status?: string;
  last_heartbeat_at?: string | number;
}

export interface OpsWorkbenchService {
  id?: string;
  name?: string;
  status?: string;
  health_status?: string;
  last_error?: string;
}

export interface OpsWorkbenchData {
  open_alerts: PlatformAlert[];
  unhealthy_nodes: OpsWorkbenchNode[];
  unhealthy_services: OpsWorkbenchService[];
  recent_failed_tasks: DeployTask[];
  recent_logs: PlatformLogRecord[];
  summary: OpsWorkbenchSummary;
}

export interface JoinTokenResponse {
  token: string;
  join_command: string;
  expires_at?: string | number;
  k3s_managed?: boolean;
}

export interface JoinRecord {
  id: string;
  name?: string;
  used_count?: number;
  expires_at?: string | number;
  revoked_at?: string | number;
  created_at?: string | number;
  status?: string;
}

export interface DeployValidation {
  valid: boolean;
  reason?: string;
  checks: Array<{ key: string; status: string; message: string }>;
  blocking_errors?: unknown[];
  warnings?: unknown[];
  selected_node?: Record<string, unknown>;
  candidates?: Array<Record<string, unknown>>;
  pool?: ComputePool;
  pool_admission?: ComputePoolAdmissionStatus;
  scheduling_mode?: SchedulingMode | string;
}

export interface DeployPayload {
  template_id: string;
  node_id?: string;
  pool_id?: string;
  scheduling_mode?: Extract<SchedulingMode, "pool" | "node">;
  parameters: Record<string, unknown>;
}

export interface ServiceLogs {
  lines: Array<{ timestamp?: string | number; level?: string; message?: string }>;
}

export interface InstallStateResponse {
  initialized: boolean;
  status: string;
  recommended_step: string;
}

export interface PreflightCheck {
  key: string;
  label: string;
  severity: "passed" | "warning" | "blocked";
  message: string;
  details?: Record<string, unknown>;
}

export interface PreflightReport {
  status: "passed" | "warning" | "blocked";
  summary: string;
  checks: PreflightCheck[];
  created_at: number;
}

export interface PreflightReportRecord extends PreflightReport {
  id: string;
  trigger: string;
  config_snapshot_json?: string;
  created_by?: string;
}

export interface PreflightReportListResponse {
  items: PreflightReportRecord[];
}

export interface ServerConfigItem {
  key: string;
  value: string;
  pending_value?: string;
  value_type: string;
  scope: string;
  editable: boolean;
  requires_restart: boolean;
  description: string;
  updated_at: number;
  updated_by?: string;
}

export interface ComponentStatus {
  key: string;
  name: string;
  type: string;
  status: string;
  required: boolean;
  version_or_path: string;
  message?: string;
  checked_at: number;
}

export interface PlatformServerStatus {
  status: string;
  version: string;
  started_at: number;
  uptime_seconds: number;
  listen_addr: string;
  public_base_url: string;
  runtime_mode: string;
  database: Record<string, unknown>;
  k3s: Record<string, unknown>;
  has_pending_restart: boolean;
}

export interface InstallCompletePayload {
  config: Record<string, string>;
  admin: {
    username?: string;
    password: string;
    display_name?: string;
    note?: string;
    description?: string;
  };
}

export interface PlatformDeployTargetOption {
  kind: "control-plane" | "agent" | string;
  label: string;
  description?: string;
  os_types: string[];
  actions_by_os: Record<string, string[]>;
}

export interface PlatformDeployOptions {
  server_url: string;
  supported_node_types: string[];
  targets: PlatformDeployTargetOption[];
}

export interface PlatformDeployCommand {
  key: string;
  label: string;
  shell: string;
  command: string;
  description?: string;
}

export interface PlatformDeployStep {
  key: string;
  title: string;
  description: string;
}

export interface PlatformDeployPlanRequest {
  target_kind: "control-plane" | "agent";
  os_type: "linux" | "windows";
  action: "preflight" | "install" | "upgrade" | "uninstall";
  server_url?: string;
  node_type?: "gpu" | "npu" | "cpu";
  port?: number;
  wait_timeout_seconds?: number;
  expires_in_minutes?: number;
  max_uses?: number | null;
  install_dir?: string;
  data_dir?: string;
  config_path?: string;
  log_path?: string;
  report_dir?: string;
  skip_k3s?: boolean;
}

export interface PlatformDeployPlanResponse {
  target_kind: string;
  os_type: string;
  action: string;
  title: string;
  summary: string;
  server_url: string;
  parameters: Record<string, unknown>;
  commands: PlatformDeployCommand[];
  steps: PlatformDeployStep[];
  evidence_files: string[];
  scripts: string[];
  warnings?: string[];
  join_token?: string;
}
