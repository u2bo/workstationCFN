package platform

import (
	"sort"
	"strings"
)

func LinuxDownloadAndRunCommand(scriptURL, tempName string, envVars map[string]string, args []string) string {
	tempPath := "/tmp/" + tempName
	command := "curl -fsSL " + ShellQuote(scriptURL) + " -o " + ShellQuote(tempPath) + " && sudo "
	if len(envVars) > 0 {
		command += "env " + ShellEnvAssignments(envVars) + " "
	}
	command += "bash " + ShellQuote(tempPath)
	if len(args) > 0 {
		command += " " + ShellArguments(args)
	}
	return command
}

func WindowsDownloadAndRunCommand(scriptURL, scriptName string, argSegments []string) string {
	run := "& powershell -NoProfile -ExecutionPolicy Bypass -File $script"
	if len(argSegments) > 0 {
		run += " " + strings.Join(argSegments, " ")
	}
	script := strings.Join([]string{
		"$script=Join-Path $env:TEMP " + PowerShellQuote(scriptName),
		"Invoke-WebRequest -UseBasicParsing " + PowerShellQuote(scriptURL) + " -OutFile $script",
		run,
	}, "; ")
	return "powershell -NoProfile -ExecutionPolicy Bypass -Command " + PowerShellQuote("& { "+script+" }")
}

func ShellEnvAssignments(values map[string]string) string {
	if len(values) == 0 {
		return ""
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+ShellQuote(values[key]))
	}
	return strings.Join(parts, " ")
}

func ShellArguments(values []string) string {
	if len(values) == 0 {
		return ""
	}
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, ShellQuote(value))
	}
	return strings.Join(parts, " ")
}

func BoolToFlag(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

func ValueOrDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func TargetFromKind(value string) string {
	switch value {
	case "control-plane":
		return "control plane"
	case "agent":
		return "agent"
	default:
		return value
	}
}

func EvidenceFilesForAgentAction(action string) []string {
	switch action {
	case "upgrade":
		return []string{"agent-upgrade-report.md", "agent-upgrade-report.json", "workstation-cfn-agent.log.tail.txt"}
	case "uninstall":
		return []string{"agent-uninstall-report.md", "agent-uninstall-report.json"}
	case "preflight":
		return []string{"agent-preflight-report.md", "agent-preflight-report.json", "control-plane-healthz.json"}
	default:
		return []string{"agent-preflight-report.md", "agent-install-report.md", "agent-install-report.json", "agent.log"}
	}
}
