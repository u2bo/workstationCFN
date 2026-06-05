package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServicesHandlersDoesNotOwnTemplateAndDeployTaskHandlers(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "server", "services", "handlers.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func (h Handlers) HandleTemplates(",
		"func (h Handlers) HandleTemplateDetail(",
		"func (h Handlers) HandleDeployTasks(",
		"func (h Handlers) HandleDeployTaskDetail(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged service catalog/deploy-task handlers %q; move them to a focused services handler module", path, forbidden)
		}
	}
}
