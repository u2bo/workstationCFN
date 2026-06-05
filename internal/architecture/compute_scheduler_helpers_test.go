package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeSchedulerDoesNotOwnConfigurationResourceOrMappingHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_scheduler.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func defaultComputeSchedulerConfig(",
		"func (a *app) computeSchedulerConfig(",
		"func (a *app) countActiveComputeTasks(",
		"func (a *app) countActiveComputeTasksByNode(",
		"func (a *app) computeGovernanceAvailability(",
		"func (a *app) computeQueueGovernanceAvailability(",
		"func (a *app) nodeHasAccelerator(",
		"func parseComputeResourceRequest(",
		"func parseComputeCPUMilli(",
		"func parseComputeMemoryRequest(",
		"func parseComputeMemoryBytes(",
		"func (a *app) computeNodeCapacity(",
		"func (a *app) activeComputeReservationUsage(",
		"func (a *app) computeReservationAvailability(",
		"func computeNodeRecordFromStore(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute scheduler helper %q; move config/resource/mapping helpers to dedicated adapters", path, forbidden)
		}
	}
}

func TestComputeSchedulerDoesNotOwnPreviewFlowOrSharedSchedulerModels(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_scheduler.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"type computeResourceRequest struct {",
		"type computeNodeCapacity =",
		"type computeReservationUsage =",
		"type computeSchedulerConfig =",
		"type computeSchedulePreview =",
		"func (a *app) previewComputeSchedule(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns scheduler preview/model concern %q; move it to focused scheduler adapter files", path, forbidden)
		}
	}
}

func TestComputeSchedulerAdapterStaysAtSchedulerBridgeLayer(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_scheduler_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		t.Fatalf("%s is missing; compute scheduler bridge should stay consolidated at module level", path)
	}
	for _, forbidden := range []string{
		"FROM accelerators",
		"FROM node_metrics",
		"SELECT type, COUNT(*) FROM accelerators",
		"servernodes.IsControlPlaneRole(",
		"nodeSchedulerReadyForWorkloads(",
		"not in target compute pool",
		"control-plane node cannot run compute tasks",
		"node scheduling is disabled",
		"required accelerator not found",
		"global active task limit reached",
		"queue active task limit reached",
		"insufficient memory",
		"insufficient gpu",
		"insufficient npu",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s owns scheduler business concern %q; keep scheduling decisions in internal/server/compute", path, forbidden)
		}
	}
}
