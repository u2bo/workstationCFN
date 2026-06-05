package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeTasksReadAdapterDoesNotOwnModelOrJSONHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_tasks_read_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func computeTaskReservationFromRow(",
		"func computeTaskReservationSummary(",
		"func computeTaskReservationSummaryMap(",
		"func computeReservationFromRow(",
		"func computeTaskTemplateFromRow(",
		"func computeTaskTemplateRecordFromStore(",
		"func computeTaskReservationRecordFromStore(",
		"func jsonMap(",
		"func jsonAny(",
		"func jsonUnmarshal(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute task model/json helper %q; move it to dedicated adapters", path, forbidden)
		}
	}
}

func TestComputeTasksReadAdapterDoesNotOwnDetailAssemblerOrQueueReservationReads(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_tasks_read_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) computeTaskDetail(",
		"func (a *app) computeTaskFromRow(",
		"func (a *app) computeTaskQueuePosition(",
		"func computeTaskQueueWaitSeconds(",
		"func (a *app) activeComputeTaskReservation(",
		"func (a *app) computeTaskReservations(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns task-detail/queue/reservation read concern %q; move it to focused task read adapters", path, forbidden)
		}
	}
}
