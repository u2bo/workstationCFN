import type {
  ApiUser,
  AgentInstallReportsResponse,
  AuditEventDetail,
  AuditEventsResponse,
  AuthResponse,
  BackupJob,
  BackupJobList,
  BackupJobListResponse,
  BackupJobResponse,
  BackupOverview,
  BackupOverviewResponse,
  BackupPolicy,
  BackupPolicyPatch,
  BackupPolicyResponse,
  BootstrapState,
  ComputeTask,
  ComputeTaskLogs,
  ComputeTaskOverview,
  ComputeTaskPayload,
  ComputePool,
  ComputePoolDetailResponse,
  ComputePoolListResponse,
  ComputeQuotaListResponse,
  ComputeQuotaPolicy,
  ComputeQueue,
  ComputeQueueListResponse,
  ComputeReservationListResponse,
  ComputeSchedulerPolicy,
  ComputeSchedulerPolicyResponse,
  ComputeTaskTemplate,
  ComputeTaskValidation,
  DashboardOverview,
  DirectoryLoginTestResult,
  DirectoryRoleMapping,
  DirectorySettings,
  DiscoveryScanJob,
  DiscoveryScanJobsResponse,
  DiscoveryInviteResponse,
  DiscoveryCandidateListResponse,
  DiscoveryScanResult,
  DeployPayload,
  DeployTask,
  DeployValidation,
  IdentityProvider,
  IdentityProviderMapping,
  ComponentStatus,
  InstallCompletePayload,
  InstallStateResponse,
  JoinRecord,
  JoinTokenResponse,
  LoginOptions,
  ManagedRole,
  ManagedUser,
  NodeDiscoveryCandidate,
  OpsWorkbenchData,
  PlatformAlert,
  PlatformDeployOptions,
  PlatformDeployPlanRequest,
  PlatformDeployPlanResponse,
  PlatformLogsResponse,
  PlatformLogsSummary,
  PlatformServerStatus,
  PreflightReport,
  PreflightReportListResponse,
  ResourceTopologyResponse,
  RestoreJob,
  RestoreJobList,
  RestoreJobListResponse,
  RestoreJobResponse,
  RestorePackageRequest,
  RestoreUpload,
  RestoreUploadResponse,
  ServiceEvent,
  ServiceInstance,
  ServiceLogs,
  ServerConfigItem,
  ServiceTemplate,
  WorkstationNode
} from "../types";

interface ApiEnvelope<T> {
  data?: T;
  error?: {
    code: string;
    message: string;
    details?: Record<string, unknown>;
  };
  request_id?: string;
}

export class ApiClientError extends Error {
  code: string;
  status: number;
  details?: Record<string, unknown>;

  constructor(message: string, code: string, status: number, details?: Record<string, unknown>) {
    super(message);
    this.name = "ApiClientError";
    this.code = code;
    this.status = status;
    this.details = details;
  }
}

const TOKEN_KEY = "workstation_token";
const AUTH_REFRESHED_EVENT = "workstation-auth-refreshed";
const AUTH_EXPIRED_EVENT = "workstation-auth-expired";

let refreshPromise: Promise<AuthResponse> | null = null;

export function getStoredToken() {
  return localStorage.getItem(TOKEN_KEY) || "";
}

export function setStoredToken(token: string) {
  if (token) localStorage.setItem(TOKEN_KEY, token);
  else localStorage.removeItem(TOKEN_KEY);
}

function emitAuthEvent(eventName: string, detail?: AuthResponse) {
  if (typeof window === "undefined") return;
  window.dispatchEvent(new CustomEvent(eventName, { detail }));
}

async function parseEnvelope<T>(response: Response) {
  return (await response.json().catch(() => ({}))) as ApiEnvelope<T>;
}

async function doRequest<T>(path: string, options: RequestInit & { auth?: boolean; retryOnUnauthorized?: boolean } = {}): Promise<T> {
  const token = options.auth === false ? "" : getStoredToken();
  const headers = new Headers(options.headers);
  headers.set("content-type", "application/json");
  headers.set("x-workstation-client", "web_console");
  if (token) headers.set("authorization", `Bearer ${token}`);

  const response = await fetch(path, {
    ...options,
    headers,
    credentials: "same-origin"
  });
  const envelope = await parseEnvelope<T>(response);
  if (!response.ok || envelope.error) {
    throw new ApiClientError(
      envelope.error?.message || response.statusText,
      envelope.error?.code || "HTTP_ERROR",
      response.status,
      envelope.error?.details
    );
  }
  return envelope.data as T;
}

async function refreshAccessToken() {
  if (!refreshPromise) {
    refreshPromise = doRequest<AuthResponse>("/api/v1/auth/refresh", {
      method: "POST",
      auth: false,
      body: "{}"
    })
      .then((auth) => {
        setStoredToken(auth.access_token);
        emitAuthEvent(AUTH_REFRESHED_EVENT, auth);
        return auth;
      })
      .catch((error) => {
        setStoredToken("");
        emitAuthEvent(AUTH_EXPIRED_EVENT);
        throw error;
      })
      .finally(() => {
        refreshPromise = null;
      });
  }
  return refreshPromise;
}

async function request<T>(path: string, options: RequestInit & { auth?: boolean; retryOnUnauthorized?: boolean } = {}): Promise<T> {
  try {
    return await doRequest<T>(path, options);
  } catch (error) {
    const shouldRetry =
      options.auth !== false &&
      options.retryOnUnauthorized !== false &&
      error instanceof ApiClientError &&
      error.status === 401 &&
      path !== "/api/v1/auth/refresh" &&
      path !== "/api/v1/auth/login" &&
      path !== "/api/v1/auth/bootstrap";

    if (!shouldRetry) throw error;

    await refreshAccessToken();
    return doRequest<T>(path, { ...options, retryOnUnauthorized: false });
  }
}

async function doFormRequest<T>(
  path: string,
  formData: FormData,
  options: RequestInit & { auth?: boolean; retryOnUnauthorized?: boolean } = {}
): Promise<T> {
  const token = options.auth === false ? "" : getStoredToken();
  const headers = new Headers(options.headers);
  headers.set("x-workstation-client", "web_console");
  if (token) headers.set("authorization", `Bearer ${token}`);

  const response = await fetch(path, {
    ...options,
    method: options.method || "POST",
    body: formData,
    headers,
    credentials: "same-origin"
  });
  const envelope = await parseEnvelope<T>(response);
  if (!response.ok || envelope.error) {
    throw new ApiClientError(
      envelope.error?.message || response.statusText,
      envelope.error?.code || "HTTP_ERROR",
      response.status,
      envelope.error?.details
    );
  }
  return envelope.data as T;
}

async function requestForm<T>(
  path: string,
  formData: FormData,
  options: RequestInit & { auth?: boolean; retryOnUnauthorized?: boolean } = {}
): Promise<T> {
  try {
    return await doFormRequest<T>(path, formData, options);
  } catch (error) {
    const shouldRetry =
      options.auth !== false &&
      options.retryOnUnauthorized !== false &&
      error instanceof ApiClientError &&
      error.status === 401 &&
      path !== "/api/v1/auth/refresh" &&
      path !== "/api/v1/auth/login" &&
      path !== "/api/v1/auth/bootstrap";

    if (!shouldRetry) throw error;

    await refreshAccessToken();
    return doFormRequest<T>(path, formData, { ...options, retryOnUnauthorized: false });
  }
}

function queryString(params?: Record<string, string | number | undefined>) {
  const search = new URLSearchParams();
  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined && value !== "") search.set(key, String(value));
  });
  const text = search.toString();
  return text ? `?${text}` : "";
}

export const apiClient = {
  bootstrap: () => request<BootstrapState>("/api/v1/auth/bootstrap", { auth: false }),
  setup: (payload: { username: string; password: string }) =>
    request<AuthResponse>("/api/v1/auth/bootstrap", { method: "POST", auth: false, body: JSON.stringify(payload) }),
  login: (payload: { username: string; password: string }) =>
    request<AuthResponse>("/api/v1/auth/login", { method: "POST", auth: false, body: JSON.stringify(payload) }),
  loginOptions: () => request<LoginOptions>("/api/v1/auth/login-options", { auth: false }),
  ldapLogin: (payload: { username: string; password: string }) =>
    request<AuthResponse>("/api/v1/auth/ldap-login", { method: "POST", auth: false, body: JSON.stringify(payload) }),
  idpAuthorizeUrl: (providerId: string, redirectAfterLogin = "#/dashboard") =>
    request<{ authorize_url: string }>(
      `/api/v1/auth/idp/${providerId}/authorize-url${queryString({ redirect_after_login: redirectAfterLogin })}`,
      { auth: false }
    ),
  exchangeIdentityLogin: (payload: { code: string }) =>
    request<AuthResponse>("/api/v1/auth/idp/exchange", { method: "POST", auth: false, body: JSON.stringify(payload) }),
  refresh: () => refreshAccessToken(),
  logout: () => request<{ ok: boolean }>("/api/v1/auth/logout", { method: "POST", body: "{}" }),
  logoutAll: () => request<{ ok: boolean }>("/api/v1/auth/logout-all", { method: "POST", body: "{}" }),
  me: () => request<ApiUser>("/api/v1/auth/me"),
  permissionCatalog: () => request<string[]>("/api/v1/permission-catalog"),
  users: () => request<ManagedUser[]>("/api/v1/users"),
  user: (id: string) => request<ManagedUser>(`/api/v1/users/${id}`),
  createUser: (payload: { username: string; display_name: string; description?: string; password: string; role_id: string }) =>
    request<ManagedUser>("/api/v1/users", { method: "POST", body: JSON.stringify(payload) }),
  updateUser: (id: string, payload: { display_name?: string; description?: string; role_id?: string }) =>
    request<ManagedUser>(`/api/v1/users/${id}`, { method: "PATCH", body: JSON.stringify(payload) }),
  deleteUser: (id: string) => request<{ ok: boolean }>(`/api/v1/users/${id}`, { method: "DELETE" }),
  resetUserPassword: (id: string, payload: { password: string }) =>
    request<{ ok: boolean }>(`/api/v1/users/${id}/reset-password`, { method: "POST", body: JSON.stringify(payload) }),
  disableUser: (id: string) => request<{ ok: boolean }>(`/api/v1/users/${id}/disable`, { method: "POST", body: "{}" }),
  enableUser: (id: string) => request<{ ok: boolean }>(`/api/v1/users/${id}/enable`, { method: "POST", body: "{}" }),
  logoutAllUserSessions: (id: string) => request<{ ok: boolean }>(`/api/v1/users/${id}/logout-all`, { method: "POST", body: "{}" }),
  roles: () => request<ManagedRole[]>("/api/v1/roles"),
  role: (id: string) => request<ManagedRole>(`/api/v1/roles/${id}`),
  createRole: (payload: { code: string; name: string; description?: string; permissions: string[] }) =>
    request<ManagedRole>("/api/v1/roles", { method: "POST", body: JSON.stringify(payload) }),
  updateRole: (id: string, payload: { name?: string; description?: string; status?: string; permissions?: string[] }) =>
    request<ManagedRole>(`/api/v1/roles/${id}`, { method: "PATCH", body: JSON.stringify(payload) }),
  cloneRole: (id: string, payload: { code: string; name: string }) =>
    request<ManagedRole>(`/api/v1/roles/${id}/clone`, { method: "POST", body: JSON.stringify(payload) }),
  deleteRole: (id: string) => request<{ ok: boolean }>(`/api/v1/roles/${id}`, { method: "DELETE" }),
  directorySettings: () => request<DirectorySettings>("/api/v1/directory/settings"),
  updateDirectorySettings: (payload: Partial<DirectorySettings> & { bind_password?: string }) =>
    request<DirectorySettings>("/api/v1/directory/settings", { method: "PUT", body: JSON.stringify(payload) }),
  testDirectoryConnection: () =>
    request<{ ok: boolean; message: string }>("/api/v1/directory/test-connection", { method: "POST", body: "{}" }),
  testDirectoryLogin: (payload: { username: string; password: string }) =>
    request<DirectoryLoginTestResult>("/api/v1/directory/test-login", { method: "POST", body: JSON.stringify(payload) }),
  directoryRoleMappings: () => request<DirectoryRoleMapping[]>("/api/v1/directory/role-mappings"),
  createDirectoryRoleMapping: (payload: Omit<DirectoryRoleMapping, "id"> & { id?: string }) =>
    request<DirectoryRoleMapping>("/api/v1/directory/role-mappings", { method: "POST", body: JSON.stringify(payload) }),
  updateDirectoryRoleMapping: (id: string, payload: Partial<DirectoryRoleMapping>) =>
    request<{ ok: boolean }>(`/api/v1/directory/role-mappings/${id}`, { method: "PATCH", body: JSON.stringify(payload) }),
  deleteDirectoryRoleMapping: (id: string) => request<{ ok: boolean }>(`/api/v1/directory/role-mappings/${id}`, { method: "DELETE" }),
  identityProviders: () => request<IdentityProvider[]>("/api/v1/identity-providers"),
  identityProvider: (id: string) => request<IdentityProvider>(`/api/v1/identity-providers/${id}`),
  createIdentityProvider: (payload: Partial<IdentityProvider>) =>
    request<IdentityProvider>("/api/v1/identity-providers", { method: "POST", body: JSON.stringify(payload) }),
  updateIdentityProvider: (id: string, payload: Partial<IdentityProvider>) =>
    request<IdentityProvider>(`/api/v1/identity-providers/${id}`, { method: "PATCH", body: JSON.stringify(payload) }),
  deleteIdentityProvider: (id: string) => request<{ ok: boolean }>(`/api/v1/identity-providers/${id}`, { method: "DELETE" }),
  testIdentityProviderConnection: (id: string) =>
    request<{ ok: boolean; status: string; message: string }>(`/api/v1/identity-providers/${id}/test-connection`, {
      method: "POST",
      body: "{}"
    }),
  identityProviderMappings: (providerId: string) => request<IdentityProviderMapping[]>(`/api/v1/identity-providers/${providerId}/mappings`),
  createIdentityProviderMapping: (providerId: string, payload: Partial<IdentityProviderMapping>) =>
    request<IdentityProviderMapping>(`/api/v1/identity-providers/${providerId}/mappings`, { method: "POST", body: JSON.stringify(payload) }),
  updateIdentityProviderMapping: (providerId: string, mappingId: string, payload: Partial<IdentityProviderMapping>) =>
    request<IdentityProviderMapping>(`/api/v1/identity-providers/${providerId}/mappings/${mappingId}`, {
      method: "PATCH",
      body: JSON.stringify(payload)
    }),
  deleteIdentityProviderMapping: (providerId: string, mappingId: string) =>
    request<{ ok: boolean }>(`/api/v1/identity-providers/${providerId}/mappings/${mappingId}`, { method: "DELETE" }),
  dashboard: () => request<DashboardOverview>("/api/v1/dashboard/overview"),
  resourceTopology: () => request<ResourceTopologyResponse>("/api/v1/resource-topology"),
  nodes: () => request<WorkstationNode[]>("/api/v1/nodes"),
  node: (id: string) => request<WorkstationNode>(`/api/v1/nodes/${id}`),
  discoveryJobs: () => request<DiscoveryScanJobsResponse>("/api/v1/nodes/discovery/jobs"),
  discoveryJob: (id: string) => request<DiscoveryScanJob>(`/api/v1/nodes/discovery/jobs/${id}`),
  cancelDiscoveryScan: (id: string) =>
    request<DiscoveryScanJob>(`/api/v1/nodes/discovery/jobs/${id}/cancel`, { method: "POST", body: "{}" }),
  discoveryCandidates: (page = 1, pageSize = 10, scanJobId = "") => {
    const search = new URLSearchParams({ page: String(page), page_size: String(pageSize) });
    if (scanJobId) search.set("scan_job_id", scanJobId);
    return request<DiscoveryCandidateListResponse>(`/api/v1/nodes/discovery/candidates?${search.toString()}`);
  },
  discoveryCandidate: (id: string) => request<NodeDiscoveryCandidate>(`/api/v1/nodes/discovery/candidates/${id}`),
  nodeInstallReports: (id: string) => request<AgentInstallReportsResponse>(`/api/v1/nodes/${id}/install-reports`),
  discoveryCandidateInstallReports: (id: string) =>
    request<AgentInstallReportsResponse>(`/api/v1/nodes/discovery/candidates/${id}/install-reports`),
  scanDiscovery: (payload: { subnet: string; node_type?: string }) =>
    request<DiscoveryScanResult>("/api/v1/nodes/discovery/scan", { method: "POST", body: JSON.stringify(payload) }),
  createDiscoveryCandidate: (payload: { ip: string; hostname?: string; os_type: string; node_type: string; notes?: string }) =>
    request<NodeDiscoveryCandidate>("/api/v1/nodes/discovery/candidates", { method: "POST", body: JSON.stringify(payload) }),
  inviteDiscoveryCandidate: (id: string, payload: { expires_in_minutes: number; max_uses?: number | null }) =>
    request<DiscoveryInviteResponse>(`/api/v1/nodes/discovery/candidates/${id}/invite`, { method: "POST", body: JSON.stringify(payload) }),
  alerts: () => request<PlatformAlert[]>("/api/v1/alerts"),
  alert: (id: string) => request<PlatformAlert>(`/api/v1/alerts/${id}`),
  acknowledgeAlert: (id: string) => request<PlatformAlert>(`/api/v1/alerts/${id}/ack`, { method: "POST", body: "{}" }),
  resolveAlert: (id: string) => request<PlatformAlert>(`/api/v1/alerts/${id}/resolve`, { method: "POST", body: "{}" }),
  platformLogs: (params: { page?: number; pageSize?: number; keyword?: string; sourceType?: string; nodeId?: string; serviceId?: string; severity?: string }) => {
    const search = new URLSearchParams();
    if (params.page) search.set("page", String(params.page));
    if (params.pageSize) search.set("page_size", String(params.pageSize));
    if (params.keyword) search.set("keyword", params.keyword);
    if (params.sourceType) search.set("source_type", params.sourceType);
    if (params.nodeId) search.set("node_id", params.nodeId);
    if (params.serviceId) search.set("service_id", params.serviceId);
    if (params.severity) search.set("severity", params.severity);
    return request<PlatformLogsResponse>(`/api/v1/logs?${search.toString()}`);
  },
  platformLogsSummary: () => request<PlatformLogsSummary>("/api/v1/logs/summary"),
  opsWorkbench: () => request<OpsWorkbenchData>("/api/v1/ops/workbench"),
  auditEvents: (params?: Record<string, string | number | undefined>) =>
    request<AuditEventsResponse>(`/api/v1/audit-events${queryString(params)}`),
  auditEvent: (id: string) => request<AuditEventDetail>(`/api/v1/audit-events/${id}`),
  auditEventsExportUrl: (params?: Record<string, string | number | undefined>) =>
    `/api/v1/audit-events/export.csv${queryString(params)}`,
  deleteNode: (id: string) => request<{ ok: boolean }>(`/api/v1/nodes/${id}`, { method: "DELETE" }),
  saveNodeLabels: (id: string, labels: Record<string, unknown>) =>
    request<WorkstationNode>(`/api/v1/nodes/${id}/labels`, { method: "PATCH", body: JSON.stringify({ labels }) }),
  isolateNode: (id: string, payload: { reason: string }) =>
    request<WorkstationNode>(`/api/v1/nodes/${id}/isolate`, { method: "POST", body: JSON.stringify(payload) }),
  restoreNode: (id: string) =>
    request<WorkstationNode>(`/api/v1/nodes/${id}/restore`, { method: "POST", body: "{}" }),
  createJoinToken: (payload: { name: string; os_type: string; node_type: string; expires_in_minutes: number; max_uses: number | null }) =>
    request<JoinTokenResponse>("/api/v1/nodes/join-token", { method: "POST", body: JSON.stringify(payload) }),
  joinRecords: () => request<JoinRecord[]>("/api/v1/nodes/join-records"),
  installState: () => request<InstallStateResponse>("/api/v1/install/state", { auth: false }),
  installPreflight: () => request<PreflightReport>("/api/v1/install/preflight", { auth: false }),
  installValidateConfig: (payload: { config: Record<string, string> }) =>
    request<{ ok: boolean; items: ServerConfigItem[] }>("/api/v1/install/validate-config", { method: "POST", auth: false, body: JSON.stringify(payload) }),
  installComplete: (payload: InstallCompletePayload) =>
    request<{ ok: boolean }>("/api/v1/install/complete", { method: "POST", auth: false, body: JSON.stringify(payload) }),
  platformServerStatus: () => request<PlatformServerStatus>("/api/v1/platform/server-status"),
  platformServerConfig: () => request<ServerConfigItem[]>("/api/v1/platform/server-config"),
  platformUpdateServerConfig: (payload: { values: Record<string, string> }) =>
    request<ServerConfigItem[]>("/api/v1/platform/server-config", { method: "PATCH", body: JSON.stringify(payload) }),
  platformServerPreflight: () => request<PreflightReport>("/api/v1/platform/server-preflight", { method: "POST", body: "{}" }),
  platformPreflightReports: () => request<PreflightReportListResponse>("/api/v1/platform/server-preflight/reports"),
  backupOverview: () => request<BackupOverviewResponse>("/api/v1/platform/backups/overview").then((response): BackupOverview => response.overview),
  backups: (page = 1, pageSize = 20) =>
    request<BackupJobListResponse>(`/api/v1/platform/backups${queryString({ page, page_size: pageSize })}`).then((response): BackupJobList => response.jobs),
  createBackup: () => request<BackupJobResponse>("/api/v1/platform/backups", { method: "POST", body: "{}" }).then((response): BackupJob => response.job),
  backupDetail: (id: string) => request<BackupJobResponse>(`/api/v1/platform/backups/${id}`).then((response): BackupJob => response.job),
  backupDownloadUrl: (id: string) => `/api/v1/platform/backups/${id}/download`,
  deleteBackup: (id: string) => request<{ ok: boolean }>(`/api/v1/platform/backups/${id}`, { method: "DELETE" }),
  backupPolicy: () => request<BackupPolicyResponse>("/api/v1/platform/backup-policy").then((response): BackupPolicy => response.policy),
  updateBackupPolicy: (payload: BackupPolicyPatch) =>
    request<BackupPolicyResponse>("/api/v1/platform/backup-policy", { method: "PATCH", body: JSON.stringify(payload) }).then((response): BackupPolicy => response.policy),
  uploadRestorePackage: (file: File) => {
    const formData = new FormData();
    formData.append("file", file);
    return requestForm<RestoreUploadResponse>("/api/v1/platform/restore/upload", formData).then((response): RestoreUpload => response.upload);
  },
  validateRestore: (payload: RestorePackageRequest) =>
    request<RestoreJobResponse>("/api/v1/platform/restore/validate", { method: "POST", body: JSON.stringify(payload) }).then((response): RestoreJob => response.job),
  dryRunRestore: (payload: RestorePackageRequest) =>
    request<RestoreJobResponse>("/api/v1/platform/restore/dry-run", { method: "POST", body: JSON.stringify(payload) }).then((response): RestoreJob => response.job),
  executeRestore: (payload: RestorePackageRequest) =>
    request<RestoreJobResponse>("/api/v1/platform/restore/execute", { method: "POST", body: JSON.stringify(payload) }).then((response): RestoreJob => response.job),
  restoreJobs: (page = 1, pageSize = 20) =>
    request<RestoreJobListResponse>(`/api/v1/platform/restore-jobs${queryString({ page, page_size: pageSize })}`).then((response): RestoreJobList => response.jobs),
  restoreJob: (id: string) => request<RestoreJobResponse>(`/api/v1/platform/restore-jobs/${id}`).then((response): RestoreJob => response.job),
  platformServerComponents: () => request<ComponentStatus[]>("/api/v1/platform/server-components"),
  platformDeployOptions: () => request<PlatformDeployOptions>("/api/v1/platform/deploy/options"),
  platformDeployPlan: (payload: PlatformDeployPlanRequest) =>
    request<PlatformDeployPlanResponse>("/api/v1/platform/deploy/plan", { method: "POST", body: JSON.stringify(payload) }),
  templates: () => request<ServiceTemplate[]>("/api/v1/service-templates"),
  template: (id: string) => request<ServiceTemplate>(`/api/v1/service-templates/${id}`),
  services: () => request<ServiceInstance[]>("/api/v1/services"),
  service: (id: string) => request<ServiceInstance>(`/api/v1/services/${id}`),
  validateDeploy: (payload: DeployPayload) =>
    request<DeployValidation>("/api/v1/services/deploy/validate", { method: "POST", body: JSON.stringify(payload) }),
  deployService: (payload: DeployPayload) =>
    request<{ task_id: string; service_id: string; status: string }>("/api/v1/services", { method: "POST", body: JSON.stringify(payload) }),
  serviceAction: (id: string, action: "start" | "stop" | "restart") =>
    request<{ task_id?: string; status?: string }>(`/api/v1/services/${id}/${action}`, { method: "POST", body: "{}" }),
  deleteService: (id: string) => request<{ task_id?: string; status?: string }>(`/api/v1/services/${id}`, { method: "DELETE" }),
  serviceLogs: (id: string, tail = 100) => request<ServiceLogs>(`/api/v1/services/${id}/logs?tail=${tail}`),
  serviceEvents: (id: string) => request<ServiceEvent[]>(`/api/v1/services/${id}/events`),
  tasks: () => request<DeployTask[]>("/api/v1/tasks"),
  task: (id: string) => request<DeployTask>(`/api/v1/tasks/${id}`),
  computeTaskTemplates: () => request<ComputeTaskTemplate[]>("/api/v1/compute-task-templates"),
  computeSchedulerPolicy: () => request<ComputeSchedulerPolicyResponse>("/api/v1/compute-scheduler/policy"),
  updateComputeSchedulerPolicy: (payload: ComputeSchedulerPolicy) =>
    request<ComputeSchedulerPolicyResponse>("/api/v1/compute-scheduler/policy", { method: "PUT", body: JSON.stringify(payload) }),
  computeReservations: () => request<ComputeReservationListResponse>("/api/v1/compute-scheduler/reservations"),
  nodeComputeReservations: (id: string) => request<ComputeReservationListResponse>(`/api/v1/nodes/${id}/compute-reservations`),
  computePools: () => request<ComputePoolListResponse>("/api/v1/compute-pools"),
  computePoolDetail: (id: string) => request<ComputePoolDetailResponse>(`/api/v1/compute-pools/${id}`),
  createComputePool: (payload: Partial<ComputePool>) =>
    request<ComputePoolDetailResponse>("/api/v1/compute-pools", { method: "POST", body: JSON.stringify(payload) }),
  updateComputePool: (id: string, payload: Partial<ComputePool>) =>
    request<ComputePoolDetailResponse>(`/api/v1/compute-pools/${id}`, { method: "PATCH", body: JSON.stringify(payload) }),
  deleteComputePool: (id: string) => request<{ ok: boolean }>(`/api/v1/compute-pools/${id}`, { method: "DELETE" }),
  updateComputePoolNodes: (id: string, node_ids: string[]) =>
    request<ComputePoolDetailResponse>(`/api/v1/compute-pools/${id}/nodes`, { method: "PUT", body: JSON.stringify({ node_ids }) }),
  computeQueues: () => request<ComputeQueueListResponse>("/api/v1/compute-queues"),
  computeQueueDetail: (id: string) => request<ComputeQueue>(`/api/v1/compute-queues/${id}`),
  createComputeQueue: (payload: Partial<ComputeQueue>) =>
    request<ComputeQueue>("/api/v1/compute-queues", { method: "POST", body: JSON.stringify(payload) }),
  updateComputeQueue: (id: string, payload: Partial<ComputeQueue>) =>
    request<ComputeQueue>(`/api/v1/compute-queues/${id}`, { method: "PATCH", body: JSON.stringify(payload) }),
  deleteComputeQueue: (id: string) => request<{ ok: boolean }>(`/api/v1/compute-queues/${id}`, { method: "DELETE" }),
  pauseComputeQueue: (id: string) => request<ComputeQueue>(`/api/v1/compute-queues/${id}/pause`, { method: "POST", body: "{}" }),
  resumeComputeQueue: (id: string) => request<ComputeQueue>(`/api/v1/compute-queues/${id}/resume`, { method: "POST", body: "{}" }),
  computeQuotas: () => request<ComputeQuotaListResponse>("/api/v1/compute-quotas"),
  computeQuotaDetail: (id: string) => request<ComputeQuotaPolicy>(`/api/v1/compute-quotas/${id}`),
  createComputeQuota: (payload: Partial<ComputeQuotaPolicy>) =>
    request<ComputeQuotaPolicy>("/api/v1/compute-quotas", { method: "POST", body: JSON.stringify(payload) }),
  updateComputeQuota: (id: string, payload: Partial<ComputeQuotaPolicy>) =>
    request<ComputeQuotaPolicy>(`/api/v1/compute-quotas/${id}`, { method: "PATCH", body: JSON.stringify(payload) }),
  deleteComputeQuota: (id: string) => request<{ ok: boolean }>(`/api/v1/compute-quotas/${id}`, { method: "DELETE" }),
  computeTaskOverview: () => request<ComputeTaskOverview>("/api/v1/compute-tasks/overview"),
  computeTasks: () => request<ComputeTask[]>("/api/v1/compute-tasks"),
  computeTask: (id: string) => request<ComputeTask>(`/api/v1/compute-tasks/${id}`),
  validateComputeTask: (payload: ComputeTaskPayload) =>
    request<ComputeTaskValidation>("/api/v1/compute-tasks/validate", { method: "POST", body: JSON.stringify(payload) }),
  createComputeTask: (payload: ComputeTaskPayload) =>
    request<ComputeTask>("/api/v1/compute-tasks", { method: "POST", body: JSON.stringify(payload) }),
  cancelComputeTask: (id: string) => request<ComputeTask>(`/api/v1/compute-tasks/${id}/cancel`, { method: "POST", body: "{}" }),
  updateComputeTaskPriority: (id: string, payload: { priority: number }) =>
    request<ComputeTask>(`/api/v1/compute-tasks/${id}/priority`, { method: "POST", body: JSON.stringify(payload) }),
  retryComputeTask: (id: string, payload: { parameters?: Record<string, unknown> } = {}) =>
    request<ComputeTask>(`/api/v1/compute-tasks/${id}/retry`, { method: "POST", body: JSON.stringify(payload) }),
  deleteComputeTask: (id: string) => request<{ ok: boolean }>(`/api/v1/compute-tasks/${id}`, { method: "DELETE" }),
  computeTaskLogs: (id: string, tail = 100) => request<ComputeTaskLogs>(`/api/v1/compute-tasks/${id}/logs?tail=${tail}`)
};
