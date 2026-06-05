package config

import "testing"

func TestNormalizeNodeType(t *testing.T) {
	cases := map[string]string{
		"":        "gpu",
		"cpu":     "cpu",
		"GPU":     "gpu",
		"npu":     "npu",
		"unknown": "gpu",
	}
	for input, expected := range cases {
		if got := NormalizeNodeType(input); got != expected {
			t.Fatalf("NormalizeNodeType(%q)=%q, want %q", input, got, expected)
		}
	}
}
