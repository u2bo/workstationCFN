package platform

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const backupSchedulerActor = "backup_scheduler"

type BackupPolicyPatch struct {
	Enabled              *bool   `json:"enabled"`
	ScheduleType         *string `json:"schedule_type"`
	ScheduleTime         *string `json:"schedule_time"`
	ScheduleWeekday      *int64  `json:"schedule_weekday"`
	RetentionCount       *int64  `json:"retention_count"`
	RetentionDays        *int64  `json:"retention_days"`
	BackupDir            *string `json:"backup_dir"`
	CapacityWarningBytes *int64  `json:"capacity_warning_bytes"`
}

type BackupPolicyValidationError struct {
	Fields []FieldError
}

func (e BackupPolicyValidationError) Error() string {
	return "backup policy validation failed"
}

func (p BackupPolicy) Validate() error {
	fieldErrors := make([]FieldError, 0)
	switch p.ScheduleType {
	case "daily", "weekly":
	default:
		fieldErrors = append(fieldErrors, FieldError{
			Field:   "schedule_type",
			Code:    "invalid",
			Message: "schedule_type must be daily or weekly",
		})
	}
	if !validScheduleTime(p.ScheduleTime) {
		fieldErrors = append(fieldErrors, FieldError{
			Field:   "schedule_time",
			Code:    "invalid",
			Message: "schedule_time must be a valid HH:mm value",
		})
	}
	if p.ScheduleWeekday < 1 || p.ScheduleWeekday > 7 {
		fieldErrors = append(fieldErrors, FieldError{
			Field:   "schedule_weekday",
			Code:    "invalid",
			Message: "schedule_weekday must be between 1 and 7",
		})
	}
	if p.RetentionCount < 1 {
		fieldErrors = append(fieldErrors, FieldError{
			Field:   "retention_count",
			Code:    "invalid",
			Message: "retention_count must be at least 1",
		})
	}
	if p.RetentionDays < 1 {
		fieldErrors = append(fieldErrors, FieldError{
			Field:   "retention_days",
			Code:    "invalid",
			Message: "retention_days must be at least 1",
		})
	}
	if err := validateBackupPolicyDir(p.BackupDir); err != nil {
		fieldErrors = append(fieldErrors, FieldError{
			Field:   "backup_dir",
			Code:    "invalid",
			Message: err.Error(),
		})
	}
	if p.CapacityWarningBytes < 0 {
		fieldErrors = append(fieldErrors, FieldError{
			Field:   "capacity_warning_bytes",
			Code:    "invalid",
			Message: "capacity_warning_bytes must be at least 0",
		})
	}
	if len(fieldErrors) > 0 {
		return BackupPolicyValidationError{Fields: fieldErrors}
	}
	return nil
}

func validateBackupPolicyDir(raw string) error {
	backupDir := strings.TrimSpace(raw)
	if backupDir == "" {
		return errors.New("backup_dir is required")
	}
	if strings.ContainsRune(backupDir, '\x00') {
		return errors.New("backup_dir contains NUL byte")
	}
	if filepath.Clean(backupDir) != backupDir {
		return errors.New("backup_dir must be a clean path")
	}
	info, err := os.Stat(backupDir)
	if err != nil {
		return fmt.Errorf("backup_dir must be an existing writable directory: %w", err)
	}
	if !info.IsDir() {
		return errors.New("backup_dir must be a directory")
	}
	probe, err := os.CreateTemp(backupDir, ".backup-policy-write-check-*")
	if err != nil {
		return fmt.Errorf("backup_dir must be writable: %w", err)
	}
	probePath := probe.Name()
	if closeErr := probe.Close(); closeErr != nil {
		_ = os.Remove(probePath)
		return fmt.Errorf("backup_dir write check failed: %w", closeErr)
	}
	if err := os.Remove(probePath); err != nil {
		return fmt.Errorf("backup_dir write check cleanup failed: %w", err)
	}
	return nil
}

func (s BackupService) Policy(ctx context.Context) (BackupPolicy, error) {
	return s.Store.GetOrDefaultPolicy(ctx, s.Env, s.now(ctx))
}

func (s BackupService) UpdatePolicy(ctx context.Context, patch BackupPolicyPatch, actorID string) (BackupPolicy, error) {
	nowMillis := s.now(ctx)
	policy, err := s.Store.GetOrDefaultPolicy(ctx, s.Env, nowMillis)
	if err != nil {
		return BackupPolicy{}, err
	}
	policy = applyBackupPolicyPatch(policy, patch)
	policy.ID = backupPolicyID(policy.ID)
	if policy.CreatedAtMillis == 0 {
		policy.CreatedAtMillis = nowMillis
	}
	policy.UpdatedAtMillis = nowMillis
	policy.UpdatedBy = backupActorID(actorID)
	if err := s.Store.UpsertPolicy(ctx, policy); err != nil {
		return BackupPolicy{}, err
	}
	return policy, nil
}

func applyBackupPolicyPatch(policy BackupPolicy, patch BackupPolicyPatch) BackupPolicy {
	if patch.Enabled != nil {
		policy.Enabled = *patch.Enabled
	}
	if patch.ScheduleType != nil {
		policy.ScheduleType = strings.TrimSpace(*patch.ScheduleType)
	}
	if patch.ScheduleTime != nil {
		policy.ScheduleTime = strings.TrimSpace(*patch.ScheduleTime)
	}
	if patch.ScheduleWeekday != nil {
		policy.ScheduleWeekday = *patch.ScheduleWeekday
	}
	if patch.RetentionCount != nil {
		policy.RetentionCount = *patch.RetentionCount
	}
	if patch.RetentionDays != nil {
		policy.RetentionDays = *patch.RetentionDays
	}
	if patch.BackupDir != nil {
		policy.BackupDir = strings.TrimSpace(*patch.BackupDir)
	}
	if patch.CapacityWarningBytes != nil {
		policy.CapacityWarningBytes = *patch.CapacityWarningBytes
	}
	return policy
}

type BackupRetentionCleanupResult struct {
	DeletedBackupIDs []string `json:"deleted_backup_ids"`
}

func (s BackupService) CleanupRetention(ctx context.Context, policy BackupPolicy) (BackupRetentionCleanupResult, error) {
	if err := policy.Validate(); err != nil {
		return BackupRetentionCleanupResult{}, err
	}
	nowMillis := s.now(ctx)
	candidates, err := s.retentionCandidates(ctx)
	if err != nil {
		return BackupRetentionCleanupResult{}, err
	}
	cutoffMillis := time.UnixMilli(nowMillis).AddDate(0, 0, -int(policy.RetentionDays)).UnixMilli()
	result := BackupRetentionCleanupResult{DeletedBackupIDs: []string{}}
	for index, job := range candidates {
		overCount := int64(index) >= policy.RetentionCount
		overDays := job.CreatedAtMillis < cutoffMillis
		if !overCount && !overDays {
			continue
		}
		if err := s.Delete(ctx, job.ID); err != nil {
			return result, fmt.Errorf("delete retained backup %s: %w", job.ID, err)
		}
		result.DeletedBackupIDs = append(result.DeletedBackupIDs, job.ID)
	}
	return result, nil
}

func (s BackupService) retentionCandidates(ctx context.Context) ([]BackupJob, error) {
	const pageSize = maxBackupPageSize
	candidates := []BackupJob{}
	for page := 1; ; page++ {
		jobs, err := s.Store.ListBackupJobs(ctx, page, pageSize)
		if err != nil {
			return nil, err
		}
		for _, job := range jobs.Items {
			if backupRetentionCandidate(job) {
				candidates = append(candidates, job)
			}
		}
		if len(jobs.Items) < pageSize || int64(page*pageSize) >= jobs.Total {
			break
		}
	}
	return candidates, nil
}

func backupRetentionCandidate(job BackupJob) bool {
	if job.Status != JobSucceeded {
		return false
	}
	switch job.JobType {
	case BackupJobManual, BackupJobScheduled, BackupJobPreRestoreSnapshot:
		return true
	default:
		return false
	}
}

type MaintenanceLocker interface {
	MaintenanceLockHeld(context.Context) (bool, error)
}

type BackupScheduler struct {
	Service      BackupService
	Store        BackupStore
	Clock        func() time.Time
	Locker       MaintenanceLocker
	TickInterval time.Duration
	OnError      func(error)

	runMu   sync.Mutex
	running bool
}

func (s *BackupScheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.tickInterval())
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.RunDueOnce(ctx); err != nil {
				s.reportError(err)
			}
		}
	}
}

func (s *BackupScheduler) RunDueOnce(ctx context.Context) error {
	if !s.tryBeginRun() {
		return nil
	}
	defer s.finishRun()
	now := s.now().Local()
	store := s.store()
	policy, err := store.GetOrDefaultPolicy(ctx, s.Service.Env, now.UnixMilli())
	if err != nil {
		return err
	}
	if !policy.Enabled {
		return nil
	}
	if s.Locker != nil {
		held, err := s.Locker.MaintenanceLockHeld(ctx)
		if err != nil {
			return err
		}
		if held {
			return nil
		}
	}
	if !backupPolicyDue(policy, now) {
		return nil
	}

	service := s.Service
	if service.Store.q == nil {
		service.Store = store
	}
	job, runErr := service.CreateScheduledBackup(ctx)
	policy.LastRunAtMillis = int64Ptr(now.UnixMilli())
	policy.LastStatus = string(JobFailed)
	if job.Status != "" {
		policy.LastStatus = string(job.Status)
	}
	policy.UpdatedAtMillis = now.UnixMilli()
	policy.UpdatedBy = backupSchedulerActor
	if err := store.UpdatePolicyRunStatus(ctx, policy.ID, *policy.LastRunAtMillis, policy.LastStatus, policy.UpdatedAtMillis, policy.UpdatedBy); err != nil {
		if runErr != nil {
			return fmt.Errorf("%w; failed to update backup policy run status: %v", runErr, err)
		}
		return err
	}
	if runErr != nil {
		return runErr
	}
	if job.Status != JobSucceeded {
		return nil
	}
	_, err = service.CleanupRetention(ctx, policy)
	return err
}

func (s *BackupScheduler) tryBeginRun() bool {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if s.running {
		return false
	}
	s.running = true
	return true
}

func (s *BackupScheduler) finishRun() {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	s.running = false
}

func (s *BackupScheduler) reportError(err error) {
	if err == nil {
		return
	}
	if s.OnError != nil {
		s.OnError(err)
		return
	}
	log.Printf("backup scheduler run failed: %v", err)
}

func (s *BackupScheduler) now() time.Time {
	if s.Clock != nil {
		return s.Clock()
	}
	return time.Now()
}

func (s *BackupScheduler) store() BackupStore {
	if s.Store.q != nil {
		return s.Store
	}
	return s.Service.Store
}

func (s *BackupScheduler) tickInterval() time.Duration {
	if s.TickInterval > 0 {
		return s.TickInterval
	}
	return time.Minute
}

func backupPolicyDue(policy BackupPolicy, now time.Time) bool {
	if !backupPolicyScheduleTimeReached(policy.ScheduleTime, now) {
		return false
	}
	if policy.LastRunAtMillis != nil && backupPolicyAlreadyRan(policy, now) {
		return false
	}
	switch policy.ScheduleType {
	case "daily":
		return true
	case "weekly":
		return isoWeekday(now) == policy.ScheduleWeekday
	default:
		return false
	}
}

func backupPolicyScheduleTimeReached(scheduleTime string, now time.Time) bool {
	hour, minute, ok := parseScheduleTime(scheduleTime)
	if !ok {
		return false
	}
	return now.Hour() > hour || (now.Hour() == hour && now.Minute() >= minute)
}

func backupPolicyAlreadyRan(policy BackupPolicy, now time.Time) bool {
	lastRun := time.UnixMilli(*policy.LastRunAtMillis).In(now.Location())
	switch policy.ScheduleType {
	case "daily":
		return sameLocalDate(lastRun, now)
	case "weekly":
		lastYear, lastWeek := lastRun.ISOWeek()
		nowYear, nowWeek := now.ISOWeek()
		return lastYear == nowYear && lastWeek == nowWeek
	default:
		return false
	}
}

func sameLocalDate(a time.Time, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func isoWeekday(value time.Time) int64 {
	weekday := int64(value.Weekday())
	if weekday == 0 {
		return 7
	}
	return weekday
}

func parseScheduleTime(value string) (int, int, bool) {
	if !validScheduleTime(value) {
		return 0, 0, false
	}
	hour, _ := strconv.Atoi(value[:2])
	minute, _ := strconv.Atoi(value[3:])
	return hour, minute, true
}

func validScheduleTime(value string) bool {
	if len(value) != len("HH:mm") || value[2] != ':' {
		return false
	}
	for _, index := range []int{0, 1, 3, 4} {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	hour, err := strconv.Atoi(value[:2])
	if err != nil {
		return false
	}
	minute, err := strconv.Atoi(value[3:])
	if err != nil {
		return false
	}
	return hour >= 0 && hour <= 23 && minute >= 0 && minute <= 59
}

func backupPolicyID(id string) string {
	if strings.TrimSpace(id) == "" {
		return DefaultBackupPolicyID
	}
	return id
}

func int64Ptr(value int64) *int64 {
	return &value
}
