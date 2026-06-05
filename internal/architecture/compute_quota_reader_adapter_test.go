package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeQuotaDetailAdapterDoesNotOwnQuotaReadEntries(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quota_detail_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) listComputeQuotas(",
		"func (a *app) computeQuotaDetail(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns quota read entry concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeQuotaReadModelAdapterDoesNotOwnQuotaAssembler(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quota_read_model_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) computeQuotaFromRow(",
		"serveriam.GetUserSummary(",
		"servercompute.GetComputeQueue(",
		"servercompute.GetComputePool(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns quota assembler concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}

func TestComputeQuotaUsageReadAdapterDoesNotOwnQuotaUsageExpansion(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "compute_quota_usage_read_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) computeQuotaUsageForPolicy(",
		"func (a *app) computeQuotaBlockedTasks(",
		"servercompute.ListQuotaBlockedComputeTasks(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns quota usage/blocked-task expansion concern %q; move it to internal/server/compute", path, forbidden)
		}
	}
}
