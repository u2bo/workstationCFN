package app

import (
	"os"
	"path/filepath"

	servershared "workstation-cfn/internal/server/shared"
)

type Config struct {
	Addr            string
	Port            string
	DBPath          string
	PublicDir       string
	DryRun          bool
	DeployAsync     bool
	DirectorySecret string
	IdentitySecret  string
	PublicBaseURL   string
}

func ConfigFromEnv() Config {
	return Config{
		Addr:            servershared.Getenv("WORKSTATION_ADDR", ""),
		Port:            servershared.Getenv("PORT", "63382"),
		DBPath:          servershared.Getenv("WORKSTATION_DB", filepath.Join("data", "workstation-cfn-go.db")),
		PublicDir:       servershared.Getenv("WORKSTATION_PUBLIC_DIR", filepath.Join("frontend", "build")),
		DryRun:          envBool("WORKSTATION_DRY_RUN"),
		DeployAsync:     !envBool("WORKSTATION_SYNC_DEPLOY"),
		DirectorySecret: servershared.Getenv("WORKSTATION_DIRECTORY_SECRET", ""),
		IdentitySecret:  servershared.Getenv("WORKSTATION_IDP_SECRET", ""),
		PublicBaseURL:   servershared.Getenv("WORKSTATION_PUBLIC_BASE_URL", ""),
	}
}

func envBool(key string) bool {
	switch os.Getenv(key) {
	case "1", "true", "TRUE", "yes", "YES", "on", "ON":
		return true
	default:
		return false
	}
}
