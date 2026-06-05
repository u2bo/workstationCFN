package platform

import (
	"context"
	"errors"
	"testing"
)

func TestDockerPreflightBlocksWhenDataDirNotWritable(t *testing.T) {
	deps := passingPreflightDeps()
	deps.DirWritable = func(path string) error {
		if path == "/data" {
			return errors.New("permission denied")
		}
		return nil
	}

	report := RunDockerPreflight(context.Background(), installStoreTestRuntimeEnvironment(), deps)

	if report.Status != CheckBlocked {
		t.Fatalf("expected blocked report, got %+v", report)
	}
	check := findPreflightCheck(t, report.Checks, "data_dir_writable")
	if check.Severity != CheckBlocked || check.Message == "" {
		t.Fatalf("expected data dir writable check to block, got %+v", check)
	}
}

func TestDockerPreflightWarnsWhenPublicURLUnreachable(t *testing.T) {
	deps := passingPreflightDeps()
	deps.PublicURLReachable = func(ctx context.Context, url string) error {
		return errors.New("connection refused")
	}

	report := RunDockerPreflight(context.Background(), installStoreTestRuntimeEnvironment(), deps)

	if report.Status != CheckWarning {
		t.Fatalf("expected warning report, got %+v", report)
	}
	check := findPreflightCheck(t, report.Checks, "public_base_url")
	if check.Severity != CheckWarning || check.Message == "" {
		t.Fatalf("expected public URL warning, got %+v", check)
	}
}

func TestDockerPreflightBlocksWhenK3sRequiredAndUnavailable(t *testing.T) {
	deps := passingPreflightDeps()
	deps.K3sAvailable = func(ctx context.Context, kubeconfigPath string) error {
		return errors.New("k3s api unavailable")
	}

	report := RunDockerPreflight(context.Background(), installStoreTestRuntimeEnvironment(), deps)

	if report.Status != CheckBlocked {
		t.Fatalf("expected blocked report, got %+v", report)
	}
	check := findPreflightCheck(t, report.Checks, "k3s_required")
	if check.Severity != CheckBlocked || check.Message == "" {
		t.Fatalf("expected k3s check to block, got %+v", check)
	}
}

func TestDockerPreflightPassesWithRequiredAssets(t *testing.T) {
	report := RunDockerPreflight(context.Background(), installStoreTestRuntimeEnvironment(), passingPreflightDeps())

	if report.Status != CheckPassed {
		t.Fatalf("expected passed report, got %+v", report)
	}
	if report.Summary == "" || report.CreatedAtMillis != 1234 {
		t.Fatalf("expected summary and deterministic timestamp, got %+v", report)
	}
	requiredAsset := findPreflightCheck(t, report.Checks, "asset_linux_agent")
	if requiredAsset.Severity != CheckPassed {
		t.Fatalf("expected required asset to pass, got %+v", requiredAsset)
	}
}

func passingPreflightDeps() PreflightDeps {
	return PreflightDeps{
		NowMillis: func() int64 { return 1234 },
		PathExists: func(path string) error {
			return nil
		},
		DirWritable: func(path string) error {
			return nil
		},
		DatabaseOpenable: func(path string) error {
			return nil
		},
		PublicURLReachable: func(ctx context.Context, url string) error {
			return nil
		},
		K3sAvailable: func(ctx context.Context, kubeconfigPath string) error {
			return nil
		},
		DiskFreeBytes: func(path string) (uint64, error) {
			return 20 << 30, nil
		},
		RequiredAssets: []RequiredAsset{
			{Key: "asset_linux_agent", Label: "Linux Agent", Path: "/app/agents/workstation-agent-linux-amd64", Required: true},
		},
	}
}

func findPreflightCheck(t *testing.T, checks []PreflightCheck, key string) PreflightCheck {
	t.Helper()
	for _, check := range checks {
		if check.Key == key {
			return check
		}
	}
	t.Fatalf("expected preflight check %q in %+v", key, checks)
	return PreflightCheck{}
}
