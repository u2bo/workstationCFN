package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestKubectlExecutorDeployWaitsForRolloutStatus(t *testing.T) {
	binDir := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "kubectl.log")
	writeFakeKubectlForPlatform(t, binDir, logPath)

	result := KubectlExecutor{
		NewCommand:     commandFactoryWithPATH(t, binDir),
		MakeTempDir:    os.MkdirTemp,
		WriteFile:      os.WriteFile,
		RolloutTimeout: "300s",
	}.Deploy(KubectlDeployTarget{
		WorkloadName: "ollama-01",
		Namespace:    "workstation-system",
		Manifest:     "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: ollama-01\n",
	})

	if result.OK || result.Code != "KUBE_ROLLOUT_FAILED" {
		t.Fatalf("expected rollout failure after successful apply, got %+v", result)
	}
	rawLog, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read kubectl log: %v", err)
	}
	if !strings.Contains(string(rawLog), "apply") || !strings.Contains(string(rawLog), "rollout status deployment/ollama-01 -n workstation-system") {
		t.Fatalf("expected apply and rollout status commands, got %s", string(rawLog))
	}
}

func TestKubectlExecutorActionAndLogsUseExpectedCommands(t *testing.T) {
	binDir := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "kubectl.log")
	writeFakeKubectlForPlatform(t, binDir, logPath)

	executor := KubectlExecutor{
		NewCommand:     commandFactoryWithPATH(t, binDir),
		MakeTempDir:    os.MkdirTemp,
		WriteFile:      os.WriteFile,
		RolloutTimeout: "300s",
		Now: func() time.Time {
			return time.Date(2026, 6, 5, 12, 0, 0, 0, time.UTC)
		},
	}
	target := KubectlActionTarget{WorkloadName: "ollama-01", Namespace: "workstation-system"}

	if result := executor.Action("restart", target); !result.OK {
		t.Fatalf("expected restart action to succeed, got %+v", result)
	}
	lines := executor.Logs(target, 20)
	if len(lines) != 2 || lines[0].Source != "kubectl" || lines[0].Timestamp != "2026-06-05T12:00:00Z" || lines[1].Message != "line-2" {
		t.Fatalf("unexpected logs: %+v", lines)
	}

	rawLog, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read kubectl log: %v", err)
	}
	if !strings.Contains(string(rawLog), "rollout restart deployment/ollama-01 -n workstation-system") || !strings.Contains(string(rawLog), "logs deployment/ollama-01 -n workstation-system --tail 20") {
		t.Fatalf("expected restart and logs commands, got %s", string(rawLog))
	}
}

func commandFactoryWithPATH(t *testing.T, binDir string) func(args ...string) *exec.Cmd {
	t.Helper()
	commandPath := filepath.Join(binDir, "kubectl")
	if runtime.GOOS == "windows" {
		commandPath = filepath.Join(binDir, "kubectl.bat")
	}
	return func(args ...string) *exec.Cmd {
		return exec.Command(commandPath, args...)
	}
}

func writeFakeKubectlForPlatform(t *testing.T, binDir, logPath string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		path := filepath.Join(binDir, "kubectl.bat")
		content := "@echo off\r\n" +
			"echo %*>>\"" + logPath + "\"\r\n" +
			"if \"%1\"==\"apply\" echo deployment.apps/ollama-01 configured & exit /b 0\r\n" +
			"if \"%1\"==\"rollout\" if \"%2\"==\"status\" echo deployment \"ollama-01\" exceeded its progress deadline 1>&2 & exit /b 1\r\n" +
			"if \"%1\"==\"rollout\" if \"%2\"==\"restart\" echo deployment.apps/ollama-01 restarted & exit /b 0\r\n" +
			"if \"%1\"==\"logs\" echo line-1 && echo line-2 & exit /b 0\r\n" +
			"exit /b 0\r\n"
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatalf("write fake kubectl: %v", err)
		}
		return
	}
	path := filepath.Join(binDir, "kubectl")
	content := "#!/usr/bin/env bash\n" +
		"echo \"$*\" >>'" + logPath + "'\n" +
		"if [[ \"$1\" == \"apply\" ]]; then echo deployment.apps/ollama-01 configured; exit 0; fi\n" +
		"if [[ \"$1\" == \"rollout\" && \"$2\" == \"status\" ]]; then echo 'deployment \"ollama-01\" exceeded its progress deadline' >&2; exit 1; fi\n" +
		"if [[ \"$1\" == \"rollout\" && \"$2\" == \"restart\" ]]; then echo deployment.apps/ollama-01 restarted; exit 0; fi\n" +
		"if [[ \"$1\" == \"logs\" ]]; then echo line-1; echo line-2; exit 0; fi\n" +
		"exit 0\n"
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake kubectl: %v", err)
	}
}
