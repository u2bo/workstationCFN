package platform

import (
	"context"
	"strings"
	"sync"
)

type MaintenanceLock struct {
	mu     sync.Mutex
	held   bool
	reason string
}

func NewMaintenanceLock() *MaintenanceLock {
	return &MaintenanceLock{}
}

func (l *MaintenanceLock) MaintenanceLockHeld(ctx context.Context) bool {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return false
		}
	}
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.held
}

func (l *MaintenanceLock) TryAcquire(reason string) (func(), bool) {
	if l == nil {
		return nil, false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held {
		return nil, false
	}
	l.held = true
	l.reason = maintenanceReason(reason)
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.held = false
			l.reason = ""
		})
	}, true
}

func (l *MaintenanceLock) Active() bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.held
}

func (l *MaintenanceLock) Reason() string {
	if l == nil {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.reason
}

func maintenanceReason(reason string) string {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return "maintenance"
	}
	return reason
}
