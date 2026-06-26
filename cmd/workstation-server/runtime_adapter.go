package main

import (
	"context"
	"net/http"
	"time"

	serverapp "workstation-cfn/internal/server/app"
)

type runtimeAdapter struct {
	app *app
}

func newRuntimeAdapter(config serverapp.Config) (serverapp.Runtime, error) {
	runtimeApp, err := newApp(appConfig{
		DBPath:          config.DBPath,
		PublicDir:       config.PublicDir,
		DryRun:          config.DryRun,
		DeployAsync:     config.DeployAsync,
		DirectorySecret: config.DirectorySecret,
		IdentitySecret:  config.IdentitySecret,
		PublicBaseURL:   config.PublicBaseURL,
	})
	if err != nil {
		return nil, err
	}
	return &runtimeAdapter{app: runtimeApp}, nil
}

func (r *runtimeAdapter) Close() error {
	return r.app.Close()
}

func (r *runtimeAdapter) Routes() http.Handler {
	return controlPlaneHandler(r.app)
}

func (r *runtimeAdapter) StartHealthLoop(interval time.Duration) func() {
	return serverapp.StartHealthLoop(interval, r.app.runHealthChecksOnce)
}

func (r *runtimeAdapter) StartBackgroundWorkers(ctx context.Context) func() {
	return serverapp.StartBackgroundWorkers(ctx, r.app.backgroundWorkers())
}
