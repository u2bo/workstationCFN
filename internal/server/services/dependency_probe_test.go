package services

import (
	"errors"
	"testing"
)

func TestServiceDependencyProbeExternalModelReachable(t *testing.T) {
	probe := ServiceDependencyProbe{
		ReachableURL: func(target string) bool {
			return target == "https://models.example.com"
		},
	}
	if !probe.ExternalModelReachable(map[string]any{"external_model_url": "https://models.example.com"}) {
		t.Fatal("expected https url to be reachable when probe says reachable")
	}
	if probe.ExternalModelReachable(map[string]any{"external_model_url": "ftp://models.example.com"}) {
		t.Fatal("expected unsupported scheme to be rejected")
	}
}

func TestServiceDependencyProbeInternalOllamaAvailable(t *testing.T) {
	probe := ServiceDependencyProbe{
		LoadService: func(id string) (ServiceDependencyStatus, error) {
			if id != "svc_ollama" {
				t.Fatalf("unexpected service id %q", id)
			}
			return ServiceDependencyStatus{TemplateType: "ollama", Status: "running"}, nil
		},
		ListTemplateServices: func(templateType string) ([]ServiceDependencyStatus, error) {
			if templateType != "ollama" {
				t.Fatalf("unexpected template type %q", templateType)
			}
			return []ServiceDependencyStatus{
				{TemplateType: "ollama", Status: "stopped"},
				{TemplateType: "ollama", Status: "running"},
			}, nil
		},
	}
	if !probe.InternalOllamaAvailable(map[string]any{"ollama_service_id": "svc_ollama"}) {
		t.Fatal("expected selected running ollama service to satisfy dependency")
	}
	if !probe.InternalOllamaAvailable(map[string]any{}) {
		t.Fatal("expected any running ollama service to satisfy dependency")
	}

	probe.LoadService = func(string) (ServiceDependencyStatus, error) {
		return ServiceDependencyStatus{}, errors.New("missing")
	}
	probe.ListTemplateServices = func(string) ([]ServiceDependencyStatus, error) {
		return []ServiceDependencyStatus{{TemplateType: "ollama", Status: "stopped"}}, nil
	}
	if probe.InternalOllamaAvailable(map[string]any{"ollama_service_id": "svc_missing"}) {
		t.Fatal("expected missing selected service to fail dependency")
	}
	if probe.InternalOllamaAvailable(map[string]any{}) {
		t.Fatal("expected no running ollama services to fail dependency")
	}
}
