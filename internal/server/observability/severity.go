package observability

import "strings"

func InferSeverityFromMessage(message string) string {
	normalized := strings.ToLower(strings.TrimSpace(message))
	switch {
	case strings.Contains(normalized, "failed"), strings.Contains(normalized, "error"), strings.Contains(normalized, "寮傚父"), strings.Contains(normalized, "澶辫触"):
		return "error"
	case strings.Contains(normalized, "warning"), strings.Contains(normalized, "warn"):
		return "warning"
	default:
		return "info"
	}
}
