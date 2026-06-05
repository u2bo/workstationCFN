package iam

import "testing"

func TestSameStringSetIgnoresOrderButCountsDuplicates(t *testing.T) {
	if !SameStringSet([]string{"a", "b"}, []string{"b", "a"}) {
		t.Fatal("same set should match")
	}
	if SameStringSet([]string{"a", "a"}, []string{"a"}) {
		t.Fatal("duplicate counts should matter")
	}
	if SameStringSet([]string{"a"}, []string{"b"}) {
		t.Fatal("different values should not match")
	}
}

func TestUnknownPermissionCodesReturnsFirstUnknownCode(t *testing.T) {
	if got := UnknownPermissionCodes([]string{"a", "b"}, []string{"a", "b"}); len(got) != 0 {
		t.Fatalf("unexpected unknown codes: %+v", got)
	}
	got := UnknownPermissionCodes([]string{"a", "x", "y"}, []string{"a", "b"})
	if len(got) != 2 || got[0] != "x" || got[1] != "y" {
		t.Fatalf("unknown codes=%+v", got)
	}
}

func TestHasPermission(t *testing.T) {
	if !HasPermission([]string{"nodes:view", "services:view"}, "services:view") {
		t.Fatal("expected permission")
	}
	if HasPermission([]string{"nodes:view"}, "services:view") {
		t.Fatal("unexpected permission")
	}
}
