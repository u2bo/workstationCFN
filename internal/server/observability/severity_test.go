package observability

import "testing"

func TestInferSeverityFromMessage(t *testing.T) {
	cases := map[string]string{
		"service failed to start": "error",
		"runtime error":           "error",
		"寮傚父":                     "error",
		"image pull warning":      "warning",
		"warn: slow response":     "warning",
		"health check passed":     "info",
		"":                        "info",
	}
	for input, expected := range cases {
		if got := InferSeverityFromMessage(input); got != expected {
			t.Fatalf("InferSeverityFromMessage(%q)=%q, want %q", input, got, expected)
		}
	}
}
