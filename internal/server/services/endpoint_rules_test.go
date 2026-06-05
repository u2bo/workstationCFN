package services

import "testing"

func TestClusterURLUsesFirstContainerPort(t *testing.T) {
	got := ClusterURL("ollama-01", "workstation-services", []map[string]any{
		{"container": int64(11434), "host": int64(30100)},
	})
	want := "http://ollama-01.workstation-services.svc.cluster.local:11434"
	if got != want {
		t.Fatalf("ClusterURL()=%q, want %q", got, want)
	}
}

func TestClusterURLFallsBackToPortAndHostFields(t *testing.T) {
	if got := ClusterURL("svc", "ns", []map[string]any{{"port": 8080}}); got != "http://svc.ns.svc.cluster.local:8080" {
		t.Fatalf("port fallback url=%q", got)
	}
	if got := ClusterURL("svc", "ns", []map[string]any{{"host": 30080}}); got != "http://svc.ns.svc.cluster.local:30080" {
		t.Fatalf("host fallback url=%q", got)
	}
}

func TestClusterURLRequiresServiceNamespaceAndPort(t *testing.T) {
	for _, tt := range []struct {
		name      string
		namespace string
		ports     []map[string]any
	}{
		{name: "", namespace: "ns", ports: []map[string]any{{"container": 80}}},
		{name: "svc", namespace: "", ports: []map[string]any{{"container": 80}}},
		{name: "svc", namespace: "ns", ports: nil},
		{name: "svc", namespace: "ns", ports: []map[string]any{{"container": 0}}},
	} {
		if got := ClusterURL(tt.name, tt.namespace, tt.ports); got != "" {
			t.Fatalf("ClusterURL(%q,%q,%#v)=%q, want empty", tt.name, tt.namespace, tt.ports, got)
		}
	}
}

func TestServicePortsUseTemplateDefaultsAndParamOverrides(t *testing.T) {
	if got := ContainerPort("ollama", 30000, map[string]any{}); got != 11434 {
		t.Fatalf("ollama container port=%d", got)
	}
	if got := ContainerPort("openwebui", 30000, map[string]any{}); got != 8080 {
		t.Fatalf("openwebui container port=%d", got)
	}
	if got := ContainerPort("embedding", 30000, map[string]any{}); got != 8000 {
		t.Fatalf("embedding container port=%d", got)
	}
	if got := ContainerPort("rerank", 30000, map[string]any{}); got != 8001 {
		t.Fatalf("rerank container port=%d", got)
	}
	if got := ContainerPort("custom", 31000, map[string]any{"container_port": 9000}); got != 9000 {
		t.Fatalf("container override port=%d", got)
	}
	if got := ContainerPort("custom", 31000, map[string]any{"web_port": 32000}); got != 32000 {
		t.Fatalf("custom container fallback port=%d", got)
	}
}

func TestHostPortPrefersWebAPIThenPortThenDefault(t *testing.T) {
	if got := HostPort(31000, map[string]any{"web_port": 32000, "api_port": 32001, "port": 32002}); got != 32000 {
		t.Fatalf("web host port=%d", got)
	}
	if got := HostPort(31000, map[string]any{"api_port": 32001, "port": 32002}); got != 32001 {
		t.Fatalf("api host port=%d", got)
	}
	if got := HostPort(31000, map[string]any{"port": 32002}); got != 32002 {
		t.Fatalf("generic host port=%d", got)
	}
	if got := HostPort(31000, map[string]any{}); got != 31000 {
		t.Fatalf("default host port=%d", got)
	}
}

func TestImageVersionReturnsLastColonSegment(t *testing.T) {
	if got := ImageVersion("repo/image:v1"); got != "v1" {
		t.Fatalf("ImageVersion()=%q", got)
	}
	if got := ImageVersion("repo/image"); got != "repo/image" {
		t.Fatalf("ImageVersion(no tag)=%q", got)
	}
	if got := ImageVersion(""); got != "" {
		t.Fatalf("ImageVersion(blank)=%q", got)
	}
}

func TestSafeNameNormalizesFallbackAndTruncates(t *testing.T) {
	if got := SafeName("LLM Service_01"); got != "llm-service-01" {
		t.Fatalf("SafeName()=%q", got)
	}
	if got := SafeName("___"); got != "service" {
		t.Fatalf("SafeName(invalid)=%q", got)
	}
	long := SafeName("abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz")
	if len(long) != 50 {
		t.Fatalf("SafeName(long) len=%d value=%q", len(long), long)
	}
}
