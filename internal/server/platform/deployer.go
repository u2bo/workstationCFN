package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type KubectlDeployTarget struct {
	WorkloadName string
	Namespace    string
	Manifest     string
}

type KubectlActionTarget struct {
	WorkloadName string
	Namespace    string
}

type KubectlLogLine struct {
	Timestamp string
	Source    string
	Message   string
}

type KubectlDeployResult struct {
	OK      bool
	Code    string
	Message string
	Output  string
}

type KubectlExecutor struct {
	DryRun         bool
	NewCommand     func(args ...string) *exec.Cmd
	MakeTempDir    func(dir, pattern string) (string, error)
	WriteFile      func(name string, data []byte, perm os.FileMode) error
	RolloutTimeout string
	Now            func() time.Time
}

func (e KubectlExecutor) Deploy(target KubectlDeployTarget) KubectlDeployResult {
	if e.DryRun {
		return KubectlDeployResult{OK: true, Output: "dry-run: deployment applied"}
	}
	dir, err := e.makeTempDir("", "workstation-cfn-")
	if err != nil {
		return KubectlDeployResult{OK: false, Code: "TASK_FAILED", Message: err.Error()}
	}
	file := filepath.Join(dir, target.WorkloadName+".yaml")
	if err := e.writeFile(file, []byte(target.Manifest), 0o644); err != nil {
		return KubectlDeployResult{OK: false, Code: "TASK_FAILED", Message: err.Error()}
	}
	out, err := e.command("apply", "-f", file).CombinedOutput()
	if err != nil {
		return KubectlDeployResult{OK: false, Code: "KUBE_API_UNAVAILABLE", Message: strings.TrimSpace(string(out))}
	}
	applyOutput := strings.TrimSpace(string(out))
	rolloutOut, err := e.command("rollout", "status", "deployment/"+target.WorkloadName, "-n", target.Namespace, "--timeout", e.rolloutTimeout()).CombinedOutput()
	rolloutOutput := strings.TrimSpace(string(rolloutOut))
	if err != nil {
		return KubectlDeployResult{
			OK:      false,
			Code:    "KUBE_ROLLOUT_FAILED",
			Message: firstNonEmptyForPlatform(rolloutOutput, err.Error()),
			Output:  strings.TrimSpace(applyOutput + "\n" + rolloutOutput),
		}
	}
	return KubectlDeployResult{OK: true, Output: strings.TrimSpace(applyOutput + "\n" + rolloutOutput)}
}

func (e KubectlExecutor) Action(action string, target KubectlActionTarget) KubectlDeployResult {
	if e.DryRun {
		return KubectlDeployResult{OK: true, Output: "dry-run: " + action}
	}
	out, err := e.command(actionArgs(action, target)...).CombinedOutput()
	if err != nil {
		return KubectlDeployResult{OK: false, Code: "KUBE_ACTION_FAILED", Message: strings.TrimSpace(string(out))}
	}
	return KubectlDeployResult{OK: true, Output: strings.TrimSpace(string(out))}
}

func (e KubectlExecutor) Logs(target KubectlActionTarget, tail int) []KubectlLogLine {
	if e.DryRun {
		return nil
	}
	out, err := e.command("logs", "deployment/"+target.WorkloadName, "-n", target.Namespace, "--tail", strconv.Itoa(tail)).CombinedOutput()
	if err != nil {
		return nil
	}
	lines := []KubectlLogLine{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lines = append(lines, KubectlLogLine{
			Timestamp: e.now().Format(time.RFC3339Nano),
			Source:    "kubectl",
			Message:   line,
		})
	}
	return lines
}

func (e KubectlExecutor) command(args ...string) *exec.Cmd {
	if e.NewCommand != nil {
		return e.NewCommand(args...)
	}
	return NewKubectlCommand(args...)
}

func (e KubectlExecutor) makeTempDir(dir, pattern string) (string, error) {
	if e.MakeTempDir != nil {
		return e.MakeTempDir(dir, pattern)
	}
	return os.MkdirTemp(dir, pattern)
}

func (e KubectlExecutor) writeFile(name string, data []byte, perm os.FileMode) error {
	if e.WriteFile != nil {
		return e.WriteFile(name, data, perm)
	}
	return os.WriteFile(name, data, perm)
}

func (e KubectlExecutor) rolloutTimeout() string {
	if strings.TrimSpace(e.RolloutTimeout) != "" {
		return e.RolloutTimeout
	}
	return "300s"
}

func (e KubectlExecutor) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

func actionArgs(action string, target KubectlActionTarget) []string {
	switch action {
	case "delete":
		return []string{"delete", "deployment", target.WorkloadName, "-n", target.Namespace}
	case "restart":
		return []string{"rollout", "restart", "deployment/" + target.WorkloadName, "-n", target.Namespace}
	case "stop":
		return []string{"scale", "deployment/" + target.WorkloadName, "-n", target.Namespace, "--replicas=0"}
	default:
		return []string{"scale", "deployment/" + target.WorkloadName, "-n", target.Namespace, "--replicas=1"}
	}
}

func firstNonEmptyForPlatform(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
