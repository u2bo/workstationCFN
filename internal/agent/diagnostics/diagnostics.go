package diagnostics

func Collect(goos string, run CommandRunner) []map[string]any {
	if run == nil {
		run = RunCommand
	}
	return []map[string]any{
		dockerDiagnostic(goos, run),
		k3sAgentDiagnostic(goos, run),
		commandCheckWithRunner("runtime.kubectl", "kubectl", []string{"version", "--client"}, "kubectl available", run),
		commandCheckWithRunner("accelerator.nvidia", "nvidia-smi", []string{"--query-gpu=name", "--format=csv,noheader"}, "NVIDIA tooling available", run),
		commandCheckWithRunner("accelerator.ascend", "npu-smi", []string{"info"}, "Ascend NPU tooling available", run),
	}
}
