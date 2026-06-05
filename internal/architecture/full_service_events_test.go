package architecture

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFullDoesNotOwnServiceEventsResponseHelper(t *testing.T) {
	path := filepath.Join("..", "..", "cmd", "workstation-server", "full.go")
	source, ok := optionalSource(t, path)
	if !ok {
		return
	}
	for _, forbidden := range []string{
		"func (a *app) serviceEvents(",
		`"occurred_at": iso(record.OccurredAt)`,
	} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("%s still owns service event response concern %q; move it to internal/server/services", path, forbidden)
		}
	}
}
