package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAPIModelsAdapterDoesNotOwnMergedNodeServiceLogModels(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "api_models.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"type apiNode struct {",
		"type apiService struct {",
		"type apiLogLine struct {",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns merged API model concern %q; split it into focused model files", path, forbidden)
		}
	}
}
