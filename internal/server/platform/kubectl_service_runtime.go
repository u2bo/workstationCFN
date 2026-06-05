package platform

import (
	"os"
	"os/exec"
)

type KubectlServiceTarget struct {
	WorkloadName string
	Namespace    string
}

type KubectlServiceDeployInput struct {
	WorkloadName string
	Namespace    string
	Manifest     string
}

type KubectlServiceLogInput struct {
	WorkloadName string
	Namespace    string
	Tail         int
}

type KubectlServiceRuntimeSettings struct {
	DryRun         bool
	NewCommand     func(args ...string) *exec.Cmd
	MakeTempDir    func(dir, pattern string) (string, error)
	WriteFile      func(name string, data []byte, perm os.FileMode) error
	RolloutTimeout string
}

type KubectlServiceRuntime struct {
	executor KubectlExecutor
}

func NewKubectlServiceRuntime(settings KubectlServiceRuntimeSettings) KubectlServiceRuntime {
	return KubectlServiceRuntime{
		executor: KubectlExecutor{
			DryRun:         settings.DryRun,
			NewCommand:     settings.NewCommand,
			MakeTempDir:    settings.MakeTempDir,
			WriteFile:      settings.WriteFile,
			RolloutTimeout: settings.RolloutTimeout,
		},
	}
}

func (r KubectlServiceRuntime) Deploy(input KubectlServiceDeployInput) KubectlDeployResult {
	return r.executor.Deploy(KubectlDeployTarget{
		WorkloadName: input.WorkloadName,
		Namespace:    input.Namespace,
		Manifest:     input.Manifest,
	})
}

func (r KubectlServiceRuntime) Action(action string, target KubectlServiceTarget) KubectlDeployResult {
	return r.executor.Action(action, KubectlActionTarget{
		WorkloadName: target.WorkloadName,
		Namespace:    target.Namespace,
	})
}

func (r KubectlServiceRuntime) Logs(input KubectlServiceLogInput) []KubectlLogLine {
	return r.executor.Logs(KubectlActionTarget{
		WorkloadName: input.WorkloadName,
		Namespace:    input.Namespace,
	}, input.Tail)
}
