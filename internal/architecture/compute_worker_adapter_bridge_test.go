package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeWorkerAdapterStaysAtWorkerBridgeLayer(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_worker_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"UPDATE compute_tasks",
		"INSERT INTO compute_task",
		"DELETE FROM compute_task",
		"servercompute.TaskMutations{",
		"servercompute.TaskProcessor{",
		"servercompute.NodeSelectorInput{",
		`stringValue(node.SchedulerStatus["node_name"])`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s owns non-bridge worker concern %q; keep worker business logic in internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeWorkerProcessorAdapterDoesNotOwnRawProcessorMutationOrSelectorAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_worker_processor_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.TaskMutations{",
		"servercompute.TaskProcessorConfig{",
		"servercompute.NodeSelectorInput{",
		`stringValue(node.SchedulerStatus["node_name"])`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns raw worker bridge assembly %q; move it into internal/server/compute helpers or focused bridge adapters", path, forbidden)
		}
	}
}
