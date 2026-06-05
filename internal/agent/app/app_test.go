package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	agentconfig "workstation-cfn/internal/agent/config"
)

func TestAgentRegistersWithSelectedNodeType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/agent/v1/register" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		var req map[string]any
		readJSON(t, r, &req)
		if req["registration_token"] != "join_test" || req["node_type"] != "npu" || strings.TrimSpace(req["hostname"].(string)) == "" {
			t.Fatalf("unexpected register request: %+v", req)
		}
		writeJSON(t, w, map[string]any{"data": map[string]any{"node_id": "node_1", "agent_token": "agent_1", "heartbeat_interval_seconds": 15, "metrics_interval_seconds": 30}})
	}))
	defer server.Close()

	client := NewClient(server.URL, "join_test", "npu", filepath.Join(t.TempDir(), "agent.json"))
	config, err := client.register()
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if config.NodeID != "node_1" || config.AgentToken != "agent_1" || config.Server != server.URL {
		t.Fatalf("unexpected config: %+v", config)
	}
}

func TestReportIntervalsDefaultToDualFrequencyCadence(t *testing.T) {
	heartbeat := heartbeatInterval(agentconfig.Config{})
	metrics := metricsInterval(agentconfig.Config{})

	if heartbeat != 15*time.Second {
		t.Fatalf("expected default heartbeat interval to be 15s, got %s", heartbeat)
	}
	if metrics != 30*time.Second {
		t.Fatalf("expected default metrics interval to be 30s, got %s", metrics)
	}
}

func TestAgentRunUsesServerFromExistingConfig(t *testing.T) {
	seen := map[string]bool{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen[r.URL.Path] = true
		writeJSON(t, w, map[string]any{"data": map[string]bool{"ok": true}})
	}))
	defer server.Close()

	configPath := filepath.Join(t.TempDir(), "agent.json")
	if err := agentconfig.Write(configPath, agentconfig.Config{
		Server:                   server.URL,
		NodeID:                   "node_1",
		AgentToken:               "agent_1",
		HeartbeatIntervalSeconds: 15,
	}); err != nil {
		t.Fatalf("write config: %v", err)
	}

	client := NewClient("", "", "cpu", configPath)
	if err := client.Run(t.Context(), true, nil); err != nil {
		t.Fatalf("run with existing config: %v", err)
	}
	if !seen["/api/agent/v1/heartbeat"] {
		t.Fatalf("expected heartbeat post through configured server, seen=%+v", seen)
	}
	updated := agentconfig.Read(configPath)
	if updated.NodeType != "cpu" {
		t.Fatalf("expected explicit node type to be persisted into config, got %+v", updated)
	}
}

func readJSON(t *testing.T, r *http.Request, target any) {
	t.Helper()
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		t.Fatalf("decode request: %v", err)
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, payload any) {
	t.Helper()
	w.Header().Set("content-type", "application/json")
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Fatalf("write response: %v", err)
	}
}
