package topology

import (
	"context"
	"errors"
	"testing"
)

func TestLoaderLoadAggregatesAllTopologyCollections(t *testing.T) {
	loader := Loader{
		LoadPools: func(context.Context) ([]map[string]any, error) {
			return []map[string]any{{"id": "pool1"}}, nil
		},
		LoadQueues: func(context.Context) ([]map[string]any, error) {
			return []map[string]any{{"id": "queue1"}}, nil
		},
		LoadQuotaPolicies: func(context.Context) ([]map[string]any, error) {
			return []map[string]any{{"id": "quota1"}}, nil
		},
		LoadNodes: func(context.Context) ([]map[string]any, error) {
			return []map[string]any{{"id": "node1"}}, nil
		},
		LoadServices: func(context.Context) ([]map[string]any, error) {
			return []map[string]any{{"id": "svc1"}}, nil
		},
		LoadTasks: func(context.Context) ([]map[string]any, error) {
			return []map[string]any{{"id": "task1"}}, nil
		},
		LoadReservations: func(context.Context) ([]map[string]any, error) {
			return []map[string]any{{"id": "res1"}}, nil
		},
		LoadAlerts: func(context.Context) ([]map[string]any, error) {
			return []map[string]any{{"id": "alert1"}}, nil
		},
	}

	data, err := loader.Load(context.Background())
	if err != nil {
		t.Fatalf("load topology data: %v", err)
	}
	if len(data.Pools) != 1 || len(data.Queues) != 1 || len(data.QuotaPolicies) != 1 || len(data.Nodes) != 1 || len(data.Services) != 1 || len(data.Tasks) != 1 || len(data.Reservations) != 1 || len(data.Alerts) != 1 {
		t.Fatalf("unexpected topology data: %+v", data)
	}
}

func TestLoaderLoadPropagatesCollectionError(t *testing.T) {
	wantErr := errors.New("queues failed")
	loader := Loader{
		LoadPools: func(context.Context) ([]map[string]any, error) {
			return []map[string]any{{"id": "pool1"}}, nil
		},
		LoadQueues: func(context.Context) ([]map[string]any, error) {
			return nil, wantErr
		},
	}

	_, err := loader.Load(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("load error=%v, want %v", err, wantErr)
	}
}

func TestObjectsToMapsConvertsStructs(t *testing.T) {
	type sample struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	items, err := ObjectsToMaps([]sample{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}})
	if err != nil {
		t.Fatalf("objects to maps: %v", err)
	}
	if len(items) != 2 || items[0]["id"] != "a" || items[1]["name"] != "B" {
		t.Fatalf("unexpected converted maps: %+v", items)
	}
}

func TestTimePtrFormatsMillisToString(t *testing.T) {
	value := int64(1710000000000)
	text := TimePtr(&value)
	if text == nil || *text == "" {
		t.Fatalf("expected formatted time ptr, got %v", text)
	}
	if TimePtr(nil) != nil {
		t.Fatalf("expected nil input to return nil")
	}
}
