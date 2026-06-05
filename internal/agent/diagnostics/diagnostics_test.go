package diagnostics

import (
	"errors"
	"strings"
	"testing"
)

func TestK3sAgentDiagnosticReportsSchedulerState(t *testing.T) {
	active := k3sAgentDiagnostic("linux", func(command string, args ...string) ([]byte, error) {
		if command != "systemctl" || strings.Join(args, " ") != "is-active k3s-agent.service" {
			t.Fatalf("unexpected command %s %v", command, args)
		}
		return []byte("active\n"), nil
	})
	if active["status"] != "passing" {
		t.Fatalf("expected active k3s-agent to pass, got %+v", active)
	}

	skipped := k3sAgentDiagnostic("windows", func(command string, args ...string) ([]byte, error) {
		t.Fatalf("non-Linux should not run commands")
		return nil, nil
	})
	if skipped["status"] != "skipped" {
		t.Fatalf("expected Windows k3s check to be skipped, got %+v", skipped)
	}
}

func TestDockerDiagnosticUsesWindowsDockerDesktopBinaryWhenPathIsMissing(t *testing.T) {
	run := func(command string, args ...string) ([]byte, error) {
		if command == "docker" {
			return []byte("docker is not recognized"), errors.New("not found")
		}
		if strings.Contains(command, `Docker\Docker\resources\bin\docker.exe`) {
			return []byte("27.5.1\r\n"), nil
		}
		return nil, errors.New("unexpected command")
	}

	got := dockerDiagnostic("windows", run)
	if got["status"] != "passing" || !strings.Contains(got["message"].(string), "27.5.1") {
		t.Fatalf("expected Docker Desktop CLI fallback to pass, got %+v", got)
	}
}

func TestDockerDiagnosticExplainsWindowsDockerDesktopInstalledButEngineUnavailable(t *testing.T) {
	run := func(command string, args ...string) ([]byte, error) {
		if command == "docker" || strings.Contains(command, `Docker\Docker\resources\bin\docker.exe`) {
			return []byte("Cannot connect to the Docker daemon"), errors.New("engine unavailable")
		}
		if command == "powershell" {
			return []byte(`{"detected":true,"docker_cli":"C:\\Program Files\\Docker\\Docker\\resources\\bin\\docker.exe","desktop_exe":true,"service_status":"Running","process_running":true,"pipes":["dockerDesktopLinuxEngine"]}`), nil
		}
		return nil, errors.New("unexpected command")
	}

	got := dockerDiagnostic("windows", run)
	message := got["message"].(string)
	if got["status"] != "warning" || !strings.Contains(message, "Docker Desktop detected") || !strings.Contains(message, "service account") {
		t.Fatalf("expected installed-but-unreachable Docker Desktop warning, got %+v", got)
	}
}
