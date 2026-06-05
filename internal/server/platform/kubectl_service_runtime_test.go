package platform

import "testing"

func TestKubectlServiceRuntimeBridgesDeployActionAndLogs(t *testing.T) {
	runtime := NewKubectlServiceRuntime(KubectlServiceRuntimeSettings{
		DryRun: true,
	})

	deploy := runtime.Deploy(KubectlServiceDeployInput{
		WorkloadName: "ollama-01",
		Namespace:    "workstation-system",
		Manifest:     "kind: Deployment",
	})
	if !deploy.OK || deploy.Output != "dry-run: deployment applied" {
		t.Fatalf("unexpected deploy result: %+v", deploy)
	}

	action := runtime.Action("restart", KubectlServiceTarget{
		WorkloadName: "ollama-01",
		Namespace:    "workstation-system",
	})
	if !action.OK || action.Output != "dry-run: restart" {
		t.Fatalf("unexpected action result: %+v", action)
	}

	if logs := runtime.Logs(KubectlServiceLogInput{
		WorkloadName: "ollama-01",
		Namespace:    "workstation-system",
		Tail:         20,
	}); len(logs) != 0 {
		t.Fatalf("expected dry-run logs to be empty, got %+v", logs)
	}
}
