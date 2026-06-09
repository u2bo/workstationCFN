package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildControlPlaneMuxRegistersCoreRoutes(t *testing.T) {
	publicDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(publicDir, "index.html"), []byte("<!doctype html><div id=\"root\"></div>"), 0o644); err != nil {
		t.Fatalf("write index: %v", err)
	}

	handler := BuildControlPlaneMux(ControlPlaneRouteSet{
		PublicDir: publicDir,
		K3sStatus: func(*http.Request) map[string]any {
			return map[string]any{"ready": true}
		},
		AuthRegister: func(mux *http.ServeMux) {
			mux.HandleFunc("/api/v1/auth/test", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})
		},
		Services: ControlPlaneServiceRoutes{
			Templates: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("templates"))
			}),
		},
		Observability: ControlPlaneObservabilityRoutes{
			AuditEvents: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("audit-events"))
			}),
			AuditEventRoute: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("audit-event"))
			}),
			AuditEventsExport: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("audit-export"))
			}),
		},
		Platform: ControlPlanePlatformRoutes{
			InstallState: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("install-state"))
			}),
			InstallPreflight: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("install-preflight"))
			}),
			InstallValidateConfig: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("install-validate"))
			}),
			InstallComplete: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("install-complete"))
			}),
			ServerStatus: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("server-status"))
			}),
			ServerConfig: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("server-config"))
			}),
			ServerPreflight: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("server-preflight"))
			}),
			ServerPreflightReports: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("server-preflight-reports"))
			}),
			ServerComponents: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("server-components"))
			}),
		},
		Agent: ControlPlaneAgentRoutes{
			Register: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("agent"))
			}),
			HardwareTopology: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("topology"))
			}),
		},
		Access: ControlPlaneAccessRoutes{
			Users: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("users"))
			}),
		},
	})

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status=%d", health.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(health.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode health payload: %v", err)
	}
	data, ok := payload["data"].(map[string]any)
	if !ok {
		t.Fatalf("unexpected health envelope: %+v", payload)
	}
	if data["status"] != "ok" || data["runtime"] != "go" {
		t.Fatalf("unexpected health payload: %+v", payload)
	}

	api := httptest.NewRecorder()
	handler.ServeHTTP(api, httptest.NewRequest(http.MethodGet, "/api/v1/service-templates", nil))
	if api.Body.String() != "templates" {
		t.Fatalf("service templates body=%q", api.Body.String())
	}

	auth := httptest.NewRecorder()
	handler.ServeHTTP(auth, httptest.NewRequest(http.MethodGet, "/api/v1/auth/test", nil))
	if auth.Code != http.StatusNoContent {
		t.Fatalf("auth status=%d", auth.Code)
	}

	agent := httptest.NewRecorder()
	handler.ServeHTTP(agent, httptest.NewRequest(http.MethodPost, "/api/agent/v1/register", nil))
	if agent.Body.String() != "agent" {
		t.Fatalf("agent body=%q", agent.Body.String())
	}
	topology := httptest.NewRecorder()
	handler.ServeHTTP(topology, httptest.NewRequest(http.MethodPost, "/api/agent/v1/hardware-topology", nil))
	if topology.Body.String() != "topology" {
		t.Fatalf("agent topology body=%q", topology.Body.String())
	}

	users := httptest.NewRecorder()
	handler.ServeHTTP(users, httptest.NewRequest(http.MethodGet, "/api/v1/users", nil))
	if users.Body.String() != "users" {
		t.Fatalf("users body=%q", users.Body.String())
	}

	options := httptest.NewRecorder()
	handler.ServeHTTP(options, httptest.NewRequest(http.MethodOptions, "/api/v1/users", nil))
	if options.Code != http.StatusNoContent {
		t.Fatalf("options status=%d", options.Code)
	}
	if got := options.Header().Get("access-control-allow-origin"); got != "*" {
		t.Fatalf("cors allow-origin=%q", got)
	}
	if got := options.Header().Get("access-control-allow-headers"); !strings.Contains(got, "x-workstation-client") {
		t.Fatalf("cors allow-headers should include x-workstation-client, got %q", got)
	}

	platformRoutes := map[string]string{
		"/api/v1/install/state":                     "install-state",
		"/api/v1/install/preflight":                 "install-preflight",
		"/api/v1/install/validate-config":           "install-validate",
		"/api/v1/install/complete":                  "install-complete",
		"/api/v1/platform/server-status":            "server-status",
		"/api/v1/platform/server-config":            "server-config",
		"/api/v1/platform/server-preflight":         "server-preflight",
		"/api/v1/platform/server-preflight/reports": "server-preflight-reports",
		"/api/v1/platform/server-components":        "server-components",
	}
	for path, want := range platformRoutes {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Body.String() != want {
			t.Fatalf("%s body=%q want %q", path, recorder.Body.String(), want)
		}
	}

	auditRoutes := map[string]string{
		"/api/v1/audit-events":            "audit-events",
		"/api/v1/audit-events/aud_1":      "audit-event",
		"/api/v1/audit-events/export.csv": "audit-export",
	}
	for path, want := range auditRoutes {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Body.String() != want {
			t.Fatalf("%s body=%q want %q", path, recorder.Body.String(), want)
		}
	}
}
