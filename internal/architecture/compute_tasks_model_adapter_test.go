package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeTasksModelAdapterDoesNotOwnTemplateOrReservationResponseHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_tasks_model_adapter.go")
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
			t.Fatalf("%s still owns compute task model helper %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
