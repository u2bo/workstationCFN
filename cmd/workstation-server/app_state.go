package main

import (
	"database/sql"
	"net"

	dbq "workstation-cfn/internal/db"
	serverapp "workstation-cfn/internal/server/app"
	servercompute "workstation-cfn/internal/server/compute"
	servernodes "workstation-cfn/internal/server/nodes"
	serverplatform "workstation-cfn/internal/server/platform"
)

type appStoreState struct {
	sqlDB   *sql.DB
	queries *dbq.Queries
	dbPath  string
}

type appRuntimeState struct {
	publicDir        string
	startedAtMillis  int64
	deployer         deployer
	dryRun           bool
	k3sChecker       func() k3sCheckResult
	runtimeCollector func(apiService) (runtimeSnapshot, bool)
	discoveryScanner func(discoveryScanRequest) ([]discoveryCandidate, error)
	computeRunner    servercompute.JobRunner
	computeScheduler *computeSchedulerConfig
	deployAsync      bool
	maintenanceLock  *serverplatform.MaintenanceLock
}

type app struct {
	appStoreState
	appRuntimeState
	authRuntime serverapp.AuthRuntime
}

func resolveAppRuntimeState(config appConfig, publicDir string) appRuntimeState {
	deploy := config.Deployer
	if deploy == nil {
		deploy = kubectlDeployer{dryRun: config.DryRun}
	}
	checker := config.K3sChecker
	if checker == nil {
		checker = defaultK3sChecker(config.DryRun)
	}
	collector := config.RuntimeCollector
	if collector == nil {
		collector = defaultRuntimeCollector(config.DryRun)
	}
	discoveryScanner := config.DiscoveryScanner
	if discoveryScanner == nil {
		discoveryScanner = servernodes.NewTCPDiscoveryScanner(net.DialTimeout)
	}
	computeRunner := config.ComputeRunner
	if computeRunner == nil {
		if config.DryRun {
			computeRunner = servercompute.FakeJobRunner{}
		} else {
			computeRunner = servercompute.K3sJobRunner{}
		}
	}
	return appRuntimeState{
		publicDir:        publicDir,
		startedAtMillis:  contextNow(contextBackground()),
		deployer:         deploy,
		dryRun:           config.DryRun,
		k3sChecker:       checker,
		runtimeCollector: collector,
		discoveryScanner: discoveryScanner,
		computeRunner:    computeRunner,
		computeScheduler: config.ComputeScheduler,
		deployAsync:      config.DeployAsync,
		maintenanceLock:  serverplatform.NewMaintenanceLock(),
	}
}
