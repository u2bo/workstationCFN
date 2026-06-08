package shared

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func NullInt(value sql.NullInt64) any {
	if value.Valid {
		return value.Int64
	}
	return nil
}

func NullFloat(value sql.NullFloat64) any {
	if value.Valid {
		return value.Float64
	}
	return nil
}

func NullStringValue(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}

func MapScan(target map[string]any, key string) sql.Scanner {
	var value sql.NullFloat64
	return scannerFunc(func(src any) error {
		if src == nil {
			target[key] = nil
			return nil
		}
		if err := value.Scan(src); err != nil {
			return err
		}
		target[key] = NullFloat(value)
		return nil
	})
}

type scannerFunc func(any) error

func (fn scannerFunc) Scan(src any) error {
	return fn(src)
}

func PercentAny(used, total any) any {
	u, okU := ToFloat(used)
	t, okT := ToFloat(total)
	if !okU || !okT || t <= 0 {
		return nil
	}
	return float64(int((u/t)*1000)) / 10
}

func AvgFloatFromMaps(items []map[string]any, key string) any {
	total := 0.0
	count := 0.0
	for _, item := range items {
		if value, ok := ToFloat(item[key]); ok {
			total += value
			count++
		}
	}
	if count == 0 {
		return nil
	}
	return Round1(total / count)
}

func Round1(value float64) float64 {
	return float64(int(value*10)) / 10
}

func Int64PtrValue(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func Float64PtrValue(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}

func FirstFloat(values map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		if value, ok := ToFloat(values[key]); ok {
			return value, true
		}
	}
	return 0, false
}

func ToFloat(value any) (float64, bool) {
	switch v := value.(type) {
	case nil:
		return 0, false
	case float64:
		return v, true
	case int64:
		return float64(v), true
	case int:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func IntValue(value any) int64 {
	switch v := value.(type) {
	case nil:
		return 0
	case int:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	case json.Number:
		i, _ := v.Int64()
		return i
	default:
		parsed, _ := strconv.ParseInt(fmt.Sprint(value), 10, 64)
		return parsed
	}
}

func OptionalInt64Value(value any) *int64 {
	switch v := value.(type) {
	case nil:
		return nil
	case int:
		result := int64(v)
		return &result
	case int64:
		result := v
		return &result
	case float64:
		result := int64(v)
		return &result
	case json.Number:
		result, err := v.Int64()
		if err != nil {
			return nil
		}
		return &result
	case string:
		text := strings.TrimSpace(v)
		if text == "" {
			return nil
		}
		result, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return nil
		}
		return &result
	default:
		text := strings.TrimSpace(fmt.Sprint(value))
		if text == "" {
			return nil
		}
		result, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return nil
		}
		return &result
	}
}

func NumberValue(value any) float64 {
	if f, ok := ToFloat(value); ok {
		return f
	}
	parsed, _ := strconv.ParseFloat(fmt.Sprint(value), 64)
	return parsed
}

func OptionalFloat64Value(value any) *float64 {
	switch v := value.(type) {
	case nil:
		return nil
	case float64:
		result := v
		return &result
	case int64:
		result := float64(v)
		return &result
	case int:
		result := float64(v)
		return &result
	case json.Number:
		result, err := v.Float64()
		if err != nil {
			return nil
		}
		return &result
	case string:
		text := strings.TrimSpace(v)
		if text == "" {
			return nil
		}
		result, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil
		}
		return &result
	default:
		text := strings.TrimSpace(fmt.Sprint(value))
		if text == "" {
			return nil
		}
		result, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil
		}
		return &result
	}
}

func BoolValue(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		text := strings.ToLower(strings.TrimSpace(v))
		return text == "true" || text == "1" || text == "yes"
	case int:
		return v != 0
	case int64:
		return v != 0
	case float64:
		return v != 0
	default:
		return false
	}
}

func StringSliceValue(value any) []string {
	switch v := value.(type) {
	case nil:
		return nil
	case []string:
		return append([]string{}, v...)
	case []any:
		result := make([]string, 0, len(v))
		for _, item := range v {
			text := strings.TrimSpace(StringValue(item))
			if text != "" {
				result = append(result, text)
			}
		}
		return result
	default:
		text := strings.TrimSpace(StringValue(value))
		if text == "" {
			return nil
		}
		return []string{text}
	}
}

func StringValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

func StringDefault(value any, fallback string) string {
	text := StringValue(value)
	if text == "" {
		return fallback
	}
	return text
}

func FirstNonNil(values ...any) any {
	for _, value := range values {
		if value != nil && value != "" {
			return value
		}
	}
	return nil
}

func FirstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func IsControlPlaneRole(role string) bool {
	return strings.EqualFold(strings.TrimSpace(role), "control-plane")
}

func SchedulerReadyForWorkloads(k8sReady bool, schedulerStatus string) bool {
	status := strings.ToLower(strings.TrimSpace(schedulerStatus))
	if status == "" {
		return k8sReady
	}
	return status == "ready" || status == "dry_run"
}
