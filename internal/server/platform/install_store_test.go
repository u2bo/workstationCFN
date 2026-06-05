package platform

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestEnsureInstallationCreatesUninitializedRecord(t *testing.T) {
	sqlDB := newInstallStoreTestDB(t)

	created, err := EnsureInstallation(context.Background(), sqlDB, 1000)
	if err != nil {
		t.Fatalf("ensure installation: %v", err)
	}
	if created.ID != "platform" || created.Status != InstallationUninitialized || created.InstallMode != "docker" {
		t.Fatalf("unexpected installation record: %+v", created)
	}
	if created.CreatedAtMillis != 1000 || created.UpdatedAtMillis != 1000 {
		t.Fatalf("expected initial timestamps to be 1000, got %+v", created)
	}

	existing, err := EnsureInstallation(context.Background(), sqlDB, 2000)
	if err != nil {
		t.Fatalf("ensure existing installation: %v", err)
	}
	if existing.CreatedAtMillis != 1000 || existing.UpdatedAtMillis != 1000 {
		t.Fatalf("expected existing record to be preserved, got %+v", existing)
	}
}

func TestCompleteInstallationPersistsInitializedState(t *testing.T) {
	sqlDB := newInstallStoreTestDB(t)
	if _, err := EnsureInstallation(context.Background(), sqlDB, 1000); err != nil {
		t.Fatalf("ensure installation: %v", err)
	}

	err := CompleteInstallation(context.Background(), sqlDB, CompleteInstallationStoreRequest{
		InstallationID: "platform",
		AdminUserID:    "user_admin",
		ActorID:        "user_admin",
		NowMillis:      2000,
	})
	if err != nil {
		t.Fatalf("complete installation: %v", err)
	}

	got, err := EnsureInstallation(context.Background(), sqlDB, 3000)
	if err != nil {
		t.Fatalf("read installation: %v", err)
	}
	if got.Status != InstallationInitialized || got.AdminUserID != "user_admin" || got.InitializedBy != "user_admin" {
		t.Fatalf("unexpected completed installation: %+v", got)
	}
	if got.InitializedAtMillis == nil || *got.InitializedAtMillis != 2000 || got.UpdatedAtMillis != 2000 {
		t.Fatalf("unexpected completed timestamps: %+v", got)
	}
}

func TestSaveServerConfigStoresPendingRestartValues(t *testing.T) {
	sqlDB := newInstallStoreTestDB(t)
	env := installStoreTestRuntimeEnvironment()
	defaults := DefaultServerConfig(env)
	if err := SeedDefaultServerConfig(context.Background(), sqlDB, defaults, "system", 1000); err != nil {
		t.Fatalf("seed default server config: %v", err)
	}

	items, err := PatchServerConfig(context.Background(), sqlDB, map[string]string{
		"public_base_url": "http://10.1.1.10:63382",
		"logs_dir":        "/data/new-logs",
	}, "user_admin", 2000)
	if err != nil {
		t.Fatalf("patch server config: %v", err)
	}

	publicURL := findServerConfigItem(t, items, "public_base_url")
	if publicURL.Value != "http://10.1.1.10:63382" || publicURL.PendingValue != "" {
		t.Fatalf("expected public_base_url to update immediately, got %+v", publicURL)
	}
	logsDir := findServerConfigItem(t, items, "logs_dir")
	if logsDir.Value != env.LogsDir || logsDir.PendingValue != "/data/new-logs" {
		t.Fatalf("expected logs_dir to store pending restart value, got %+v", logsDir)
	}
	if !HasPendingRestart(items) {
		t.Fatalf("expected pending restart to be detected")
	}
}

func TestReadServerConfigReturnsDefaultSeededKeys(t *testing.T) {
	sqlDB := newInstallStoreTestDB(t)
	env := installStoreTestRuntimeEnvironment()
	if err := SeedDefaultServerConfig(context.Background(), sqlDB, DefaultServerConfig(env), "system", 1000); err != nil {
		t.Fatalf("seed default server config: %v", err)
	}

	items, err := ListServerConfig(context.Background(), sqlDB)
	if err != nil {
		t.Fatalf("list server config: %v", err)
	}
	if len(items) < 10 {
		t.Fatalf("expected seeded server config keys, got %d: %+v", len(items), items)
	}

	k3sRequired := findServerConfigItem(t, items, "k3s_required")
	if k3sRequired.Value != "true" || k3sRequired.Editable || k3sRequired.ValueType != "boolean" {
		t.Fatalf("expected readonly required k3s config, got %+v", k3sRequired)
	}
	databasePath := findServerConfigItem(t, items, "database_path")
	if databasePath.Value != env.DatabasePath || databasePath.Editable {
		t.Fatalf("expected readonly database path, got %+v", databasePath)
	}
	imageRegistry := findServerConfigItem(t, items, "image_registry")
	if imageRegistry.Value != env.ImageRegistry || !imageRegistry.Editable || !imageRegistry.RequiresRestart {
		t.Fatalf("expected editable restart-required image registry, got %+v", imageRegistry)
	}
}

func newInstallStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`
CREATE TABLE platform_installation (
  id TEXT PRIMARY KEY,
  status TEXT NOT NULL,
  initialized_at INTEGER,
  initialized_by TEXT,
  install_mode TEXT NOT NULL,
  admin_user_id TEXT,
  last_preflight_status TEXT,
  last_preflight_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE platform_server_config (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL,
  pending_value TEXT,
  value_type TEXT NOT NULL,
  scope TEXT NOT NULL,
  editable INTEGER NOT NULL,
  requires_restart INTEGER NOT NULL,
  description TEXT NOT NULL,
  updated_at INTEGER NOT NULL,
  updated_by TEXT
);`); err != nil {
		t.Fatalf("create install store tables: %v", err)
	}
	return sqlDB
}

func installStoreTestRuntimeEnvironment() RuntimeEnvironment {
	return RuntimeEnvironment{
		PublicBaseURL:        "http://localhost:63382",
		DataDir:              "/data",
		DatabasePath:         "/data/workstation-cfn-go.db",
		LogsDir:              "/data/logs",
		PreflightReportDir:   "/data/install-evidence",
		KubeconfigPath:       "/data/k3s/kubeconfig.yaml",
		ServerListenAddr:     "0.0.0.0:63382",
		StaticPublicDir:      "/app/frontend",
		AgentDistributionDir: "/app/agents",
		ImageRegistry:        "swr.cn-east-3.myhuaweicloud.com/cfn-ws",
		ModelSource:          "modelscope",
	}
}

func findServerConfigItem(t *testing.T, items []ServerConfigItem, key string) ServerConfigItem {
	t.Helper()
	for _, item := range items {
		if item.Key == key {
			return item
		}
	}
	t.Fatalf("expected config key %q in %+v", key, items)
	return ServerConfigItem{}
}
