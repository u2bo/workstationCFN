package diagnostics

import "strings"

func k3sAgentDiagnostic(goos string, run CommandRunner) map[string]any {
	if goos != "linux" {
		return map[string]any{"key": "scheduler.k3s_agent", "status": "skipped", "severity": "info", "message": "k3s agent service check skipped for non-Linux nodes"}
	}
	output, err := run("systemctl", "is-active", "k3s-agent.service")
	text := CommandOutputString(output)
	if err == nil && strings.TrimSpace(text) == "active" {
		return map[string]any{"key": "scheduler.k3s_agent", "status": "passing", "severity": "info", "message": "k3s agent service active", "raw": map[string]any{"output": text}}
	}
	message := "k3s agent service is not active"
	raw := map[string]any{"output": text}
	if err != nil {
		raw["error"] = err.Error()
	}
	return map[string]any{"key": "scheduler.k3s_agent", "status": "warning", "severity": "warning", "message": message, "raw": raw}
}
