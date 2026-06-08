package compute

import "testing"

func TestPodWaitingTaskStateMapsKnownReasons(t *testing.T) {
	status, step, progress := PodWaitingTaskState("ImagePullBackOff")
	if status != "pulling" || step != "pulling image: ImagePullBackOff" || progress != 45 {
		t.Fatalf("image pull state=(%q,%q,%d)", status, step, progress)
	}

	status, step, progress = PodWaitingTaskState("Unschedulable")
	if status != "scheduling" || step != "waiting for scheduler: Unschedulable" || progress != 25 {
		t.Fatalf("unschedulable state=(%q,%q,%d)", status, step, progress)
	}
}

func TestPodWaitingTaskStateDefaultsToRunningWait(t *testing.T) {
	status, step, progress := PodWaitingTaskState("CrashLoopBackOff")
	if status != "running" || step != "waiting: CrashLoopBackOff" || progress != 55 {
		t.Fatalf("default state=(%q,%q,%d)", status, step, progress)
	}
}

func TestParseJobJSONReadsCountersAndTrueConditions(t *testing.T) {
	raw := []byte(`{
		"status": {
			"succeeded": 1,
			"failed": 0,
			"conditions": [
				{"type":"Failed","status":"False","reason":"Ignored","message":"ignored"},
				{"type":"Complete","status":"True","reason":"Completed","message":"done"}
			]
		}
	}`)
	got := ParseJobJSON(raw)
	if !got.Complete || got.Failed || got.Reason != "Completed" || got.Message != "done" {
		t.Fatalf("ParseJobJSON()=%+v", got)
	}
}

func TestParseJobJSONReadsFailedCondition(t *testing.T) {
	raw := []byte(`{"status":{"failed":1,"conditions":[{"type":"Failed","status":"True","reason":"ErrImagePull","message":"pull failed"}]}}`)
	got := ParseJobJSON(raw)
	if got.Complete || !got.Failed || got.Reason != "ErrImagePull" || got.Message != "pull failed" {
		t.Fatalf("ParseJobJSON()=%+v", got)
	}
}

func TestParseJobJSONReturnsZeroSnapshotForInvalidJSON(t *testing.T) {
	got := ParseJobJSON([]byte(`not json`))
	if got.Complete || got.Failed || got.Reason != "" || got.Message != "" {
		t.Fatalf("ParseJobJSON(invalid)=%+v", got)
	}
}

func TestK3sErrorCodeMapsKnownReasons(t *testing.T) {
	cases := map[string]string{
		"ImagePullBackOff":       "IMAGE_PULL_FAILED",
		"ErrImagePull":           "IMAGE_PULL_FAILED",
		"CONTEXT_CANCELED":       "CONTEXT_CANCELED",
		"KUBE_JOB_STATUS_FAILED": "KUBE_JOB_STATUS_FAILED",
		"Other":                  "TASK_FAILED",
	}
	for input, expected := range cases {
		if got := K3sErrorCode(input); got != expected {
			t.Fatalf("K3sErrorCode(%q)=%q, want %q", input, got, expected)
		}
	}
}
