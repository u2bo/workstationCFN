package services

import "testing"

func TestManifestHealthPathUsesExplicitPathOrTemplateDefault(t *testing.T) {
	if got := ManifestHealthPath("ollama", map[string]any{"path": "api/tags"}); got != "/api/tags" {
		t.Fatalf("explicit health path=%q", got)
	}
	if got := ManifestHealthPath("ollama", map[string]any{}); got != "/api/tags" {
		t.Fatalf("ollama default health path=%q", got)
	}
	if got := ManifestHealthPath("embedding", map[string]any{}); got != "/health" {
		t.Fatalf("default health path=%q", got)
	}
}

func TestIsBGERuntimeTemplate(t *testing.T) {
	for _, templateType := range []string{"embedding", "rerank"} {
		if !IsBGERuntimeTemplate(templateType) {
			t.Fatalf("%q should use BGE runtime", templateType)
		}
	}
	for _, templateType := range []string{"ollama", "openwebui", ""} {
		if IsBGERuntimeTemplate(templateType) {
			t.Fatalf("%q should not use BGE runtime", templateType)
		}
	}
}

func TestIndentYAMLBlockPrefixesEveryLine(t *testing.T) {
	got := IndentYAMLBlock("line1\n\nline2", "  ")
	want := "  line1\n  \n  line2"
	if got != want {
		t.Fatalf("IndentYAMLBlock()=%q, want %q", got, want)
	}
}

func TestSchedulerNodeSelectorUsesBestAvailableNodeName(t *testing.T) {
	cases := []struct {
		name string
		in   NodeSelectorInput
		want string
	}{
		{name: "scheduler node name", in: NodeSelectorInput{SchedulerStatus: map[string]any{"node_name": " scheduler-node "}, K8sNodeName: "k8s", Hostname: "host", Name: "node", ServiceNodeID: "node_id"}, want: "scheduler-node"},
		{name: "k8s node", in: NodeSelectorInput{K8sNodeName: " k8s ", Hostname: "host", Name: "node", ServiceNodeID: "node_id"}, want: "k8s"},
		{name: "hostname", in: NodeSelectorInput{Hostname: " host ", Name: "node", ServiceNodeID: "node_id"}, want: "host"},
		{name: "display name", in: NodeSelectorInput{Name: " node ", ServiceNodeID: "node_id"}, want: "node"},
		{name: "service node id", in: NodeSelectorInput{ServiceNodeID: "node_id"}, want: "node_id"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := SchedulerNodeSelector(tt.in); got != tt.want {
				t.Fatalf("SchedulerNodeSelector()=%q, want %q", got, tt.want)
			}
		})
	}
}

func TestYAMLScalarQuotesRiskyValues(t *testing.T) {
	cases := map[string]string{
		"":            "\"\"",
		"simple":      "simple",
		"has space":   "\"has space\"",
		"hash#value":  "\"hash#value\"",
		"quote\"here": "\"quote\\\"here\"",
	}
	for input, expected := range cases {
		if got := YAMLScalar(input); got != expected {
			t.Fatalf("YAMLScalar(%q)=%q, want %q", input, got, expected)
		}
	}
}
