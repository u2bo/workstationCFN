package main

import (
	"context"
	"errors"
	"testing"
	"time"

	serverapp "workstation-cfn/internal/server/app"
)

func TestDetectK3sNodeNameWithRunnerTrimsSuccessfulOutput(t *testing.T) {
	calls := 0
	got := serverapp.DetectK3sNodeNameWithRunner(250*time.Millisecond, func(timeout time.Duration, args ...string) ([]byte, error, bool) {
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
	if got := serverapp.DetectK3sNodeNameWithRunner(250*time.Millisecond, func(time.Duration, ...string) ([]byte, error, bool) {
		return []byte("worker-1"), errors.New("kubectl failed"), false
	}); got != "" {
		t.Fatalf("error result=%q, want empty", got)
	}
	if got := serverapp.DetectK3sNodeNameWithRunner(250*time.Millisecond, func(time.Duration, ...string) ([]byte, error, bool) {
		return []byte("worker-1"), context.DeadlineExceeded, true
	}); got != "" {
		t.Fatalf("timeout result=%q, want empty", got)
	}
}
