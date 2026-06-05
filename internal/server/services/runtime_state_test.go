package services

import "testing"

func TestDeployResultMayStillBeProgressingOnlyForRolloutTimeouts(t *testing.T) {
	if DeployResultMayStillBeProgressing(DeployResult{OK: true, Code: "KUBE_ROLLOUT_FAILED", Message: "timed out waiting"}) {
		t.Fatal("successful deployment should not be treated as progressing")
	}
	if DeployResultMayStillBeProgressing(DeployResult{OK: false, Code: "OTHER", Message: "timed out waiting"}) {
		t.Fatal("non-rollout failure should not be treated as progressing")
	}
	if !DeployResultMayStillBeProgressing(DeployResult{OK: false, Code: "KUBE_ROLLOUT_FAILED", Message: "timed out waiting for rollout to finish"}) {
		t.Fatal("rollout timeout should still be considered progressing")
	}
	if !DeployResultMayStillBeProgressing(DeployResult{OK: false, Code: "KUBE_ROLLOUT_FAILED", Message: "rollout to finish"}) {
		t.Fatal("rollout finish message should still be considered progressing")
	}
}

func TestRuntimeSnapshotInProgress(t *testing.T) {
	cases := []RuntimeSnapshot{
		{Phase: "Pending", Reason: "ContainerCreating"},
		{Phase: "Running", Reason: "ContainersNotReady"},
		{Phase: "", Reason: ""},
		{Phase: "Pending", Reason: "ImagePullBackOff", Message: "pulling image"},
	}
	for _, snapshot := range cases {
		if !RuntimeSnapshotInProgress(snapshot) {
			t.Fatalf("snapshot should be in progress: %+v", snapshot)
		}
	}
	if RuntimeSnapshotInProgress(RuntimeSnapshot{Ready: true, Phase: "Running"}) {
		t.Fatal("ready snapshot should not be in progress")
	}
	if RuntimeSnapshotInProgress(RuntimeSnapshot{Phase: "Failed", Reason: "CrashLoopBackOff"}) {
		t.Fatal("crash loop should not be in progress")
	}
	if RuntimeSnapshotInProgress(RuntimeSnapshot{Phase: "Pending", Reason: "ImagePullBackOff", Message: "pull access denied"}) {
		t.Fatal("terminal image pull failure should not be in progress")
	}
}

func TestRuntimeSnapshotFailed(t *testing.T) {
	if RuntimeSnapshotFailed(RuntimeSnapshot{Ready: true, Reason: "CrashLoopBackOff"}) {
		t.Fatal("ready snapshot should not be failed")
	}
	for _, reason := range []string{"CrashLoopBackOff", "CreateContainerConfigError", "CreateContainerError", "InvalidImageName", "RunContainerError"} {
		if !RuntimeSnapshotFailed(RuntimeSnapshot{Reason: reason}) {
			t.Fatalf("%s should be failed", reason)
		}
	}
	if !RuntimeSnapshotFailed(RuntimeSnapshot{Reason: "ImagePullBackOff", Message: "manifest unknown"}) {
		t.Fatal("terminal image pull message should be failed")
	}
	if RuntimeSnapshotFailed(RuntimeSnapshot{Reason: "ImagePullBackOff", Message: "pulling image"}) {
		t.Fatal("nonterminal image pull should not be failed")
	}
}

func TestMessageLooksTerminalImagePullFailure(t *testing.T) {
	for _, message := range []string{
		"pull access denied for image",
		"authentication required",
		"unauthorized",
		"repository not found",
		"manifest unknown",
		"invalid reference format",
	} {
		if !MessageLooksTerminalImagePullFailure(message) {
			t.Fatalf("message should be terminal: %q", message)
		}
	}
	if MessageLooksTerminalImagePullFailure("still pulling layers") {
		t.Fatal("ordinary pull progress should not be terminal")
	}
}

func TestDeploymentProgressMessage(t *testing.T) {
	if got := DeploymentProgressMessage(RuntimeSnapshot{Reason: "ContainerCreating", Message: "creating"}, "fallback"); got != "ContainerCreating: creating" {
		t.Fatalf("DeploymentProgressMessage()=%q", got)
	}
	if got := DeploymentProgressMessage(RuntimeSnapshot{Phase: "Pending"}, "fallback"); got != "Pending: fallback" {
		t.Fatalf("DeploymentProgressMessage()=%q", got)
	}
	if got := DeploymentProgressMessage(RuntimeSnapshot{}, ""); got != "deploying" {
		t.Fatalf("DeploymentProgressMessage()=%q", got)
	}
}
