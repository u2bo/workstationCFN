package nodes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestHandleNodesListsEnrichedNodes(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	stmts := []string{
		`INSERT INTO nodes (id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json, k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash, last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at, isolated_by, created_at, updated_at) VALUES ('node_old', 'old-node', 'old-host', '10.0.0.1', 'linux', 'ubuntu', 'amd64', 'gpu', 'worker', 'online', '{}', 'k-old', 1, '1.0', 1, 'hash', 1000, 900, 'active', NULL, NULL, NULL, 1000, 1000)`,
		`INSERT INTO nodes (id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json, k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash, last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at, isolated_by, created_at, updated_at) VALUES ('node_new', 'new-node', 'new-host', '10.0.0.2', 'linux', 'ubuntu', 'amd64', 'cpu', 'control-plane', 'online', '{}', 'k-new', 1, '1.1', 1, 'hash2', 2000, 1900, 'active', NULL, NULL, NULL, 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed node: %v", err)
		}
	}

	handler := Handlers{DB: sqlDB}
	assignNodeReadModel(t, &handler)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes", nil)
	res := httptest.NewRecorder()
	callNodesHandler(t, handler, "HandleNodes", res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}

	var envelope struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v body=%s", err, res.Body.String())
	}
	if len(envelope.Data) != 2 {
		t.Fatalf("expected 2 nodes, got %+v", envelope.Data)
	}
	if envelope.Data[0]["id"] != "node_new" || envelope.Data[0]["display_name"] != "new-node@10.0.0.2" {
		t.Fatalf("unexpected first node payload: %+v", envelope.Data[0])
	}
	if envelope.Data[1]["id"] != "node_old" || envelope.Data[1]["display_name"] != "old-node@10.0.0.1" {
		t.Fatalf("unexpected second node payload: %+v", envelope.Data[1])
	}
}

func TestHandleNodesRejectsInvalidMethod(t *testing.T) {
	handler := Handlers{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nodes", nil)
	res := httptest.NewRecorder()

	callNodesHandler(t, handler, "HandleNodes", res, req)

	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d body=%s", res.Code, res.Body.String())
	}
}

func assignNodeReadModel(t *testing.T, handler *Handlers) {
	t.Helper()
	field := reflect.ValueOf(handler).Elem().FieldByName("BuildNode")
	if !field.IsValid() {
		t.Fatal("expected Handlers.BuildNode field to exist")
	}
	builder := reflect.MakeFunc(field.Type(), func(args []reflect.Value) []reflect.Value {
		row := args[0].Interface().(NodeRecord)
		return []reflect.Value{
			reflect.ValueOf(map[string]any{
				"id":           row.ID,
				"display_name": row.Name + "@" + row.IP,
			}),
			reflect.Zero(field.Type().Out(1)),
		}
	})
	field.Set(builder)
}

func callNodesHandler(t *testing.T, handler Handlers, method string, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	m := reflect.ValueOf(handler).MethodByName(method)
	if !m.IsValid() {
		t.Fatalf("expected nodes.Handlers.%s to exist", method)
	}
	m.Call([]reflect.Value{reflect.ValueOf(w), reflect.ValueOf(r)})
}
