package platform

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	backupPackageExtension    = ".wsbak"
	backupManifestPath        = "manifest.json"
	backupChecksumsPath       = "checksums.json"
	backupDatabasePackagePath = "database/workstation-cfn.db"
)

type BackupPackageBuilder struct {
	WorkDir string
	Limits  BackupPackageLimits
}

type BackupPackageLimits struct {
	MaxUploadBytes       int64
	MaxFiles             int
	MaxUncompressedBytes int64
	MaxFileBytes         int64
}

type BuildBackupPackageRequest struct {
	Manifest             BackupManifest
	DatabaseSnapshotPath string
	OutputDir            string
	OutputFileName       string
	Files                []BackupPackageFile
}

type BackupPackageFile struct {
	SourcePath  string
	PackagePath string
}

type BuildBackupPackageResult struct {
	PackagePath string
	SizeBytes   int64
	Manifest    BackupManifest
	Checksums   BackupChecksums
}

type backupPackageSource struct {
	sourcePath  string
	packagePath string
	info        fs.FileInfo
}

func (b BackupPackageBuilder) Build(ctx context.Context, req BuildBackupPackageRequest) (BuildBackupPackageResult, error) {
	outputDir := strings.TrimSpace(req.OutputDir)
	if outputDir == "" {
		outputDir = strings.TrimSpace(b.WorkDir)
	}
	if outputDir == "" {
		return BuildBackupPackageResult{}, errors.New("backup output dir is required")
	}
	if strings.TrimSpace(req.OutputFileName) == "" {
		return BuildBackupPackageResult{}, errors.New("backup output file name is required")
	}
	if filepath.Base(req.OutputFileName) != req.OutputFileName || filepath.VolumeName(req.OutputFileName) != "" {
		return BuildBackupPackageResult{}, fmt.Errorf("backup output file name must not include a path: %s", req.OutputFileName)
	}
	if !strings.EqualFold(filepath.Ext(req.OutputFileName), backupPackageExtension) {
		return BuildBackupPackageResult{}, fmt.Errorf("backup package must use %s extension", backupPackageExtension)
	}
	if strings.TrimSpace(req.DatabaseSnapshotPath) == "" {
		return BuildBackupPackageResult{}, errors.New("database snapshot path is required")
	}

	sources, err := collectBackupPackageSources(req.DatabaseSnapshotPath, req.Files)
	if err != nil {
		return BuildBackupPackageResult{}, err
	}
	if b.Limits.MaxFiles > 0 && len(sources)+2 > b.Limits.MaxFiles {
		return BuildBackupPackageResult{}, fmt.Errorf("backup package file count %d exceeds limit %d", len(sources)+2, b.Limits.MaxFiles)
	}
	if err := enforceBackupPackageSourceSizeLimits(sources, b.Limits); err != nil {
		return BuildBackupPackageResult{}, err
	}
	if err := os.MkdirAll(outputDir, 0o700); err != nil {
		return BuildBackupPackageResult{}, fmt.Errorf("create backup output dir: %w", err)
	}

	packagePath := filepath.Join(outputDir, req.OutputFileName)
	file, err := os.Create(packagePath)
	if err != nil {
		return BuildBackupPackageResult{}, fmt.Errorf("create backup package: %w", err)
	}
	closeFile := true
	defer func() {
		if closeFile {
			_ = file.Close()
		}
	}()

	zipWriter := zip.NewWriter(file)
	checksums := BackupChecksums{Files: make([]ChecksumFile, 0, len(sources))}
	if err := writeJSONZipEntry(zipWriter, backupManifestPath, req.Manifest); err != nil {
		_ = zipWriter.Close()
		return BuildBackupPackageResult{}, err
	}
	for _, source := range sources {
		if err := ctx.Err(); err != nil {
			_ = zipWriter.Close()
			return BuildBackupPackageResult{}, err
		}
		checksum, err := writeFileZipEntry(zipWriter, source)
		if err != nil {
			_ = zipWriter.Close()
			return BuildBackupPackageResult{}, err
		}
		checksums.Files = append(checksums.Files, checksum)
	}
	if err := writeJSONZipEntry(zipWriter, backupChecksumsPath, checksums); err != nil {
		_ = zipWriter.Close()
		return BuildBackupPackageResult{}, err
	}
	if err := zipWriter.Close(); err != nil {
		return BuildBackupPackageResult{}, fmt.Errorf("close backup zip writer: %w", err)
	}
	if err := file.Close(); err != nil {
		return BuildBackupPackageResult{}, fmt.Errorf("close backup package: %w", err)
	}
	closeFile = false

	info, err := os.Stat(packagePath)
	if err != nil {
		return BuildBackupPackageResult{}, fmt.Errorf("stat backup package: %w", err)
	}
	if b.Limits.MaxUploadBytes > 0 && info.Size() > b.Limits.MaxUploadBytes {
		_ = os.Remove(packagePath)
		return BuildBackupPackageResult{}, fmt.Errorf("backup package size %d exceeds limit %d", info.Size(), b.Limits.MaxUploadBytes)
	}
	return BuildBackupPackageResult{
		PackagePath: packagePath,
		SizeBytes:   info.Size(),
		Manifest:    req.Manifest,
		Checksums:   checksums,
	}, nil
}

func ValidateBackupPackage(ctx context.Context, packagePath string, extractDir string, limits BackupPackageLimits) (BackupPackageValidationReport, error) {
	report := newBackupPackageValidationReport()
	if !strings.EqualFold(filepath.Ext(packagePath), backupPackageExtension) {
		return failBackupPackageValidation(&report, "extension", fmt.Sprintf("backup package must use %s extension", backupPackageExtension))
	}
	addBackupValidationCheck(&report, "extension", BackupValidationCheckPassed, "")

	info, err := os.Stat(packagePath)
	if err != nil {
		return failBackupPackageValidation(&report, "read_package", fmt.Sprintf("read backup package: %v", err))
	}
	if limits.MaxUploadBytes > 0 && info.Size() > limits.MaxUploadBytes {
		return failBackupPackageValidation(&report, "size_limit", fmt.Sprintf("backup package size %d exceeds limit %d", info.Size(), limits.MaxUploadBytes))
	}
	addBackupValidationCheck(&report, "size_limit", BackupValidationCheckPassed, "")

	reader, err := zip.OpenReader(packagePath)
	if err != nil {
		return failBackupPackageValidation(&report, "open_zip", fmt.Sprintf("open backup package zip: %v", err))
	}
	defer reader.Close()
	if limits.MaxFiles > 0 && len(reader.File) > limits.MaxFiles {
		return failBackupPackageValidation(&report, "file_count_limit", fmt.Sprintf("backup package file count %d exceeds limit %d", len(reader.File), limits.MaxFiles))
	}
	addBackupValidationCheck(&report, "file_count_limit", BackupValidationCheckPassed, "")

	entries := make(map[string]*zip.File, len(reader.File))
	foldedEntries := make(map[string]string, len(reader.File))
	var totalUncompressedBytes uint64
	for _, entry := range reader.File {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		cleanName, err := cleanBackupPackagePath(entry.Name)
		if err != nil {
			return failBackupPackageValidation(&report, "safe_paths", fmt.Sprintf("unsafe zip entry %q: %v", entry.Name, err))
		}
		if err := rejectReservedBackupPackagePathVariant(cleanName); err != nil {
			return failBackupPackageValidation(&report, "safe_paths", err.Error())
		}
		foldedName := backupPackagePathKey(cleanName)
		if previous, exists := foldedEntries[foldedName]; exists {
			return failBackupPackageValidation(&report, "safe_paths", fmt.Sprintf("case-insensitive backup package path collision between %q and %q", previous, cleanName))
		}
		foldedEntries[foldedName] = cleanName
		if _, exists := entries[cleanName]; exists {
			return failBackupPackageValidation(&report, "safe_paths", fmt.Sprintf("duplicate zip entry %q", cleanName))
		}
		if err := enforceBackupZipEntryHeaderLimits(cleanName, entry, limits, &totalUncompressedBytes); err != nil {
			return failBackupPackageValidation(&report, "uncompressed_size_limit", err.Error())
		}
		entries[cleanName] = entry
	}
	addBackupValidationCheck(&report, "safe_paths", BackupValidationCheckPassed, "")
	addBackupValidationCheck(&report, "uncompressed_size_limit", BackupValidationCheckPassed, "")

	manifestFile, ok := entries[backupManifestPath]
	if !ok {
		return failBackupPackageValidation(&report, "manifest", "backup package is missing manifest.json")
	}
	var manifest BackupManifest
	if err := readJSONZipEntry(manifestFile, &manifest, limits); err != nil {
		return failBackupPackageValidation(&report, "manifest", fmt.Sprintf("read manifest.json: %v", err))
	}
	report.Manifest = &manifest
	report.FormatVersion = manifest.FormatVersion
	report.BackupID = manifest.BackupID
	if manifest.FormatVersion != BackupFormatVersion {
		return failBackupPackageValidation(&report, "format_version", fmt.Sprintf("unsupported backup format_version %q", manifest.FormatVersion))
	}
	addBackupValidationCheck(&report, "manifest", BackupValidationCheckPassed, "")
	addBackupValidationCheck(&report, "format_version", BackupValidationCheckPassed, "")

	if _, ok := entries[backupDatabasePackagePath]; !ok {
		return failBackupPackageValidation(&report, "database", "backup package is missing database/workstation-cfn.db")
	}
	addBackupValidationCheck(&report, "database", BackupValidationCheckPassed, "")

	checksumsFile, ok := entries[backupChecksumsPath]
	if !ok {
		return failBackupPackageValidation(&report, "checksums", "backup package is missing checksums.json")
	}
	var checksums BackupChecksums
	if err := readJSONZipEntry(checksumsFile, &checksums, limits); err != nil {
		return failBackupPackageValidation(&report, "checksums", fmt.Sprintf("read checksums.json: %v", err))
	}
	if err := validateBackupChecksums(ctx, entries, checksums, limits); err != nil {
		return failBackupPackageValidation(&report, "checksums", err.Error())
	}
	addBackupValidationCheck(&report, "checksums", BackupValidationCheckPassed, "")

	if err := extractBackupZip(ctx, entries, extractDir, limits); err != nil {
		return failBackupPackageValidation(&report, "extract", err.Error())
	}
	addBackupValidationCheck(&report, "extract", BackupValidationCheckPassed, "")

	report.Valid = true
	report.Status = BackupPackageValidationStatusValid
	return report, nil
}

func SnapshotSQLite(ctx context.Context, sqlDB *sql.DB, targetPath string) error {
	targetPath = strings.TrimSpace(targetPath)
	if targetPath == "" {
		return errors.New("target path is required")
	}
	if strings.ContainsRune(targetPath, '\x00') {
		return errors.New("target path contains NUL byte")
	}
	if sqlDB == nil {
		return errors.New("sqlite database is required")
	}
	if _, err := sqlDB.ExecContext(ctx, "VACUUM INTO ?", targetPath); err == nil {
		return nil
	} else if !shouldFallbackSnapshotSQLiteLiteral(err) {
		return err
	}
	_, err := sqlDB.ExecContext(ctx, "VACUUM INTO "+sqliteStringLiteral(targetPath))
	return err
}

func collectBackupPackageSources(databaseSnapshotPath string, files []BackupPackageFile) ([]backupPackageSource, error) {
	sources := make([]backupPackageSource, 0, len(files)+1)
	dbSource, err := backupPackageFileSource(databaseSnapshotPath, backupDatabasePackagePath, true)
	if err != nil {
		return nil, fmt.Errorf("database snapshot: %w", err)
	}
	sources = append(sources, dbSource)
	seen := map[string]string{backupPackagePathKey(backupDatabasePackagePath): backupDatabasePackagePath}

	for _, item := range files {
		if strings.TrimSpace(item.SourcePath) == "" {
			return nil, errors.New("backup package source path is required")
		}
		info, err := os.Stat(item.SourcePath)
		if err != nil {
			return nil, fmt.Errorf("stat backup package source %s: %w", item.SourcePath, err)
		}
		if info.IsDir() {
			dirSources, err := collectBackupPackageDirSources(item.SourcePath, item.PackagePath)
			if err != nil {
				return nil, err
			}
			for _, source := range dirSources {
				if err := rememberBackupPackagePath(seen, source.packagePath); err != nil {
					return nil, err
				}
				sources = append(sources, source)
			}
			continue
		}
		source, err := backupPackageFileSource(item.SourcePath, item.PackagePath, false)
		if err != nil {
			return nil, err
		}
		if err := rememberBackupPackagePath(seen, source.packagePath); err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}

	sort.Slice(sources, func(i, j int) bool {
		return sources[i].packagePath < sources[j].packagePath
	})
	return sources, nil
}

func collectBackupPackageDirSources(sourceDir string, packageDir string) ([]backupPackageSource, error) {
	cleanPackageDir, err := cleanBackupPackagePath(packageDir)
	if err != nil {
		return nil, fmt.Errorf("invalid backup package directory %q: %w", packageDir, err)
	}
	sources := []backupPackageSource{}
	err = filepath.WalkDir(sourceDir, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		relPath, err := filepath.Rel(sourceDir, filePath)
		if err != nil {
			return err
		}
		packagePath := path.Join(cleanPackageDir, filepath.ToSlash(relPath))
		source, err := backupPackageFileSource(filePath, packagePath, false)
		if err != nil {
			return err
		}
		source.info = info
		sources = append(sources, source)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk backup package source dir %s: %w", sourceDir, err)
	}
	return sources, nil
}

func backupPackageFileSource(sourcePath string, packagePath string, allowReserved bool) (backupPackageSource, error) {
	cleanPackagePath, err := cleanBackupPackagePath(packagePath)
	if err != nil {
		return backupPackageSource{}, fmt.Errorf("invalid backup package path %q: %w", packagePath, err)
	}
	if !allowReserved {
		if canonical, reserved := canonicalReservedBackupPackagePath(cleanPackagePath); reserved {
			return backupPackageSource{}, fmt.Errorf("backup package path %q collides with reserved path %q", cleanPackagePath, canonical)
		}
	}
	if allowReserved {
		if err := rejectReservedBackupPackagePathVariant(cleanPackagePath); err != nil {
			return backupPackageSource{}, err
		}
	}
	if cleanPackagePath == backupManifestPath || cleanPackagePath == backupChecksumsPath {
		return backupPackageSource{}, fmt.Errorf("backup package path %q is reserved", cleanPackagePath)
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		return backupPackageSource{}, fmt.Errorf("stat backup package source %s: %w", sourcePath, err)
	}
	if info.IsDir() {
		return backupPackageSource{}, fmt.Errorf("backup package source %s is a directory", sourcePath)
	}
	return backupPackageSource{
		sourcePath:  sourcePath,
		packagePath: cleanPackagePath,
		info:        info,
	}, nil
}

func rememberBackupPackagePath(seen map[string]string, packagePath string) error {
	key := backupPackagePathKey(packagePath)
	if previous, exists := seen[key]; exists {
		return fmt.Errorf("case-insensitive backup package path collision between %q and %q", previous, packagePath)
	}
	seen[key] = packagePath
	return nil
}

func writeJSONZipEntry(zipWriter *zip.Writer, name string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal %s: %w", name, err)
	}
	raw = append(raw, '\n')
	entry, err := zipWriter.Create(name)
	if err != nil {
		return fmt.Errorf("create zip entry %s: %w", name, err)
	}
	if _, err := entry.Write(raw); err != nil {
		return fmt.Errorf("write zip entry %s: %w", name, err)
	}
	return nil
}

func writeFileZipEntry(zipWriter *zip.Writer, source backupPackageSource) (ChecksumFile, error) {
	input, err := os.Open(source.sourcePath)
	if err != nil {
		return ChecksumFile{}, fmt.Errorf("open backup package source %s: %w", source.sourcePath, err)
	}
	defer input.Close()

	entry, err := zipWriter.Create(source.packagePath)
	if err != nil {
		return ChecksumFile{}, fmt.Errorf("create zip entry %s: %w", source.packagePath, err)
	}
	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(entry, hasher), input)
	if err != nil {
		return ChecksumFile{}, fmt.Errorf("write zip entry %s: %w", source.packagePath, err)
	}
	if written != source.info.Size() {
		return ChecksumFile{}, fmt.Errorf("read backup package source %s: copied %d bytes, expected %d", source.sourcePath, written, source.info.Size())
	}
	return ChecksumFile{
		Path:      source.packagePath,
		SHA256:    hex.EncodeToString(hasher.Sum(nil)),
		SizeBytes: written,
	}, nil
}

func enforceBackupPackageSourceSizeLimits(sources []backupPackageSource, limits BackupPackageLimits) error {
	var totalBytes int64
	for _, source := range sources {
		sizeBytes := source.info.Size()
		if limits.MaxFileBytes > 0 && sizeBytes > limits.MaxFileBytes {
			return fmt.Errorf("backup package file %s uncompressed file size %d exceeds limit %d", source.packagePath, sizeBytes, limits.MaxFileBytes)
		}
		totalBytes += sizeBytes
		if limits.MaxUncompressedBytes > 0 && totalBytes > limits.MaxUncompressedBytes {
			return fmt.Errorf("backup package total uncompressed size %d exceeds limit %d", totalBytes, limits.MaxUncompressedBytes)
		}
	}
	return nil
}

func enforceBackupZipEntryHeaderLimits(packagePath string, entry *zip.File, limits BackupPackageLimits, totalUncompressedBytes *uint64) error {
	if entry.FileInfo().IsDir() {
		return nil
	}
	uncompressedBytes := entry.UncompressedSize64
	if limits.MaxFileBytes > 0 && uncompressedBytes > uint64(limits.MaxFileBytes) {
		return fmt.Errorf("backup package file %s uncompressed file size %d exceeds limit %d", packagePath, uncompressedBytes, limits.MaxFileBytes)
	}
	if totalUncompressedBytes != nil {
		if ^uint64(0)-*totalUncompressedBytes < uncompressedBytes {
			return fmt.Errorf("backup package total uncompressed size exceeds uint64 range")
		}
		*totalUncompressedBytes += uncompressedBytes
		if limits.MaxUncompressedBytes > 0 && *totalUncompressedBytes > uint64(limits.MaxUncompressedBytes) {
			return fmt.Errorf("backup package total uncompressed size %d exceeds limit %d", *totalUncompressedBytes, limits.MaxUncompressedBytes)
		}
	}
	return nil
}

func copyZipEntryWithLimits(dst io.Writer, src io.Reader, packagePath string, limits BackupPackageLimits, totalReadBytes *int64) (int64, error) {
	buffer := make([]byte, 32*1024)
	var fileBytes int64
	for {
		n, readErr := src.Read(buffer)
		if n > 0 {
			nextFileBytes := fileBytes + int64(n)
			if limits.MaxFileBytes > 0 && nextFileBytes > limits.MaxFileBytes {
				return fileBytes, fmt.Errorf("backup package file %s uncompressed file size exceeds limit %d", packagePath, limits.MaxFileBytes)
			}
			var nextTotalBytes int64
			if totalReadBytes != nil {
				nextTotalBytes = *totalReadBytes + int64(n)
				if limits.MaxUncompressedBytes > 0 && nextTotalBytes > limits.MaxUncompressedBytes {
					return fileBytes, fmt.Errorf("backup package total uncompressed size exceeds limit %d", limits.MaxUncompressedBytes)
				}
			}
			written, writeErr := dst.Write(buffer[:n])
			if writeErr != nil {
				return fileBytes, fmt.Errorf("write zip entry %s: %w", packagePath, writeErr)
			}
			if written != n {
				return fileBytes, fmt.Errorf("write zip entry %s: %w", packagePath, io.ErrShortWrite)
			}
			fileBytes = nextFileBytes
			if totalReadBytes != nil {
				*totalReadBytes = nextTotalBytes
			}
		}
		if readErr == io.EOF {
			return fileBytes, nil
		}
		if readErr != nil {
			return fileBytes, fmt.Errorf("read zip entry %s: %w", packagePath, readErr)
		}
	}
}

func validateBackupChecksums(ctx context.Context, entries map[string]*zip.File, checksums BackupChecksums, limits BackupPackageLimits) error {
	expected := make(map[string]ChecksumFile, len(checksums.Files))
	for _, checksum := range checksums.Files {
		cleanPath, err := cleanBackupPackagePath(checksum.Path)
		if err != nil {
			return fmt.Errorf("unsafe checksum path %q: %w", checksum.Path, err)
		}
		if cleanPath != checksum.Path {
			return fmt.Errorf("checksum path %q must be normalized", checksum.Path)
		}
		if _, exists := expected[cleanPath]; exists {
			return fmt.Errorf("duplicate checksum path %q", cleanPath)
		}
		expected[cleanPath] = checksum
	}
	for packagePath, entry := range entries {
		if entry.FileInfo().IsDir() || packagePath == backupManifestPath || packagePath == backupChecksumsPath {
			continue
		}
		if _, ok := expected[packagePath]; !ok {
			return fmt.Errorf("missing checksum for %s", packagePath)
		}
	}
	var totalReadBytes int64
	for packagePath, checksum := range expected {
		if err := ctx.Err(); err != nil {
			return err
		}
		entry, ok := entries[packagePath]
		if !ok {
			return fmt.Errorf("checksum references missing file %s", packagePath)
		}
		actual, sizeBytes, err := checksumZipEntry(entry, limits, &totalReadBytes)
		if err != nil {
			return err
		}
		if sizeBytes != checksum.SizeBytes {
			return fmt.Errorf("checksum size mismatch for %s: got %d, expected %d", packagePath, sizeBytes, checksum.SizeBytes)
		}
		if !strings.EqualFold(actual, checksum.SHA256) {
			return fmt.Errorf("checksum mismatch for %s", packagePath)
		}
	}
	return nil
}

func checksumZipEntry(entry *zip.File, limits BackupPackageLimits, totalReadBytes *int64) (string, int64, error) {
	reader, err := entry.Open()
	if err != nil {
		return "", 0, fmt.Errorf("open zip entry %s: %w", entry.Name, err)
	}
	defer reader.Close()

	hasher := sha256.New()
	sizeBytes, err := copyZipEntryWithLimits(hasher, reader, entry.Name, limits, totalReadBytes)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(hasher.Sum(nil)), sizeBytes, nil
}

func extractBackupZip(ctx context.Context, entries map[string]*zip.File, extractDir string, limits BackupPackageLimits) error {
	targetAbs, parentDir, err := validateBackupExtractTarget(extractDir)
	if err != nil {
		return err
	}
	stagingDir, err := os.MkdirTemp(parentDir, "."+filepath.Base(targetAbs)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create backup package extract staging dir: %w", err)
	}
	cleanupStaging := true
	defer func() {
		if cleanupStaging {
			_ = os.RemoveAll(stagingDir)
		}
	}()

	var totalExtractedBytes int64
	for packagePath, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		targetPath, err := safeBackupExtractPath(stagingDir, packagePath)
		if err != nil {
			return err
		}
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0o700); err != nil {
				return fmt.Errorf("create extracted dir %s: %w", packagePath, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o700); err != nil {
			return fmt.Errorf("create extracted parent for %s: %w", packagePath, err)
		}
		input, err := entry.Open()
		if err != nil {
			return fmt.Errorf("open zip entry %s: %w", packagePath, err)
		}
		output, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			_ = input.Close()
			return fmt.Errorf("create extracted file %s: %w", packagePath, err)
		}
		_, copyErr := copyZipEntryWithLimits(output, input, packagePath, limits, &totalExtractedBytes)
		closeInputErr := input.Close()
		closeOutputErr := output.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeInputErr != nil {
			return fmt.Errorf("close zip entry %s: %w", packagePath, closeInputErr)
		}
		if closeOutputErr != nil {
			return fmt.Errorf("close extracted file %s: %w", packagePath, closeOutputErr)
		}
	}
	if _, err := os.Lstat(targetAbs); err == nil {
		return fmt.Errorf("backup package extract target already exists: %s", targetAbs)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check backup package extract target: %w", err)
	}
	if err := os.Rename(stagingDir, targetAbs); err != nil {
		return fmt.Errorf("replace backup package extract dir: publish staging: %w", err)
	}
	cleanupStaging = false
	return nil
}

func readJSONZipEntry(entry *zip.File, value any, limits BackupPackageLimits) error {
	reader, err := entry.Open()
	if err != nil {
		return err
	}
	defer reader.Close()
	var buffer bytes.Buffer
	var totalReadBytes int64
	if _, err := copyZipEntryWithLimits(&buffer, reader, entry.Name, limits, &totalReadBytes); err != nil {
		return err
	}
	decoder := json.NewDecoder(&buffer)
	if err := decoder.Decode(value); err != nil {
		return err
	}
	return nil
}

func cleanBackupPackagePath(packagePath string) (string, error) {
	if strings.TrimSpace(packagePath) == "" {
		return "", errors.New("path is required")
	}
	if strings.ContainsRune(packagePath, '\x00') {
		return "", errors.New("path contains NUL byte")
	}
	if strings.Contains(packagePath, `\`) {
		return "", errors.New("path must use forward slashes")
	}
	if path.IsAbs(packagePath) || filepath.IsAbs(packagePath) || filepath.VolumeName(filepath.FromSlash(packagePath)) != "" {
		return "", errors.New("absolute paths are not allowed")
	}
	cleanPath := path.Clean(packagePath)
	if cleanPath == "." || cleanPath == ".." || strings.HasPrefix(cleanPath, "../") {
		return "", errors.New("path escapes backup package root")
	}
	return cleanPath, nil
}

func safeBackupExtractPath(extractDir string, packagePath string) (string, error) {
	cleanPackagePath, err := cleanBackupPackagePath(packagePath)
	if err != nil {
		return "", err
	}
	baseAbs, err := filepath.Abs(extractDir)
	if err != nil {
		return "", fmt.Errorf("resolve extract dir: %w", err)
	}
	targetAbs, err := filepath.Abs(filepath.Join(baseAbs, filepath.FromSlash(cleanPackagePath)))
	if err != nil {
		return "", fmt.Errorf("resolve extracted path: %w", err)
	}
	rel, err := filepath.Rel(baseAbs, targetAbs)
	if err != nil {
		return "", fmt.Errorf("check extracted path: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("zip entry %s escapes extract dir", packagePath)
	}
	return targetAbs, nil
}

func validateBackupExtractTarget(extractDir string) (string, string, error) {
	if strings.TrimSpace(extractDir) == "" {
		return "", "", errors.New("backup package extract dir is required")
	}
	if filepath.Clean(extractDir) == "." {
		return "", "", errors.New("backup package extract dir must not be the current directory")
	}
	targetAbs, err := filepath.Abs(extractDir)
	if err != nil {
		return "", "", fmt.Errorf("resolve backup package extract dir: %w", err)
	}
	targetAbs = filepath.Clean(targetAbs)
	if filepath.Dir(targetAbs) == targetAbs {
		return "", "", fmt.Errorf("backup package extract dir must not be a filesystem root: %s", targetAbs)
	}
	if _, err := os.Lstat(targetAbs); err == nil {
		return "", "", fmt.Errorf("backup package extract target already exists: %s", targetAbs)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", "", fmt.Errorf("check backup package extract target: %w", err)
	}
	parentDir := filepath.Dir(targetAbs)
	if err := os.MkdirAll(parentDir, 0o700); err != nil {
		return "", "", fmt.Errorf("create backup package extract parent dir: %w", err)
	}
	return targetAbs, parentDir, nil
}

func backupPackagePathKey(packagePath string) string {
	return strings.ToLower(packagePath)
}

func canonicalReservedBackupPackagePath(packagePath string) (string, bool) {
	switch backupPackagePathKey(packagePath) {
	case backupPackagePathKey(backupManifestPath):
		return backupManifestPath, true
	case backupPackagePathKey(backupChecksumsPath):
		return backupChecksumsPath, true
	case backupPackagePathKey(backupDatabasePackagePath):
		return backupDatabasePackagePath, true
	default:
		return "", false
	}
}

func rejectReservedBackupPackagePathVariant(packagePath string) error {
	canonical, reserved := canonicalReservedBackupPackagePath(packagePath)
	if reserved && packagePath != canonical {
		return fmt.Errorf("case-insensitive backup package path collision with reserved path %q: %q", canonical, packagePath)
	}
	return nil
}

func newBackupPackageValidationReport() BackupPackageValidationReport {
	return BackupPackageValidationReport{
		Valid:             false,
		Status:            BackupPackageValidationStatusInvalid,
		Errors:            []string{},
		Warnings:          []string{},
		Checks:            []BackupValidationCheck{},
		ValidatedAtMillis: time.Now().UnixMilli(),
	}
}

func failBackupPackageValidation(report *BackupPackageValidationReport, checkName string, message string) (BackupPackageValidationReport, error) {
	report.Valid = false
	report.Status = BackupPackageValidationStatusInvalid
	report.FailureReason = message
	report.Errors = append(report.Errors, message)
	addBackupValidationCheck(report, checkName, BackupValidationCheckFailed, message)
	return *report, errors.New(message)
}

func addBackupValidationCheck(report *BackupPackageValidationReport, name string, status BackupValidationCheckStatus, message string) {
	report.Checks = append(report.Checks, BackupValidationCheck{
		Name:    name,
		Status:  status,
		Message: message,
	})
}

func sqliteStringLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func shouldFallbackSnapshotSQLiteLiteral(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, `near "?"`) ||
		strings.Contains(message, "unsupported") ||
		strings.Contains(message, "not supported") ||
		strings.Contains(message, "syntax error")
}
