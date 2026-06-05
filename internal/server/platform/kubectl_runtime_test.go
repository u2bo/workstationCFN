package platform

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestNewKubectlCommandContextUsesWorkspaceKubeconfigFallback(t *testing.T) {
	root := t.TempDir()
	kubeconfig := filepath.Join(root, ".cache", "k3s-kubeconfig.yaml")
	if err := os.MkdirAll(filepath.Dir(kubeconfig), 0o755); err != nil {
		t.Fatalf("create kubeconfig dir: %v", err)
	}
	if err := os.WriteFile(kubeconfig, []byte("apiVersion: v1\n"), 0o600); err != nil {
		t.Fatalf("write kubeconfig: %v", err)
	}

	cmd := NewKubectlCommandContext(context.Background(), KubectlCommandEnvironment{
		Env:                   []string{},
		CurrentKubeconfig:     "",
		WorkstationKubeconfig: "",
		WorkingDir:            root,
		ExecutablePath:        filepath.Join(root, "bin", "workstation-server.exe"),
		FileExists: func(path string) bool {
			info, err := os.Stat(path)
			return err == nil && !info.IsDir()
		},
	}, "get", "nodes")

	if got := envValueForTest(cmd.Env, "KUBECONFIG"); got != kubeconfig {
		t.Fatalf("expected kubeconfig fallback %q, got env=%+v", kubeconfig, cmd.Env)
	}
}

func TestRunCombinedOutputWithTimeoutStopsHungCommand(t *testing.T) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command", "Start-Sleep -Milliseconds 400")

	started := time.Now()
	out, err, timedOut := RunCombinedOutputWithTimeout(75*time.Millisecond, cmd)
	elapsed := time.Since(started)

	if !timedOut {
		t.Fatalf("expected timeout, got timedOut=%v err=%v out=%q", timedOut, err, string(out))
	}
	if err == nil {
		t.Fatalf("expected deadline error on timeout")
	}
	if elapsed > time.Second {
		t.Fatalf("expected hung command to stop quickly, elapsed=%s", elapsed)
	}
}

func envValueForTest(env []string, key string) string {
	prefix := key + "="
	for _, entry := range env {
		if len(entry) > len(prefix) && entry[:len(prefix)] == prefix {
			return entry[len(prefix):]
		}
	}
	return ""
}
