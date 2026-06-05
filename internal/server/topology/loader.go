package topology

import (
	"context"
	"encoding/json"
	"time"
)

type Loader struct {
	LoadPools         func(context.Context) ([]map[string]any, error)
	LoadQueues        func(context.Context) ([]map[string]any, error)
	LoadQuotaPolicies func(context.Context) ([]map[string]any, error)
	LoadNodes         func(context.Context) ([]map[string]any, error)
	LoadServices      func(context.Context) ([]map[string]any, error)
	LoadTasks         func(context.Context) ([]map[string]any, error)
	LoadReservations  func(context.Context) ([]map[string]any, error)
	LoadAlerts        func(context.Context) ([]map[string]any, error)
}

func (l Loader) Load(ctx context.Context) (Data, error) {
	pools, err := l.loadPools(ctx)
	if err != nil {
		return Data{}, err
	}
	queues, err := l.loadQueues(ctx)
	if err != nil {
		return Data{}, err
	}
	quotaPolicies, err := l.loadQuotaPolicies(ctx)
	if err != nil {
		return Data{}, err
	}
	nodes, err := l.loadNodes(ctx)
	if err != nil {
		return Data{}, err
	}
	services, err := l.loadServices(ctx)
	if err != nil {
		return Data{}, err
	}
	tasks, err := l.loadTasks(ctx)
	if err != nil {
		return Data{}, err
	}
	reservations, err := l.loadReservations(ctx)
	if err != nil {
		return Data{}, err
	}
	alerts, err := l.loadAlerts(ctx)
	if err != nil {
		return Data{}, err
	}
	return Data{
		Pools:         pools,
		Queues:        queues,
		QuotaPolicies: quotaPolicies,
		Nodes:         nodes,
		Services:      services,
		Tasks:         tasks,
		Reservations:  reservations,
		Alerts:        alerts,
	}, nil
}

func ObjectsToMaps[T any](items []T) ([]map[string]any, error) {
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		mapped, err := ObjectMap(item)
		if err != nil {
			return nil, err
		}
		result = append(result, mapped)
	}
	return result, nil
}

func ObjectMap(value any) (map[string]any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var mapped map[string]any
	if err := json.Unmarshal(raw, &mapped); err != nil {
		return nil, err
	}
	return mapped, nil
}

func TimePtr(value *int64) *string {
	if value == nil {
		return nil
	}
	text := isoMillis(*value)
	return &text
}

func isoMillis(value int64) string {
	return time.UnixMilli(value).UTC().Format(time.RFC3339)
}

func (l Loader) loadPools(ctx context.Context) ([]map[string]any, error) {
	if l.LoadPools == nil {
		return nil, nil
	}
	return l.LoadPools(ctx)
}

func (l Loader) loadQueues(ctx context.Context) ([]map[string]any, error) {
	if l.LoadQueues == nil {
		return nil, nil
	}
	return l.LoadQueues(ctx)
}

func (l Loader) loadQuotaPolicies(ctx context.Context) ([]map[string]any, error) {
	if l.LoadQuotaPolicies == nil {
		return nil, nil
	}
	return l.LoadQuotaPolicies(ctx)
}

func (l Loader) loadNodes(ctx context.Context) ([]map[string]any, error) {
	if l.LoadNodes == nil {
		return nil, nil
	}
	return l.LoadNodes(ctx)
}

func (l Loader) loadServices(ctx context.Context) ([]map[string]any, error) {
	if l.LoadServices == nil {
		return nil, nil
	}
	return l.LoadServices(ctx)
}

func (l Loader) loadTasks(ctx context.Context) ([]map[string]any, error) {
	if l.LoadTasks == nil {
		return nil, nil
	}
	return l.LoadTasks(ctx)
}

func (l Loader) loadReservations(ctx context.Context) ([]map[string]any, error) {
	if l.LoadReservations == nil {
		return nil, nil
	}
	return l.LoadReservations(ctx)
}

func (l Loader) loadAlerts(ctx context.Context) ([]map[string]any, error) {
	if l.LoadAlerts == nil {
		return nil, nil
	}
	return l.LoadAlerts(ctx)
}
