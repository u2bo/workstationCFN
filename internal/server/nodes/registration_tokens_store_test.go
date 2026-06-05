package nodes

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestCreateAgentRegistrationTokenStoresOptionalLimits(t *testing.T) {
	sqlDB := newRegistrationTokenStoreTestDB(t)
	maxUses := int64(3)

	err := CreateAgentRegistrationToken(sqlDB, CreateAgentRegistrationTokenRequest{
		ID:              "join_1",
		TokenHash:       "hash_1",
		Name:            "worker join",
		ExpiresAtMillis: 2000,
		MaxUses:         &maxUses,
		CreatedBy:       "user_1",
		CreatedAtMillis: 1000,
	})
	if err != nil {
		t.Fatalf("create registration token: %v", err)
	}

	var row struct {
		ID        string
		TokenHash string
		Name      sql.NullString
		ExpiresAt int64
		MaxUses   sql.NullInt64
		CreatedBy sql.NullString
		CreatedAt int64
	}
	if err := sqlDB.QueryRow(`SELECT id, token_hash, name, expires_at, max_uses, created_by, created_at FROM agent_registration_tokens WHERE id = 'join_1'`).Scan(
		&row.ID,
		&row.TokenHash,
		&row.Name,
		&row.ExpiresAt,
		&row.MaxUses,
		&row.CreatedBy,
		&row.CreatedAt,
	); err != nil {
		t.Fatalf("query token: %v", err)
	}
	if row.ID != "join_1" || row.TokenHash != "hash_1" || row.Name.String != "worker join" || row.ExpiresAt != 2000 || row.CreatedAt != 1000 {
		t.Fatalf("unexpected token row: %+v", row)
	}
	if !row.MaxUses.Valid || row.MaxUses.Int64 != 3 || row.CreatedBy.String != "user_1" {
		t.Fatalf("unexpected optional fields: %+v", row)
	}
}

func TestCreateAgentRegistrationTokenAllowsBlankOptionalFields(t *testing.T) {
	sqlDB := newRegistrationTokenStoreTestDB(t)

	err := CreateAgentRegistrationToken(sqlDB, CreateAgentRegistrationTokenRequest{
		ID:              "join_1",
		TokenHash:       "hash_1",
		ExpiresAtMillis: 2000,
		CreatedAtMillis: 1000,
	})
	if err != nil {
		t.Fatalf("create registration token: %v", err)
	}

	var name sql.NullString
	var maxUses sql.NullInt64
	var createdBy sql.NullString
	if err := sqlDB.QueryRow(`SELECT name, max_uses, created_by FROM agent_registration_tokens WHERE id = 'join_1'`).Scan(&name, &maxUses, &createdBy); err != nil {
		t.Fatalf("query token: %v", err)
	}
	if name.Valid || maxUses.Valid || createdBy.Valid {
		t.Fatalf("expected optional fields to remain null, got name=%+v maxUses=%+v createdBy=%+v", name, maxUses, createdBy)
	}
}

func TestCreateAgentRegistrationTokenRejectsMissingRequiredFields(t *testing.T) {
	sqlDB := newRegistrationTokenStoreTestDB(t)
	cases := []CreateAgentRegistrationTokenRequest{
		{TokenHash: "hash_1", ExpiresAtMillis: 2000, CreatedAtMillis: 1000},
		{ID: "join_1", ExpiresAtMillis: 2000, CreatedAtMillis: 1000},
		{ID: "join_1", TokenHash: "hash_1", CreatedAtMillis: 1000},
		{ID: "join_1", TokenHash: "hash_1", ExpiresAtMillis: 2000},
	}
	for _, req := range cases {
		if err := CreateAgentRegistrationToken(sqlDB, req); err == nil {
			t.Fatalf("expected request %+v to be rejected", req)
		}
	}
}

func TestConsumeAgentRegistrationTokenIncrementsUsage(t *testing.T) {
	sqlDB := newRegistrationTokenStoreTestDB(t)
	if _, err := sqlDB.Exec(`
INSERT INTO agent_registration_tokens (id, token_hash, name, expires_at, used_count, created_at)
VALUES ('join_1', 'hash_1', 'worker join', 2000, 2, 1000)`); err != nil {
		t.Fatalf("seed token: %v", err)
	}

	if err := ConsumeAgentRegistrationToken(sqlDB, "join_1"); err != nil {
		t.Fatalf("consume token: %v", err)
	}

	var usedCount int64
	if err := sqlDB.QueryRow(`SELECT used_count FROM agent_registration_tokens WHERE id = 'join_1'`).Scan(&usedCount); err != nil {
		t.Fatalf("query token: %v", err)
	}
	if usedCount != 3 {
		t.Fatalf("used_count=%d, want 3", usedCount)
	}
}

func TestConsumeAgentRegistrationTokenRejectsMissingID(t *testing.T) {
	sqlDB := newRegistrationTokenStoreTestDB(t)
	if err := ConsumeAgentRegistrationToken(sqlDB, " "); err == nil {
		t.Fatalf("expected blank token id to be rejected")
	}
}

func TestListAgentRegistrationTokensOrdersByCreatedAt(t *testing.T) {
	sqlDB := newRegistrationTokenStoreTestDB(t)
	seedRegistrationToken(t, sqlDB, "join_old", "hash_old", "old token", 0, 5000, nil, 1000, nil)
	revokedAt := int64(2500)
	seedRegistrationToken(t, sqlDB, "join_new", "hash_new", "new token", 2, 6000, int64Ptr(3), 2000, &revokedAt)

	items, err := ListAgentRegistrationTokens(sqlDB, 20)
	if err != nil {
		t.Fatalf("list tokens: %v", err)
	}
	if len(items) != 2 || items[0].ID != "join_new" || items[1].ID != "join_old" {
		t.Fatalf("unexpected token ordering: %+v", items)
	}
	if items[0].Name != "new token" || items[0].UsedCount != 2 || items[0].RevokedAtMillis == nil || *items[0].RevokedAtMillis != revokedAt {
		t.Fatalf("unexpected token fields: %+v", items[0])
	}
}

func TestValidateAgentRegistrationTokenForRegistrationAcceptsUsableToken(t *testing.T) {
	sqlDB := newRegistrationTokenStoreTestDB(t)
	seedRegistrationToken(t, sqlDB, "join_1", "hash_1", "worker join", 1, 5000, int64Ptr(3), 1000, nil)

	result, err := ValidateAgentRegistrationTokenForRegistration(sqlDB, "hash_1", 2000)
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if result.Invalid || result.ID != "join_1" {
		t.Fatalf("unexpected validation result: %+v", result)
	}
}

func TestValidateAgentRegistrationTokenForRegistrationRejectsInvalidStates(t *testing.T) {
	sqlDB := newRegistrationTokenStoreTestDB(t)
	revokedAt := int64(1500)
	seedRegistrationToken(t, sqlDB, "join_expired", "hash_expired", "expired", 0, 1000, nil, 100, nil)
	seedRegistrationToken(t, sqlDB, "join_revoked", "hash_revoked", "revoked", 0, 5000, nil, 100, &revokedAt)
	seedRegistrationToken(t, sqlDB, "join_exhausted", "hash_exhausted", "exhausted", 2, 5000, int64Ptr(2), 100, nil)

	for _, tokenHash := range []string{"missing", "hash_expired", "hash_revoked", "hash_exhausted", " "} {
		result, err := ValidateAgentRegistrationTokenForRegistration(sqlDB, tokenHash, 2000)
		if err != nil {
			t.Fatalf("validate %q: %v", tokenHash, err)
		}
		if !result.Invalid || result.ID != "" {
			t.Fatalf("expected %q to be invalid, got %+v", tokenHash, result)
		}
	}
}

func TestResolveAgentRegistrationTokenIDIgnoresUsageLimit(t *testing.T) {
	sqlDB := newRegistrationTokenStoreTestDB(t)
	seedRegistrationToken(t, sqlDB, "join_1", "hash_1", "worker join", 5, 5000, int64Ptr(1), 1000, nil)

	result, err := ResolveAgentRegistrationTokenID(sqlDB, "hash_1", 2000)
	if err != nil {
		t.Fatalf("resolve token: %v", err)
	}
	if result.Invalid || result.ID != "join_1" {
		t.Fatalf("expected token to resolve despite exhausted max uses, got %+v", result)
	}
}

func TestResolveAgentRegistrationTokenIDRejectsExpiredRevokedMissingAndBlank(t *testing.T) {
	sqlDB := newRegistrationTokenStoreTestDB(t)
	revokedAt := int64(1500)
	seedRegistrationToken(t, sqlDB, "join_expired", "hash_expired", "expired", 0, 1000, nil, 100, nil)
	seedRegistrationToken(t, sqlDB, "join_revoked", "hash_revoked", "revoked", 0, 5000, nil, 100, &revokedAt)

	for _, tokenHash := range []string{"missing", "hash_expired", "hash_revoked", " "} {
		result, err := ResolveAgentRegistrationTokenID(sqlDB, tokenHash, 2000)
		if err != nil {
			t.Fatalf("resolve %q: %v", tokenHash, err)
		}
		if !result.Invalid || result.ID != "" {
			t.Fatalf("expected %q to be invalid, got %+v", tokenHash, result)
		}
	}
}

func newRegistrationTokenStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`
CREATE TABLE agent_registration_tokens (
  id TEXT PRIMARY KEY,
  token_hash TEXT NOT NULL UNIQUE,
  name TEXT,
  expires_at INTEGER NOT NULL,
  used_count INTEGER NOT NULL DEFAULT 0,
  max_uses INTEGER,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  revoked_at INTEGER
)`); err != nil {
		t.Fatalf("create registration token table: %v", err)
	}
	return sqlDB
}

func seedRegistrationToken(t *testing.T, sqlDB *sql.DB, id, tokenHash, name string, usedCount, expiresAt int64, maxUses *int64, createdAt int64, revokedAt *int64) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO agent_registration_tokens (id, token_hash, name, expires_at, used_count, max_uses, created_at, revoked_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id,
		tokenHash,
		sqlNullString(name),
		expiresAt,
		usedCount,
		nullableInt64(maxUses),
		createdAt,
		nullableInt64(revokedAt),
	); err != nil {
		t.Fatalf("seed token %s: %v", id, err)
	}
}

func nullableInt64(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sqlNullInt(*value, true)
}

func int64Ptr(value int64) *int64 {
	return &value
}
