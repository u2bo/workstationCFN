package main

import (
	"path/filepath"

	serverapp "workstation-cfn/internal/server/app"
	serverplatform "workstation-cfn/internal/server/platform"
)

const backupSchedulerWorkerName = "backup_scheduler"

func (a *app) backgroundWorkers() []serverapp.BackgroundWorker {
	scheduler := a.backupScheduler()
	return []serverapp.BackgroundWorker{
		{
			Name:  backupSchedulerWorkerName,
			Start: scheduler.Start,
		},
	}
}

func (a *app) backupScheduler() serverplatform.BackupScheduler {
	store := serverplatform.NewBackupStore(a.sqlDB)
	return serverplatform.BackupScheduler{
		Service: a.backupService(store),
		Store:   store,
		Locker:  a.maintenanceLock,
	}
}

func (a *app) backupService(store serverplatform.BackupStore) serverplatform.BackupService {
	env := a.platformRuntimeEnvironment()
	return serverplatform.BackupService{
		Store:           store,
		SQLDB:           a.sqlDB,
		Env:             env,
		PackageBuilder:  serverplatform.BackupPackageBuilder{WorkDir: filepath.Join(env.DataDir, "backup-work")},
		MaintenanceLock: a.maintenanceLock,
		NowMillis:       contextNow,
		NewID:           randomID,
		SnapshotSQLite:  serverplatform.SnapshotSQLite,
	}
}
