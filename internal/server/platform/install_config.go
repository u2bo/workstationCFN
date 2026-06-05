package platform

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func DefaultServerConfig(env RuntimeEnvironment) []ServerConfigItem {
	return []ServerConfigItem{
		stringConfig("public_base_url", env.PublicBaseURL, "runtime", true, false, "Platform external access URL."),
		stringConfig("data_dir", env.DataDir, "storage", false, false, "Container data directory."),
		stringConfig("database_path", env.DatabasePath, "storage", false, false, "SQLite database path."),
		stringConfig("logs_dir", env.LogsDir, "logging", true, true, "Server and runtime logs directory."),
		stringConfig("preflight_report_dir", env.PreflightReportDir, "storage", true, true, "Install preflight report directory."),
		stringConfig("image_registry", env.ImageRegistry, "source", true, true, "Default image registry."),
		stringConfig("model_source", env.ModelSource, "source", true, true, "Default model download source."),
		numberConfig("log_retention_days", "14", "logging", true, false, "Log retention days."),
		booleanConfig("install_report_retention_enabled", "true", "logging", true, false, "Whether install reports are retained."),
		booleanConfig("k3s_required", "true", "runtime", false, false, "k3s server is required for scheduling."),
		stringConfig("kubeconfig_path", env.KubeconfigPath, "runtime", false, false, "k3s kubeconfig path."),
		stringConfig("server_listen_addr", env.ServerListenAddr, "runtime", false, false, "Server listen address."),
		stringConfig("static_public_dir", env.StaticPublicDir, "runtime", false, false, "Static frontend assets directory."),
		stringConfig("agent_distribution_dir", env.AgentDistributionDir, "runtime", false, false, "Agent binary and script distribution directory."),
	}
}

func ValidateServerConfigPatch(existing []ServerConfigItem, patch map[string]string) ([]ServerConfigItem, []FieldError) {
	items := cloneServerConfigItems(existing)
	index := make(map[string]int, len(items))
	for i, item := range items {
		index[item.Key] = i
	}

	var errs []FieldError
	for key, rawValue := range patch {
		itemIndex, ok := index[key]
		if !ok {
			errs = append(errs, FieldError{Field: key, Code: "UNKNOWN_CONFIG_KEY", Message: "unknown server config key"})
			continue
		}
		item := items[itemIndex]
		if !item.Editable {
			errs = append(errs, FieldError{Field: key, Code: "READONLY_CONFIG_KEY", Message: "server config key is readonly"})
			continue
		}
		value, err := normalizeServerConfigValue(item, rawValue)
		if err != nil {
			errs = append(errs, FieldError{Field: key, Code: "INVALID_CONFIG_VALUE", Message: err.Error()})
			continue
		}
		if item.RequiresRestart {
			if value == item.Value {
				item.PendingValue = ""
			} else {
				item.PendingValue = value
			}
		} else {
			item.Value = value
			item.PendingValue = ""
		}
		items[itemIndex] = item
	}
	if len(errs) > 0 {
		return existing, errs
	}
	return items, nil
}

func HasPendingRestart(items []ServerConfigItem) bool {
	for _, item := range items {
		if item.PendingValue != "" {
			return true
		}
	}
	return false
}

func stringConfig(key, value, scope string, editable, requiresRestart bool, description string) ServerConfigItem {
	return ServerConfigItem{
		Key:             key,
		Value:           strings.TrimSpace(value),
		ValueType:       "string",
		Scope:           scope,
		Editable:        editable,
		RequiresRestart: requiresRestart,
		Description:     description,
	}
}

func numberConfig(key, value, scope string, editable, requiresRestart bool, description string) ServerConfigItem {
	item := stringConfig(key, value, scope, editable, requiresRestart, description)
	item.ValueType = "number"
	return item
}

func booleanConfig(key, value, scope string, editable, requiresRestart bool, description string) ServerConfigItem {
	item := stringConfig(key, strings.ToLower(value), scope, editable, requiresRestart, description)
	item.ValueType = "boolean"
	return item
}

func cloneServerConfigItems(items []ServerConfigItem) []ServerConfigItem {
	cloned := make([]ServerConfigItem, len(items))
	copy(cloned, items)
	return cloned
}

func normalizeServerConfigValue(item ServerConfigItem, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	switch item.ValueType {
	case "string":
		return trimmed, nil
	case "number":
		if _, err := strconv.ParseInt(trimmed, 10, 64); err != nil {
			return "", fmt.Errorf("%s must be a number", item.Key)
		}
		return trimmed, nil
	case "boolean":
		parsed, err := strconv.ParseBool(trimmed)
		if err != nil {
			return "", fmt.Errorf("%s must be a boolean", item.Key)
		}
		if parsed {
			return "true", nil
		}
		return "false", nil
	case "json":
		if !json.Valid([]byte(trimmed)) {
			return "", fmt.Errorf("%s must be valid json", item.Key)
		}
		return trimmed, nil
	default:
		return "", fmt.Errorf("%s has unsupported value type", item.Key)
	}
}
