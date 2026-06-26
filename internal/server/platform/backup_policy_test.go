package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"workstation-cfn/internal/server/shared"
)

func TestBackupPolicyValidationRejectsInvalidScheduleTime(t *testing.T) {
	for _, value := range []string{"24:00", "+1:00", "12:+0"} {
		t.Run(value, func(t *testing.T) {
			policy := backupPolicyForPolicyTest(t)
			policy.ScheduleTime = value

			err := policy.Validate()

			assertBackupPolicyFieldError(t, err, "schedule_time")
		})
	}
}

func TestBackupPolicyValidationAllowsLargeRetentionAndCapacityValues(t *testing.T) {
	policy := backupPolicyForPolicyTest(t)
	policy.RetentionCount = 10001
	policy.RetentionDays = 36501
	policy.CapacityWarningBytes = (int64(1) << 60) + 1

	if err := policy.Validate(); err != nil {
		t.Fatalf("expected large positive retention/capacity values to be valid, got %v", err)
	}
}

func TestBackupPolicyValidationWeeklyRequiresWeekdayOneThroughSeven(t *testing.T) {
	for _, weekday := range []int64{0, 8} {
		t.Run("weekday_"+string(rune('0'+weekday)), func(t *testing.T) {
			policy := backupPolicyForPolicyTest(t)
			policy.ScheduleType = "weekly"
			policy.ScheduleWeekday = weekday

			err := policy.Validate()

			assertBackupPolicyFieldError(t, err, "schedule_weekday")
		})
	}
}

func TestBackupPolicyValidationRetentionCountMinimum(t *testing.T) {
	policy := backupPolicyForPolicyTest(t)
	policy.RetentionCount = 0

	err := policy.Validate()

	assertBackupPolicyFieldError(t, err, "retention_count")
}

func TestBackupPolicyValidationAllowsZeroCapacityWarningBytes(t *testing.T) {
	policy := backupPolicyForPolicyTest(t)
	policy.CapacityWarningBytes = 0

	if err := policy.Validate(); err != nil {
		t.Fatalf("expected zero capacity warning bytes to be valid, got %v", err)
	}
}

func TestBackupPolicyValidationRejectsUncleanBackupDir(t *testing.T) {
	root := t.TempDir()
	policy := backupPolicyForPolicyTest(t)
	policy.BackupDir = filepath.Join(root, "backups", "..", "backups")

	err := policy.Validate()

	assertBackupPolicyFieldError(t, err, "backup_dir")
}

func TestBackupPolicyRetentionCleanupDeletesOnlyOldSucceededBackups(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	backupDir := t.TempDir()
	policy := backupPolicyForPolicyTest(t)
	policy.BackupDir = backupDir
	policy.RetentionCount = 2
	policy.RetentionDays = 365
	if err := store.UpsertPolicy(ctx, policy); err != nil {
		t.Fatalf("upsert policy: %v", err)
	}
	service := BackupService{Store: store, NowMillis: fixedBackupClock(millisForPolicyDate(2026, time.June, 9, 10, 0))}

	oldest := createBackupPolicyJob(t, ctx, store, backupDir, "backup_oldest", BackupJobManual, JobSucceeded, millisForPolicyDate(2026, time.June, 1, 2, 0))
	middle := createBackupPolicyJob(t, ctx, store, backupDir, "backup_middle", BackupJobScheduled, JobSucceeded, millisForPolicyDate(2026, time.June, 2, 2, 0))
	newest := createBackupPolicyJob(t, ctx, store, backupDir, "backup_newest", BackupJobPreRestoreSnapshot, JobSucceeded, millisForPolicyDate(2026, time.June, 3, 2, 0))
	failed := createBackupPolicyJob(t, ctx, store, backupDir, "backup_failed", BackupJobManual, JobFailed, millisForPolicyDate(2026, time.May, 1, 2, 0))
	running := createBackupPolicyJob(t, ctx, store, backupDir, "backup_running", BackupJobManual, JobRunning, millisForPolicyDate(2026, time.May, 2, 2, 0))

	result, err := service.CleanupRetention(ctx, policy)
	if err != nil {
		t.Fatalf("cleanup retention: %v", err)
	}

	if len(result.DeletedBackupIDs) != 1 || result.DeletedBackupIDs[0] != oldest.ID {
		t.Fatalf("expected only oldest succeeded backup deleted, got %+v", result.DeletedBackupIDs)
	}
	assertBackupPolicyJobDeleted(t, ctx, store, oldest)
	assertBackupPolicyJobKept(t, ctx, store, middle)
	assertBackupPolicyJobKept(t, ctx, store, newest)
	assertBackupPolicyJobKept(t, ctx, store, failed)
	assertBackupPolicyJobKept(t, ctx, store, running)
}

func TestBackupPolicyRetentionCleanupDeletesSucceededBackupsOlderThanRetentionDays(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	backupDir := t.TempDir()
	policy := backupPolicyForPolicyTest(t)
	policy.BackupDir = backupDir
	policy.RetentionCount = 10
	policy.RetentionDays = 7
	if err := store.UpsertPolicy(ctx, policy); err != nil {
		t.Fatalf("upsert policy: %v", err)
	}
	service := BackupService{Store: store, NowMillis: fixedBackupClock(millisForPolicyDate(2026, time.June, 9, 2, 0))}

	oldSucceeded := createBackupPolicyJob(t, ctx, store, backupDir, "backup_old_succeeded", BackupJobManual, JobSucceeded, millisForPolicyDate(2026, time.May, 20, 2, 0))
	recentSucceeded := createBackupPolicyJob(t, ctx, store, backupDir, "backup_recent_succeeded", BackupJobManual, JobSucceeded, millisForPolicyDate(2026, time.June, 5, 2, 0))
	oldFailed := createBackupPolicyJob(t, ctx, store, backupDir, "backup_old_failed", BackupJobScheduled, JobFailed, millisForPolicyDate(2026, time.May, 19, 2, 0))

	result, err := service.CleanupRetention(ctx, policy)
	if err != nil {
		t.Fatalf("cleanup retention: %v", err)
	}

	if len(result.DeletedBackupIDs) != 1 || result.DeletedBackupIDs[0] != oldSucceeded.ID {
		t.Fatalf("expected only old succeeded backup deleted, got %+v", result.DeletedBackupIDs)
	}
	assertBackupPolicyJobDeleted(t, ctx, store, oldSucceeded)
	assertBackupPolicyJobKept(t, ctx, store, recentSucceeded)
	assertBackupPolicyJobKept(t, ctx, store, oldFailed)
}

func TestBackupSchedulerDoesNotRunWhileMaintenanceLockIsHeld(t *testing.T) {
	ctx := context.Background()
	env := newBackupSchedulerPolicyTest(t, "backup_locked", time.Date(2026, time.June, 9, 2, 0, 0, 0, time.Local))
	env.scheduler.Locker = backupPolicyTestLocker{held: true}

	if err := env.scheduler.RunDueOnce(ctx); err != nil {
		t.Fatalf("run due once: %v", err)
	}

	assertBackupSchedulerNoJobs(t, ctx, env.store)
}

func TestMaintenanceLockReportsHeldWhileAcquired(t *testing.T) {
	ctx := context.Background()
	lock := NewMaintenanceLock()

	if lock.MaintenanceLockHeld(ctx) {
		t.Fatal("new maintenance lock should not be held")
	}

	release, acquired := lock.TryAcquire("scheduled_backup")
	if !acquired {
		t.Fatal("expected maintenance lock acquisition")
	}
	t.Cleanup(release)

	if !lock.MaintenanceLockHeld(ctx) {
		t.Fatal("maintenance lock should report held while acquired")
	}
	if secondRelease, secondAcquired := lock.TryAcquire("restore_current"); secondAcquired {
		secondRelease()
		t.Fatal("maintenance lock should reject concurrent acquisition")
	}

	release()
	if lock.MaintenanceLockHeld(ctx) {
		t.Fatal("maintenance lock should not be held after release")
	}
}

func TestBackupSchedulerSkipsDisabledPolicy(t *testing.T) {
	ctx := context.Background()
	env := newBackupSchedulerPolicyTest(t, "backup_disabled", time.Date(2026, time.June, 9, 2, 0, 0, 0, time.Local))
	env.policy.Enabled = false
	if err := env.store.UpsertPolicy(ctx, env.policy); err != nil {
		t.Fatalf("upsert disabled policy: %v", err)
	}

	if err := env.scheduler.RunDueOnce(ctx); err != nil {
		t.Fatalf("run due once: %v", err)
	}

	assertBackupSchedulerNoJobs(t, ctx, env.store)
}

func TestBackupSchedulerRunsScheduledBackupAndRetentionCleanupWhenDue(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.June, 9, 2, 0, 0, 0, time.Local)
	env := newBackupSchedulerPolicyTest(t, "backup_scheduled_due", now)
	env.policy.RetentionCount = 1
	if err := env.store.UpsertPolicy(ctx, env.policy); err != nil {
		t.Fatalf("upsert policy: %v", err)
	}
	old := createBackupPolicyJob(t, ctx, env.store, env.policy.BackupDir, "backup_old_for_scheduler", BackupJobManual, JobSucceeded, millisForPolicyDate(2026, time.May, 1, 2, 0))

	if err := env.scheduler.RunDueOnce(ctx); err != nil {
		t.Fatalf("run due once: %v", err)
	}

	created, err := env.store.GetBackupJob(ctx, "backup_scheduled_due")
	if err != nil {
		t.Fatalf("expected scheduled backup to be created: %v", err)
	}
	if created.JobType != BackupJobScheduled || created.Status != JobSucceeded {
		t.Fatalf("expected succeeded scheduled backup, got %+v", created)
	}
	if created.Manifest == nil || created.Manifest.BackupType != string(BackupJobScheduled) {
		t.Fatalf("expected scheduled manifest type, got %+v", created.Manifest)
	}
	assertBackupPolicyJobDeleted(t, ctx, env.store, old)
	gotPolicy, err := env.store.GetOrDefaultPolicy(ctx, RuntimeEnvironment{}, now.UnixMilli())
	if err != nil {
		t.Fatalf("get updated policy: %v", err)
	}
	if gotPolicy.LastRunAtMillis == nil || *gotPolicy.LastRunAtMillis != now.UnixMilli() || gotPolicy.LastStatus != string(JobSucceeded) {
		t.Fatalf("expected scheduler to update policy run status, got %+v", gotPolicy)
	}
}

func TestBackupSchedulerRunStatusDoesNotOverwriteConcurrentPolicyUpdate(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.June, 9, 2, 0, 0, 0, time.Local)
	env := newBackupSchedulerPolicyTest(t, "backup_policy_concurrent_update", now)
	backupStarted := make(chan struct{})
	resumeBackup := make(chan struct{})
	var startedOnce sync.Once
	env.scheduler.Service.SnapshotSQLite = func(ctx context.Context, sqlDB *sql.DB, targetPath string) error {
		startedOnce.Do(func() { close(backupStarted) })
		select {
		case <-resumeBackup:
		case <-ctx.Done():
			return ctx.Err()
		}
		return SnapshotSQLite(ctx, sqlDB, targetPath)
	}

	done := make(chan error, 1)
	go func() {
		done <- env.scheduler.RunDueOnce(ctx)
	}()
	select {
	case <-backupStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("scheduled backup did not start")
	}

	updatedPolicy := env.policy
	updatedPolicy.Enabled = false
	updatedPolicy.ScheduleType = "weekly"
	updatedPolicy.ScheduleTime = "23:30"
	updatedPolicy.ScheduleWeekday = 5
	updatedPolicy.RetentionCount = 99
	updatedPolicy.RetentionDays = 120
	updatedPolicy.BackupDir = t.TempDir()
	updatedPolicy.CapacityWarningBytes = 42
	updatedPolicy.UpdatedAtMillis = now.Add(time.Minute).UnixMilli()
	updatedPolicy.UpdatedBy = "user_admin"
	if err := env.store.UpsertPolicy(ctx, updatedPolicy); err != nil {
		t.Fatalf("upsert concurrent policy update: %v", err)
	}

	close(resumeBackup)
	if err := <-done; err != nil {
		t.Fatalf("run due once: %v", err)
	}

	gotPolicy, err := env.store.GetOrDefaultPolicy(ctx, RuntimeEnvironment{}, now.UnixMilli())
	if err != nil {
		t.Fatalf("get policy after scheduler completion: %v", err)
	}
	if gotPolicy.Enabled != updatedPolicy.Enabled ||
		gotPolicy.ScheduleType != updatedPolicy.ScheduleType ||
		gotPolicy.ScheduleTime != updatedPolicy.ScheduleTime ||
		gotPolicy.ScheduleWeekday != updatedPolicy.ScheduleWeekday ||
		gotPolicy.RetentionCount != updatedPolicy.RetentionCount ||
		gotPolicy.RetentionDays != updatedPolicy.RetentionDays ||
		gotPolicy.BackupDir != updatedPolicy.BackupDir ||
		gotPolicy.CapacityWarningBytes != updatedPolicy.CapacityWarningBytes {
		t.Fatalf("scheduler run status update overwrote concurrent policy config:\n got: %+v\nwant config from: %+v", gotPolicy, updatedPolicy)
	}
	if gotPolicy.LastRunAtMillis == nil || *gotPolicy.LastRunAtMillis != now.UnixMilli() || gotPolicy.LastStatus != string(JobSucceeded) {
		t.Fatalf("expected scheduler runtime status to be recorded, got %+v", gotPolicy)
	}
}

func TestBackupSchedulerSerializesConcurrentDueRuns(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.June, 9, 2, 0, 0, 0, time.Local)
	env := newBackupSchedulerPolicyTest(t, "backup_concurrent_unused", now)
	env.scheduler.Service.SQLDB.SetMaxOpenConns(1)
	env.scheduler.Service.NewID = sequentialBackupID("backup_concurrent")
	env.scheduler.Service.NowMillis = func(context.Context) int64 { return now.UnixMilli() }
	env.scheduler.Service.SnapshotSQLite = func(ctx context.Context, sqlDB *sql.DB, targetPath string) error {
		time.Sleep(50 * time.Millisecond)
		return SnapshotSQLite(ctx, sqlDB, targetPath)
	}

	const runs = 8
	start := make(chan struct{})
	errs := make(chan error, runs)
	var wg sync.WaitGroup
	for i := 0; i < runs; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs <- env.scheduler.RunDueOnce(ctx)
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent RunDueOnce returned error: %v", err)
		}
	}

	jobs, err := env.store.ListBackupJobs(ctx, 1, 20)
	if err != nil {
		t.Fatalf("list backup jobs: %v", err)
	}
	if jobs.Total != 1 {
		t.Fatalf("expected one scheduled backup from concurrent RunDueOnce calls, got %+v", jobs.Items)
	}
	if jobs.Items[0].JobType != BackupJobScheduled || jobs.Items[0].Status != JobSucceeded {
		t.Fatalf("expected the single scheduled backup to succeed, got %+v", jobs.Items[0])
	}
}

func TestBackupSchedulerStartReportsRunDueErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close test database: %v", err)
	}
	errs := make(chan error, 1)
	scheduler := BackupScheduler{
		Service:      BackupService{Store: store},
		Store:        store,
		TickInterval: time.Millisecond,
		OnError: func(err error) {
			select {
			case errs <- err:
			default:
			}
		},
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		scheduler.Start(ctx)
	}()

	select {
	case err := <-errs:
		if err == nil || !strings.Contains(err.Error(), "closed") {
			t.Fatalf("expected database closed error from scheduler Start, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("expected scheduler Start to report RunDueOnce error")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("scheduler Start did not stop after context cancellation")
	}
}

func TestBackupSchedulerUsesLastRunAtToAvoidDuplicateDailyRun(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.June, 9, 3, 0, 0, 0, time.Local)
	env := newBackupSchedulerPolicyTest(t, "backup_daily_duplicate", now)
	lastRunAt := time.Date(2026, time.June, 9, 2, 0, 0, 0, time.Local).UnixMilli()
	env.policy.LastRunAtMillis = &lastRunAt
	if err := env.store.UpsertPolicy(ctx, env.policy); err != nil {
		t.Fatalf("upsert policy: %v", err)
	}

	if err := env.scheduler.RunDueOnce(ctx); err != nil {
		t.Fatalf("run due once: %v", err)
	}

	assertBackupSchedulerNoJobs(t, ctx, env.store)
}

func TestBackupSchedulerUsesLastRunAtToAvoidDuplicateWeeklyRun(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.June, 10, 3, 0, 0, 0, time.Local)
	env := newBackupSchedulerPolicyTest(t, "backup_weekly_duplicate", now)
	lastRunAt := time.Date(2026, time.June, 8, 2, 0, 0, 0, time.Local).UnixMilli()
	env.policy.ScheduleType = "weekly"
	env.policy.ScheduleWeekday = 3
	env.policy.LastRunAtMillis = &lastRunAt
	if err := env.store.UpsertPolicy(ctx, env.policy); err != nil {
		t.Fatalf("upsert policy: %v", err)
	}

	if err := env.scheduler.RunDueOnce(ctx); err != nil {
		t.Fatalf("run due once: %v", err)
	}

	assertBackupSchedulerNoJobs(t, ctx, env.store)
}

func TestBackupHandlersGetAndPatchBackupPolicy(t *testing.T) {
	handlers, store, recorder := newBackupHandlersForTest(t, "backup_policy_handler")
	backupDir := t.TempDir()
	patchBody := strings.NewReader(`{"enabled":true,"schedule_type":"weekly","schedule_time":"23:30","schedule_weekday":5,"retention_count":3,"retention_days":14,"backup_dir":` + mustJSONLiteral(t, backupDir) + `,"capacity_warning_bytes":0}`)
	patchReq := backupPolicyHandlerRequest(http.MethodPatch, patchBody)
	patchRec := httptest.NewRecorder()

	handlers.HandleBackupPolicy(patchRec, patchReq)

	if patchRec.Code != http.StatusOK {
		t.Fatalf("patch status=%d body=%s", patchRec.Code, patchRec.Body.String())
	}
	var patchResponse BackupPolicyResponse
	decodeBackupHandlerData(t, patchRec, &patchResponse)
	if !patchResponse.Policy.Enabled || patchResponse.Policy.ScheduleType != "weekly" || patchResponse.Policy.BackupDir != backupDir || patchResponse.Policy.CapacityWarningBytes != 0 {
		t.Fatalf("unexpected patched policy: %+v", patchResponse.Policy)
	}
	stored, err := store.GetOrDefaultPolicy(context.Background(), RuntimeEnvironment{}, 9000)
	if err != nil {
		t.Fatalf("get stored policy: %v", err)
	}
	if stored.ScheduleWeekday != 5 || stored.RetentionCount != 3 || stored.RetentionDays != 14 || stored.UpdatedBy != "user_admin" {
		t.Fatalf("unexpected stored policy: %+v", stored)
	}
	if len(recorder.events) != 1 || recorder.events[0].Module != "platform_config" || recorder.events[0].ObjectType != "backup_policy" || recorder.events[0].Action != "update" {
		t.Fatalf("unexpected policy audit events: %+v", recorder.events)
	}
	if recorder.events[0].Metadata["raw"] != nil || recorder.events[0].Metadata["policy"] != nil {
		t.Fatalf("policy audit metadata must not include raw policy payload: %+v", recorder.events[0].Metadata)
	}

	getRec := httptest.NewRecorder()
	handlers.HandleBackupPolicy(getRec, backupPolicyHandlerRequest(http.MethodGet, nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status=%d body=%s", getRec.Code, getRec.Body.String())
	}
	var getResponse BackupPolicyResponse
	decodeBackupHandlerData(t, getRec, &getResponse)
	if getResponse.Policy.BackupDir != backupDir || getResponse.Policy.ScheduleType != "weekly" {
		t.Fatalf("unexpected GET policy: %+v", getResponse.Policy)
	}
}

func TestBackupHandlersPatchBackupPolicyRejectsInvalidPayload(t *testing.T) {
	handlers, _, _ := newBackupHandlersForTest(t, "backup_policy_invalid")
	req := backupPolicyHandlerRequest(http.MethodPatch, strings.NewReader(`{"schedule_time":"25:00"}`))
	rec := httptest.NewRecorder()

	handlers.HandleBackupPolicy(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected validation failure status, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "backup policy validation failed") {
		t.Fatalf("expected explicit validation error, body=%s", rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode validation response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	details := errBody["details"].(map[string]any)
	fields := details["fields"].([]any)
	if len(fields) == 0 {
		t.Fatalf("expected validation response to include field errors, body=%s", rec.Body.String())
	}
	first := fields[0].(map[string]any)
	if first["field"] != "schedule_time" {
		t.Fatalf("expected schedule_time field error, got %+v", fields)
	}
}

type backupSchedulerPolicyTestEnv struct {
	scheduler BackupScheduler
	store     BackupStore
	policy    BackupPolicy
}

type backupPolicyTestLocker struct {
	held bool
}

func (l backupPolicyTestLocker) MaintenanceLockHeld(context.Context) bool {
	return l.held
}

func newBackupSchedulerPolicyTest(t *testing.T, id string, now time.Time) backupSchedulerPolicyTestEnv {
	t.Helper()
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	policy := backupPolicyForPolicyTest(t)
	policy.BackupDir = t.TempDir()
	policy.Enabled = true
	policy.ScheduleType = "daily"
	policy.ScheduleTime = "02:00"
	policy.RetentionCount = 7
	policy.RetentionDays = 30
	if err := store.UpsertPolicy(ctx, policy); err != nil {
		t.Fatalf("upsert scheduler policy: %v", err)
	}
	service := BackupService{
		Store:          store,
		SQLDB:          sqlDB,
		Env:            RuntimeEnvironment{PublicBaseURL: "https://workstation.test", DataDir: t.TempDir()},
		PackageBuilder: BackupPackageBuilder{WorkDir: t.TempDir()},
		NowMillis:      fixedBackupClock(now.UnixMilli(), now.UnixMilli(), now.UnixMilli()),
		NewID:          fixedBackupID(id),
		SnapshotSQLite: SnapshotSQLite,
	}
	return backupSchedulerPolicyTestEnv{
		scheduler: BackupScheduler{
			Service: service,
			Store:   store,
			Clock:   func() time.Time { return now },
			Locker:  backupPolicyTestLocker{},
		},
		store:  store,
		policy: policy,
	}
}

func backupPolicyForPolicyTest(t *testing.T) BackupPolicy {
	t.Helper()
	policy := validBackupPolicyForTest()
	policy.BackupDir = t.TempDir()
	policy.CapacityWarningBytes = 1024
	return policy
}

func createBackupPolicyJob(t *testing.T, ctx context.Context, store BackupStore, backupDir string, id string, jobType BackupJobType, status BackupJobStatus, createdAt int64) BackupJob {
	t.Helper()
	path := filepath.Join(backupDir, id+".wsbak")
	if err := os.WriteFile(path, []byte(id), 0o600); err != nil {
		t.Fatalf("write backup package file: %v", err)
	}
	job := BackupJob{
		ID:              id,
		JobType:         jobType,
		Status:          status,
		BackupFileName:  filepath.Base(path),
		BackupFilePath:  path,
		BackupSizeBytes: int64(len(id)),
		BackupScope:     []string{"database"},
		CreatedBy:       "user_admin",
		CreatedAtMillis: createdAt,
		UpdatedAtMillis: createdAt,
	}
	if err := store.CreateBackupJob(ctx, job); err != nil {
		t.Fatalf("create backup job %s: %v", id, err)
	}
	return job
}

func sequentialBackupID(idPrefix string) func(string) (string, error) {
	var mu sync.Mutex
	index := 0
	return func(prefix string) (string, error) {
		if prefix != "backup" {
			return "", errors.New("unexpected id prefix: " + prefix)
		}
		mu.Lock()
		defer mu.Unlock()
		index++
		return fmt.Sprintf("%s_%02d", idPrefix, index), nil
	}
}

func assertBackupPolicyFieldError(t *testing.T, err error, field string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected validation error for %s", field)
	}
	var validationErr BackupPolicyValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected BackupPolicyValidationError, got %T: %v", err, err)
	}
	if !backupPolicyFieldErrorContains(validationErr.Fields, field) {
		t.Fatalf("expected %s field error, got %+v", field, validationErr.Fields)
	}
}

func assertBackupPolicyJobDeleted(t *testing.T, ctx context.Context, store BackupStore, job BackupJob) {
	t.Helper()
	if _, err := os.Stat(job.BackupFilePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected backup file %s removed, stat err=%v", job.ID, err)
	}
	if _, err := store.GetBackupJob(ctx, job.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected backup metadata %s removed, got %v", job.ID, err)
	}
}

func assertBackupPolicyJobKept(t *testing.T, ctx context.Context, store BackupStore, job BackupJob) {
	t.Helper()
	if _, err := os.Stat(job.BackupFilePath); err != nil {
		t.Fatalf("expected backup file %s kept: %v", job.ID, err)
	}
	if _, err := store.GetBackupJob(ctx, job.ID); err != nil {
		t.Fatalf("expected backup metadata %s kept: %v", job.ID, err)
	}
}

func assertBackupSchedulerNoJobs(t *testing.T, ctx context.Context, store BackupStore) {
	t.Helper()
	jobs, err := store.ListBackupJobs(ctx, 1, 20)
	if err != nil {
		t.Fatalf("list backup jobs: %v", err)
	}
	if jobs.Total != 0 {
		t.Fatalf("expected no scheduler-created jobs, got %+v", jobs.Items)
	}
}

func backupPolicyHandlerRequest(method string, body *strings.Reader) *http.Request {
	var reader io.Reader
	if body != nil {
		reader = body
	}
	req := httptest.NewRequest(method, "/api/v1/platform/backups/policy", reader)
	actor := shared.AuditActor{UserID: "user_admin", Username: "admin", ClientType: shared.AuditClientWebConsole, ClientName: shared.AuditClientWebConsoleName}
	req = req.WithContext(shared.ContextWithAuditActor(req.Context(), actor))
	req.Header.Set("X-Workstation-Client", shared.AuditClientWebConsole)
	return req
}

func mustJSONLiteral(t *testing.T, value string) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal JSON literal: %v", err)
	}
	return string(raw)
}

func millisForPolicyDate(year int, month time.Month, day int, hour int, minute int) int64 {
	return time.Date(year, month, day, hour, minute, 0, 0, time.Local).UnixMilli()
}
