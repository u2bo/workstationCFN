package nodes

import (
	"database/sql"
	"encoding/json"
	"strings"
)

type InstallReportInput struct {
	NodeID       string
	CandidateID  string
	Hostname     string
	IP           string
	OSType       string
	NodeType     string
	Phase        string
	Status       string
	Summary      string
	Checks       []map[string]any
	LogsExcerpt  string
	Remediation  string
	StartedAtMs  int64
	FinishedAtMs int64
}

type AgentInstallReportRecord struct {
	ID           string
	NodeID       string
	CandidateID  string
	JoinTokenID  string
	Hostname     string
	IP           string
	OSType       string
	NodeType     string
	Phase        string
	Status       string
	Summary      string
	Checks       []map[string]any
	LogsExcerpt  string
	Remediation  string
	StartedAtMs  int64
	FinishedAtMs int64
	CreatedAtMs  int64
}

func NormalizeInstallReportInput(input InstallReportInput) InstallReportInput {
	checks := input.Checks
	if checks == nil {
		checks = []map[string]any{}
	}
	return InstallReportInput{
		NodeID:       strings.TrimSpace(input.NodeID),
		CandidateID:  strings.TrimSpace(input.CandidateID),
		Hostname:     strings.TrimSpace(input.Hostname),
		IP:           strings.TrimSpace(input.IP),
		OSType:       NormalizeOSType(input.OSType),
		NodeType:     NormalizeNodeType(input.NodeType),
		Phase:        firstNonEmpty(strings.TrimSpace(input.Phase), "install"),
		Status:       firstNonEmpty(strings.TrimSpace(input.Status), "running"),
		Summary:      strings.TrimSpace(input.Summary),
		Checks:       checks,
		LogsExcerpt:  strings.TrimSpace(input.LogsExcerpt),
		Remediation:  strings.TrimSpace(input.Remediation),
		StartedAtMs:  input.StartedAtMs,
		FinishedAtMs: input.FinishedAtMs,
	}
}

func CreateAgentInstallReport(sqlDB *sql.DB, report AgentInstallReportRecord) (AgentInstallReportRecord, error) {
	if strings.TrimSpace(report.ID) == "" {
		return AgentInstallReportRecord{}, errRequired("install report id")
	}
	if report.CreatedAtMs <= 0 {
		return AgentInstallReportRecord{}, errRequired("created at millis")
	}
	checks := report.Checks
	if checks == nil {
		checks = []map[string]any{}
	}
	_, err := sqlDB.Exec(`INSERT INTO agent_install_reports (
  id, node_id, candidate_id, join_token_id, hostname, ip, os_type, node_type,
  phase, status, summary, checks_json, logs_excerpt, remediation, started_at, finished_at, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		report.ID,
		sqlNullString(report.NodeID),
		sqlNullString(report.CandidateID),
		sqlNullString(report.JoinTokenID),
		sqlNullString(report.Hostname),
		sqlNullString(report.IP),
		sqlNullString(report.OSType),
		sqlNullString(report.NodeType),
		report.Phase,
		report.Status,
		sqlNullString(report.Summary),
		mustJSON(checks),
		sqlNullString(report.LogsExcerpt),
		sqlNullString(report.Remediation),
		sqlNullInt(report.StartedAtMs, report.StartedAtMs > 0),
		sqlNullInt(report.FinishedAtMs, report.FinishedAtMs > 0),
		report.CreatedAtMs,
	)
	if err != nil {
		return AgentInstallReportRecord{}, err
	}
	return AgentInstallReportByID(sqlDB, report.ID)
}

func AgentInstallReportByID(sqlDB *sql.DB, id string) (AgentInstallReportRecord, error) {
	return scanAgentInstallReport(sqlDB.QueryRow(agentInstallReportSelectSQL+` WHERE id = ?`, id))
}

func ListAgentInstallReportsByNode(sqlDB *sql.DB, nodeID string, limit int) ([]AgentInstallReportRecord, error) {
	return listAgentInstallReports(sqlDB, `node_id = ?`, []any{nodeID}, limit)
}

func ListAgentInstallReportsByCandidate(sqlDB *sql.DB, candidateID string, limit int) ([]AgentInstallReportRecord, error) {
	return listAgentInstallReports(sqlDB, `candidate_id = ?`, []any{candidateID}, limit)
}

func LatestAgentInstallReportForCandidate(sqlDB *sql.DB, candidateID, lastJoinTokenID string) (*AgentInstallReportRecord, error) {
	where := `candidate_id = ?`
	args := []any{candidateID}
	if strings.TrimSpace(lastJoinTokenID) != "" {
		where = `(candidate_id = ? OR join_token_id = ?)`
		args = []any{candidateID, lastJoinTokenID}
	}
	reports, err := listAgentInstallReports(sqlDB, where, args, 1)
	if err != nil {
		return nil, err
	}
	if len(reports) == 0 {
		return nil, nil
	}
	return &reports[0], nil
}

func listAgentInstallReports(sqlDB *sql.DB, whereClause string, args []any, limit int) ([]AgentInstallReportRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, limit)
	rows, err := sqlDB.Query(agentInstallReportSelectSQL+`
WHERE `+whereClause+`
ORDER BY created_at DESC
LIMIT ?`, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	reports := []AgentInstallReportRecord{}
	for rows.Next() {
		report, err := scanAgentInstallReport(rows)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return reports, nil
}

func scanAgentInstallReport(scanner installReportSQLScanner) (AgentInstallReportRecord, error) {
	var row struct {
		ID          string
		NodeID      sql.NullString
		CandidateID sql.NullString
		JoinTokenID sql.NullString
		Hostname    sql.NullString
		IP          sql.NullString
		OSType      sql.NullString
		NodeType    sql.NullString
		Phase       string
		Status      string
		Summary     sql.NullString
		ChecksJSON  string
		LogsExcerpt sql.NullString
		Remediation sql.NullString
		StartedAt   sql.NullInt64
		FinishedAt  sql.NullInt64
		CreatedAt   int64
	}
	if err := scanner.Scan(
		&row.ID,
		&row.NodeID,
		&row.CandidateID,
		&row.JoinTokenID,
		&row.Hostname,
		&row.IP,
		&row.OSType,
		&row.NodeType,
		&row.Phase,
		&row.Status,
		&row.Summary,
		&row.ChecksJSON,
		&row.LogsExcerpt,
		&row.Remediation,
		&row.StartedAt,
		&row.FinishedAt,
		&row.CreatedAt,
	); err != nil {
		return AgentInstallReportRecord{}, err
	}
	checks := []map[string]any{}
	if strings.TrimSpace(row.ChecksJSON) != "" {
		_ = json.Unmarshal([]byte(row.ChecksJSON), &checks)
	}
	return AgentInstallReportRecord{
		ID:           row.ID,
		NodeID:       nullString(row.NodeID),
		CandidateID:  nullString(row.CandidateID),
		JoinTokenID:  nullString(row.JoinTokenID),
		Hostname:     nullString(row.Hostname),
		IP:           nullString(row.IP),
		OSType:       nullString(row.OSType),
		NodeType:     nullString(row.NodeType),
		Phase:        row.Phase,
		Status:       row.Status,
		Summary:      nullString(row.Summary),
		Checks:       checks,
		LogsExcerpt:  nullString(row.LogsExcerpt),
		Remediation:  nullString(row.Remediation),
		StartedAtMs:  nullInt(row.StartedAt),
		FinishedAtMs: nullInt(row.FinishedAt),
		CreatedAtMs:  row.CreatedAt,
	}, nil
}

func nullString(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}

func nullInt(value sql.NullInt64) int64 {
	if value.Valid {
		return value.Int64
	}
	return 0
}

func NormalizeOSType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "windows", "win":
		return "windows"
	default:
		return "linux"
	}
}

func errRequired(name string) error {
	return requiredFieldError{name: name}
}

type requiredFieldError struct {
	name string
}

func (err requiredFieldError) Error() string {
	return err.name + " is required"
}

const agentInstallReportSelectSQL = `SELECT
  id, node_id, candidate_id, join_token_id, hostname, ip, os_type, node_type,
  phase, status, summary, checks_json, logs_excerpt, remediation, started_at, finished_at, created_at
FROM agent_install_reports`

type installReportSQLScanner interface {
	Scan(dest ...any) error
}

func NormalizeNodeType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "gpu", "npu", "cpu":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "gpu"
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
