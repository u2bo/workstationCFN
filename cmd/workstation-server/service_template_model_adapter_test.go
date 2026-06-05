package main

import (
	"testing"

	serverservices "workstation-cfn/internal/server/services"
)

func TestAPITemplateFromResponse(t *testing.T) {
	response := serverservices.TemplateResponse{
		ID:                "tmpl_1",
		Name:              "Ollama",
		Type:              "ollama",
		Version:           "1.0.0",
		Description:       "local llm runtime",
		DefaultImage:      "ollama/ollama:latest",
		RecommendedDevice: map[string]any{"type": "gpu"},
		DefaultPort:       11434,
		Enabled:           true,
		Parameters:        []any{map[string]any{"key": "model"}},
		ParametersSchema:  []any{map[string]any{"key": "model"}},
		DefaultValues:     map[string]any{"model": "qwen2:1.5b"},
		Healthcheck:       map[string]any{"path": "/api/tags"},
	}

	got := apiTemplateFromResponse(response)
	if got.ID != "tmpl_1" || got.Type != "ollama" || got.DefaultImage != "ollama/ollama:latest" {
		t.Fatalf("apiTemplateFromResponse() basic fields = %+v", got)
	}
	if got.RecommendedDevice["type"] != "gpu" || got.DefaultValues["model"] != "qwen2:1.5b" {
		t.Fatalf("apiTemplateFromResponse() maps = %+v", got)
	}
	if len(got.Parameters) != 1 || got.Healthcheck["path"] != "/api/tags" {
		t.Fatalf("apiTemplateFromResponse() lists = %+v", got)
	}
}
