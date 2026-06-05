package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	serverapp "workstation-cfn/internal/server/app"
)

func TestSPAIndexDisablesBrowserCache(t *testing.T) {
	publicDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(publicDir, "index.html"), []byte("<!doctype html><div id=\"root\"></div>"), 0o644); err != nil {
		t.Fatalf("write index: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	res := httptest.NewRecorder()
	serverapp.SPAHandler(publicDir).ServeHTTP(res, req)

	cacheControl := res.Header().Get("Cache-Control")
	for _, want := range []string{"no-store", "no-cache", "max-age=0"} {
		if !strings.Contains(cacheControl, want) {
			t.Fatalf("expected index cache-control to include %q, got %q", want, cacheControl)
		}
	}
	if got := res.Header().Get("Pragma"); got != "no-cache" {
		t.Fatalf("expected Pragma no-cache for index, got %q", got)
	}
}
