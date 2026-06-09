package main

import (
	"path/filepath"
	"testing"
)

func TestDisplayControlPlaneURL(t *testing.T) {
	testCases := []struct {
		name string
		addr string
		want string
	}{
		{
			name: "default port binding",
			addr: ":63382",
			want: "http://localhost:63382",
		},
		{
			name: "all interfaces binding reports localhost",
			addr: "0.0.0.0:63383",
			want: "http://localhost:63383",
		},
		{
			name: "loopback binding preserved",
			addr: "127.0.0.1:63384",
			want: "http://127.0.0.1:63384",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := displayControlPlaneURL(tc.addr); got != tc.want {
				t.Fatalf("displayControlPlaneURL(%q) = %q, want %q", tc.addr, got, tc.want)
			}
		})
	}
}

func TestAppBackgroundWorkersIncludeBackupScheduler(t *testing.T) {
	app, err := newApp(appConfig{
		DBPath:    filepath.Join(t.TempDir(), "workstation.db"),
		PublicDir: filepath.Join("..", "..", "frontend"),
		DryRun:    true,
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	workers := app.backgroundWorkers()

	for _, worker := range workers {
		if worker.Name == "backup_scheduler" {
			if worker.Start == nil {
				t.Fatal("backup scheduler worker has no start function")
			}
			return
		}
	}
	t.Fatalf("expected backup_scheduler worker, got %+v", workers)
}
