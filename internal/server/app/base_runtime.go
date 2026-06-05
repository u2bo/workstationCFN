package app

import "database/sql"

type BaseRuntimeConfig struct {
	DBPath               string
	PublicDir            string
	DryRun               bool
	SeedBuiltinRoles     func(*sql.DB) error
	SeedServiceTemplates func(*sql.DB) error
	KubectlRunner        KubectlNodeNameRunner
	Auth                 AuthRuntimeConfig
}

type BaseRuntime struct {
	Bootstrapped *BootstrappedRuntime
	Auth         AuthRuntime
}

func OpenBaseRuntime(config BaseRuntimeConfig) (*BaseRuntime, error) {
	bootstrapped, err := OpenBootstrappedRuntime(RuntimeBootstrapConfig{
		DBPath:               config.DBPath,
		PublicDir:            config.PublicDir,
		DryRun:               config.DryRun,
		SeedBuiltinRoles:     config.SeedBuiltinRoles,
		SeedServiceTemplates: config.SeedServiceTemplates,
	}, config.KubectlRunner)
	if err != nil {
		return nil, err
	}
	return &BaseRuntime{
		Bootstrapped: bootstrapped,
		Auth:         ResolveAuthRuntime(config.Auth),
	}, nil
}
