package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeHandlersDoesNotOwnMergedTaskResourceAndPolicyHandlers(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "server", "compute", "handlers.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (h TaskHandlers) HandleTemplates(",
		"func (h TaskHandlers) HandleOverview(",
		"func (h TaskHandlers) HandleValidate(",
		"func (h TaskHandlers) HandleTasks(",
		"func (h TaskHandlers) HandleTaskRoute(",
		"func (h QueueHandlers) HandleQueues(",
		"func (h QueueHandlers) HandleQueueRoute(",
		"func (h ReservationHandlers) HandleReservations(",
		"func (h ReservationHandlers) HandleNodeReservations(",
		"func (h PoolHandlers) HandlePools(",
		"func (h PoolHandlers) HandlePoolRoute(",
		"func (h PoolHandlers) handlePoolNodes(",
		"func (h QuotaHandlers) HandleQuotas(",
		"func (h QuotaHandlers) HandleQuotaRoute(",
		"func (h SchedulerPolicyHandlers) HandlePolicy(",
		"func (h SchedulerPolicyHandlers) writePolicy(",
		"func decodeSchedulerPolicyRequest(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged compute handler concern %q; move it to focused compute handler modules", path, forbidden)
		}
	}
}
