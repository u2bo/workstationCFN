package main

import (
	"net/http"
	"time"

	serverapp "workstation-cfn/internal/server/app"
	servercompute "workstation-cfn/internal/server/compute"
)

type appConfig struct {
	DBPath             string
	PublicDir          string
	DryRun             bool
	Deployer           deployer
	K3sChecker         func() k3sCheckResult
	RuntimeCollector   func(apiService) (runtimeSnapshot, bool)
	DiscoveryScanner   func(discoveryScanRequest) ([]discoveryCandidate, error)
	ComputeRunner      servercompute.JobRunner
	ComputeScheduler   *computeSchedulerConfig
	DeployAsync        bool
	JWTSecret          string
	JWTIssuer          string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	AuthCookieSecure   bool
	AuthCookieSameSite http.SameSite
	DirectorySecret    string
	IdentitySecret     string
	PublicBaseURL      string
}

func newApp(config appConfig) (*app, error) {
	baseRuntime, err := serverapp.OpenBaseRuntime(serverapp.BaseRuntimeConfig{
		DBPath:               config.DBPath,
		PublicDir:            config.PublicDir,
		DryRun:               config.DryRun,
		SeedBuiltinRoles:     seedBuiltinRoles,
		SeedServiceTemplates: seedServiceTemplates,
		KubectlRunner:        runKubectlCombinedOutputWithTimeout,
		Auth: serverapp.AuthRuntimeConfig{
			JWTSecret:       config.JWTSecret,
			DirectorySecret: config.DirectorySecret,
			IdentitySecret:  config.IdentitySecret,
			PublicBaseURL:   config.PublicBaseURL,
			JWTIssuer:       config.JWTIssuer,
			AccessTokenTTL:  config.AccessTokenTTL,
			RefreshTokenTTL: config.RefreshTokenTTL,
			CookieSecure:    config.AuthCookieSecure,
			CookieSameSite:  config.AuthCookieSameSite,
		},
	})
	if err != nil {
		return nil, err
	}
	storeState := appStoreState{
		sqlDB:   baseRuntime.Bootstrapped.DB,
		queries: baseRuntime.Bootstrapped.Queries,
		dbPath:  baseRuntime.Bootstrapped.DBPath,
	}
	runtimeState := resolveAppRuntimeState(config, baseRuntime.Bootstrapped.PublicDir)
	return &app{
		appStoreState:   storeState,
		appRuntimeState: runtimeState,
		authRuntime:     baseRuntime.Auth,
	}, nil
}
