package nodes

import (
	"database/sql"
	"fmt"
	"strings"
)

type DiscoveryScanJobRecord struct {
	ID                      string
	Subnet                  string
	NodeType                string
	Status                  string
	CandidateCount          int64
	ScannedCount            int64
	FailedCount             int64
	ProgressPercent         float64
	ErrorMessage            string
	CancelRequestedAtMillis *int64
	CreatedAtMillis         int64
	FinishedAtMillis        *int64
}

type CreateDiscoveryScanJobRequest struct {
	ID        string
	Subnet    string
	NodeType  string
	CreatedBy string
	NowMillis int64
}

type FinishDiscoveryScanJobRequest struct {
	ID             string
	Status         string
	CandidateCount int64
	ErrorMessage   string
	NowMillis      int64
}

type scanJobSQLScanner interface {
	Scan(dest ...any) error
}

func CreateDiscoveryScanJob(sqlDB *sql.DB, req CreateDiscoveryScanJobRequest) (DiscoveryScanJobRecord, error) {
	if strings.TrimSpace(req.ID) == "" {
		return DiscoveryScanJobRecord{}, fmt.Errorf("scan job id is required")
	}
	if req.NowMillis <= 0 {
		return DiscoveryScanJobRecord{}, fmt.Errorf("now millis is required")
	}
	draft := NewDiscoveryScanJobDraft(req.ID, req.Subnet, req.NodeType, "")
	if _, err := sqlDB.Exec(`INSERT INTO discovery_scan_jobs (id, subnet, node_type, status, candidate_count, scanned_count, failed_count, progress_percent, created_by, created_at) VALUES (?, ?, ?, ?, 0, 0, 0, 0, ?, ?)`,
		draft.ID,
		draft.Subnet,
		draft.NodeType,
		draft.Status,
		req.CreatedBy,
		req.NowMillis,
	); err != nil {
		return DiscoveryScanJobRecord{}, err
	}
	return DiscoveryScanJobByID(sqlDB, draft.ID)
}

func FinishDiscoveryScanJob(sqlDB *sql.DB, req FinishDiscoveryScanJobRequest) (DiscoveryScanJobRecord, error) {
	if strings.TrimSpace(req.ID) == "" {
		return DiscoveryScanJobRecord{}, fmt.Errorf("scan job id is required")
	}
	if req.NowMillis <= 0 {
		return DiscoveryScanJobRecord{}, fmt.Errorf("now millis is required")
	}
	next := FinishDiscoveryScanJobState(req.Status, req.CandidateCount, req.ErrorMessage)
	if _, err := sqlDB.Exec(`UPDATE discovery_scan_jobs SET status = ?, candidate_count = ?, scanned_count = ?, failed_count = ?, progress_percent = 100, error_message = ?, finished_at = ? WHERE id = ?`,
		next.Status,
		next.CandidateCount,
		next.ScannedCount,
		next.FailedCount,
		sqlNullString(next.ErrorMessage),
		req.NowMillis,
		req.ID,
	); err != nil {
		return DiscoveryScanJobRecord{}, err
	}
	return DiscoveryScanJobByID(sqlDB, req.ID)
}

func CancelDiscoveryScanJob(sqlDB *sql.DB, jobID string, nowMillis int64) (DiscoveryScanJobRecord, error) {
	if strings.TrimSpace(jobID) == "" {
		return DiscoveryScanJobRecord{}, fmt.Errorf("scan job id is required")
	}
	if nowMillis <= 0 {
		return DiscoveryScanJobRecord{}, fmt.Errorf("now millis is required")
	}
	job, err := DiscoveryScanJobByID(sqlDB, jobID)
	if err != nil {
		return DiscoveryScanJobRecord{}, err
	}
	if job.Status == "completed" || job.Status == "failed" {
		return job, nil
	}
	if _, err := sqlDB.Exec(`UPDATE discovery_scan_jobs SET status = 'cancel_requested', cancel_requested_at = ? WHERE id = ?`, nowMillis, jobID); err != nil {
		return DiscoveryScanJobRecord{}, err
	}
	return DiscoveryScanJobByID(sqlDB, jobID)
}

func DiscoveryScanJobByID(sqlDB *sql.DB, jobID string) (DiscoveryScanJobRecord, error) {
	return scanDiscoveryScanJob(sqlDB.QueryRow(`SELECT id, subnet, node_type, status, candidate_count, scanned_count, failed_count, progress_percent, error_message, cancel_requested_at, created_at, finished_at FROM discovery_scan_jobs WHERE id = ?`, jobID))
}

func ListDiscoveryScanJobs(sqlDB *sql.DB, limit int) ([]DiscoveryScanJobRecord, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := sqlDB.Query(`SELECT id, subnet, node_type, status, candidate_count, scanned_count, failed_count, progress_percent, error_message, cancel_requested_at, created_at, finished_at FROM discovery_scan_jobs ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]DiscoveryScanJobRecord, 0)
	for rows.Next() {
		row, err := scanDiscoveryScanJob(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, rows.Close()
}

func scanDiscoveryScanJob(scanner scanJobSQLScanner) (DiscoveryScanJobRecord, error) {
	var row DiscoveryScanJobRecord
	var errorMessage sql.NullString
	var cancelRequestedAt sql.NullInt64
	var finishedAt sql.NullInt64
	err := scanner.Scan(
		&row.ID,
		&row.Subnet,
		&row.NodeType,
		&row.Status,
		&row.CandidateCount,
		&row.ScannedCount,
		&row.FailedCount,
		&row.ProgressPercent,
		&errorMessage,
		&cancelRequestedAt,
		&row.CreatedAtMillis,
		&finishedAt,
	)
	if err != nil {
		return DiscoveryScanJobRecord{}, err
	}
	row.ErrorMessage = nullSQLString(errorMessage)
	row.CancelRequestedAtMillis = nullSQLIntPtr(cancelRequestedAt)
	row.FinishedAtMillis = nullSQLIntPtr(finishedAt)
	return row, nil
}

func nullSQLString(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}

func nullSQLIntPtr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}
