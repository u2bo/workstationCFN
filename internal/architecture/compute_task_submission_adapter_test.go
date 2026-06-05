package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeTaskSubmissionAdapterDoesNotOwnHTTPErrorMapping(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_task_submission_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func computeTaskSubmissionHTTPError(",
		`case "QUEUE_POOL_CONFLICT", "POOL_NOT_ACTIVE", "NO_FEASIBLE_NODE", "TASK_NOT_QUEUED":`,
		`code = "VALIDATION_ERROR"`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute task submission HTTP error mapping concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeTaskRequestAdapterDoesNotOwnHTTPErrorMapping(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_task_request_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func computeTaskRequestAPIError(",
		`case "QUEUE_POOL_CONFLICT", "POOL_NOT_ACTIVE":`,
		`code = "VALIDATION_ERROR"`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns compute task request HTTP error mapping concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
