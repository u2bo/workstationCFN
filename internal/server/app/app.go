package app

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type Runtime interface {
	Close() error
	Routes() http.Handler
	StartHealthLoop(interval time.Duration) func()
	StartBackgroundWorkers(ctx context.Context) func()
}

type RuntimeFactory func(Config) (Runtime, error)

type App struct {
	runtime Runtime
}

func New(config Config, factory RuntimeFactory) (*App, error) {
	if factory == nil {
		return nil, fmt.Errorf("server runtime factory is required")
	}
	runtime, err := factory(config)
	if err != nil {
		return nil, err
	}
	return &App{runtime: runtime}, nil
}

func (a *App) Close() error {
	if a == nil || a.runtime == nil {
		return nil
	}
	return a.runtime.Close()
}

func (a *App) StartHealthLoop(interval time.Duration) func() {
	if a == nil || a.runtime == nil {
		return func() {}
	}
	return a.runtime.StartHealthLoop(interval)
}

func (a *App) StartBackgroundWorkers(ctx context.Context) func() {
	if a == nil || a.runtime == nil {
		return func() {}
	}
	return a.runtime.StartBackgroundWorkers(ctx)
}
