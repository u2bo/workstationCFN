package main

import (
	"context"
	"path/filepath"

	serverplatform "workstation-cfn/internal/server/platform"
)

func (a *app) backupHandlers() serverplatform.BackupHandlers {
	store := serverplatform.NewBackupStore(a.sqlDB)
	backupService := a.backupService(store)
	restoreService := a.restoreService(store, backupService)
	return serverplatform.BackupHandlers{
		Service:        backupService,
		RestoreService: restoreService,
		AuditRecorder:  a.auditRecorder(),
	}
}

func (a *app) restoreService(store serverplatform.BackupStore, backupService serverplatform.BackupService) serverplatform.RestoreService {
	env := a.platformRuntimeEnvironment()
	return serverplatform.RestoreService{
		Store:           store,
		Env:             env,
		UploadDir:       filepath.Join(env.DataDir, "restore-uploads"),
		ReportDir:       filepath.Join(env.DataDir, "restore-reports"),
		Prechecker:      a.restorePrechecker(env),
		BackupService:   backupService,
		MaintenanceLock: a.maintenanceLock,
		NowMillis:       contextNow,
		NewID:           randomID,
	}
}

func (a *app) restorePrechecker(env serverplatform.RuntimeEnvironment) serverplatform.RestorePrechecker {
	return serverplatform.RestorePrechecker{
		Env: env,
		CurrentSchemaVersion: func(ctx context.Context) (int64, error) {
			return serverplatform.CurrentRuntimeSchemaVersion(ctx, a.sqlDB)
		},
	}
}
