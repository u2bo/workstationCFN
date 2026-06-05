package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientPostsJSONAndBearerToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/agent/v1/heartbeat" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("authorization") != "Bearer agent_1" {
			t.Fatalf("missing bearer token: %s", r.Header.Get("authorization"))
		}
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if req["node_id"] != "node_1" {
			t.Fatalf("unexpected payload: %+v", req)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]bool{"ok": true}})
	}))
	defer server.Close()

	client := New(server.URL+"/", &http.Client{})
	if err := client.Post("/api/agent/v1/heartbeat", map[string]string{"node_id": "node_1"}, "Bearer agent_1", nil); err != nil {
		t.Fatalf("post: %v", err)
	}
	if client.Server() != server.URL {
		t.Fatalf("expected trimmed server URL, got %q", client.Server())
	}
}

func TestClientReturnsEnvelopeErrorMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": "token expired"}})
	}))
	defer server.Close()

	client := New(server.URL, &http.Client{})
	err := client.Post("/api/agent/v1/heartbeat", map[string]string{"node_id": "node_1"}, "Bearer bad", nil)
	if err == nil || err.Error() != "token expired" {
		t.Fatalf("expected envelope error message, got %v", err)
	}
}
