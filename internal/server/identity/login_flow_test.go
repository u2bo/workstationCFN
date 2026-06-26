package identity

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestLoginFlowExchangeCodeIsSingleUse(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	flow := LoginFlowService{
		Store:        store,
		ExchangeTTL:  2 * time.Minute,
		NowMillis:    func(context.Context) int64 { return 1_000 },
		RandomString: sequentialRandom("exchange-1", "ex_1"),
	}

	code, err := flow.CreateExchange(ctx, ExchangeRequest{
		UserID:          "user_1",
		ProviderID:      "idp_1",
		ExternalSubject: "sub_1",
		ClientIP:        "10.0.0.1",
		UserAgent:       "test",
	})
	if err != nil {
		t.Fatalf("create exchange: %v", err)
	}
	if code != "exchange-1" {
		t.Fatalf("code=%q", code)
	}

	result, err := flow.ConsumeExchange(ctx, code)
	if err != nil {
		t.Fatalf("consume exchange: %v", err)
	}
	if result.UserID != "user_1" || result.ProviderID != "idp_1" || result.ExternalSubject != "sub_1" {
		t.Fatalf("result=%+v", result)
	}
	if _, err := flow.ConsumeExchange(ctx, code); !errors.Is(err, ErrExchangeConsumed) {
		t.Fatalf("second consume error=%v, want ErrExchangeConsumed", err)
	}
}

func TestLoginFlowRejectsExpiredExchangeCode(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	now := int64(1_000)
	flow := LoginFlowService{
		Store:        store,
		ExchangeTTL:  time.Millisecond,
		NowMillis:    func(context.Context) int64 { return now },
		RandomString: sequentialRandom("exchange-1", "ex_1"),
	}
	code, err := flow.CreateExchange(ctx, ExchangeRequest{UserID: "user_1", ProviderID: "idp_1", ExternalSubject: "sub_1"})
	if err != nil {
		t.Fatalf("create exchange: %v", err)
	}
	now = 2_000
	if _, err := flow.ConsumeExchange(ctx, code); !errors.Is(err, ErrExchangeExpired) {
		t.Fatalf("expired consume error=%v, want ErrExchangeExpired", err)
	}
}
