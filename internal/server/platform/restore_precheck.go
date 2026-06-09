package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type RestorePrechecker struct {
	Env                  RuntimeEnvironment
	CurrentSchemaVersion func(context.Context) (int64, error)
	Limits               BackupPackageLimits
}

type RestoreValidationError struct {
	Message string
	Cause   error
}

func (e RestoreValidationError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return "restore precheck failed"
}

func (e RestoreValidationError) Unwrap() error {
	return e.Cause
}

func (p RestorePrechecker) Validate(ctx context.Context, packagePath string) (RestorePrecheckReport, error) {
	return p.validate(ctx, packagePath)
}

func (p RestorePrechecker) DryRun(ctx context.Context, packagePath string) (RestorePrecheckReport, RestoreImpactSummary, error) {
	report, err := p.validate(ctx, packagePath)
	if err != nil {
		return report, RestoreImpactSummary{}, err
	}
	return report, p.impactSummary(report), nil
}

func (p RestorePrechecker) validate(ctx context.Context, packagePath string) (RestorePrecheckReport, error) {
	extractParent, extractTarget, err := p.newExtractTarget()
	if err != nil {
		report := newBackupPackageValidationReport()
		failRestorePrecheck(&report, "temp_dir_permissions", err.Error())
		return report, err
	}
	defer os.RemoveAll(extractParent)

	report, err := ValidateBackupPackage(ctx, strings.TrimSpace(packagePath), extractTarget, p.Limits)
	if err != nil {
		return report, RestoreValidationError{Message: report.FailureReason, Cause: err}
	}
	if report.Manifest == nil {
		return report, RestoreValidationError{Message: "backup manifest is missing"}
	}
	if err := p.checkSchemaCompatibility(ctx, &report); err != nil {
		return report, err
	}
	if err := p.checkAppCompatibility(&report); err != nil {
		return report, err
	}
	p.checkBackupScope(&report)
	p.checkEnvironmentDifferences(&report)
	if err := p.checkDirectoryPermissions(&report, packagePath); err != nil {
		return report, err
	}
	p.checkK3sAvailability(&report)
	report.Valid = true
	report.Status = BackupPackageValidationStatusValid
	return report, nil
}

func (p RestorePrechecker) checkSchemaCompatibility(ctx context.Context, report *RestorePrecheckReport) error {
	manifest := report.Manifest
	if manifest == nil {
		return failRestorePrecheck(report, "schema_version", "backup manifest is missing")
	}
	if p.CurrentSchemaVersion == nil {
		report.Warnings = append(report.Warnings, "current schema version is unavailable; schema compatibility was not fully verified")
		addBackupValidationCheck(report, "schema_version", BackupValidationCheckPassed, "current schema version unavailable")
		return nil
	}
	current, err := p.CurrentSchemaVersion(ctx)
	if err != nil {
		return failRestorePrecheck(report, "schema_version", fmt.Sprintf("read current schema version: %v", err))
	}
	if manifest.SchemaVersion > current {
		return failRestorePrecheck(report, "schema_version", fmt.Sprintf("backup schema version %d is newer than current schema version %d; upgrade the program before restore", manifest.SchemaVersion, current))
	}
	if manifest.SchemaVersion < current {
		report.Warnings = append(report.Warnings, fmt.Sprintf("backup schema version %d is older than current schema version %d; restore may require migrations after execution", manifest.SchemaVersion, current))
	}
	addBackupValidationCheck(report, "schema_version", BackupValidationCheckPassed, fmt.Sprintf("backup schema version %d is compatible with current schema version %d", manifest.SchemaVersion, current))
	return nil
}

func (p RestorePrechecker) checkAppCompatibility(report *RestorePrecheckReport) error {
	manifest := report.Manifest
	if manifest == nil {
		return nil
	}
	requiredRaw := strings.TrimSpace(manifest.RequiresMinAppVersion)
	if requiredRaw != "" {
		required, ok := parseRestoreAppVersion(requiredRaw)
		if !ok {
			return failRestorePrecheck(report, "app_version", fmt.Sprintf("backup requires_min_app_version %q is not a supported numeric version", requiredRaw))
		}
		currentRaw := strings.TrimSpace(p.Env.AppVersion)
		if currentRaw == "" {
			return failRestorePrecheck(report, "app_version", fmt.Sprintf("current app version is required to validate backup minimum app version %s", requiredRaw))
		}
		current, ok := parseRestoreAppVersion(currentRaw)
		if !ok {
			return failRestorePrecheck(report, "app_version", fmt.Sprintf("current app version %q is not a supported numeric version", currentRaw))
		}
		if compareRestoreAppVersion(current, required) < 0 {
			return failRestorePrecheck(report, "app_version", fmt.Sprintf("current app version %s is lower than backup requires_min_app_version %s", currentRaw, requiredRaw))
		}
		addBackupValidationCheck(report, "app_version", BackupValidationCheckPassed, fmt.Sprintf("current app version %s satisfies backup requires_min_app_version %s", currentRaw, requiredRaw))
		return nil
	}
	switch {
	case strings.TrimSpace(manifest.AppVersion) == "":
		report.Warnings = append(report.Warnings, "backup package does not declare app version metadata; no minimum app version requirement was provided")
		addBackupValidationCheck(report, "app_version", BackupValidationCheckPassed, "no minimum app version requirement was provided")
	default:
		addBackupValidationCheck(report, "app_version", BackupValidationCheckPassed, fmt.Sprintf("backup app version %s recorded without a minimum app version requirement", manifest.AppVersion))
	}
	return nil
}

func parseRestoreAppVersion(raw string) ([3]int, bool) {
	var version [3]int
	value := strings.TrimSpace(raw)
	value = strings.TrimPrefix(value, "v")
	value = strings.TrimPrefix(value, "V")
	if value == "" {
		return version, false
	}
	parts := strings.Split(value, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return version, false
	}
	for index, part := range parts {
		if part == "" {
			return version, false
		}
		for _, r := range part {
			if r < '0' || r > '9' {
				return version, false
			}
		}
		number, err := strconv.Atoi(part)
		if err != nil {
			return version, false
		}
		version[index] = number
	}
	return version, true
}

func compareRestoreAppVersion(left [3]int, right [3]int) int {
	for i := 0; i < len(left); i++ {
		switch {
		case left[i] < right[i]:
			return -1
		case left[i] > right[i]:
			return 1
		}
	}
	return 0
}

func (p RestorePrechecker) checkBackupScope(report *RestorePrecheckReport) {
	manifest := report.Manifest
	if manifest == nil {
		return
	}
	if len(manifest.BackupScope) == 0 {
		report.Warnings = append(report.Warnings, "backup scope is empty; restore impact may be incomplete")
	}
	report.Warnings = append(report.Warnings, "backup package does not include model weights, container images, k3s runtime workloads, online sessions, or refresh tokens")
	addBackupValidationCheck(report, "backup_scope", BackupValidationCheckPassed, fmt.Sprintf("backup scope: %s", strings.Join(manifest.BackupScope, ", ")))
}

func (p RestorePrechecker) checkEnvironmentDifferences(report *RestorePrecheckReport) {
	manifest := report.Manifest
	if manifest == nil {
		return
	}
	sourceURL := strings.TrimSpace(manifest.SourcePublicBaseURL)
	currentURL := strings.TrimSpace(p.Env.PublicBaseURL)
	if sourceURL != "" && currentURL != "" && !strings.EqualFold(sourceURL, currentURL) {
		report.Warnings = append(report.Warnings, fmt.Sprintf("public base URL mismatch: backup source %s, current %s; agents may need reconfiguration", sourceURL, currentURL))
	}
	addBackupValidationCheck(report, "environment", BackupValidationCheckPassed, "current environment differences checked")
}

func (p RestorePrechecker) checkDirectoryPermissions(report *RestorePrecheckReport, packagePath string) error {
	if err := checkWritableRestoreDir(filepath.Dir(packagePath)); err != nil {
		return failRestorePrecheck(report, "package_dir_permissions", fmt.Sprintf("restore package directory is not writable: %v", err))
	}
	dataDir := strings.TrimSpace(p.Env.DataDir)
	if dataDir == "" {
		report.Warnings = append(report.Warnings, "data dir is not configured; restore execution will need an explicit writable data directory")
	} else if err := checkWritableRestoreDir(dataDir); err != nil {
		return failRestorePrecheck(report, "data_dir_permissions", fmt.Sprintf("restore data dir is not writable: %v", err))
	}
	if err := checkWritableRestoreDir(os.TempDir()); err != nil {
		return failRestorePrecheck(report, "temp_dir_permissions", fmt.Sprintf("restore temp dir is not writable: %v", err))
	}
	addBackupValidationCheck(report, "directory_permissions", BackupValidationCheckPassed, "restore package, data, and temp directories are writable")
	return nil
}

func (p RestorePrechecker) checkK3sAvailability(report *RestorePrecheckReport) {
	kubeconfig := strings.TrimSpace(p.Env.KubeconfigPath)
	if kubeconfig == "" {
		report.Warnings = append(report.Warnings, "k3s kubeconfig path is not configured; dry-run cannot verify k3s availability")
		addBackupValidationCheck(report, "k3s_availability", BackupValidationCheckPassed, "k3s availability warning recorded")
		return
	}
	if _, err := os.Stat(kubeconfig); err != nil {
		report.Warnings = append(report.Warnings, fmt.Sprintf("k3s availability was not verified from kubeconfig %s: %v", kubeconfig, err))
	}
	addBackupValidationCheck(report, "k3s_availability", BackupValidationCheckPassed, "k3s availability is advisory for validate and dry-run")
}

func (p RestorePrechecker) impactSummary(report RestorePrecheckReport) RestoreImpactSummary {
	manifest := report.Manifest
	if manifest == nil {
		return RestoreImpactSummary{Warnings: append([]string{}, report.Warnings...)}
	}
	willRestore := append([]string{}, manifest.BackupScope...)
	willOverwrite := make([]string, 0, len(willRestore))
	for _, scope := range willRestore {
		switch scope {
		case "database":
			willOverwrite = append(willOverwrite, "current control-plane database")
		case "platform_config":
			willOverwrite = append(willOverwrite, "current platform configuration")
		case "evidence":
			willOverwrite = append(willOverwrite, "current evidence package records")
		case "templates":
			willOverwrite = append(willOverwrite, "current template records")
		}
	}
	return RestoreImpactSummary{
		BackupID:           manifest.BackupID,
		TargetControlPlane: p.Env.PublicBaseURL,
		WillRestore:        willRestore,
		WillOverwrite:      willOverwrite,
		Warnings:           append([]string{}, report.Warnings...),
	}
}

func (p RestorePrechecker) newExtractTarget() (string, string, error) {
	base := strings.TrimSpace(p.Env.DataDir)
	if base == "" {
		base = os.TempDir()
	}
	parent := filepath.Join(base, "restore-precheck")
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return "", "", fmt.Errorf("create restore precheck dir: %w", err)
	}
	if err := checkWritableRestoreDir(parent); err != nil {
		return "", "", fmt.Errorf("restore precheck dir is not writable: %w", err)
	}
	extractParent, err := os.MkdirTemp(parent, "extract-parent-*")
	if err != nil {
		return "", "", fmt.Errorf("create restore precheck extract parent: %w", err)
	}
	target := filepath.Join(extractParent, fmt.Sprintf("extract-%d", time.Now().UnixNano()))
	return extractParent, target, nil
}

func checkWritableRestoreDir(dir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return errors.New("directory is required")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}
	probe, err := os.CreateTemp(dir, ".restore-write-check-*")
	if err != nil {
		return err
	}
	probePath := probe.Name()
	if closeErr := probe.Close(); closeErr != nil {
		_ = os.Remove(probePath)
		return closeErr
	}
	if err := os.Remove(probePath); err != nil {
		return err
	}
	return nil
}

func failRestorePrecheck(report *RestorePrecheckReport, checkName string, message string) error {
	report.Valid = false
	report.Status = BackupPackageValidationStatusInvalid
	report.FailureReason = message
	report.Errors = append(report.Errors, message)
	addBackupValidationCheck(report, checkName, BackupValidationCheckFailed, message)
	return RestoreValidationError{Message: message}
}
