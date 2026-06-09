package platform

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestBackupPackageBuildWritesExpectedEntries(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	source := filepath.Join(root, "source")
	output := filepath.Join(root, "out")
	work := filepath.Join(root, "work")
	mustMkdir(t, source)
	mustMkdir(t, output)
	mustMkdir(t, work)

	dbPath := writeFile(t, source, "snapshot.db", []byte("sqlite snapshot"))
	configPath := writeFile(t, source, filepath.Join("config", "app.json"), []byte(`{"port":8080}`))
	evidencePath := writeFile(t, source, filepath.Join("evidence", "incident-1", "log.txt"), []byte("evidence"))
	templatePath := writeFile(t, source, filepath.Join("templates", "base.yaml"), []byte("template"))
	reportPath := writeFile(t, source, filepath.Join("reports", "summary.md"), []byte("# report"))

	result, err := (BackupPackageBuilder{WorkDir: work}).Build(ctx, BuildBackupPackageRequest{
		Manifest: BackupManifest{
			FormatVersion: BackupFormatVersion,
			BackupID:      "backup-1",
			BackupType:    string(BackupJobManual),
		},
		DatabaseSnapshotPath: dbPath,
		OutputDir:            output,
		OutputFileName:       "backup-1.wsbak",
		Files: []BackupPackageFile{
			{SourcePath: configPath, PackagePath: "config/app.json"},
			{SourcePath: evidencePath, PackagePath: "evidence/incident-1/log.txt"},
			{SourcePath: templatePath, PackagePath: "templates/base.yaml"},
			{SourcePath: reportPath, PackagePath: "reports/summary.md"},
		},
	})
	if err != nil {
		t.Fatalf("build backup package: %v", err)
	}
	if result.PackagePath != filepath.Join(output, "backup-1.wsbak") {
		t.Fatalf("unexpected package path %q", result.PackagePath)
	}
	if result.SizeBytes <= 0 {
		t.Fatalf("expected package size to be recorded")
	}

	entries := readZipEntries(t, result.PackagePath)
	for _, name := range []string{
		"manifest.json",
		"checksums.json",
		"database/workstation-cfn.db",
		"config/app.json",
		"evidence/incident-1/log.txt",
		"templates/base.yaml",
		"reports/summary.md",
	} {
		if _, ok := entries[name]; !ok {
			t.Fatalf("expected backup package to contain %s", name)
		}
	}

	var checksums BackupChecksums
	if err := json.Unmarshal(entries["checksums.json"], &checksums); err != nil {
		t.Fatalf("decode checksums: %v", err)
	}
	if len(checksums.Files) != 5 {
		t.Fatalf("expected checksums for payload files, got %d", len(checksums.Files))
	}

	report, err := ValidateBackupPackage(ctx, result.PackagePath, filepath.Join(root, "extract"), BackupPackageLimits{})
	if err != nil {
		t.Fatalf("validate built package: %v", err)
	}
	if !report.Valid || report.Status != BackupPackageValidationStatusValid {
		t.Fatalf("expected valid report, got %#v", report)
	}
	if report.Manifest == nil || report.Manifest.BackupID != "backup-1" {
		t.Fatalf("expected manifest in report, got %#v", report.Manifest)
	}
}

func TestBackupPackageValidationFailsWhenFileChanges(t *testing.T) {
	ctx := context.Background()
	archive := buildMinimalPackage(t, BackupManifest{
		FormatVersion: BackupFormatVersion,
		BackupID:      "backup-1",
	})
	mutateZipEntry(t, archive, "database/workstation-cfn.db", []byte("tampered"))

	report, err := ValidateBackupPackage(ctx, archive, filepath.Join(t.TempDir(), "extract"), BackupPackageLimits{})
	if err == nil {
		t.Fatal("expected checksum validation error")
	}
	if report.Valid || report.Status != BackupPackageValidationStatusInvalid {
		t.Fatalf("expected invalid report, got %#v", report)
	}
	if !strings.Contains(report.FailureReason, "checksum") {
		t.Fatalf("expected checksum failure reason, got %q", report.FailureReason)
	}
}

func TestBackupPackageValidationRejectsZipSlip(t *testing.T) {
	archive := createZipWithEntry(t, "../evil.txt", []byte("bad"))
	_, err := ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{})
	if err == nil {
		t.Fatal("expected zip slip validation error")
	}
}

func TestBackupPackageValidationRejectsInvalidExtension(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "backup.zip")
	if err := os.WriteFile(archive, []byte("not a wsbak"), 0o600); err != nil {
		t.Fatalf("write archive: %v", err)
	}

	_, err := ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{})
	if err == nil {
		t.Fatal("expected invalid extension error")
	}
}

func TestBackupPackageValidationEnforcesPackageSizeLimit(t *testing.T) {
	archive := buildMinimalPackage(t, BackupManifest{
		FormatVersion: BackupFormatVersion,
		BackupID:      "backup-1",
	})

	report, err := ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{
		MaxUploadBytes: 1,
	})
	if err == nil {
		t.Fatal("expected package size limit error")
	}
	if report.Valid {
		t.Fatalf("expected invalid report, got %#v", report)
	}
	if !strings.Contains(report.FailureReason, "size") {
		t.Fatalf("expected size failure reason, got %q", report.FailureReason)
	}
}

func TestBackupPackageValidationEnforcesUncompressedSizeLimit(t *testing.T) {
	archive := createValidBackupZipWithPayload(t, map[string][]byte{
		"database/workstation-cfn.db": []byte(strings.Repeat("a", 4096)),
	})

	report, err := ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{
		MaxUncompressedBytes: 1024,
	})
	if err == nil {
		t.Fatal("expected uncompressed size limit error")
	}
	if report.Valid {
		t.Fatalf("expected invalid report, got %#v", report)
	}
	failure := strings.ToLower(report.FailureReason)
	if !strings.Contains(failure, "uncompressed") || !strings.Contains(failure, "size") {
		t.Fatalf("expected uncompressed size failure reason, got %q", report.FailureReason)
	}
}

func TestBackupPackageValidationEnforcesUncompressedFileSizeLimit(t *testing.T) {
	archive := createValidBackupZipWithPayload(t, map[string][]byte{
		"database/workstation-cfn.db": []byte(strings.Repeat("a", 2048)),
	})

	report, err := ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{
		MaxFileBytes: 1024,
	})
	if err == nil {
		t.Fatal("expected file size limit error")
	}
	if report.Valid {
		t.Fatalf("expected invalid report, got %#v", report)
	}
	failure := strings.ToLower(report.FailureReason)
	if !strings.Contains(failure, "file") || !strings.Contains(failure, "size") {
		t.Fatalf("expected file size failure reason, got %q", report.FailureReason)
	}
}

func TestBackupPackageValidationRequiresManifest(t *testing.T) {
	archive := createZipWithEntries(t, map[string][]byte{
		"database/workstation-cfn.db": []byte("db"),
	})

	_, err := ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{})
	if err == nil {
		t.Fatal("expected missing manifest error")
	}
}

func TestBackupPackageValidationRejectsUnsupportedFormatVersion(t *testing.T) {
	archive := buildMinimalPackage(t, BackupManifest{
		FormatVersion: "2",
		BackupID:      "backup-1",
	})

	_, err := ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{})
	if err == nil {
		t.Fatal("expected unsupported format version error")
	}
}

func TestBackupPackageValidationRequiresDatabaseSnapshot(t *testing.T) {
	manifestBytes, err := json.Marshal(BackupManifest{
		FormatVersion: BackupFormatVersion,
		BackupID:      "backup-1",
	})
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	checksumBytes, err := json.Marshal(BackupChecksums{})
	if err != nil {
		t.Fatalf("marshal checksums: %v", err)
	}
	archive := createZipWithEntries(t, map[string][]byte{
		"manifest.json":  manifestBytes,
		"checksums.json": checksumBytes,
	})

	_, err = ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{})
	if err == nil {
		t.Fatal("expected missing database snapshot error")
	}
}

func TestBackupPackageValidationRejectsUnsafeChecksumPath(t *testing.T) {
	manifestBytes, err := json.Marshal(BackupManifest{
		FormatVersion: BackupFormatVersion,
		BackupID:      "backup-1",
	})
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	checksumBytes, err := json.Marshal(BackupChecksums{
		Files: []ChecksumFile{{Path: "/absolute/path", SHA256: strings.Repeat("0", 64)}},
	})
	if err != nil {
		t.Fatalf("marshal checksums: %v", err)
	}
	archive := createZipWithEntries(t, map[string][]byte{
		"manifest.json":                  manifestBytes,
		"checksums.json":                 checksumBytes,
		"database/workstation-cfn.db":    []byte("db"),
		"database/extra-for-coverage":    []byte("ignored"),
		"config/app-for-coverage.json":   []byte("{}"),
		"templates/template-for-test.md": []byte("template"),
	})

	_, err = ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{})
	if err == nil {
		t.Fatal("expected unsafe checksum path error")
	}
}

func TestBackupPackageValidationRejectsCaseInsensitivePathCollision(t *testing.T) {
	archive := createValidBackupZipWithPayload(t, map[string][]byte{
		"database/workstation-cfn.db": []byte("db"),
		"DATABASE/workstation-cfn.db": []byte("case collision"),
	})

	report, err := ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{})
	if err == nil {
		t.Fatal("expected case-insensitive path collision error")
	}
	if report.Valid {
		t.Fatalf("expected invalid report, got %#v", report)
	}
	if !strings.Contains(strings.ToLower(report.FailureReason), "collision") {
		t.Fatalf("expected collision failure reason, got %q", report.FailureReason)
	}
}

func TestBackupPackageBuildRejectsCaseInsensitivePackagePathCollision(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	output := filepath.Join(root, "out")
	mustMkdir(t, source)
	mustMkdir(t, output)

	dbPath := writeFile(t, source, "snapshot.db", []byte("sqlite snapshot"))
	configPath := writeFile(t, source, filepath.Join("config", "app.json"), []byte("{}"))
	configUpperPath := writeFile(t, source, filepath.Join("config", "app-upper.json"), []byte("{}"))

	_, err := (BackupPackageBuilder{}).Build(context.Background(), BuildBackupPackageRequest{
		Manifest: BackupManifest{
			FormatVersion: BackupFormatVersion,
			BackupID:      "backup-1",
		},
		DatabaseSnapshotPath: dbPath,
		OutputDir:            output,
		OutputFileName:       "backup.wsbak",
		Files: []BackupPackageFile{
			{SourcePath: configPath, PackagePath: "config/app.json"},
			{SourcePath: configUpperPath, PackagePath: "CONFIG/app.json"},
		},
	})
	if err == nil {
		t.Fatal("expected case-insensitive package path collision error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "collision") {
		t.Fatalf("expected collision error, got %v", err)
	}
}

func TestBackupPackageValidationEnforcesFileCountLimit(t *testing.T) {
	archive := buildMinimalPackage(t, BackupManifest{
		FormatVersion: BackupFormatVersion,
		BackupID:      "backup-1",
	})

	_, err := ValidateBackupPackage(context.Background(), archive, t.TempDir(), BackupPackageLimits{
		MaxFiles: 1,
	})
	if err == nil {
		t.Fatal("expected file count limit error")
	}
}

func TestBackupPackageValidationRejectsExistingExtractDir(t *testing.T) {
	archive := createValidBackupZipWithPayload(t, map[string][]byte{
		"database/workstation-cfn.db": []byte("db"),
	})
	extractDir := filepath.Join(t.TempDir(), "extract")
	mustMkdir(t, extractDir)
	sentinelPath := writeFile(t, extractDir, "sentinel.txt", []byte("keep me"))

	report, err := ValidateBackupPackage(context.Background(), archive, extractDir, BackupPackageLimits{})
	if err == nil {
		t.Fatal("expected existing extract dir error")
	}
	if report.Valid {
		t.Fatalf("expected invalid report, got %#v", report)
	}
	failure := strings.ToLower(report.FailureReason)
	if !strings.Contains(failure, "extract") || !strings.Contains(failure, "exist") {
		t.Fatalf("expected existing extract dir failure reason, got %q", report.FailureReason)
	}
	data, readErr := os.ReadFile(sentinelPath)
	if readErr != nil {
		t.Fatalf("expected sentinel to remain readable: %v", readErr)
	}
	if string(data) != "keep me" {
		t.Fatalf("expected sentinel contents to remain unchanged, got %q", string(data))
	}
}

func TestBackupPackageValidationRejectsDangerousExtractDir(t *testing.T) {
	if _, _, err := validateBackupExtractTarget("."); err == nil {
		t.Fatal("expected current directory extract target to be rejected")
	}
}

func TestBackupPackageValidationCleansStagingOnExtractFailure(t *testing.T) {
	archive := createZipWithEntries(t, map[string][]byte{
		"a-good.txt":            []byte("good"),
		"b-conflict":            []byte("file"),
		"b-conflict/child.txt":  []byte("child"),
		"c-another-good.txt":    []byte("another"),
		"d-final-good-file.txt": []byte("final"),
	})
	reader, entries := openZipEntriesForTest(t, archive)
	defer reader.Close()

	extractDir := filepath.Join(t.TempDir(), "extract")
	err := extractBackupZip(context.Background(), entries, extractDir, BackupPackageLimits{})
	if err == nil {
		t.Fatal("expected extract failure")
	}
	if pathExists(filepath.Join(extractDir, "a-good.txt")) ||
		pathExists(filepath.Join(extractDir, "b-conflict")) ||
		pathExists(filepath.Join(extractDir, "c-another-good.txt")) ||
		pathExists(filepath.Join(extractDir, "d-final-good-file.txt")) {
		t.Fatalf("expected failed extract to leave no files in %s", extractDir)
	}
	if entries, readErr := os.ReadDir(extractDir); readErr == nil && len(entries) > 0 {
		t.Fatalf("expected empty extract dir after failure, got %d entries", len(entries))
	}
}

func TestSnapshotSQLiteRejectsEmptyTargetPath(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := SnapshotSQLite(context.Background(), db, " "); err == nil {
		t.Fatal("expected empty target path error")
	}
}

func TestSnapshotSQLiteRejectsNilDatabase(t *testing.T) {
	if err := SnapshotSQLite(context.Background(), nil, filepath.Join(t.TempDir(), "snapshot.db")); err == nil {
		t.Fatal("expected nil sqlite database error")
	}
}

func TestSnapshotSQLiteSupportsQuotedTargetPath(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	if _, err := db.ExecContext(context.Background(), "CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT)"); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), "INSERT INTO items (name) VALUES ('alpha')"); err != nil {
		t.Fatalf("insert row: %v", err)
	}

	targetPath := filepath.Join(t.TempDir(), "snap'shot.db")
	if err := SnapshotSQLite(context.Background(), db, targetPath); err != nil {
		t.Fatalf("snapshot sqlite: %v", err)
	}

	snapshot, err := sql.Open("sqlite", targetPath)
	if err != nil {
		t.Fatalf("open snapshot: %v", err)
	}
	defer snapshot.Close()
	var count int
	if err := snapshot.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM items").Scan(&count); err != nil {
		t.Fatalf("query snapshot: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected snapshot row count 1, got %d", count)
	}
}

func TestSnapshotSQLiteLiteralFallbackIsConservative(t *testing.T) {
	fallbackErrors := []error{
		errors.New(`SQL logic error: near "?": syntax error`),
		errors.New("unsupported parameter in VACUUM INTO"),
		errors.New("syntax error around VACUUM INTO"),
	}
	for _, err := range fallbackErrors {
		if !shouldFallbackSnapshotSQLiteLiteral(err) {
			t.Fatalf("expected fallback for %q", err)
		}
	}

	realErrors := []error{
		errors.New("permission denied"),
		errors.New("unable to open database file"),
		errors.New("disk I/O error"),
		context.Canceled,
		nil,
	}
	for _, err := range realErrors {
		if shouldFallbackSnapshotSQLiteLiteral(err) {
			t.Fatalf("did not expect fallback for %v", err)
		}
	}
}

func buildMinimalPackage(t *testing.T, manifest BackupManifest) string {
	t.Helper()
	root := t.TempDir()
	source := filepath.Join(root, "source")
	output := filepath.Join(root, "out")
	mustMkdir(t, source)
	mustMkdir(t, output)

	dbPath := writeFile(t, source, "snapshot.db", []byte("sqlite snapshot"))
	result, err := (BackupPackageBuilder{}).Build(context.Background(), BuildBackupPackageRequest{
		Manifest:             manifest,
		DatabaseSnapshotPath: dbPath,
		OutputDir:            output,
		OutputFileName:       "backup.wsbak",
	})
	if err != nil {
		t.Fatalf("build minimal package: %v", err)
	}
	return result.PackagePath
}

func createZipWithEntry(t *testing.T, name string, data []byte) string {
	t.Helper()
	return createZipWithEntries(t, map[string][]byte{name: data})
}

func createValidBackupZipWithPayload(t *testing.T, payload map[string][]byte) string {
	t.Helper()
	entries := make(map[string][]byte, len(payload)+2)
	for name, data := range payload {
		entries[name] = data
	}
	manifestBytes, err := json.Marshal(BackupManifest{
		FormatVersion: BackupFormatVersion,
		BackupID:      "backup-1",
	})
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	checksumsBytes, err := json.Marshal(checksumsForZipPayload(payload))
	if err != nil {
		t.Fatalf("marshal checksums: %v", err)
	}
	entries["manifest.json"] = manifestBytes
	entries["checksums.json"] = checksumsBytes
	return createZipWithEntries(t, entries)
}

func checksumsForZipPayload(payload map[string][]byte) BackupChecksums {
	checksums := BackupChecksums{Files: make([]ChecksumFile, 0, len(payload))}
	for name, data := range payload {
		sum := sha256.Sum256(data)
		checksums.Files = append(checksums.Files, ChecksumFile{
			Path:      name,
			SHA256:    hex.EncodeToString(sum[:]),
			SizeBytes: int64(len(data)),
		})
	}
	return checksums
}

func createZipWithEntries(t *testing.T, entries map[string][]byte) string {
	t.Helper()
	archive := filepath.Join(t.TempDir(), "backup.wsbak")
	file, err := os.Create(archive)
	if err != nil {
		t.Fatalf("create archive: %v", err)
	}
	defer file.Close()

	zipWriter := zip.NewWriter(file)
	defer zipWriter.Close()
	for name, data := range entries {
		entry, err := zipWriter.Create(name)
		if err != nil {
			t.Fatalf("create zip entry: %v", err)
		}
		if _, err := entry.Write(data); err != nil {
			t.Fatalf("write zip entry: %v", err)
		}
	}
	return archive
}

func openZipEntriesForTest(t *testing.T, archive string) (*zip.ReadCloser, map[string]*zip.File) {
	t.Helper()
	reader, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	entries := make(map[string]*zip.File, len(reader.File))
	for _, file := range reader.File {
		entries[file.Name] = file
	}
	return reader, entries
}

func mutateZipEntry(t *testing.T, archive string, entryName string, data []byte) {
	t.Helper()
	reader, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}

	mutated := archive + ".tmp"
	file, err := os.Create(mutated)
	if err != nil {
		t.Fatalf("create mutated archive: %v", err)
	}
	zipWriter := zip.NewWriter(file)
	for _, oldFile := range reader.File {
		entry, err := zipWriter.Create(oldFile.Name)
		if err != nil {
			t.Fatalf("create mutated entry: %v", err)
		}
		if oldFile.Name == entryName {
			if _, err := entry.Write(data); err != nil {
				t.Fatalf("write mutated entry: %v", err)
			}
			continue
		}
		oldEntry, err := oldFile.Open()
		if err != nil {
			t.Fatalf("open existing entry: %v", err)
		}
		if _, err := io.Copy(entry, oldEntry); err != nil {
			oldEntry.Close()
			t.Fatalf("copy existing entry: %v", err)
		}
		if err := oldEntry.Close(); err != nil {
			t.Fatalf("close existing entry: %v", err)
		}
	}
	if err := zipWriter.Close(); err != nil {
		t.Fatalf("close mutated zip writer: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close mutated archive: %v", err)
	}
	if err := reader.Close(); err != nil {
		t.Fatalf("close original archive: %v", err)
	}
	if err := os.Rename(mutated, archive); err != nil {
		t.Fatalf("replace archive: %v", err)
	}
}

func readZipEntries(t *testing.T, archive string) map[string][]byte {
	t.Helper()
	reader, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	defer reader.Close()

	entries := make(map[string][]byte, len(reader.File))
	for _, file := range reader.File {
		entry, err := file.Open()
		if err != nil {
			t.Fatalf("open zip entry %s: %v", file.Name, err)
		}
		data, err := io.ReadAll(entry)
		if closeErr := entry.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
		if err != nil {
			t.Fatalf("read zip entry %s: %v", file.Name, err)
		}
		entries[file.Name] = data
	}
	return entries
}

func writeFile(t *testing.T, root string, relativePath string, data []byte) string {
	t.Helper()
	path := filepath.Join(root, relativePath)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("create parent dir: %v", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	return path
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatalf("create dir %s: %v", path, err)
	}
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
