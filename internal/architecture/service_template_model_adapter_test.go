package architecture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceTemplateModelAdapterDoesNotOwnTemplateAssembly(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "service_template_model_adapter.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	source := string(data)
	for _, forbidden := range []string{
		"func templateFromStore(",
		"func templateFromRow(",
		"ServiceTemplateRecord{",
		"TemplateResponseFromRecord(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns template assembly concern %q; keep template response assembly in internal/server/services", path, forbidden)
		}
	}
}
