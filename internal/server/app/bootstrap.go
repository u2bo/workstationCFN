package app

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
	dbq "workstation-cfn/internal/db"
)

type RuntimeBootstrapConfig struct {
	DBPath               string
	PublicDir            string
	DryRun               bool
	SeedBuiltinRoles     func(*sql.DB) error
	SeedServiceTemplates func(*sql.DB) error
}

type BootstrappedRuntime struct {
	DB        *sql.DB
	Queries   *dbq.Queries
	DBPath    string
	PublicDir string
}

func OpenBootstrappedRuntime(config RuntimeBootstrapConfig, run KubectlNodeNameRunner) (*BootstrappedRuntime, error) {
	dbPath := config.DBPath
	if dbPath == "" {
		dbPath = filepath.Join("data", "workstation-cfn-go.db")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	if err := ConfigureSQLite(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if err := RunRepoMigrations(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if config.SeedBuiltinRoles == nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("runtime builtin-role seeder is required")
	}
	if err := config.SeedBuiltinRoles(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if config.SeedServiceTemplates == nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("runtime service-template seeder is required")
	}
	if err := config.SeedServiceTemplates(sqlDB); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if err := BootstrapControlPlaneNode(sqlDB, config.DryRun, run); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	publicDir := config.PublicDir
	if publicDir == "" {
		publicDir = filepath.Join("frontend", "dist")
	}
	return &BootstrappedRuntime{
		DB:        sqlDB,
		Queries:   dbq.New(sqlDB),
		DBPath:    dbPath,
		PublicDir: publicDir,
	}, nil
}
