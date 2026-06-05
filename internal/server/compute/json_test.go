package compute

import (
	"reflect"
	"testing"
)

func TestJSONMapParsesObjectOrReturnsEmptyMap(t *testing.T) {
	if got := JSONMap(`{"name":"task","priority":5}`); got["name"] != "task" || got["priority"] != float64(5) {
		t.Fatalf("JSONMap(valid)=%#v", got)
	}
	if got := JSONMap(``); len(got) != 0 {
		t.Fatalf("JSONMap(blank)=%#v, want empty", got)
	}
	if got := JSONMap(`not json`); len(got) != 0 {
		t.Fatalf("JSONMap(invalid)=%#v, want empty", got)
	}
}

func TestJSONAnyUsesFallbackForBlankOrInvalidJSON(t *testing.T) {
	fallback := map[string]any{"ok": true}
	if got := JSONAny("", fallback); !reflect.DeepEqual(got, fallback) {
		t.Fatalf("JSONAny(blank)=%#v, want %#v", got, fallback)
	}
	if got := JSONAny("not json", fallback); !reflect.DeepEqual(got, fallback) {
		t.Fatalf("JSONAny(invalid)=%#v, want %#v", got, fallback)
	}
	if got := JSONAny(`[1,2]`, []any{}); !reflect.DeepEqual(got, []any{float64(1), float64(2)}) {
		t.Fatalf("JSONAny(valid)=%#v", got)
	}
}

func TestJSONUnmarshalTreatsBlankAsNoop(t *testing.T) {
	target := map[string]any{"existing": "value"}
	if err := JSONUnmarshal("", &target); err != nil {
		t.Fatalf("JSONUnmarshal(blank) unexpected error: %v", err)
	}
	if target["existing"] != "value" {
		t.Fatalf("blank JSON should not mutate target: %#v", target)
	}
	if err := JSONUnmarshal(`{"next":"value"}`, &target); err != nil {
		t.Fatalf("JSONUnmarshal(valid) unexpected error: %v", err)
	}
	if target["next"] != "value" {
		t.Fatalf("JSONUnmarshal(valid) target=%#v", target)
	}
}
