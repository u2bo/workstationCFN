package compute

import (
	"testing"
	"time"
)

func TestBoolValueAcceptsCommonTruthyValues(t *testing.T) {
	for _, value := range []any{true, "true", "1", "yes", float64(1), int(1), int64(1)} {
		if !BoolValue(value) {
			t.Fatalf("BoolValue(%#v)=false, want true", value)
		}
	}
}

func TestBoolValueRejectsFalsyAndUnknownValues(t *testing.T) {
	for _, value := range []any{false, "false", "0", "no", float64(0), int(0), int64(0), nil} {
		if BoolValue(value) {
			t.Fatalf("BoolValue(%#v)=true, want false", value)
		}
	}
}

func TestParseDurationDefaultUsesFallbackForBlankOrInvalidValues(t *testing.T) {
	fallback := 30 * time.Second
	if got := ParseDurationDefault("", fallback); got != fallback {
		t.Fatalf("blank duration=%s, want %s", got, fallback)
	}
	if got := ParseDurationDefault("bad", fallback); got != fallback {
		t.Fatalf("invalid duration=%s, want %s", got, fallback)
	}
	if got := ParseDurationDefault("2m", fallback); got != 2*time.Minute {
		t.Fatalf("valid duration=%s, want 2m", got)
	}
}
