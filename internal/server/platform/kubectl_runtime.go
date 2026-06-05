package platform

import (
	"bytes"
	"context"
	"os/exec"
	"time"
)

type KubectlCommandEnvironment struct {
	Env                   []string
	CurrentKubeconfig     string
	WorkstationKubeconfig string
	WorkingDir            string
	ExecutablePath        string
	FileExists            func(string) bool
}

func NewKubectlCommand(args ...string) *exec.Cmd {
	return NewKubectlCommandContext(context.Background(), KubectlCommandEnvironment{}, args...)
}

func NewKubectlCommandContext(ctx context.Context, env KubectlCommandEnvironment, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "kubectl", args...)
	if kubeconfig := kubectlCommandKubeconfigFallbackPath(env); kubeconfig != "" {
		cmd.Env = EnvWithValue(env.Env, "KUBECONFIG", kubeconfig)
	}
	return cmd
}

func RunCombinedOutputWithTimeout(timeout time.Duration, cmd *exec.Cmd) ([]byte, error, bool) {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return CombinedCommandOutput(stdout.Bytes(), stderr.Bytes()), err, false
	}
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-done:
		return CombinedCommandOutput(stdout.Bytes(), stderr.Bytes()), err, false
	case <-timer.C:
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		return nil, context.DeadlineExceeded, true
	}
}

func kubectlCommandKubeconfigFallbackPath(env KubectlCommandEnvironment) string {
	return KubeconfigFallbackPath(
		env.CurrentKubeconfig,
		env.WorkstationKubeconfig,
		KubeconfigCandidates(env.WorkingDir, env.ExecutablePath),
		env.FileExists,
	)
}
