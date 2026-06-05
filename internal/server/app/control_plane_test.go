package app

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	servernodes "workstation-cfn/internal/server/nodes"

	_ "modernc.org/sqlite"
)

func TestDetectK3sNodeNameWithRunnerTrimsSuccessfulOutput(t *testing.T) {
	calls := 0
	got := DetectK3sNodeNameWithRunner(250*time.Millisecond, func(timeout time.Duration, args ...string) ([]byte, error, bool) {
		calls++
		if timeout != 250*time.Millisecond {
			t.Fatalf("timeout=%v, want 250ms", timeout)
		}
		if len(args) != 4 || args[0] != "get" || args[1] != "nodes" {
			t.Fatalf("unexpected args: %+v", args)
		}
		return []byte(" worker-1 \n"), nil, false
	})
	if got != "worker-1" {
		t.Fatalf("node name=%q, want worker-1", got)
	}
	if calls != 1 {
		t.Fatalf("runner calls=%d, want 1", calls)
	}
}

func TestDetectK3sNodeNameWithRunnerReturnsEmptyOnErrorOrTimeout(t *testing.T) {
	if got := DetectK3sNodeNameWithRunner(250*time.Millisecond, func(time.Duration, ...string) ([]byte, error, bool) {
		return []byte("worker-1"), errors.New("kubectl failed"), false
	}); got != "" {
		t.Fatalf("error result=%q, want empty", got)
	}
	if got := DetectK3sNodeNameWithRunner(250*time.Millisecond, func(time.Duration, ...string) ([]byte, error, bool) {
		return []byte("worker-1"), context.DeadlineExceeded, true
	}); got != "" {
		t.Fatalf("timeout result=%q, want empty", got)
	}
}

func TestBootstrapControlPlaneNodeSeedsExpectedK3sMetadata(t *testing.T) {
	sqlDB := newControlPlaneBootstrapTestDB(t)
	t.Setenv("WORKSTATION_CONTROL_PLANE_IP", "10.10.10.8")
	t.Setenv("WORKSTATION_K3S_SERVER", "https://10.10.10.8:6443")
	t.Setenv("WORKSTATION_K3S_NODE_NAME", "")
	t.Setenv("WORKSTATION_K3S_NODE_NAME_DETECT_TIMEOUT", "250ms")
	resetDetectedK3sNodeNameCache()

	calls := 0
	if err := BootstrapControlPlaneNode(sqlDB, false, func(timeout time.Duration, args ...string) ([]byte, error, bool) {
		calls++
		if timeout != 250*time.Millisecond {
			t.Fatalf("timeout=%v, want 250ms", timeout)
		}
		return []byte(" seeded-worker \n"), nil, false
	}); err != nil {
		t.Fatalf("bootstrap control-plane node: %v", err)
	}

	if calls != 1 {
		t.Fatalf("runner calls=%d, want 1", calls)
	}

	var row struct {
		IP          sql.NullString
		K3sNodeName string
		K3sReady    int64
	}
	if err := sqlDB.QueryRow(`SELECT ip, k8s_node_name, k8s_ready FROM nodes WHERE id = ?`, servernodes.ControlPlaneNodeID).Scan(
		&row.IP,
		&row.K3sNodeName,
		&row.K3sReady,
	); err != nil {
		t.Fatalf("query control-plane node: %v", err)
	}
	if row.IP.String != "10.10.10.8" || !row.IP.Valid {
		t.Fatalf("ip=%+v, want 10.10.10.8", row.IP)
	}
	if row.K3sNodeName != "seeded-worker" {
		t.Fatalf("k3s node name=%q, want seeded-worker", row.K3sNodeName)
	}
	if row.K3sReady != 1 {
		t.Fatalf("k3s ready=%d, want 1", row.K3sReady)
	}
}

func newControlPlaneBootstrapTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := ConfigureSQLite(sqlDB); err != nil {
		t.Fatalf("configure sqlite: %v", err)
	}
	repoRoot, err := FindRepoRoot()
	if err != nil {
		t.Fatalf("find repo root: %v", err)
	}
	if err := RunMigrations(sqlDB, repoRoot); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	return sqlDB
}

func resetDetectedK3sNodeNameCache() {
	detectedK3sNodeNameOnce = sync.Once{}
	detectedK3sNodeNameValue = ""
}
