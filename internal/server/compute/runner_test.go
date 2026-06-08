package compute

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestK3sJobRunnerRunWaitsForCompletionAndCollectsLogs(t *testing.T) {
	binDir := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "kubectl.log")
	kubectlPath := writeFakeKubectl(t, binDir, logPath)
	t.Setenv("KUBECTL_LOG", logPath)
	t.Setenv("WORKSTATION_DRY_RUN", "")

	runner := K3sJobRunner{
		Timeout:      2 * time.Second,
		PollInterval: 10 * time.Millisecond,
		NewCommand: func(ctx context.Context, args ...string) *exec.Cmd {
			return exec.CommandContext(ctx, kubectlPath, args...)
		},
	}
	result := runner.Run(context.Background(), RunSpec{
		TaskID:       "ctask_abc123",
		RunID:        "crun_001",
		Attempt:      1,
		TemplateID:   "ctpl_embedding_batch",
		TaskType:     "embedding_batch",
		NodeID:       "node_gpu_01",
		NodeSelector: "gpu-worker-01",
		Image:        "workstation/bge-m3-embedding:latest",
		Parameters:   map[string]any{"output_dir": "/data/output/embeddings"},
		ResourceRequest: map[string]any{
			"device_type": "gpu",
			"gpu_count":   1,
		},
	})
	if !result.OK || result.ExternalJobID != "k3s:workstation-tasks:wscfn-task-abc123-1" {
		t.Fatalf("expected completed k3s job result, got %+v", result)
	}
	if result.Result["pod_name"] != "wscfn-task-abc123-1-pod" {
		t.Fatalf("expected pod metadata in result, got %+v", result.Result)
	}
	if !containsLine(result.Logs, "batch complete") {
		t.Fatalf("expected kubectl logs in runner result, got %+v", result.Logs)
	}
	rawLog, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read kubectl log: %v", err)
	}
	logText := string(rawLog)
	for _, want := range []string{
		"apply -f",
		"get job wscfn-task-abc123-1 -n workstation-tasks -o json",
		"get pods -n workstation-tasks -l workstation.cfn/task-id=ctask_abc123 -o json",
		"logs job/wscfn-task-abc123-1 -n workstation-tasks --tail 200",
	} {
		if !strings.Contains(logText, want) {
			t.Fatalf("expected kubectl command %q in log, got:\n%s", want, logText)
		}
	}
}

func TestK3sJobRunnerRefreshMapsCompletedJob(t *testing.T) {
	binDir := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "kubectl.log")
	kubectlPath := writeFakeKubectl(t, binDir, logPath)
	t.Setenv("KUBECTL_LOG", logPath)
	t.Setenv("WORKSTATION_DRY_RUN", "")

	runner := K3sJobRunner{
		NewCommand: func(ctx context.Context, args ...string) *exec.Cmd {
			return exec.CommandContext(ctx, kubectlPath, args...)
		},
	}
	result := runner.Refresh(context.Background(), "k3s:workstation-tasks:wscfn-task-abc123-1")
	if !result.OK || !result.Terminal || result.Status != "succeeded" {
		t.Fatalf("expected refresh to return terminal succeeded job, got %+v", result)
	}
	if result.Result["pod_name"] != "wscfn-task-abc123-1-pod" || result.Result["namespace"] != "workstation-tasks" {
		t.Fatalf("expected k3s metadata in refresh result, got %+v", result.Result)
	}
	if !containsLine(result.Logs, "batch complete") {
		t.Fatalf("expected kubectl logs in refresh result, got %+v", result.Logs)
	}
}

func TestFakeJobRunnerSubmitReturnsTerminalOutcome(t *testing.T) {
	runner := FakeJobRunner{}

	success := runner.Submit(context.Background(), RunSpec{
		TaskID:     "ctask_success",
		RunID:      "crun_success",
		TemplateID: "ctpl_embedding_batch",
		NodeID:     "node_1",
		Parameters: map[string]any{"output_dir": "/data/output"},
	})
	if !success.OK || !success.Terminal || success.Status != "succeeded" {
		t.Fatalf("expected fake submit success to be terminal succeeded, got %+v", success)
	}

	failure := runner.Submit(context.Background(), RunSpec{
		TaskID:     "ctask_failure",
		RunID:      "crun_failure",
		TemplateID: "ctpl_rerank_batch",
		NodeID:     "node_1",
		Parameters: map[string]any{"simulate_failure": true},
	})
	if failure.OK || !failure.Terminal || failure.Status != "failed" || failure.ErrorCode != "SIMULATED_FAILURE" {
		t.Fatalf("expected fake submit failure to be terminal simulated failure, got %+v", failure)
	}
}

func writeFakeKubectl(t *testing.T, dir, logPath string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		path := filepath.Join(dir, "kubectl.bat")
		content := "@echo off\r\n" +
			"echo %*>>\"%KUBECTL_LOG%\"\r\n" +
			"if \"%1\"==\"apply\" echo job.batch/wscfn-task-abc123-1 created & exit /b 0\r\n" +
			"if \"%1\"==\"get\" if \"%2\"==\"job\" echo {\"status\":{\"conditions\":[{\"type\":\"Complete\",\"status\":\"True\",\"reason\":\"Completed\",\"message\":\"batch complete\"}],\"succeeded\":1}} & exit /b 0\r\n" +
			"if \"%1\"==\"get\" if \"%2\"==\"pods\" echo {\"items\":[{\"metadata\":{\"name\":\"wscfn-task-abc123-1-pod\"},\"status\":{\"phase\":\"Succeeded\",\"containerStatuses\":[{\"ready\":false,\"restartCount\":0}]}}]} & exit /b 0\r\n" +
			"if \"%1\"==\"logs\" echo batch complete & exit /b 0\r\n" +
			"if \"%1\"==\"delete\" echo job.batch \"wscfn-task-abc123-1\" deleted & exit /b 0\r\n" +
			"exit /b 0\r\n"
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatalf("write fake kubectl: %v", err)
		}
		return path
	}
	script := `#!/bin/sh
set -eu
printf '%s\n' "$*" >> "$KUBECTL_LOG"
cmd="$1"
shift
case "$cmd" in
  apply)
    printf 'job.batch/wscfn-task-abc123-1 created\n'
    ;;
  get)
    if [ "$1" = "job" ]; then
      cat <<'JSON'
{"status":{"succeeded":1,"conditions":[{"type":"Complete","status":"True","reason":"Completed","message":"batch complete"}]}}
JSON
    else
      cat <<'JSON'
{"items":[{"metadata":{"name":"wscfn-task-abc123-1-pod"},"status":{"phase":"Succeeded"}}]}
JSON
    fi
    ;;
  logs)
    printf 'batch complete\n'
    ;;
  delete)
    printf 'job.batch "wscfn-task-abc123-1" deleted\n'
    ;;
  *)
    printf 'unexpected command: %s\n' "$cmd" >&2
    exit 1
    ;;
esac
`
	path := filepath.Join(dir, "kubectl")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake kubectl: %v", err)
	}
	return path
}

func containsLine(lines []string, want string) bool {
	for _, line := range lines {
		if strings.Contains(line, want) {
			return true
		}
	}
	return false
}
