package main

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	serveriam "workstation-cfn/internal/server/iam"
	servernodes "workstation-cfn/internal/server/nodes"
	serverplatform "workstation-cfn/internal/server/platform"
)

func (a *app) platformHandlers() serverplatform.Handlers {
	return serverplatform.Handlers{
		SQLDB:           a.sqlDB,
		Env:             a.platformRuntimeEnvironment(),
		Version:         getenv("WORKSTATION_VERSION", "dev"),
		StartedAtMillis: a.startedAtMillis,
		Preflight: func(ctx context.Context, env serverplatform.RuntimeEnvironment) serverplatform.PreflightReport {
			return serverplatform.RunDockerPreflight(ctx, env, serverplatform.PreflightDeps{})
		},
		Components: func(ctx context.Context, env serverplatform.RuntimeEnvironment) []serverplatform.ComponentStatus {
			return serverplatform.CollectServerComponents(ctx, env, serverplatform.ComponentDeps{})
		},
		K3sStatus: func(ctx context.Context, env serverplatform.RuntimeEnvironment) map[string]any {
			return a.platformK3sStatus(ctx, env)
		},
		NowMillis:     contextNow,
		NewID:         randomID,
		AuditRecorder: a.auditRecorder(),
		IssueJoinToken: func(ctx context.Context, req serverplatform.JoinTokenIssueRequest) (serverplatform.JoinTokenIssueResult, error) {
			expiresInMinutes := req.ExpiresInMinutes
			if expiresInMinutes == 0 {
				expiresInMinutes = 1440
			}
			now := contextNow(ctx)
			token, err := randomToken("join")
			if err != nil {
				return serverplatform.JoinTokenIssueResult{}, err
			}
			id, err := randomID("join")
			if err != nil {
				return serverplatform.JoinTokenIssueResult{}, err
			}
			if err := servernodes.CreateAgentRegistrationToken(a.sqlDB, servernodes.CreateAgentRegistrationTokenRequest{
				ID:              id,
				TokenHash:       hash(token),
				Name:            "platform-" + req.OSType + "-" + req.NodeType,
				ExpiresAtMillis: now + expiresInMinutes*60_000,
				MaxUses:         req.MaxUses,
				CreatedBy:       req.CreatedBy,
				CreatedAtMillis: now,
			}); err != nil {
				return serverplatform.JoinTokenIssueResult{}, err
			}
			return serverplatform.JoinTokenIssueResult{
				Token:   token,
				Command: serverplatform.JoinCommand(req.BaseURL, token, req.OSType, req.NodeType),
			}, nil
		},
	}
}

func (a *app) installHandlers() serverplatform.InstallHandlers {
	return serverplatform.InstallHandlers{
		SQLDB: a.sqlDB,
		Env:   a.platformRuntimeEnvironment(),
		Preflight: func(ctx context.Context, env serverplatform.RuntimeEnvironment) serverplatform.PreflightReport {
			return serverplatform.RunDockerPreflight(ctx, env, serverplatform.PreflightDeps{})
		},
		Admin:         platformAdminBootstrapper{handlers: a.authHandlers()},
		NowMillis:     contextNow,
		NewID:         randomID,
		AuditRecorder: a.auditRecorder(),
	}
}

type platformAdminBootstrapper struct {
	handlers serveriam.Handlers
}

func (b platformAdminBootstrapper) CreateInitialAdmin(ctx context.Context, req serverplatform.InitialAdminRequest) (serverplatform.InitialAdminResult, error) {
	admin, err := b.handlers.CreateInitialAdmin(ctx, serveriam.InitialAdminRequest{
		Username:    req.Username,
		Password:    req.Password,
		DisplayName: req.DisplayName,
		Description: req.Description,
	})
	if err != nil {
		return serverplatform.InitialAdminResult{}, err
	}
	return serverplatform.InitialAdminResult{UserID: admin.UserID, Username: admin.Username}, nil
}

func (a *app) platformRuntimeEnvironment() serverplatform.RuntimeEnvironment {
	dataDir := filepath.Dir(a.dbPath)
	if dataDir == "." || dataDir == "" {
		dataDir = "data"
	}
	return serverplatform.RuntimeEnvironment{
		AppVersion:           getenv("WORKSTATION_VERSION", "dev"),
		PublicBaseURL:        getenv("WORKSTATION_PUBLIC_BASE_URL", "http://localhost:63382"),
		DataDir:              dataDir,
		DatabasePath:         a.dbPath,
		LogsDir:              getenv("WORKSTATION_LOGS_DIR", filepath.Join(dataDir, "logs")),
		PreflightReportDir:   getenv("WORKSTATION_PREFLIGHT_REPORT_DIR", filepath.Join(dataDir, "install-evidence")),
		KubeconfigPath:       getenv("WORKSTATION_KUBECONFIG", kubectlKubeconfigFallbackPath()),
		ServerListenAddr:     platformServerListenAddr(),
		StaticPublicDir:      a.publicDir,
		AgentDistributionDir: getenv("WORKSTATION_AGENT_DIR", filepath.Join("/app", "agents")),
		ImageRegistry:        getenv("WORKSTATION_IMAGE_REGISTRY", "swr.cn-east-3.myhuaweicloud.com/cfn-ws"),
		ModelSource:          getenv("WORKSTATION_MODEL_SOURCE", "modelscope"),
	}
}

func platformServerListenAddr() string {
	if value := os.Getenv("WORKSTATION_SERVER_LISTEN_ADDR"); value != "" {
		return value
	}
	if value := os.Getenv("WORKSTATION_ADDR"); value != "" {
		return value
	}
	return ":" + getenv("PORT", "63382")
}

func (a *app) platformK3sStatus(_ context.Context, env serverplatform.RuntimeEnvironment) map[string]any {
	check := a.k3sChecker()
	join := a.k3sJoinInfo(env.PublicBaseURL)
	return map[string]any{
		"ready":           check.OK,
		"status":          check.Status,
		"message":         check.Message,
		"nodes":           check.Nodes,
		"kubeconfig_path": env.KubeconfigPath,
		"server_url":      join.ServerURL,
		"has_join_token":  join.Token != "" && join.Token != placeholderK3sToken,
	}
}

func (a *app) k3sStatus(r *http.Request) map[string]any {
	join := a.k3sJoinInfo("http://" + r.Host)
	check := a.k3sChecker()
	return map[string]any{"status": check.Status, "message": check.Message, "server_url": join.ServerURL, "has_join_token": join.Token != ""}
}

func defaultK3sChecker(dryRun bool) func() k3sCheckResult {
	return func() k3sCheckResult {
		if dryRun || os.Getenv("WORKSTATION_DRY_RUN") == "1" {
			return k3sCheckResult{OK: true, Status: "dry_run", Message: "dry run mode; k3s commands are not executed"}
		}
		if _, err := exec.LookPath("kubectl"); err != nil {
			return k3sCheckResult{OK: false, Status: "missing", Message: "kubectl not found"}
		}
		out, err, timedOut := runKubectlCombinedOutputWithTimeout(kubectlStatusTimeout(), "get", "nodes", "-o", "json")
		if timedOut {
			return k3sCheckResult{OK: false, Status: "unavailable", Message: "kubectl get nodes timed out"}
		}
		if err != nil {
			message := strings.TrimSpace(string(out))
			if message == "" {
				message = err.Error()
			}
			return k3sCheckResult{OK: false, Status: "unavailable", Message: message}
		}
		return k3sCheckResult{OK: true, Status: "ready", Message: "kubectl can list nodes", Nodes: servernodes.ParseKubectlNodeJSON(out)}
	}
}

func runKubectlCombinedOutputWithTimeout(timeout time.Duration, args ...string) ([]byte, error, bool) {
	return serverplatform.RunCombinedOutputWithTimeout(timeout, newKubectlCommand(args...))
}

func combinedCommandOutput(stdout []byte, stderr []byte) []byte {
	return serverplatform.CombinedCommandOutput(stdout, stderr)
}

func kubectlStatusTimeout() time.Duration {
	return serverplatform.KubectlStatusTimeout(os.Getenv("WORKSTATION_KUBECTL_STATUS_TIMEOUT"), 3*time.Second)
}

func (a *app) k3sJoinInfo(baseURL string) k3sJoinInfo {
	serverURL := publicK3sServerURL(baseURL, os.Getenv("WORKSTATION_K3S_SERVER"))
	token := os.Getenv("WORKSTATION_K3S_TOKEN")
	if token == "" && !a.dryRun {
		if raw, err := os.ReadFile("/var/lib/rancher/k3s/server/node-token"); err == nil {
			token = strings.TrimSpace(string(raw))
		}
	}
	if token == "" {
		token = placeholderK3sToken
	}
	return k3sJoinInfo{ServerURL: serverURL, Token: token}
}

func publicK3sServerURL(baseURL, configured string) string {
	return serverplatform.PublicK3sServerURL(baseURL, configured, os.Getenv("WORKSTATION_K3S_PUBLIC_SERVER"))
}

func deriveK3sServerURL(baseURL string) string {
	return serverplatform.DeriveK3sServerURL(baseURL)
}

func endpointHost(endpoint string) string {
	return serverplatform.EndpointHost(endpoint)
}

func isLoopbackHost(host string) bool {
	return serverplatform.IsLoopbackHost(host)
}

func joinCommand(baseURL, token, osType, nodeType string, _ k3sJoinInfo) string {
	return serverplatform.JoinCommand(baseURL, token, osType, nodeType)
}

func shellQuote(value string) string {
	return serverplatform.ShellQuote(value)
}

func powerShellQuote(value string) string {
	return serverplatform.PowerShellQuote(value)
}
