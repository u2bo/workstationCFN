package app

import (
	"context"
	"sync"
)

type BackgroundWorker struct {
	Name  string
	Start func(context.Context)
}

func StartBackgroundWorkers(parent context.Context, workers []BackgroundWorker) func() {
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	var wg sync.WaitGroup
	for _, worker := range workers {
		if worker.Start == nil {
			continue
		}
		start := worker.Start
		wg.Add(1)
		go func() {
			defer wg.Done()
			start(ctx)
		}()
	}
	return func() {
		cancel()
		wg.Wait()
	}
}
