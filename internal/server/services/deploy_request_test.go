package services

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"workstation-cfn/internal/server/httpapi"
)

func TestNormalizeDeployRequestInfersModeAndTrimsFields(t *testing.T) {
	got, err := NormalizeDeployRequest(DeployRequestInput{
		TemplateID: " tpl ",
		NodeID:     " node-01 ",
		Parameters: map[string]any{"x": "y"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	if got.TemplateID != "tpl" || got.NodeID != "node-01" || got.SchedulingMode != "node" || got.PoolID != "" {
		t.Fatalf("normalized request=%+v", got)
	}

	pool, err := NormalizeDeployRequest(DeployRequestInput{TemplateID: "tpl", PoolID: " pool-01 "})
	if err != nil {
		t.Fatalf("unexpected pool error: %+v", err)
	}
	if pool.SchedulingMode != "pool" || pool.PoolID != "pool-01" || pool.NodeID != "" {
		t.Fatalf("pool request=%+v", pool)
	}
}

func TestNormalizeDeployRequestValidatesRequiredFields(t *testing.T) {
	cases := []struct {
		name string
		in   DeployRequestInput
		want string
	}{
		{name: "template required", in: DeployRequestInput{NodeID: "node"}, want: "template_id is required"},
		{name: "node required", in: DeployRequestInput{TemplateID: "tpl", SchedulingMode: "node"}, want: "node_id is required for node deployment"},
		{name: "pool required", in: DeployRequestInput{TemplateID: "tpl", SchedulingMode: "pool"}, want: "pool_id is required for pool deployment"},
		{name: "invalid mode", in: DeployRequestInput{TemplateID: "tpl", SchedulingMode: "invalid", NodeID: "node"}, want: "invalid scheduling_mode"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NormalizeDeployRequest(tt.in)
			if err == nil || err.Message != tt.want || err.Code != "VALIDATION_ERROR" {
				t.Fatalf("error=%+v, want %q", err, tt.want)
			}
		})
	}
}

func TestNormalizeDeployRequestInitializesNilParameters(t *testing.T) {
	got, err := NormalizeDeployRequest(DeployRequestInput{TemplateID: "tpl", NodeID: "node"})
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	if got.Parameters == nil {
		t.Fatal("parameters should be initialized")
	}
}

func TestDeployRequestNormalizerValidatesPoolExistence(t *testing.T) {
	normalizer := DeployRequestNormalizer{
		EnsurePoolExists: func(_ context.Context, poolID string) error {
			if poolID != "pool-01" {
				t.Fatalf("unexpected pool lookup: %q", poolID)
			}
			return nil
		},
	}

	got, err := normalizer.Normalize(context.Background(), DeployRequestInput{TemplateID: "tpl", PoolID: " pool-01 "})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.SchedulingMode != "pool" || got.PoolID != "pool-01" {
		t.Fatalf("unexpected normalized request: %+v", got)
	}

	normalizer.EnsurePoolExists = func(context.Context, string) error {
		return sql.ErrNoRows
	}
	_, err = normalizer.Normalize(context.Background(), DeployRequestInput{TemplateID: "tpl", PoolID: "missing"})
	var apiErr httpapi.HTTPError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected httpapi.HTTPError, got %v", err)
	}
	if apiErr.Status != 404 || apiErr.Code != "NOT_FOUND" {
		t.Fatalf("unexpected api error: %+v", apiErr)
	}
}
