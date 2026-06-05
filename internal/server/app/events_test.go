package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConnectedEventStreamHandlerWritesConnectedEvent(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/events/stream", nil)

	ConnectedEventStreamHandler("go").ServeHTTP(rec, req)

	if got := rec.Header().Get("content-type"); got != "text/event-stream" {
		t.Fatalf("content-type=%q, want text/event-stream", got)
	}
	if got := rec.Header().Get("cache-control"); got != "no-cache" {
		t.Fatalf("cache-control=%q, want no-cache", got)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"event: connected",
		`"runtime":"go"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("body=%q missing %q", body, want)
		}
	}
}
