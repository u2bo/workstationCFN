package compute

import (
	"reflect"
	"testing"
)

func TestTaskCPUUsesRequestedCoresWithDefault(t *testing.T) {
	if got := TaskCPU(map[string]any{"cpu_cores": 2}); got != "2" {
		t.Fatalf("TaskCPU()=%q, want %q", got, "2")
	}
	if got := TaskCPU(map[string]any{}); got != "1" {
		t.Fatalf("default TaskCPU()=%q, want %q", got, "1")
	}
}

func TestTaskMemoryUsesExplicitValueOrDefaultGi(t *testing.T) {
	if got := TaskMemory(map[string]any{"memory_limit": "12Gi"}); got != "12Gi" {
		t.Fatalf("TaskMemory()=%q, want %q", got, "12Gi")
	}
	if got := TaskMemory(map[string]any{"memory_gb": 8}); got != "8Gi" {
		t.Fatalf("TaskMemory()=%q, want %q", got, "8Gi")
	}
	if got := TaskMemory(map[string]any{}); got != "4Gi" {
		t.Fatalf("default TaskMemory()=%q, want %q", got, "4Gi")
	}
}

func TestTaskGPUCountOnlyAppliesToGPUDeviceType(t *testing.T) {
	if got := TaskGPUCount(map[string]any{"device_type": "cpu", "gpu_count": 2}); got != 0 {
		t.Fatalf("cpu TaskGPUCount()=%d, want 0", got)
	}
	if got := TaskGPUCount(map[string]any{"device_type": "gpu"}); got != 1 {
		t.Fatalf("default gpu TaskGPUCount()=%d, want 1", got)
	}
	if got := TaskGPUCount(map[string]any{"device_type": "gpu", "accelerator_count": 3}); got != 3 {
		t.Fatalf("gpu accelerator TaskGPUCount()=%d, want 3", got)
	}
}

func TestTaskGPUResourceNameUsesExplicitValueWithNvidiaDefault(t *testing.T) {
	if got := TaskGPUResourceName(map[string]any{"device_type": "gpu"}); got != "nvidia.com/gpu" {
		t.Fatalf("default gpu resource name=%q, want nvidia.com/gpu", got)
	}
	if got := TaskGPUResourceName(map[string]any{"device_type": "gpu", "gpu_runtime_resource_name": "amd.com/gpu"}); got != "amd.com/gpu" {
		t.Fatalf("explicit gpu resource name=%q, want amd.com/gpu", got)
	}
	if got := TaskGPUResourceName(map[string]any{"device_type": "cpu", "gpu_runtime_resource_name": "amd.com/gpu"}); got != "" {
		t.Fatalf("cpu resource name=%q, want empty", got)
	}
}

func TestTaskVolumesOnlyUsesAbsolutePaths(t *testing.T) {
	got := TaskVolumes(map[string]any{
		"input_source": "/data/input/../input",
		"output_dir":   "relative/output",
	})
	want := []map[string]any{
		{"name": "task-input", "host_path": "/data/input", "mount_path": "/data/input"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TaskVolumes()=%#v, want %#v", got, want)
	}
}

func TestCompactLinesTrimsAndDropsEmptyLines(t *testing.T) {
	got := CompactLines([]string{" first ", "", " \t", "second"})
	want := []string{"first", "second"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CompactLines()=%#v, want %#v", got, want)
	}
}

func TestTaskNodeSelectorUsesSchedulerThenNodeIdentityFallbacks(t *testing.T) {
	if got := TaskNodeSelector(NodeSelectorInput{
		NodeID:            "node-1",
		SchedulerNodeName: " scheduler-node ",
		K3sNodeName:       "k3s-node",
		Hostname:          "host-node",
		Name:              "display-node",
	}); got != "scheduler-node" {
		t.Fatalf("scheduler node selector=%q", got)
	}
	if got := TaskNodeSelector(NodeSelectorInput{
		NodeID:      "node-1",
		K3sNodeName: " k3s-node ",
		Hostname:    "host-node",
		Name:        "display-node",
	}); got != "k3s-node" {
		t.Fatalf("k3s node selector=%q", got)
	}
	if got := TaskNodeSelector(NodeSelectorInput{
		NodeID: "node-1",
		Name:   " display-node ",
	}); got != "display-node" {
		t.Fatalf("display name selector=%q", got)
	}
	if got := TaskNodeSelector(NodeSelectorInput{NodeID: " node-1 "}); got != "node-1" {
		t.Fatalf("node id selector=%q", got)
	}
	if got := TaskNodeSelector(NodeSelectorInput{}); got != "" {
		t.Fatalf("empty selector=%q", got)
	}
}

func TestTaskNodeSelectorForNodeUsesSchedulerStatusAndIdentityFallbacks(t *testing.T) {
	if got := TaskNodeSelectorForNode(NodeSelectorRecord{
		NodeID:          "node-1",
		SchedulerStatus: map[string]any{"node_name": "scheduler-node"},
		K3sNodeName:     "k3s-node",
		Hostname:        "host-1",
		Name:            "display-1",
	}); got != "scheduler-node" {
		t.Fatalf("selector=%q, want scheduler-node", got)
	}
	if got := TaskNodeSelectorForNode(NodeSelectorRecord{
		NodeID:      "node-2",
		K3sNodeName: "k3s-node",
		Hostname:    "host-2",
		Name:        "display-2",
	}); got != "k3s-node" {
		t.Fatalf("selector=%q, want k3s-node", got)
	}
}
