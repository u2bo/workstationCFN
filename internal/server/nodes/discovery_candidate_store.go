package nodes

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type UpsertDiscoveryCandidateRequest struct {
	NewID     string
	NowMillis int64
	TouchSeen bool
	Candidate DiscoveryCandidateInput
}

type UpsertDiscoveryCandidateResult struct {
	ID        string
	InvalidIP bool
}

type MarkDiscoveryCandidateRegisteredRequest struct {
	TokenID   string
	NodeID    string
	NowMillis int64
	Hostname  string
	IP        string
	OSType    string
	NodeType  string
}

type MarkDiscoveryCandidateInvitedRequest struct {
	CandidateID string
	TokenID     string
	NowMillis   int64
}

type DiscoveryCandidateRecord struct {
	ID                 string
	ScanJobID          string
	Source             string
	Hostname           string
	IP                 string
	OSType             string
	NodeType           string
	Status             string
	Reachability       string
	Notes              string
	LastError          string
	LastJoinTokenID    string
	RegisteredNodeID   string
	ConfidenceScore    float64
	ManagementProtocol string
	OpenPorts          []int
	Evidence           map[string]any
	Metadata           map[string]any
	LastSeenAtMillis   *int64
	CreatedAtMillis    int64
	UpdatedAtMillis    int64
}

type ListDiscoveryCandidatesRequest struct {
	Page      int
	PageSize  int
	ScanJobID string
}

type ListDiscoveryCandidatesResult struct {
	Items []DiscoveryCandidateRecord
	Total int
}

type discoveryCandidateStoreRow struct {
	ID               string
	ScanJobID        sql.NullString
	Hostname         sql.NullString
	Status           string
	Notes            sql.NullString
	LastError        sql.NullString
	LastJoinTokenID  sql.NullString
	RegisteredNodeID sql.NullString
	MetadataJSON     string
	LastSeenAt       sql.NullInt64
	UpdatedAt        int64
}

func UpsertDiscoveryCandidate(sqlDB *sql.DB, req UpsertDiscoveryCandidateRequest) (UpsertDiscoveryCandidateResult, error) {
	candidate := NormalizeDiscoveryCandidate(req.Candidate)
	if candidate.InvalidIP {
		return UpsertDiscoveryCandidateResult{InvalidIP: true}, nil
	}
	now := req.NowMillis
	if now <= 0 {
		return UpsertDiscoveryCandidateResult{}, fmt.Errorf("now millis is required")
	}

	existing, found, err := discoveryCandidateRowByIP(sqlDB, candidate.IP)
	if err != nil {
		return UpsertDiscoveryCandidateResult{}, err
	}

	metadataJSON := "{}"
	if candidate.Metadata != nil {
		metadataJSON = mustJSON(candidate.Metadata)
	} else if found && strings.TrimSpace(existing.MetadataJSON) != "" {
		metadataJSON = existing.MetadataJSON
	}
	openPortsJSON := mustJSON(candidate.OpenPorts)
	evidenceJSON := mustJSON(candidate.Evidence)

	if found {
		if now <= existing.UpdatedAt {
			now = existing.UpdatedAt + 1
		}
		status := candidate.Status
		if existing.Status == "registered" || existing.Status == "invited" {
			status = existing.Status
		}
		hostname := candidate.Hostname
		if hostname == "" {
			hostname = existing.Hostname.String
		}
		notes := candidate.Notes
		if notes == "" {
			notes = existing.Notes.String
		}
		lastError := candidate.LastError
		if lastError == "" {
			lastError = existing.LastError.String
		}
		scanJobID := firstNonEmpty(candidate.ScanJobID, existing.ScanJobID.String)
		lastJoinTokenID := firstNonEmpty(candidate.LastJoinTokenID, existing.LastJoinTokenID.String)
		registeredNodeID := firstNonEmpty(candidate.RegisteredNodeID, existing.RegisteredNodeID.String)
		lastSeenAt := existing.LastSeenAt
		if req.TouchSeen {
			lastSeenAt = sqlNullInt(now, true)
		}
		if _, err := sqlDB.Exec(`UPDATE node_discovery_candidates
SET scan_job_id = ?, source = ?, hostname = ?, os_type = ?, node_type = ?, status = ?, reachability = ?, notes = ?, last_error = ?, last_join_token_id = ?, registered_node_id = ?, confidence_score = ?, management_protocol = ?, open_ports_json = ?, evidence_json = ?, metadata_json = ?, last_seen_at = ?, updated_at = ?
WHERE id = ?`,
			sqlNullString(scanJobID),
			candidate.Source,
			sqlNullString(hostname),
			candidate.OSType,
			candidate.NodeType,
			status,
			candidate.Reachability,
			sqlNullString(notes),
			sqlNullString(lastError),
			sqlNullString(lastJoinTokenID),
			sqlNullString(registeredNodeID),
			candidate.ConfidenceScore,
			sqlNullString(candidate.ManagementProtocol),
			openPortsJSON,
			evidenceJSON,
			metadataJSON,
			lastSeenAt,
			now,
			existing.ID,
		); err != nil {
			return UpsertDiscoveryCandidateResult{}, err
		}
		return UpsertDiscoveryCandidateResult{ID: existing.ID}, nil
	}

	if strings.TrimSpace(req.NewID) == "" {
		return UpsertDiscoveryCandidateResult{}, fmt.Errorf("new candidate id is required")
	}
	lastSeenAt := sql.NullInt64{}
	if req.TouchSeen {
		lastSeenAt = sqlNullInt(now, true)
	}
	if _, err := sqlDB.Exec(`INSERT INTO node_discovery_candidates (
  id, scan_job_id, source, hostname, ip, os_type, node_type, status, reachability, notes, last_error,
  last_join_token_id, registered_node_id, confidence_score, management_protocol, open_ports_json, evidence_json, metadata_json, last_seen_at, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.NewID,
		sqlNullString(candidate.ScanJobID),
		candidate.Source,
		sqlNullString(candidate.Hostname),
		candidate.IP,
		candidate.OSType,
		candidate.NodeType,
		candidate.Status,
		candidate.Reachability,
		sqlNullString(candidate.Notes),
		sqlNullString(candidate.LastError),
		sqlNullString(candidate.LastJoinTokenID),
		sqlNullString(candidate.RegisteredNodeID),
		candidate.ConfidenceScore,
		sqlNullString(candidate.ManagementProtocol),
		openPortsJSON,
		evidenceJSON,
		metadataJSON,
		lastSeenAt,
		now,
		now,
	); err != nil {
		return UpsertDiscoveryCandidateResult{}, err
	}
	return UpsertDiscoveryCandidateResult{ID: req.NewID}, nil
}

func MarkDiscoveryCandidateRegistered(sqlDB *sql.DB, req MarkDiscoveryCandidateRegisteredRequest) error {
	if strings.TrimSpace(req.TokenID) == "" {
		return fmt.Errorf("join token id is required")
	}
	if req.NowMillis <= 0 {
		return fmt.Errorf("now millis is required")
	}
	_, err := sqlDB.Exec(`UPDATE node_discovery_candidates
SET status = 'registered',
    hostname = COALESCE(NULLIF(?, ''), hostname),
    ip = COALESCE(NULLIF(?, ''), ip),
    os_type = ?,
    node_type = ?,
    reachability = 'reachable',
    last_error = NULL,
    registered_node_id = ?,
    last_seen_at = ?,
    updated_at = ?
WHERE last_join_token_id = ?`,
		req.Hostname,
		req.IP,
		NormalizeOSType(req.OSType),
		NormalizeNodeType(req.NodeType),
		req.NodeID,
		req.NowMillis,
		req.NowMillis,
		req.TokenID,
	)
	return err
}

func MarkDiscoveryCandidateInvited(sqlDB *sql.DB, req MarkDiscoveryCandidateInvitedRequest) error {
	if strings.TrimSpace(req.CandidateID) == "" {
		return fmt.Errorf("candidate id is required")
	}
	if strings.TrimSpace(req.TokenID) == "" {
		return fmt.Errorf("join token id is required")
	}
	if req.NowMillis <= 0 {
		return fmt.Errorf("now millis is required")
	}
	_, err := sqlDB.Exec(`UPDATE node_discovery_candidates SET status = 'invited', last_join_token_id = ?, updated_at = ? WHERE id = ?`,
		req.TokenID,
		req.NowMillis,
		req.CandidateID,
	)
	return err
}

func DiscoveryCandidateByID(sqlDB *sql.DB, id string) (DiscoveryCandidateRecord, error) {
	return scanDiscoveryCandidateRecord(sqlDB.QueryRow(candidateRecordSelectSQL+`
WHERE id = ?`, id))
}

func ListDiscoveryCandidates(sqlDB *sql.DB, req ListDiscoveryCandidatesRequest) (ListDiscoveryCandidatesResult, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	whereClause := "WHERE source = 'manual'"
	args := []any{}
	if scanJobID := strings.TrimSpace(req.ScanJobID); scanJobID != "" {
		whereClause = "WHERE scan_job_id = ?"
		args = append(args, scanJobID)
	} else if latestScanJobID, found, err := latestDiscoveryScanJobID(sqlDB); err != nil {
		return ListDiscoveryCandidatesResult{}, err
	} else if found {
		whereClause = "WHERE source = 'manual' OR (source = 'scan' AND scan_job_id = ?)"
		args = append(args, latestScanJobID)
	}

	var total int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM node_discovery_candidates `+whereClause, args...).Scan(&total); err != nil {
		return ListDiscoveryCandidatesResult{}, err
	}

	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, pageSize, (page-1)*pageSize)
	rows, err := sqlDB.Query(candidateRecordSelectSQL+whereClause+`
ORDER BY updated_at DESC, created_at DESC, rowid DESC
LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return ListDiscoveryCandidatesResult{}, err
	}
	defer rows.Close()

	items := make([]DiscoveryCandidateRecord, 0)
	for rows.Next() {
		item, err := scanDiscoveryCandidateRecord(rows)
		if err != nil {
			return ListDiscoveryCandidatesResult{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return ListDiscoveryCandidatesResult{}, err
	}
	return ListDiscoveryCandidatesResult{Items: items, Total: total}, nil
}

func DiscoveryCandidateIDForJoinToken(sqlDB *sql.DB, joinTokenID string) (string, error) {
	if strings.TrimSpace(joinTokenID) == "" {
		return "", nil
	}
	var candidateID string
	err := sqlDB.QueryRow(`SELECT id FROM node_discovery_candidates WHERE last_join_token_id = ? ORDER BY updated_at DESC LIMIT 1`, joinTokenID).Scan(&candidateID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return candidateID, nil
}

func discoveryCandidateRowByIP(sqlDB *sql.DB, ip string) (discoveryCandidateStoreRow, bool, error) {
	var row discoveryCandidateStoreRow
	err := sqlDB.QueryRow(`SELECT
  id, scan_job_id, hostname, status, notes, last_error,
  last_join_token_id, registered_node_id, metadata_json, last_seen_at, updated_at
FROM node_discovery_candidates
WHERE ip = ?`, ip).Scan(
		&row.ID,
		&row.ScanJobID,
		&row.Hostname,
		&row.Status,
		&row.Notes,
		&row.LastError,
		&row.LastJoinTokenID,
		&row.RegisteredNodeID,
		&row.MetadataJSON,
		&row.LastSeenAt,
		&row.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return discoveryCandidateStoreRow{}, false, nil
		}
		return discoveryCandidateStoreRow{}, false, err
	}
	return row, true, nil
}

func sqlNullInt(value int64, valid bool) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: valid}
}

const candidateRecordSelectSQL = `SELECT
  id, scan_job_id, source, hostname, ip, os_type, node_type, status, reachability, notes, last_error,
  last_join_token_id, registered_node_id, confidence_score, management_protocol, open_ports_json, evidence_json, metadata_json, last_seen_at, created_at, updated_at
FROM node_discovery_candidates
`

type candidateRecordSQLScanner interface {
	Scan(dest ...any) error
}

func latestDiscoveryScanJobID(sqlDB *sql.DB) (string, bool, error) {
	var id string
	if err := sqlDB.QueryRow(`SELECT id FROM discovery_scan_jobs ORDER BY created_at DESC LIMIT 1`).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}
	return id, true, nil
}

func scanDiscoveryCandidateRecord(scanner candidateRecordSQLScanner) (DiscoveryCandidateRecord, error) {
	var row struct {
		ID                 string
		ScanJobID          sql.NullString
		Source             string
		Hostname           sql.NullString
		IP                 string
		OSType             string
		NodeType           string
		Status             string
		Reachability       string
		Notes              sql.NullString
		LastError          sql.NullString
		LastJoinTokenID    sql.NullString
		RegisteredNodeID   sql.NullString
		ConfidenceScore    float64
		ManagementProtocol sql.NullString
		OpenPortsJSON      string
		EvidenceJSON       string
		MetadataJSON       string
		LastSeenAt         sql.NullInt64
		CreatedAt          int64
		UpdatedAt          int64
	}
	if err := scanner.Scan(
		&row.ID,
		&row.ScanJobID,
		&row.Source,
		&row.Hostname,
		&row.IP,
		&row.OSType,
		&row.NodeType,
		&row.Status,
		&row.Reachability,
		&row.Notes,
		&row.LastError,
		&row.LastJoinTokenID,
		&row.RegisteredNodeID,
		&row.ConfidenceScore,
		&row.ManagementProtocol,
		&row.OpenPortsJSON,
		&row.EvidenceJSON,
		&row.MetadataJSON,
		&row.LastSeenAt,
		&row.CreatedAt,
		&row.UpdatedAt,
	); err != nil {
		return DiscoveryCandidateRecord{}, err
	}

	return DiscoveryCandidateRecord{
		ID:                 row.ID,
		ScanJobID:          nullSQLString(row.ScanJobID),
		Source:             row.Source,
		Hostname:           nullSQLString(row.Hostname),
		IP:                 row.IP,
		OSType:             row.OSType,
		NodeType:           row.NodeType,
		Status:             row.Status,
		Reachability:       row.Reachability,
		Notes:              nullSQLString(row.Notes),
		LastError:          nullSQLString(row.LastError),
		LastJoinTokenID:    nullSQLString(row.LastJoinTokenID),
		RegisteredNodeID:   nullSQLString(row.RegisteredNodeID),
		ConfidenceScore:    row.ConfidenceScore,
		ManagementProtocol: nullSQLString(row.ManagementProtocol),
		OpenPorts:          decodeIntSlice(row.OpenPortsJSON),
		Evidence:           decodeMap(row.EvidenceJSON),
		Metadata:           decodeMap(row.MetadataJSON),
		LastSeenAtMillis:   nullSQLIntPtr(row.LastSeenAt),
		CreatedAtMillis:    row.CreatedAt,
		UpdatedAtMillis:    row.UpdatedAt,
	}, nil
}

func decodeIntSlice(raw string) []int {
	items := []int{}
	if strings.TrimSpace(raw) == "" {
		return items
	}
	_ = json.Unmarshal([]byte(raw), &items)
	return items
}

func decodeMap(raw string) map[string]any {
	items := map[string]any{}
	if strings.TrimSpace(raw) == "" {
		return items
	}
	_ = json.Unmarshal([]byte(raw), &items)
	return items
}
