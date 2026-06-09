package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	serverplatform "workstation-cfn/internal/server/platform"
)

func TestDisplayControlPlaneURL(t *testing.T) {
	testCases := []struct {
		name string
		addr string
		want string
	}{
		{
			name: "default port binding",
			addr: ":63382",
			want: "http://localhost:63382",
		},
		{
			name: "all interfaces binding reports localhost",
			addr: "0.0.0.0:63383",
			want: "http://localhost:63383",
		},
		{
			name: "loopback binding preserved",
			addr: "127.0.0.1:63384",
			want: "http://127.0.0.1:63384",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := displayControlPlaneURL(tc.addr); got != tc.want {
				t.Fatalf("displayControlPlaneURL(%q) = %q, want %q", tc.addr, got, tc.want)
			}
		})
	}
}

func TestAppBackgroundWorkersIncludeBackupScheduler(t *testing.T) {
	app, err := newApp(appConfig{
		DBPath:    filepath.Join(t.TempDir(), "workstation.db"),
		PublicDir: filepath.Join("..", "..", "frontend"),
		DryRun:    true,
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	workers := app.backgroundWorkers()

	for _, worker := range workers {
		if worker.Name == "backup_scheduler" {
			if worker.Start == nil {
				t.Fatal("backup scheduler worker has no start function")
			}
			return
		}
	}
	t.Fatalf("expected backup_scheduler worker, got %+v", workers)
}

func TestAppRuntimeEnvironmentIncludesAppVersion(t *testing.T) {
	t.Setenv("WORKSTATION_VERSION", "9.8.7")
	app, err := newApp(appConfig{
		DBPath:    filepath.Join(t.TempDir(), "workstation.db"),
		PublicDir: filepath.Join("..", "..", "frontend"),
		DryRun:    true,
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	env := app.platformRuntimeEnvironment()

	if env.AppVersion != "9.8.7" {
		t.Fatalf("expected runtime environment app version from WORKSTATION_VERSION, got %q", env.AppVersion)
	}
}

func TestAppBackupSchedulerUsesSharedMaintenanceLock(t *testing.T) {
	ctx := context.Background()
	app, err := newApp(appConfig{
		DBPath:    filepath.Join(t.TempDir(), "workstation.db"),
		PublicDir: filepath.Join("..", "..", "frontend"),
		DryRun:    true,
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	if app.maintenanceLock == nil {
		t.Fatal("app should initialize a shared maintenance lock")
	}

	scheduler := app.backupScheduler()
	if scheduler.Locker == nil {
		t.Fatal("backup scheduler should be wired with a maintenance locker")
	}
	if scheduler.Locker != app.maintenanceLock {
		t.Fatalf("backup scheduler should use the app shared maintenance lock, got %T", scheduler.Locker)
	}

	release, acquired := app.maintenanceLock.TryAcquire("restore_current")
	if !acquired {
		t.Fatal("expected to acquire shared maintenance lock")
	}
	t.Cleanup(release)

	now := time.Date(2026, time.June, 9, 2, 0, 0, 0, time.Local)
	store := serverplatform.NewBackupStore(app.sqlDB)
	policy := serverplatform.BackupPolicy{
		ID:                   serverplatform.DefaultBackupPolicyID,
		Enabled:              true,
		ScheduleType:         "daily",
		ScheduleTime:         "02:00",
		ScheduleWeekday:      1,
		RetentionCount:       7,
		RetentionDays:        30,
		BackupDir:            t.TempDir(),
		CapacityWarningBytes: 0,
		CreatedAtMillis:      now.UnixMilli(),
		UpdatedAtMillis:      now.UnixMilli(),
		UpdatedBy:            "test",
	}
	if err := store.UpsertPolicy(ctx, policy); err != nil {
		t.Fatalf("upsert due backup policy: %v", err)
	}

	scheduler.Clock = func() time.Time { return now }
	if err := scheduler.RunDueOnce(ctx); err != nil {
		t.Fatalf("run due backup scheduler with maintenance lock held: %v", err)
	}

	jobs, err := store.ListBackupJobs(ctx, 1, 20)
	if err != nil {
		t.Fatalf("list backup jobs: %v", err)
	}
	if jobs.Total != 0 {
		t.Fatalf("scheduler should skip while maintenance lock is held, got jobs %+v", jobs.Items)
	}
}
