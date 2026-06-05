package app

import (
	"sync"
	"time"
)

func StartHealthLoop(interval time.Duration, run func() error) func() {
	if interval <= 0 {
		interval = 60 * time.Second
	}
	if run == nil {
		return func() {}
	}
	stop := make(chan struct{})
	var stopOnce sync.Once
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				_ = run()
			case <-stop:
				return
			}
		}
	}()
	return func() {
		stopOnce.Do(func() {
			close(stop)
		})
	}
}
