package directory

import (
	"fmt"
	"regexp"
	"strings"
)

var filterPlaceholderPattern = regexp.MustCompile(`\{([a-zA-Z0-9_]+)\}`)

func EscapeFilterValue(value string) string {
	var builder strings.Builder
	for _, r := range value {
		switch r {
		case '*':
			builder.WriteString(`\2a`)
		case '(':
			builder.WriteString(`\28`)
		case ')':
			builder.WriteString(`\29`)
		case '\\':
			builder.WriteString(`\5c`)
		case 0:
			builder.WriteString(`\00`)
		default:
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func ApplyFilterTemplate(template string, values map[string]string) (string, error) {
	if strings.TrimSpace(template) == "" {
		return "", fmt.Errorf("ldap filter template is required")
	}
	var firstErr error
	result := filterPlaceholderPattern.ReplaceAllStringFunc(template, func(match string) string {
		if firstErr != nil {
			return match
		}
		name := strings.TrimSuffix(strings.TrimPrefix(match, "{"), "}")
		value, ok := values[name]
		if !ok {
			firstErr = fmt.Errorf("missing ldap filter placeholder value: %s", name)
			return match
		}
		return EscapeFilterValue(value)
	})
	if firstErr != nil {
		return "", firstErr
	}
	return result, nil
}
