package platform

import (
	"context"
	"testing"
	"time"
)

func TestMaintenanceLockExposesSingleHolderReasonAndIdempotentRelease(t *testing.T) {
	ctx := context.Background()
	lock := NewMaintenanceLock()

	if lock.Active() {
		t.Fatal("new maintenance lock should not be active")
	}
	if got := lock.Reason(); got != "" {
		t.Fatalf("new maintenance lock reason=%q, want empty", got)
	}
	if lock.MaintenanceLockHeld(ctx) {
		t.Fatal("new maintenance lock should report not held")
	}

	release, acquired := lock.TryAcquire("restore_current")
	if !acquired {
		t.Fatal("expected first maintenance lock acquisition")
	}

	if !lock.Active() || !lock.MaintenanceLockHeld(ctx) {
		t.Fatal("maintenance lock should report active while acquired")
	}
	if got := lock.Reason(); got != "restore_current" {
		t.Fatalf("maintenance lock reason=%q, want restore_current", got)
	}
	if secondRelease, secondAcquired := lock.TryAcquire("manual_backup"); secondAcquired {
		secondRelease()
		t.Fatal("maintenance lock should reject concurrent acquisition")
	}

	release()
	release()
	if lock.Active() || lock.MaintenanceLockHeld(ctx) {
		t.Fatal("maintenance lock release should be idempotent and clear active state")
	}
	if got := lock.Reason(); got != "" {
		t.Fatalf("maintenance lock reason after release=%q, want empty", got)
	}
}

func TestMaintenanceLockCausesScheduledBackupSkip(t *testing.T) {
	ctx := context.Background()
	lock := NewMaintenanceLock()
	release, acquired := lock.TryAcquire("restore_current")
	if !acquired {
		t.Fatal("expected maintenance lock acquisition")
	}
	defer release()

	env := newBackupSchedulerPolicyTest(t, "backup_locked_by_real_lock", time.Date(2026, time.June, 9, 2, 0, 0, 0, time.Local))
	env.scheduler.Locker = lock

	if err := env.scheduler.RunDueOnce(ctx); err != nil {
		t.Fatalf("run due once: %v", err)
	}

	assertBackupSchedulerNoJobs(t, ctx, env.store)
}
