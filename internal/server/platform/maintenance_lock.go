package platform

import (
	"context"
	"sync"
)

type MaintenanceLock struct {
	mu   sync.Mutex
	held bool
}

func NewMaintenanceLock() *MaintenanceLock {
	return &MaintenanceLock{}
}

func (l *MaintenanceLock) MaintenanceLockHeld(ctx context.Context) (bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return false, err
		}
	}
	if l == nil {
		return false, nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.held, nil
}

func (l *MaintenanceLock) TryAcquire(ctx context.Context) (func(), bool) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, false
		}
	}
	if l == nil {
		return nil, false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held {
		return nil, false
	}
	l.held = true
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.held = false
		})
	}, true
}
