package compute

import (
	"encoding/json"
	"strings"
)

func JSONMap(raw string) map[string]any {
	result := map[string]any{}
	_ = JSONUnmarshal(raw, &result)
	return result
}

func JSONAny(raw string, fallback any) any {
	if strings.TrimSpace(raw) == "" {
		return fallback
	}
	var result any
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return fallback
	}
	return result
}

func JSONUnmarshal(raw string, target any) error {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return json.Unmarshal([]byte(raw), target)
}
