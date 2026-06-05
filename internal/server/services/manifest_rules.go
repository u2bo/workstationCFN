package services

import (
	"strconv"
	"strings"
)

func ManifestHealthPath(templateType string, healthcheck map[string]any) string {
	path := strings.TrimSpace(stringValue(healthcheck["path"]))
	if path == "" {
		switch templateType {
		case "ollama":
			path = "/api/tags"
		default:
			path = "/health"
		}
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return path
}

func IsBGERuntimeTemplate(templateType string) bool {
	return templateType == "embedding" || templateType == "rerank"
}

func IndentYAMLBlock(value, prefix string) string {
	lines := strings.Split(value, "\n")
	for index, line := range lines {
		lines[index] = prefix + line
	}
	return strings.Join(lines, "\n")
}

type NodeSelectorInput struct {
	SchedulerStatus map[string]any
	K8sNodeName     string
	Hostname        string
	Name            string
	ServiceNodeID   string
}

func SchedulerNodeSelector(input NodeSelectorInput) string {
	selector := firstNonEmpty(
		strings.TrimSpace(stringValue(input.SchedulerStatus["node_name"])),
		strings.TrimSpace(input.K8sNodeName),
		strings.TrimSpace(input.Hostname),
		strings.TrimSpace(input.Name),
	)
	if selector == "" {
		selector = input.ServiceNodeID
	}
	return selector
}

func YAMLScalar(value string) string {
	if value == "" {
		return "\"\""
	}
	if strings.ContainsAny(value, "#{}[],'\"") || strings.Contains(value, " ") {
		return strconv.Quote(value)
	}
	return value
}
