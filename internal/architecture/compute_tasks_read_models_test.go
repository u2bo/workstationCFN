package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeTasksDoNotOwnReadModelAssemblers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_tasks.go")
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
			t.Fatalf("%s still owns compute task read-model assembler %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}
