package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestServerDoesNotOwnRemainingHTTPOrModelHelpers(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func templateFromStore(",
		"func templateFromRow(",
		"func (a *app) serviceFromStore(",
		"func nodeRecordToDB(",
		"func isoMillisPtrValue(",
		"func sqlNullIntPtrValue(",
		"func writeJSON(",
		"func writeJSONStatus(",
		"func writeError(",
		"func decodeJSON(",
		"func nodeStatuses(",
		"func nullString(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns remaining helper %q; move it to a dedicated adapter/module", path, forbidden)
		}
	}
}

func TestServerDoesNotOwnSharedTypeBuckets(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"type apiUser =",
		"type apiTemplate struct {",
		"type apiError struct {",
		"type envelope struct {",
		"type httpError struct {",
		"type sqlScanner interface {",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns shared type bucket %q; move it to a focused compatibility file", path, forbidden)
		}
	}
}

func TestServerServiceModelsAdapterDoesNotOwnTemplateAndServiceAssemblyTogether(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "server_service_models_adapter.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func templateFromStore(",
		"func templateFromRow(",
		"func (a *app) serviceFromStore(",
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns template and service model assembly concern %q; move it to focused service model adapters", path, forbidden)
		}
	}
}
