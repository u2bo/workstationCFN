package observability

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuditContextUsesRemoteAddrUnlessTrustedProxyConfigured(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.RemoteAddr = "10.0.0.8:52100"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")

	ctx := AuditContextFromRequest(req, AuditContextOptions{})

	if ctx.IPAddress != "10.0.0.8" {
		t.Fatalf("unexpected IP: %s", ctx.IPAddress)
	}
}

func TestAuditContextDetectsWebConsoleClient(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set("X-Workstation-Client", "web_console")

	ctx := AuditContextFromRequest(req, AuditContextOptions{})

	if ctx.ClientType != AuditClientWebConsole {
		t.Fatalf("unexpected client type: %s", ctx.ClientType)
	}
}
