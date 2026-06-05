package shared

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type NowContextKey struct{}

func ContextBackground() context.Context {
	return context.Background()
}

func MustJSON(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func RandomToken(prefix string) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return prefix + "_" + hex.EncodeToString(buf), nil
}

func RandomID(prefix string) (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return prefix + "_" + hex.EncodeToString(buf), nil
}

func MustID(prefix string) string {
	id, err := RandomID(prefix)
	if err != nil {
		panic(err)
	}
	return id
}

func Hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func PasswordHash(value string) string {
	return Hash("workstation-cfn-mvp:" + value)
}

func ContextNow(ctx context.Context) int64 {
	if value := ctx.Value(NowContextKey{}); value != nil {
		if now, ok := value.(int64); ok {
			return now
		}
	}
	return time.Now().UnixMilli()
}

func ISO(ms int64) string {
	return time.UnixMilli(ms).Format(time.RFC3339Nano)
}

func ISOPtr(value sql.NullInt64) *string {
	if !value.Valid {
		return nil
	}
	text := ISO(value.Int64)
	return &text
}

func ISOMillisPtr(ms int64) *string {
	if ms <= 0 {
		return nil
	}
	text := ISO(ms)
	return &text
}

func SQLNullString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func SQLNullInt(value int64, valid bool) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: valid}
}

func WrapErr(message string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}

func Getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
