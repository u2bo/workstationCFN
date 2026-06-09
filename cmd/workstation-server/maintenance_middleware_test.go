package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	serverplatform "workstation-cfn/internal/server/platform"
)

func TestMaintenanceWriteBlockerBlocksHighRiskWritesFromSingleGuard(t *testing.T) {
	lock := serverplatform.NewMaintenanceLock()
	release, acquired := lock.TryAcquire("restore_current")
	if !acquired {
		t.Fatal("expected maintenance lock acquisition")
	}
	defer release()

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	handler := MaintenanceWriteBlocker(lock, next)

	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services", nil)
	handler.ServeHTTP(res, req)

	if called {
		t.Fatal("guarded write handler should not be called during maintenance")
	}
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 while maintenance is active, got %d body=%s", res.Code, res.Body.String())
	}
	if body := res.Body.String(); body == "" || !contains(body, "MAINTENANCE_LOCK_ACTIVE") || !contains(body, "restore_current") {
		t.Fatalf("expected maintenance error with reason, got %q", body)
	}
}

func TestMaintenanceWriteBlockerAllowsReadsAndUnguardedWritesWhenInactive(t *testing.T) {
	lock := serverplatform.NewMaintenanceLock()
	calls := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusAccepted)
	})
	handler := MaintenanceWriteBlocker(lock, next)

	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/api/v1/services", nil),
		httptest.NewRequest(http.MethodPost, "/api/v1/services", nil),
	} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != http.StatusAccepted {
			t.Fatalf("%s %s expected pass-through, got %d", req.Method, req.URL.Path, res.Code)
		}
	}
	if calls != 2 {
		t.Fatalf("expected pass-through calls, got %d", calls)
	}
}
