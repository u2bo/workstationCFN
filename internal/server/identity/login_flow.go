package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"time"

	db "workstation-cfn/internal/db"
)

var (
	ErrExchangeConsumed = errors.New("identity login exchange consumed")
	ErrExchangeExpired  = errors.New("identity login exchange expired")
	ErrExchangeNotFound = errors.New("identity login exchange not found")
)

type ExchangeRequest struct {
	UserID          string
	ProviderID      string
	ExternalSubject string
	ClientIP        string
	UserAgent       string
}

type ExchangeResult struct {
	UserID          string
	ProviderID      string
	ExternalSubject string
}

type LoginFlowService struct {
	Store        *Store
	ExchangeTTL  time.Duration
	NowMillis    func(context.Context) int64
	RandomString func(int) (string, error)
}

func (s LoginFlowService) CreateExchange(ctx context.Context, req ExchangeRequest) (string, error) {
	if s.Store == nil {
		return "", ErrValidation
	}
	code, err := s.randomString(32)
	if err != nil {
		return "", err
	}
	id, err := s.randomString(16)
	if err != nil {
		return "", err
	}
	nowMillis := s.now(ctx)
	ttl := s.ExchangeTTL
	if ttl <= 0 {
		ttl = 2 * time.Minute
	}
	if err := s.Store.q.CreateIdentityLoginExchange(ctx, db.CreateIdentityLoginExchangeParams{
		ID:              id,
		CodeHash:        hashOpaque(code),
		UserID:          req.UserID,
		ProviderID:      req.ProviderID,
		ExternalSubject: req.ExternalSubject,
		ExpiresAt:       nowMillis + ttl.Milliseconds(),
		ClientIp:        req.ClientIP,
		UserAgent:       req.UserAgent,
		CreatedAt:       nowMillis,
	}); err != nil {
		return "", err
	}
	return code, nil
}

func (s LoginFlowService) ConsumeExchange(ctx context.Context, code string) (ExchangeResult, error) {
	if s.Store == nil {
		return ExchangeResult{}, ErrExchangeNotFound
	}
	row, err := s.Store.q.GetIdentityLoginExchangeByCode(ctx, hashOpaque(code))
	if err != nil {
		return ExchangeResult{}, ErrExchangeNotFound
	}
	if row.ConsumedAt > 0 {
		return ExchangeResult{}, ErrExchangeConsumed
	}
	if row.ExpiresAt <= s.now(ctx) {
		return ExchangeResult{}, ErrExchangeExpired
	}
	if err := s.Store.q.ConsumeIdentityLoginExchange(ctx, db.ConsumeIdentityLoginExchangeParams{
		ConsumedAt: s.now(ctx),
		ID:         row.ID,
	}); err != nil {
		return ExchangeResult{}, err
	}
	return ExchangeResult{UserID: row.UserID, ProviderID: row.ProviderID, ExternalSubject: row.ExternalSubject}, nil
}

func (s LoginFlowService) now(ctx context.Context) int64 {
	if s.NowMillis != nil {
		return s.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func (s LoginFlowService) randomString(size int) (string, error) {
	if s.RandomString != nil {
		return s.RandomString(size)
	}
	return randomURLSafeString(size)
}

func randomURLSafeString(size int) (string, error) {
	if size <= 0 {
		size = 32
	}
	buf := make([]byte, size)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return "", fmt.Errorf("generate random identity token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashOpaque(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
