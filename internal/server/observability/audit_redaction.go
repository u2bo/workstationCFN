package observability

import (
	"encoding/json"
	"strings"
	"unicode"
)

const (
	auditRedactedValue    = "***"
	auditMaxJSONTextBytes = 4096
	auditMaxUserAgentLen  = 512
)

var auditSensitiveKeys = map[string]bool{
	"password":         true,
	"passwordhash":     true,
	"token":            true,
	"accesstoken":      true,
	"refreshtoken":     true,
	"jointoken":        true,
	"k3stoken":         true,
	"secret":           true,
	"apikey":           true,
	"privatekey":       true,
	"registrypassword": true,
	"authorization":    true,
	"cookie":           true,
}

func RedactAuditMap(input map[string]any) map[string]any {
	if input == nil {
		return map[string]any{}
	}
	output := make(map[string]any, len(input))
	for key, value := range input {
		if isAuditSensitiveKey(key) {
			output[key] = auditRedactedValue
			continue
		}
		output[key] = redactAuditValue(value)
	}
	return output
}

func MarshalRedactedAuditJSON(input map[string]any) (string, error) {
	data, err := json.Marshal(RedactAuditMap(input))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func TruncateAuditUserAgent(value string) string {
	return truncateAuditString(value, auditMaxUserAgentLen)
}

func redactAuditValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return RedactAuditMap(typed)
	case []any:
		output := make([]any, 0, len(typed))
		for _, item := range typed {
			output = append(output, redactAuditValue(item))
		}
		return output
	case string:
		return truncateAuditString(typed, auditMaxJSONTextBytes)
	default:
		return value
	}
}

func isAuditSensitiveKey(key string) bool {
	canonical := canonicalAuditKey(key)
	if auditSensitiveKeys[canonical] {
		return true
	}
	return strings.HasSuffix(canonical, "token") ||
		strings.HasSuffix(canonical, "password") ||
		strings.HasSuffix(canonical, "secret") ||
		strings.HasSuffix(canonical, "apikey") ||
		strings.HasSuffix(canonical, "privatekey")
}

func canonicalAuditKey(key string) string {
	var builder strings.Builder
	for _, r := range strings.TrimSpace(key) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(unicode.ToLower(r))
		}
	}
	return builder.String()
}

func truncateAuditString(value string, maxLen int) string {
	if maxLen <= 0 || len(value) <= maxLen {
		return value
	}
	if maxLen <= 3 {
		return value[:maxLen]
	}
	return value[:maxLen-3] + "..."
}
