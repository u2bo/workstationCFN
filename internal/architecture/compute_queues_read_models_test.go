package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQueuesDoNotOwnReadModelAssemblers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_queues.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) listComputeQueues(",
		"func (a *app) computeQueueDetail(",
		"func (a *app) computeQueueSummary(",
		"func computeQueueFromRow(",
		"func (a *app) computeQueueTasksByStatus(",
		"func (a *app) computeQueueActiveTasks(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute queue read-model helper %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}

func TestComputeQueuesReadAdapterDoesNotOwnDetailSummaryOrTaskReadHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_queues_read_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) listComputeQueues(",
		"func (a *app) computeQueueDetail(",
		"func (a *app) computeQueueSummary(",
		"func computeQueueFromRow(",
		"func (a *app) computeQueueTasksByStatus(",
		"func (a *app) computeQueueActiveTasks(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns queue detail/summary/task read concern %q; move it to focused queue read adapters", path, forbidden)
		}
	}
}

func TestComputeQueueDetailAdapterDoesNotOwnQueueStoreWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_queue_detail_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.ListComputeQueues(a.sqlDB",
		"servercompute.GetComputeQueue(a.sqlDB",
		"servercompute.ComputeQueueWaitingReasonSummary(a.sqlDB",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns queue detail store workflow %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeQueueReadModelAdapterDoesNotOwnQueueSummaryAssemblyWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_queue_read_model_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.ComputeQueueTaskStatusSummary(a.sqlDB",
		"servercompute.ListActiveReservationsForQueue(a.sqlDB",
		"servercompute.ComputePoolName(a.sqlDB",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns queue summary assembly workflow %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeQueueTaskReadAdapterDoesNotOwnQueueTaskReadWorkflow(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_queue_task_read_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"servercompute.ListTasksByQueueAndStatus(a.sqlDB",
		"servercompute.ListActiveTasksByQueue(a.sqlDB",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns queue task read workflow %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
