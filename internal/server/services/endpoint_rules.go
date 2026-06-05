package services

import (
	"fmt"
	"strings"
)

func ClusterURL(serviceName, namespace string, ports []map[string]any) string {
	if serviceName == "" || namespace == "" {
		return ""
	}
	var port int64
	if len(ports) > 0 {
		port = intValue(firstNonNil(ports[0]["container"], ports[0]["port"], ports[0]["host"]))
	}
	if port <= 0 {
		return ""
	}
	return fmt.Sprintf("http://%s.%s.svc.cluster.local:%d", serviceName, namespace, port)
}

func ContainerPort(templateType string, defaultPort int64, params map[string]any) int64 {
	if port := intValue(params["container_port"]); port > 0 {
		return port
	}
	switch templateType {
	case "ollama":
		return 11434
	case "openwebui":
		return 8080
	case "embedding":
		return 8000
	case "rerank":
		return 8001
	default:
		return HostPort(defaultPort, params)
	}
}

func HostPort(defaultPort int64, params map[string]any) int64 {
	return intValue(firstNonNil(params["web_port"], params["api_port"], params["port"], defaultPort))
}

func ImageVersion(image string) string {
	parts := strings.Split(image, ":")
	if len(parts) == 0 {
		return "latest"
	}
	return parts[len(parts)-1]
}

func SafeName(value string) string {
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
