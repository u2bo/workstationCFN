package shared

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestNumericAndStringHelpers(t *testing.T) {
	if got := IntValue(json.Number("42")); got != 42 {
		t.Fatalf("IntValue(json.Number)= %d, want 42", got)
	}
	if got := NumberValue(json.Number("3.5")); got != 3.5 {
		t.Fatalf("NumberValue(json.Number)= %v, want 3.5", got)
	}
	if got := StringDefault(nil, "fallback"); got != "fallback" {
		t.Fatalf("StringDefault(nil)= %q, want fallback", got)
	}
	if got := FirstNonEmpty("", "alpha", "beta"); got != "alpha" {
		t.Fatalf("FirstNonEmpty(...) = %q, want alpha", got)
	}
	if got := FirstNonNil(nil, "", 7); got != 7 {
		t.Fatalf("FirstNonNil(...) = %#v, want 7", got)
	}
	if got := OptionalInt64Value(json.Number("9")); got == nil || *got != 9 {
		t.Fatalf("OptionalInt64Value(...) = %#v, want 9", got)
	}
	if got := OptionalInt64Value("N/A"); got != nil {
		t.Fatalf("OptionalInt64Value(N/A) = %#v, want nil", got)
	}
	if got := OptionalFloat64Value("42.5"); got == nil || *got != 42.5 {
		t.Fatalf("OptionalFloat64Value(...) = %#v, want 42.5", got)
	}
	if got := OptionalFloat64Value(""); got != nil {
		t.Fatalf("OptionalFloat64Value(empty) = %#v, want nil", got)
	}
	if got := BoolValue("yes"); !got {
		t.Fatalf("BoolValue(yes) = false, want true")
	}
	if got := StringSliceValue([]any{"a", "", "b"}); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("StringSliceValue(...) = %#v, want [a b]", got)
	}
}

func TestPercentAndAverageHelpers(t *testing.T) {
	if got := PercentAny(int64(25), int64(100)); got != 25.0 {
		t.Fatalf("PercentAny(...) = %#v, want 25.0", got)
	}
	items := []map[string]any{
		{"utilization_percent": 10.0},
		{"utilization_percent": 20.0},
		{"utilization_percent": nil},
	}
	if got := AvgFloatFromMaps(items, "utilization_percent"); got != 15.0 {
		t.Fatalf("AvgFloatFromMaps(...) = %#v, want 15.0", got)
	}
}

func TestSQLHelpers(t *testing.T) {
	target := map[string]any{}
	scanner := MapScan(target, "value")
	if err := scanner.Scan(float64(12.5)); err != nil {
		t.Fatalf("MapScan.Scan: %v", err)
	}
	if got := target["value"]; got != 12.5 {
		t.Fatalf("target[value] = %#v, want 12.5", got)
	}
	if got := NullInt(sql.NullInt64{Int64: 9, Valid: true}); got != int64(9) {
		t.Fatalf("NullInt(...) = %#v, want 9", got)
	}
	if got := NullFloat(sql.NullFloat64{Float64: 2.5, Valid: true}); got != 2.5 {
		t.Fatalf("NullFloat(...) = %#v, want 2.5", got)
	}
	if got := NullStringValue(sql.NullString{String: "alpha", Valid: true}); got != "alpha" {
		t.Fatalf("NullStringValue(...) = %q, want alpha", got)
	}
	if got := NullStringValue(sql.NullString{}); got != "" {
		t.Fatalf("NullStringValue(invalid) = %q, want empty string", got)
	}
}

func TestRuntimeHelpers(t *testing.T) {
	if got := MustJSON(map[string]any{"name": "alpha"}); !strings.Contains(got, `"name":"alpha"`) {
		t.Fatalf("MustJSON(...) = %q, want json payload", got)
	}
	if ContextBackground() == nil {
		t.Fatal("ContextBackground() returned nil")
	}
	token, err := RandomToken("join")
	if err != nil || !strings.HasPrefix(token, "join_") {
		t.Fatalf("RandomToken(...) = %q, %v", token, err)
	}
	id, err := RandomID("node")
	if err != nil || !strings.HasPrefix(id, "node_") {
		t.Fatalf("RandomID(...) = %q, %v", id, err)
	}
	if got := Hash("alpha"); got == "" {
		t.Fatal("Hash(alpha) returned empty string")
	}
	if got := PasswordHash("secret"); got == Hash("secret") || got == "" {
		t.Fatalf("PasswordHash(secret) = %q, want salted hash", got)
	}
	if got := MustID("evt"); !strings.HasPrefix(got, "evt_") {
		t.Fatalf("MustID(evt) = %q, want evt_ prefix", got)
	}
	if got := SQLNullString("alpha"); !got.Valid || got.String != "alpha" {
		t.Fatalf("SQLNullString(alpha) = %#v", got)
	}
	if got := SQLNullInt(7, true); !got.Valid || got.Int64 != 7 {
		t.Fatalf("SQLNullInt(7,true) = %#v", got)
	}
	if got := ISO(1000); got == "" || !strings.Contains(got, "1970-01-01T") || !strings.Contains(got, ":01") {
		t.Fatalf("ISO(1000) = %q", got)
	}
	if got := ISOPtr(sql.NullInt64{Int64: 1000, Valid: true}); got == nil || !strings.Contains(*got, "1970-01-01T") || !strings.Contains(*got, ":01") {
		t.Fatalf("ISOPtr(...) = %#v", got)
	}
	if got := ISOMillisPtr(1000); got == nil || !strings.Contains(*got, "1970-01-01T") || !strings.Contains(*got, ":01") {
		t.Fatalf("ISOMillisPtr(...) = %#v", got)
	}
	if err := WrapErr("prefix", errors.New("boom")); err == nil || !strings.Contains(err.Error(), "prefix: boom") {
		t.Fatalf("WrapErr(...) = %v, want wrapped error", err)
	}
	ctx := context.WithValue(context.Background(), NowContextKey{}, int64(42))
	if got := ContextNow(ctx); got != 42 {
		t.Fatalf("ContextNow(ctx) = %d, want 42", got)
	}
}

func TestWorkloadSchedulingHelpers(t *testing.T) {
	if !IsControlPlaneRole(" control-plane ") {
		t.Fatal("expected control-plane role to be recognized")
	}
	if IsControlPlaneRole("worker") {
		t.Fatal("did not expect worker role to be recognized as control-plane")
	}
	if !SchedulerReadyForWorkloads(true, "dry_run") {
		t.Fatal("expected dry_run scheduler status to be schedulable")
	}
	if SchedulerReadyForWorkloads(true, "not_ready") {
		t.Fatal("expected explicit not_ready scheduler status to override k8s ready")
	}
}
