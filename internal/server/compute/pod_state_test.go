package compute

import (
	"strings"
	"testing"
)

func TestParsePodJSONCapturesWaitingReasonAndMessage(t *testing.T) {
	snapshot, ok := ParsePodJSON([]byte(`{
		"items": [{
			"metadata": {"name": "ollama-pod"},
			"status": {
				"phase": "Pending",
				"containerStatuses": [{
					"ready": false,
					"restartCount": 0,
					"state": {
						"waiting": {
							"reason": "ContainerCreating",
							"message": "failed to pull image rancher/mirrored-pause:3.6: i/o timeout"
						}
					}
				}]
			}
		}]
	}`))

	if !ok || snapshot.PodName != "ollama-pod" || snapshot.Phase != "Pending" || snapshot.Reason != "ContainerCreating" || !strings.Contains(snapshot.Message, "i/o timeout") {
		t.Fatalf("expected waiting reason and message, got ok=%v snapshot=%+v", ok, snapshot)
	}
}

func TestParsePodJSONCapturesReadyConditionReasonWhenContainerIsRunning(t *testing.T) {
	snapshot, ok := ParsePodJSON([]byte(`{
		"items": [{
			"metadata": {"name": "embedding-pod"},
			"status": {
				"phase": "Running",
				"conditions": [{
					"type": "Ready",
					"status": "False",
					"reason": "ContainersNotReady",
					"message": "containers with unready status: [embedding]"
				}],
				"containerStatuses": [{
					"ready": false,
					"restartCount": 0,
					"state": {
						"running": {"startedAt": "2026-05-29T11:16:23Z"}
					}
				}]
			}
		}]
	}`))

	if !ok || snapshot.PodName != "embedding-pod" || snapshot.Phase != "Running" || snapshot.Ready || snapshot.Reason != "ContainersNotReady" || !strings.Contains(snapshot.Message, "unready") {
		t.Fatalf("expected ready condition reason and message, got ok=%v snapshot=%+v", ok, snapshot)
	}
}

func TestMergeTopMetricsParsesKubernetesCPUAndMemory(t *testing.T) {
	snapshot := PodSnapshot{}
	MergeTopMetrics(&snapshot, "embedding-pod 250m 512Mi")

	if snapshot.CPUUsagePercent != 25 {
		t.Fatalf("CPUUsagePercent=%v, want 25", snapshot.CPUUsagePercent)
	}
	if snapshot.MemoryUsedBytes != 512*1024*1024 {
		t.Fatalf("MemoryUsedBytes=%v, want %v", snapshot.MemoryUsedBytes, int64(512*1024*1024))
	}

	MergeTopMetrics(&snapshot, "embedding-pod 1 2Gi")
	if snapshot.CPUUsagePercent != 100 {
		t.Fatalf("CPUUsagePercent=%v, want 100", snapshot.CPUUsagePercent)
	}
	if snapshot.MemoryUsedBytes != 2*1024*1024*1024 {
		t.Fatalf("MemoryUsedBytes=%v, want %v", snapshot.MemoryUsedBytes, int64(2*1024*1024*1024))
	}
}
