package services

import "testing"

func TestResolveServiceParametersUsesExternalModelURLForOpenWebUI(t *testing.T) {
	got := ResolveServiceParameters("openwebui", map[string]any{
		"model_service_source": "external",
		"external_model_url":   "http://model.example",
	}, nil)
	if got["ollama_base_url"] != "http://model.example" {
		t.Fatalf("ollama_base_url=%#v", got["ollama_base_url"])
	}
}

func TestResolveServiceParametersPreservesExplicitOllamaBaseURL(t *testing.T) {
	got := ResolveServiceParameters("openwebui", map[string]any{"ollama_base_url": "http://explicit"}, &ServiceEndpoint{
		ServiceName: "ollama",
		Namespace:   "workstation",
		Ports:       []map[string]any{{"container": 11434}},
		AccessURL:   "http://node:11434",
	})
	if got["ollama_base_url"] != "http://explicit" {
		t.Fatalf("ollama_base_url=%#v", got["ollama_base_url"])
	}
}

func TestResolveServiceParametersUsesInternalOllamaClusterURLThenAccessURL(t *testing.T) {
	got := ResolveServiceParameters("openwebui", map[string]any{}, &ServiceEndpoint{
		ServiceName: "ollama-svc",
		Namespace:   "workstation-system",
		Ports:       []map[string]any{{"container": 11434}},
		AccessURL:   "http://node:31434",
	})
	if got["ollama_base_url"] != "http://ollama-svc.workstation-system.svc.cluster.local:11434" {
		t.Fatalf("cluster ollama url=%#v", got["ollama_base_url"])
	}

	fallback := ResolveServiceParameters("openwebui", map[string]any{}, &ServiceEndpoint{AccessURL: "http://node:31434"})
	if fallback["ollama_base_url"] != "http://node:31434" {
		t.Fatalf("fallback ollama url=%#v", fallback["ollama_base_url"])
	}
}

func TestResolveServiceParametersCopiesNonOpenWebUIParams(t *testing.T) {
	params := map[string]any{"model": "qwen"}
	got := ResolveServiceParameters("ollama", params, nil)
	got["model"] = "changed"
	if params["model"] != "qwen" {
		t.Fatal("expected copied params")
	}
}
