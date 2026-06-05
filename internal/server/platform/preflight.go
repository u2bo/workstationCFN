package platform

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type CheckSeverity string

const (
	CheckPassed  CheckSeverity = "passed"
	CheckWarning CheckSeverity = "warning"
	CheckBlocked CheckSeverity = "blocked"
)

type PreflightCheck struct {
	Key      string         `json:"key"`
	Label    string         `json:"label"`
	Severity CheckSeverity  `json:"severity"`
	Message  string         `json:"message"`
	Details  map[string]any `json:"details,omitempty"`
}

type PreflightReport struct {
	Status          CheckSeverity    `json:"status"`
	Summary         string           `json:"summary"`
	Checks          []PreflightCheck `json:"checks"`
	CreatedAtMillis int64            `json:"created_at"`
}

type RequiredAsset struct {
	Key      string
	Label    string
	Path     string
	Required bool
}

type PreflightDeps struct {
	NowMillis          func() int64
	PathExists         func(path string) error
	DirWritable        func(path string) error
	DatabaseOpenable   func(path string) error
	PublicURLReachable func(ctx context.Context, url string) error
	K3sAvailable       func(ctx context.Context, kubeconfigPath string) error
	DiskFreeBytes      func(path string) (uint64, error)
	RequiredAssets     []RequiredAsset
}

func RunDockerPreflight(ctx context.Context, env RuntimeEnvironment, deps PreflightDeps) PreflightReport {
	deps = fillPreflightDeps(deps)
	checks := []PreflightCheck{
		runBlockingPathCheck("data_dir_exists", "Data directory", env.DataDir, deps.PathExists),
		runBlockingDirWritableCheck("data_dir_writable", "Data directory writable", env.DataDir, deps.DirWritable),
		runBlockingDatabaseCheck("database_openable", "Database path openable", env.DatabasePath, deps.DatabaseOpenable),
		runPathCheck("logs_dir_exists", "Logs directory", env.LogsDir, true, deps.PathExists),
		runPathCheck("preflight_report_dir_exists", "Preflight report directory", env.PreflightReportDir, true, deps.PathExists),
		runPathCheck("static_public_dir_exists", "Frontend assets directory", env.StaticPublicDir, true, deps.PathExists),
		runPathCheck("agent_distribution_dir_exists", "Agent distribution directory", env.AgentDistributionDir, true, deps.PathExists),
		runK3sCheck(ctx, env.KubeconfigPath, deps.K3sAvailable),
		runPublicURLCheck(ctx, env.PublicBaseURL, deps.PublicURLReachable),
	}
	if deps.DiskFreeBytes != nil {
		checks = append(checks, runDiskCheck(env.DataDir, deps.DiskFreeBytes))
	}
	for _, asset := range deps.RequiredAssets {
		checks = append(checks, runPathCheck(asset.Key, asset.Label, asset.Path, asset.Required, deps.PathExists))
	}

	status := summarizeCheckStatus(checks)
	return PreflightReport{
		Status:          status,
		Summary:         preflightSummary(status, checks),
		Checks:          checks,
		CreatedAtMillis: deps.NowMillis(),
	}
}

func fillPreflightDeps(deps PreflightDeps) PreflightDeps {
	if deps.NowMillis == nil {
		deps.NowMillis = func() int64 { return time.Now().UnixMilli() }
	}
	if deps.PathExists == nil {
		deps.PathExists = defaultPathExists
	}
	if deps.DirWritable == nil {
		deps.DirWritable = defaultDirWritable
	}
	if deps.DatabaseOpenable == nil {
		deps.DatabaseOpenable = defaultDatabaseOpenable
	}
	if deps.PublicURLReachable == nil {
		deps.PublicURLReachable = defaultPublicURLReachable
	}
	if deps.K3sAvailable == nil {
		deps.K3sAvailable = defaultK3sAvailable
	}
	return deps
}

func runBlockingPathCheck(key, label, path string, exists func(string) error) PreflightCheck {
	return runPathCheck(key, label, path, true, exists)
}

func runPathCheck(key, label, path string, required bool, exists func(string) error) PreflightCheck {
	if path == "" {
		return PreflightCheck{Key: key, Label: label, Severity: severityForRequired(required), Message: "path is not configured"}
	}
	if err := exists(path); err != nil {
		return PreflightCheck{
			Key:      key,
			Label:    label,
			Severity: severityForRequired(required),
			Message:  err.Error(),
			Details:  map[string]any{"path": path},
		}
	}
	return PreflightCheck{Key: key, Label: label, Severity: CheckPassed, Message: "available", Details: map[string]any{"path": path}}
}

func runBlockingDirWritableCheck(key, label, path string, writable func(string) error) PreflightCheck {
	if path == "" {
		return PreflightCheck{Key: key, Label: label, Severity: CheckBlocked, Message: "path is not configured"}
	}
	if err := writable(path); err != nil {
		return PreflightCheck{Key: key, Label: label, Severity: CheckBlocked, Message: err.Error(), Details: map[string]any{"path": path}}
	}
	return PreflightCheck{Key: key, Label: label, Severity: CheckPassed, Message: "writable", Details: map[string]any{"path": path}}
}

func runBlockingDatabaseCheck(key, label, path string, openable func(string) error) PreflightCheck {
	if path == "" {
		return PreflightCheck{Key: key, Label: label, Severity: CheckBlocked, Message: "database path is not configured"}
	}
	if err := openable(path); err != nil {
		return PreflightCheck{Key: key, Label: label, Severity: CheckBlocked, Message: err.Error(), Details: map[string]any{"path": path}}
	}
	return PreflightCheck{Key: key, Label: label, Severity: CheckPassed, Message: "openable", Details: map[string]any{"path": path}}
}

func runK3sCheck(ctx context.Context, kubeconfigPath string, available func(context.Context, string) error) PreflightCheck {
	if err := available(ctx, kubeconfigPath); err != nil {
		return PreflightCheck{Key: "k3s_required", Label: "k3s required", Severity: CheckBlocked, Message: err.Error(), Details: map[string]any{"kubeconfig_path": kubeconfigPath}}
	}
	return PreflightCheck{Key: "k3s_required", Label: "k3s required", Severity: CheckPassed, Message: "available", Details: map[string]any{"kubeconfig_path": kubeconfigPath}}
}

func runPublicURLCheck(ctx context.Context, url string, reachable func(context.Context, string) error) PreflightCheck {
	if url == "" {
		return PreflightCheck{Key: "public_base_url", Label: "Public base URL", Severity: CheckWarning, Message: "public base URL is not configured"}
	}
	if err := reachable(ctx, url); err != nil {
		return PreflightCheck{Key: "public_base_url", Label: "Public base URL", Severity: CheckWarning, Message: err.Error(), Details: map[string]any{"url": url}}
	}
	return PreflightCheck{Key: "public_base_url", Label: "Public base URL", Severity: CheckPassed, Message: "reachable", Details: map[string]any{"url": url}}
}

func runDiskCheck(path string, freeBytes func(string) (uint64, error)) PreflightCheck {
	bytes, err := freeBytes(path)
	if err != nil {
		return PreflightCheck{Key: "data_dir_disk_free", Label: "Data directory free space", Severity: CheckWarning, Message: err.Error(), Details: map[string]any{"path": path}}
	}
	const minimumFreeBytes = 5 << 30
	if bytes < minimumFreeBytes {
		return PreflightCheck{Key: "data_dir_disk_free", Label: "Data directory free space", Severity: CheckWarning, Message: "free space is below recommended threshold", Details: map[string]any{"path": path, "free_bytes": bytes}}
	}
	return PreflightCheck{Key: "data_dir_disk_free", Label: "Data directory free space", Severity: CheckPassed, Message: "sufficient free space", Details: map[string]any{"path": path, "free_bytes": bytes}}
}

func severityForRequired(required bool) CheckSeverity {
	if required {
		return CheckBlocked
	}
	return CheckWarning
}

func summarizeCheckStatus(checks []PreflightCheck) CheckSeverity {
	status := CheckPassed
	for _, check := range checks {
		if check.Severity == CheckBlocked {
			return CheckBlocked
		}
		if check.Severity == CheckWarning {
			status = CheckWarning
		}
	}
	return status
}

func preflightSummary(status CheckSeverity, checks []PreflightCheck) string {
	blocked, warnings := 0, 0
	for _, check := range checks {
		switch check.Severity {
		case CheckBlocked:
			blocked++
		case CheckWarning:
			warnings++
		}
	}
	switch status {
	case CheckBlocked:
		return fmt.Sprintf("%d blocking check(s), %d warning(s)", blocked, warnings)
	case CheckWarning:
		return fmt.Sprintf("0 blocking checks, %d warning(s)", warnings)
	default:
		return "all checks passed"
	}
}

func defaultPathExists(path string) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	return nil
}

func defaultDirWritable(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}
	file, err := os.CreateTemp(path, ".workstation-cfn-preflight-*")
	if err != nil {
		return err
	}
	name := file.Name()
	if closeErr := file.Close(); closeErr != nil {
		_ = os.Remove(name)
		return closeErr
	}
	return os.Remove(name)
}

func defaultDatabaseOpenable(path string) error {
	parent := filepath.Dir(path)
	if parent == "." || parent == "" {
		parent = "."
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return defaultDirWritable(parent)
	} else if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	return file.Close()
}

func defaultPublicURLReachable(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusInternalServerError {
		return fmt.Errorf("server returned status %d", resp.StatusCode)
	}
	return nil
}

func defaultK3sAvailable(ctx context.Context, kubeconfigPath string) error {
	if kubeconfigPath == "" {
		return fmt.Errorf("kubeconfig path is not configured")
	}
	return defaultPathExists(kubeconfigPath)
}
