package compute

import (
	"encoding/json"
	"strings"
)

func RequiredParamsPresent(schemaJSON string, parameters map[string]any) bool {
	var schema []map[string]any
	if strings.TrimSpace(schemaJSON) != "" {
		if err := json.Unmarshal([]byte(schemaJSON), &schema); err != nil {
			return false
		}
	}
	for _, item := range schema {
		if !BoolValue(item["required"]) {
			continue
		}
		key := stringValue(item["key"])
		if key == "" || stringValue(parameters[key]) == "" {
			return false
		}
	}
	return true
}
