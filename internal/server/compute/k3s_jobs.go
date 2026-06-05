package compute

import (
	"fmt"
	"strings"
)

func K3sJobName(taskID string, attempt int64) string {
	if attempt <= 0 {
		attempt = 1
	}
	shortID := strings.TrimPrefix(strings.TrimSpace(taskID), "ctask_")
	if shortID == "" {
		shortID = "task"
	}
	if len(shortID) > 16 {
		shortID = shortID[:16]
	}
	return fmt.Sprintf("wscfn-task-%s-%d", safeName(shortID), attempt)
}

func ExternalJobID(namespace, jobName string) string {
	return "k3s:" + namespace + ":" + jobName
}

func ParseExternalJobID(value string) (string, string, bool) {
	parts := strings.Split(value, ":")
	if len(parts) != 3 || parts[0] != "k3s" || parts[1] == "" || parts[2] == "" {
		return "", "", false
	}
	return parts[1], parts[2], true
}

func safeName(value string) string {
	value = strings.ToLower(value)
	builder := strings.Builder{}
	lastDash := false
	for _, r := range value {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			builder.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			builder.WriteRune('-')
			lastDash = true
		}
	}
	result := strings.Trim(builder.String(), "-")
	if result == "" {
		return "service"
	}
	if len(result) > 50 {
		return strings.Trim(result[:50], "-")
	}
	return result
}
