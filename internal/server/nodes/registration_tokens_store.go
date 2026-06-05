package nodes

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type CreateAgentRegistrationTokenRequest struct {
	ID              string
	TokenHash       string
	Name            string
	ExpiresAtMillis int64
	MaxUses         *int64
	CreatedBy       string
	CreatedAtMillis int64
}

type AgentRegistrationTokenRecord struct {
	ID              string
	Name            string
	UsedCount       int64
	ExpiresAtMillis int64
	RevokedAtMillis *int64
	CreatedAtMillis int64
}

type AgentRegistrationTokenValidationResult struct {
	ID      string
	Invalid bool
}

func CreateAgentRegistrationToken(sqlDB *sql.DB, req CreateAgentRegistrationTokenRequest) error {
	if strings.TrimSpace(req.ID) == "" {
		return fmt.Errorf("registration token id is required")
	}
	if strings.TrimSpace(req.TokenHash) == "" {
		return fmt.Errorf("registration token hash is required")
	}
	if req.ExpiresAtMillis <= 0 {
		return fmt.Errorf("expires at millis is required")
	}
	if req.CreatedAtMillis <= 0 {
		return fmt.Errorf("created at millis is required")
	}

	maxUses := sql.NullInt64{}
	if req.MaxUses != nil {
		maxUses = sqlNullInt(*req.MaxUses, true)
	}
	_, err := sqlDB.Exec(`INSERT INTO agent_registration_tokens (id, token_hash, name, expires_at, max_uses, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		req.ID,
		req.TokenHash,
		sqlNullString(req.Name),
		req.ExpiresAtMillis,
		maxUses,
		sqlNullString(req.CreatedBy),
		req.CreatedAtMillis,
	)
	return err
}

func ConsumeAgentRegistrationToken(sqlDB *sql.DB, tokenID string) error {
	if strings.TrimSpace(tokenID) == "" {
		return fmt.Errorf("registration token id is required")
	}
	_, err := sqlDB.Exec(`UPDATE agent_registration_tokens SET used_count = used_count + 1 WHERE id = ?`, tokenID)
	return err
}

func ListAgentRegistrationTokens(sqlDB *sql.DB, limit int) ([]AgentRegistrationTokenRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := sqlDB.Query(`SELECT id, name, used_count, expires_at, revoked_at, created_at FROM agent_registration_tokens ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]AgentRegistrationTokenRecord, 0)
	for rows.Next() {
		var row struct {
			ID        string
			Name      sql.NullString
			UsedCount int64
			ExpiresAt int64
			RevokedAt sql.NullInt64
			CreatedAt int64
		}
		if err := rows.Scan(&row.ID, &row.Name, &row.UsedCount, &row.ExpiresAt, &row.RevokedAt, &row.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, AgentRegistrationTokenRecord{
			ID:              row.ID,
			Name:            nullSQLString(row.Name),
			UsedCount:       row.UsedCount,
			ExpiresAtMillis: row.ExpiresAt,
			RevokedAtMillis: nullSQLIntPtr(row.RevokedAt),
			CreatedAtMillis: row.CreatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, rows.Close()
}

func ValidateAgentRegistrationTokenForRegistration(sqlDB *sql.DB, tokenHash string, nowMillis int64) (AgentRegistrationTokenValidationResult, error) {
	if strings.TrimSpace(tokenHash) == "" || nowMillis <= 0 {
		return AgentRegistrationTokenValidationResult{Invalid: true}, nil
	}
	var row struct {
		ID        string
		ExpiresAt int64
		UsedCount int64
		MaxUses   sql.NullInt64
		RevokedAt sql.NullInt64
	}
	err := sqlDB.QueryRow(`SELECT id, expires_at, used_count, max_uses, revoked_at FROM agent_registration_tokens WHERE token_hash = ?`, tokenHash).Scan(
		&row.ID,
		&row.ExpiresAt,
		&row.UsedCount,
		&row.MaxUses,
		&row.RevokedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AgentRegistrationTokenValidationResult{Invalid: true}, nil
		}
		return AgentRegistrationTokenValidationResult{}, err
	}
	if row.RevokedAt.Valid || row.ExpiresAt < nowMillis || (row.MaxUses.Valid && row.UsedCount >= row.MaxUses.Int64) {
		return AgentRegistrationTokenValidationResult{Invalid: true}, nil
	}
	return AgentRegistrationTokenValidationResult{ID: row.ID}, nil
}

func ResolveAgentRegistrationTokenID(sqlDB *sql.DB, tokenHash string, nowMillis int64) (AgentRegistrationTokenValidationResult, error) {
	if strings.TrimSpace(tokenHash) == "" || nowMillis <= 0 {
		return AgentRegistrationTokenValidationResult{Invalid: true}, nil
	}
	var row struct {
		ID        string
		ExpiresAt int64
		RevokedAt sql.NullInt64
	}
	err := sqlDB.QueryRow(`SELECT id, expires_at, revoked_at FROM agent_registration_tokens WHERE token_hash = ?`, tokenHash).Scan(
		&row.ID,
		&row.ExpiresAt,
		&row.RevokedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AgentRegistrationTokenValidationResult{Invalid: true}, nil
		}
		return AgentRegistrationTokenValidationResult{}, err
	}
	if row.RevokedAt.Valid || row.ExpiresAt < nowMillis {
		return AgentRegistrationTokenValidationResult{Invalid: true}, nil
	}
	return AgentRegistrationTokenValidationResult{ID: row.ID}, nil
}
