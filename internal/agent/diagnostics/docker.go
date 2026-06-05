package diagnostics

import (
	"encoding/json"
)

func dockerDiagnostic(goos string, run CommandRunner) map[string]any {
	var firstError string
	for _, command := range dockerRuntimeCommands(goos) {
		output, err := run(command, "version", "--format", "{{.Server.Version}}")
		text := truncateText(CommandOutputString(output), 300)
		if err == nil {
			message := "Docker runtime available"
			if text != "" {
				message += " (server " + text + ")"
			}
			return map[string]any{"key": "runtime.docker", "status": "passing", "severity": "info", "message": message, "raw": map[string]any{"command": command, "output": text}}
		}
		if firstError == "" {
			firstError = err.Error()
			if text != "" {
				firstError += ": " + text
			}
		}
	}
	if goos == "windows" {
		probe := probeWindowsDockerDesktop(run)
		if probe.Detected {
			return map[string]any{
				"key":      "runtime.docker",
				"status":   "warning",
				"severity": "warning",
				"message":  "Docker Desktop detected, but Docker Engine is not reachable from the WorkstationCFNAgent service account",
				"raw":      map[string]any{"error": firstError, "docker_desktop": probe},
			}
		}
	}
	return map[string]any{"key": "runtime.docker", "status": "warning", "severity": "warning", "message": "docker unavailable or not configured", "raw": map[string]any{"error": firstError}}
}

func dockerRuntimeCommands(goos string) []string {
	commands := []string{"docker"}
	if goos == "windows" {
		commands = append(commands, `C:\Program Files\Docker\Docker\resources\bin\docker.exe`)
	}
	return commands
}

type windowsDockerDesktopProbe struct {
	Detected       bool     `json:"detected"`
	DockerCLI      string   `json:"docker_cli"`
	DesktopExe     bool     `json:"desktop_exe"`
	ServiceStatus  string   `json:"service_status"`
	ProcessRunning bool     `json:"process_running"`
	Pipes          []string `json:"pipes"`
}

func probeWindowsDockerDesktop(run CommandRunner) windowsDockerDesktopProbe {
	script := `$ErrorActionPreference='SilentlyContinue';` +
		`$cli=(Get-Command docker.exe -ErrorAction SilentlyContinue | Select-Object -First 1 -ExpandProperty Source);` +
		`$knownCli='C:\Program Files\Docker\Docker\resources\bin\docker.exe';` +
		`$desktopExe='C:\Program Files\Docker\Docker\Docker Desktop.exe';` +
		`$service=Get-Service -Name 'com.docker.service' -ErrorAction SilentlyContinue;` +
		`$process=Get-Process -Name 'Docker Desktop' -ErrorAction SilentlyContinue;` +
		`$pipes=@(); foreach ($pipe in @('docker_engine','dockerDesktopLinuxEngine')) { if (Test-Path "\\.\pipe\$pipe") { $pipes += $pipe } };` +
		`[pscustomobject]@{detected=[bool]($cli -or (Test-Path $knownCli) -or (Test-Path $desktopExe) -or $service -or $process -or $pipes.Count);docker_cli=if($cli){$cli}elseif(Test-Path $knownCli){$knownCli}else{''};desktop_exe=(Test-Path $desktopExe);service_status=if($service){[string]$service.Status}else{''};process_running=[bool]$process;pipes=$pipes} | ConvertTo-Json -Compress`
	output, err := run("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", "$OutputEncoding=[Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false); "+script)
	if err != nil {
		return windowsDockerDesktopProbe{}
	}
	var probe windowsDockerDesktopProbe
	_ = json.Unmarshal([]byte(CommandOutputString(output)), &probe)
	return probe
}
