package app

import (
	"path/filepath"
	"testing"
)

func TestConfigFromEnvUsesCurrentServerDefaults(t *testing.T) {
	config := ConfigFromEnv()

	if config.Port != "63382" {
		t.Fatalf("unexpected default port: %q", config.Port)
	}
	if config.DBPath != filepath.Join("data", "workstation-cfn-go.db") {
		t.Fatalf("unexpected default db path: %q", config.DBPath)
	}
	if config.PublicDir != filepath.Join("frontend", "build") {
		t.Fatalf("unexpected default public dir: %q", config.PublicDir)
	}
	if !config.DeployAsync {
		t.Fatalf("expected deploy async by default")
	}
	if config.DirectorySecret != "" {
		t.Fatalf("expected directory secret env default empty, got %q", config.DirectorySecret)
	}
}

func TestConfigFromEnvRespectsSyncDeployFlag(t *testing.T) {
	t.Setenv("WORKSTATION_SYNC_DEPLOY", "1")

	config := ConfigFromEnv()
	if config.DeployAsync {
		t.Fatalf("expected sync deploy env to disable async deploy")
	}
}

func TestConfigFromEnvReadsDirectorySecret(t *testing.T) {
	t.Setenv("WORKSTATION_DIRECTORY_SECRET", "directory-secret")

	config := ConfigFromEnv()
	if config.DirectorySecret != "directory-secret" {
		t.Fatalf("directory secret=%q", config.DirectorySecret)
	}
}
