package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeRuntime struct {
	closeCount      int
	healthIntervals []time.Duration
	workerStarts    int
	handler         http.Handler
}

func (f *fakeRuntime) Close() error {
	f.closeCount++
	return nil
}

func (f *fakeRuntime) Routes() http.Handler {
	if f.handler != nil {
		return f.handler
	}
	return http.NotFoundHandler()
}

func (f *fakeRuntime) StartHealthLoop(interval time.Duration) func() {
	f.healthIntervals = append(f.healthIntervals, interval)
	return func() {}
}

func (f *fakeRuntime) StartBackgroundWorkers(ctx context.Context) func() {
	if ctx == nil {
		panic("background worker context is required")
	}
	f.workerStarts++
	return func() {}
}

func TestNewBuildsRuntimeWithFactoryAndDelegates(t *testing.T) {
	runtime := &fakeRuntime{
		handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte("ok"))
		}),
	}

	app, err := New(Config{DBPath: "test.db", PublicDir: "frontend/dist"}, func(config Config) (Runtime, error) {
		if config.DBPath != "test.db" || config.PublicDir != "frontend/dist" {
			t.Fatalf("unexpected config: %+v", config)
		}
		return runtime, nil
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	app.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("routes status=%d", rec.Code)
	}

	stop := app.StartHealthLoop(45 * time.Second)
	stop()
	if len(runtime.healthIntervals) != 1 || runtime.healthIntervals[0] != 45*time.Second {
		t.Fatalf("unexpected health loop calls: %+v", runtime.healthIntervals)
	}

	stopWorkers := app.StartBackgroundWorkers(context.Background())
	stopWorkers()
	if runtime.workerStarts != 1 {
		t.Fatalf("expected background workers to start once, got %d", runtime.workerStarts)
	}

	if err := app.Close(); err != nil {
		t.Fatalf("close app: %v", err)
	}
	if runtime.closeCount != 1 {
		t.Fatalf("expected runtime close once, got %d", runtime.closeCount)
	}
}

func TestNewRequiresFactory(t *testing.T) {
	_, err := New(Config{}, nil)
	if err == nil || err.Error() != "server runtime factory is required" {
		t.Fatalf("expected missing factory error, got %v", err)
	}
}

func TestNewPropagatesFactoryError(t *testing.T) {
	_, err := New(Config{}, func(Config) (Runtime, error) {
		return nil, fmt.Errorf("boom")
	})
	if err == nil || err.Error() != "boom" {
		t.Fatalf("expected factory error, got %v", err)
	}
}
