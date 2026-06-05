package platform

import (
	"context"
	"fmt"
	"os/exec"
	"path"
	"strings"
	"time"
)

type ComponentStatus struct {
	Key             string `json:"key"`
	Name            string `json:"name"`
	Type            string `json:"type"`
	Status          string `json:"status"`
	Required        bool   `json:"required"`
	VersionOrPath   string `json:"version_or_path"`
	Message         string `json:"message,omitempty"`
	CheckedAtMillis int64  `json:"checked_at"`
}

type ComponentDeps struct {
	NowMillis       func() int64
	PathExists      func(path string) error
	CommandVersion  func(ctx context.Context, command string, args ...string) (string, error)
	MigrationStatus func(ctx context.Context) (status string, message string, err error)
}

type componentDefinition struct {
	Key      string
	Name     string
	Type     string
	Required bool
	Path     string
	Command  string
	Args     []string
}

func CollectServerComponents(ctx context.Context, env RuntimeEnvironment, deps ComponentDeps) []ComponentStatus {
	deps = fillComponentDeps(deps)
	now := deps.NowMillis()
	items := make([]ComponentStatus, 0, 8)
	for _, def := range defaultComponentDefinitions(env) {
		items = append(items, collectComponent(ctx, def, deps, now))
	}
	status, message, err := deps.MigrationStatus(ctx)
	if err != nil {
		status = "warning"
		message = err.Error()
	}
	items = append(items, ComponentStatus{
		Key:             "database_migrations",
		Name:            "Database migrations",
		Type:            "database",
		Status:          normalizeComponentStatus(status),
		Required:        true,
		Message:         message,
		CheckedAtMillis: now,
	})
	items = append(items,
		staticComponent("service_templates", "Service templates", "template", false, "available", "builtin", now),
		staticComponent("task_templates", "Task templates", "template", false, "available", "builtin", now),
	)
	return items
}

func fillComponentDeps(deps ComponentDeps) ComponentDeps {
	if deps.NowMillis == nil {
		deps.NowMillis = func() int64 { return time.Now().UnixMilli() }
	}
	if deps.PathExists == nil {
		deps.PathExists = defaultPathExists
	}
	if deps.CommandVersion == nil {
		deps.CommandVersion = defaultCommandVersion
	}
	if deps.MigrationStatus == nil {
		deps.MigrationStatus = func(context.Context) (string, string, error) {
			return "available", "migration status check is not configured", nil
		}
	}
	return deps
}

func defaultComponentDefinitions(env RuntimeEnvironment) []componentDefinition {
	return []componentDefinition{
		{
			Key:      "frontend_assets",
			Name:     "Frontend assets",
			Type:     "asset",
			Required: true,
			Path:     env.StaticPublicDir,
		},
		{
			Key:      "linux_agent_binary",
			Name:     "Linux Agent binary",
			Type:     "agent",
			Required: true,
			Path:     path.Join(env.AgentDistributionDir, "workstation-agent-linux-amd64"),
		},
		{
			Key:      "windows_agent_binary",
			Name:     "Windows Agent binary",
			Type:     "agent",
			Required: true,
			Path:     path.Join(env.AgentDistributionDir, "workstation-agent-windows-amd64.exe"),
		},
		{
			Key:      "k3s",
			Name:     "k3s",
			Type:     "runtime",
			Required: true,
			Command:  "k3s",
			Args:     []string{"--version"},
		},
		{
			Key:      "kubectl",
			Name:     "kubectl",
			Type:     "runtime",
			Required: true,
			Command:  "kubectl",
			Args:     []string{"version", "--client"},
		},
	}
}

func collectComponent(ctx context.Context, def componentDefinition, deps ComponentDeps, now int64) ComponentStatus {
	item := ComponentStatus{
		Key:             def.Key,
		Name:            def.Name,
		Type:            def.Type,
		Required:        def.Required,
		CheckedAtMillis: now,
	}
	if def.Path != "" {
		item.VersionOrPath = def.Path
		if err := deps.PathExists(def.Path); err != nil {
			item.Status = "missing"
			item.Message = err.Error()
			return item
		}
		item.Status = "available"
		return item
	}
	if def.Command != "" {
		version, err := deps.CommandVersion(ctx, def.Command, def.Args...)
		if err != nil {
			item.Status = "missing"
			item.Message = err.Error()
			item.VersionOrPath = def.Command
			return item
		}
		item.Status = "available"
		item.VersionOrPath = firstLine(version)
		return item
	}
	item.Status = "available"
	return item
}

func staticComponent(key, name, componentType string, required bool, status string, versionOrPath string, checkedAt int64) ComponentStatus {
	return ComponentStatus{
		Key:             key,
		Name:            name,
		Type:            componentType,
		Status:          normalizeComponentStatus(status),
		Required:        required,
		VersionOrPath:   versionOrPath,
		CheckedAtMillis: checkedAt,
	}
}

func normalizeComponentStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "available", "missing", "warning", "installing", "unknown":
		return strings.ToLower(strings.TrimSpace(status))
	default:
		return "unknown"
	}
}

func firstLine(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	lines := strings.Split(value, "\n")
	return strings.TrimSpace(lines[0])
}

func defaultCommandVersion(ctx context.Context, command string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, command, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if len(output) > 0 {
			return "", fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
		}
		return "", err
	}
	return string(output), nil
}
