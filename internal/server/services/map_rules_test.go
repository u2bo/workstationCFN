package services

import (
	"reflect"
	"testing"
)

func TestMergeMapsShallowCopiesAndOverrideWins(t *testing.T) {
	base := map[string]any{"a": 1, "b": 2}
	override := map[string]any{"b": 3, "c": 4}
	got := MergeMaps(base, override)
	want := map[string]any{"a": 1, "b": 3, "c": 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MergeMaps()=%#v, want %#v", got, want)
	}
	got["a"] = 99
	if base["a"] == 99 {
		t.Fatal("MergeMaps should return a new map")
	}
}

func TestMapValueReturnsMapOrEmptyMap(t *testing.T) {
	input := map[string]any{"ok": true}
	if got := MapValue(input); !reflect.DeepEqual(got, input) {
		t.Fatalf("MapValue(map)=%#v", got)
	}
	if got := MapValue(nil); len(got) != 0 {
		t.Fatalf("MapValue(nil)=%#v, want empty", got)
	}
	if got := MapValue("not-map"); len(got) != 0 {
		t.Fatalf("MapValue(non-map)=%#v, want empty", got)
	}
}

func TestCheckMapBuildsPassingOrFailingCheck(t *testing.T) {
	if got := CheckMap("node.online", true, "online", "offline"); !reflect.DeepEqual(got, map[string]any{"key": "node.online", "status": "passing", "message": "online"}) {
		t.Fatalf("CheckMap(pass)=%#v", got)
	}
	if got := CheckMap("node.online", false, "online", "offline"); !reflect.DeepEqual(got, map[string]any{"key": "node.online", "status": "failing", "message": "offline"}) {
		t.Fatalf("CheckMap(fail)=%#v", got)
	}
}
