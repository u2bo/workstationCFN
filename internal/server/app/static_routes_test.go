package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileHandlerServesConfiguredContentType(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "install-agent.sh")
	if err := os.WriteFile(filePath, []byte("#!/usr/bin/env bash\necho ok\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/install-agent.sh", nil)
	FileHandler(filePath, "text/x-shellscript; charset=utf-8").ServeHTTP(rec, req)

	if got := rec.Header().Get("content-type"); got != "text/x-shellscript; charset=utf-8" {
		t.Fatalf("content-type=%q", got)
	}
	if !strings.Contains(rec.Body.String(), "echo ok") {
		t.Fatalf("unexpected body=%q", rec.Body.String())
	}
}

func TestWorkspaceFilePrefersExistingCandidate(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.sh")
	existing := filepath.Join(t.TempDir(), "existing.sh")
	if err := os.WriteFile(existing, []byte("ok"), 0o644); err != nil {
		t.Fatalf("write existing file: %v", err)
	}

	if got := WorkspaceFile(missing, existing); got != existing {
		t.Fatalf("workspace file=%q, want %q", got, existing)
	}
}

func TestSPAHandlerDisablesBrowserCacheForIndex(t *testing.T) {
	publicDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(publicDir, "index.html"), []byte("<!doctype html><div id=\"root\"></div>"), 0o644); err != nil {
		t.Fatalf("write index: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	res := httptest.NewRecorder()
	SPAHandler(publicDir).ServeHTTP(res, req)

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
