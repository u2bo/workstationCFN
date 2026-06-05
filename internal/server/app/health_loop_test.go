package app

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestStartHealthLoopRunsUntilStopped(t *testing.T) {
	var calls atomic.Int32
	done := make(chan struct{}, 8)

	stop := StartHealthLoop(5*time.Millisecond, func() error {
		calls.Add(1)
		select {
		case done <- struct{}{}:
		default:
		}
		return nil
	})
	defer stop()

	select {
	case <-done:
	case <-time.After(250 * time.Millisecond):
		t.Fatal("expected health loop callback to run")
	}

	beforeStop := calls.Load()
	stop()
	time.Sleep(25 * time.Millisecond)
	afterStop := calls.Load()
	if afterStop != beforeStop {
		t.Fatalf("calls after stop=%d, want unchanged from %d", afterStop, beforeStop)
	}
}
