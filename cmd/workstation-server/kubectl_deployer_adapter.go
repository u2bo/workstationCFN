package main

import (
	"context"
	"os"
	"os/exec"

	serverplatform "workstation-cfn/internal/server/platform"
)

func newKubectlCommand(args ...string) *exec.Cmd {
	return newKubectlCommandContext(context.Background(), args...)
}

func newKubectlCommandContext(ctx context.Context, args ...string) *exec.Cmd {
	return serverplatform.NewKubectlCommandContext(ctx, kubectlCommandEnvironment(), args...)
}

func kubectlKubeconfigFallbackPath() string {
	return kubeconfigFromEnvironment(kubectlCommandEnvironment())
}

func kubectlKubeconfigCandidates() []string {
	cwd, _ := os.Getwd()
	executable, _ := os.Executable()
	return serverplatform.KubeconfigCandidates(cwd, executable)
}

func kubectlCommandEnvironment() serverplatform.KubectlCommandEnvironment {
	cwd, _ := os.Getwd()
	executable, _ := os.Executable()
	return serverplatform.KubectlCommandEnvironment{
		Env:                   os.Environ(),
		CurrentKubeconfig:     os.Getenv("KUBECONFIG"),
		WorkstationKubeconfig: os.Getenv("WORKSTATION_KUBECONFIG"),
		WorkingDir:            cwd,
		ExecutablePath:        executable,
		FileExists:            fileExists,
	}
}

func kubeconfigFromEnvironment(env serverplatform.KubectlCommandEnvironment) string {
	return serverplatform.KubeconfigFallbackPath(
		env.CurrentKubeconfig,
		env.WorkstationKubeconfig,
		serverplatform.KubeconfigCandidates(env.WorkingDir, env.ExecutablePath),
		env.FileExists,
	)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func envWithValue(env []string, key, value string) []string {
	return serverplatform.EnvWithValue(env, key, value)
}

func (d kubectlDeployer) Deploy(ctx deployContext) deployResult {
	result := d.kubectlRuntime().Deploy(serverplatform.KubectlServiceDeployInput{
		WorkloadName: ctx.Service.WorkloadName,
		Namespace:    ctx.Service.Namespace,
		Manifest:     renderManifest(ctx),
	})
	return deployResult{
		OK:      result.OK,
		Code:    result.Code,
		Message: result.Message,
		Output:  result.Output,
	}
}

func (d kubectlDeployer) Action(action string, service apiService) deployResult {
	result := d.kubectlRuntime().Action(action, serverplatform.KubectlServiceTarget{
		WorkloadName: service.WorkloadName,
		Namespace:    service.Namespace,
	})
	return deployResult{
		OK:      result.OK,
		Code:    result.Code,
		Message: result.Message,
		Output:  result.Output,
	}
}

func (d kubectlDeployer) Logs(service apiService, tail int) []apiLogLine {
	platformLines := d.kubectlRuntime().Logs(serverplatform.KubectlServiceLogInput{
		WorkloadName: service.WorkloadName,
		Namespace:    service.Namespace,
		Tail:         tail,
	})
	lines := make([]apiLogLine, 0, len(platformLines))
	for _, line := range platformLines {
		lines = append(lines, apiLogLine{
			Timestamp: line.Timestamp,
			Source:    line.Source,
			Message:   line.Message,
		})
	}
	return lines
}

func (d kubectlDeployer) kubectlRuntime() serverplatform.KubectlServiceRuntime {
	return serverplatform.NewKubectlServiceRuntime(serverplatform.KubectlServiceRuntimeSettings{
		DryRun:         d.dryRun || os.Getenv("WORKSTATION_DRY_RUN") == "1",
		NewCommand:     newKubectlCommand,
		MakeTempDir:    os.MkdirTemp,
		WriteFile:      os.WriteFile,
		RolloutTimeout: getenv("WORKSTATION_ROLLOUT_TIMEOUT", "300s"),
	})
}
