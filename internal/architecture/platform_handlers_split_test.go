package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlatformHandlersDoesNotOwnMergedPlanBuilders(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "server", "platform", "handlers.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func buildControlPlanePlan(",
		"func (h Handlers) buildAgentPlan(",
		"func defaultAgentPaths(",
		"func stepsForPlan(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged platform plan builder concern %q; move it to focused platform modules", path, forbidden)
		}
	}
}
