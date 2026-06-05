package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestHandleServicesListsBuiltServices(t *testing.T) {
	sqlDB := newDeploymentStoreTestDB(t)
	stmts := []string{
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, version, ports_json, volumes_json, env_json, parameters_json, access_url, namespace, workload_kind, workload_name, service_name, health_status, last_error, created_by, created_at, updated_at) VALUES ('svc_old', 'old', 'tmpl_1', 'ollama', 'node_1', 'node', 'running', 'running', 'image', 'v1', '[]', '[]', '{}', '{}', 'http://old', 'ns', 'Deployment', 'old', 'old-svc', 'passing', NULL, 'usr_1', 1000, 1000)`,
		`INSERT INTO service_instances (id, name, template_id, template_type, node_id, scheduling_mode, status, desired_status, image, version, ports_json, volumes_json, env_json, parameters_json, access_url, namespace, workload_kind, workload_name, service_name, health_status, last_error, created_by, created_at, updated_at) VALUES ('svc_new', 'new', 'tmpl_2', 'embedding', 'node_2', 'pool', 'deploying', 'running', 'image2', 'v2', '[]', '[]', '{}', '{}', 'http://new', 'ns', 'Deployment', 'new', 'new-svc', 'checking', NULL, 'usr_1', 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed service: %v", err)
		}
	}

	handler := Handlers{DB: sqlDB}
	assignServiceBuilders(t, &handler)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/services", nil)
	res := httptest.NewRecorder()
	callServicesHandler(t, handler, "HandleServices", res, req, "usr_admin")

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
		t.Fatalf("expected 2 services, got %+v", envelope.Data)
	}
	if envelope.Data[0]["id"] != "svc_new" || envelope.Data[0]["summary"] != "embedding:new" {
		t.Fatalf("unexpected first service payload: %+v", envelope.Data[0])
	}
	if envelope.Data[1]["id"] != "svc_old" || envelope.Data[1]["summary"] != "ollama:old" {
		t.Fatalf("unexpected second service payload: %+v", envelope.Data[1])
	}
}

func TestHandleServicesCreatesServiceThroughCallback(t *testing.T) {
	handler := Handlers{}
	assignServiceBuilders(t, &handler)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/services", strings.NewReader(`{"template_id":"tmpl_ollama","node_id":"node_1","parameters":{"name":"ollama-01"}}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	callServicesHandler(t, handler, "HandleServices", res, req, "usr_admin")

	if res.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}

	var envelope struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode create response: %v body=%s", err, res.Body.String())
	}
	if envelope.Data["service_id"] != "svc_created" || envelope.Data["task_id"] != "task_created" || envelope.Data["actor_id"] != "usr_admin" {
		t.Fatalf("unexpected create payload: %+v", envelope.Data)
	}
	if envelope.Data["template_id"] != "tmpl_ollama" || envelope.Data["node_id"] != "node_1" {
		t.Fatalf("expected request fields to reach callback, got %+v", envelope.Data)
	}
}

func TestHandleServicesRejectsUnsupportedMethod(t *testing.T) {
	handler := Handlers{}
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/services", nil)
	res := httptest.NewRecorder()

	callServicesHandler(t, handler, "HandleServices", res, req, "usr_admin")

	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d body=%s", res.Code, res.Body.String())
	}
}

func assignServiceBuilders(t *testing.T, handler *Handlers) {
	t.Helper()
	value := reflect.ValueOf(handler).Elem()

	buildField := value.FieldByName("BuildService")
	if !buildField.IsValid() {
		t.Fatal("expected Handlers.BuildService field to exist")
	}
	buildFunc := reflect.MakeFunc(buildField.Type(), func(args []reflect.Value) []reflect.Value {
		row := args[0].Interface().(ServiceInstanceRecord)
		return []reflect.Value{
			reflect.ValueOf(map[string]any{
				"id":      row.ID,
				"summary": row.TemplateType + ":" + row.Name,
			}),
			reflect.Zero(buildField.Type().Out(1)),
		}
	})
	buildField.Set(buildFunc)

	createField := value.FieldByName("CreateService")
	if !createField.IsValid() {
		t.Fatal("expected Handlers.CreateService field to exist")
	}
	createFunc := reflect.MakeFunc(createField.Type(), func(args []reflect.Value) []reflect.Value {
		req := args[1]
		actorID := args[2].String()
		return []reflect.Value{
			reflect.ValueOf(map[string]any{
				"service_id":  "svc_created",
				"task_id":     "task_created",
				"status":      "deploying",
				"actor_id":    actorID,
				"template_id": req.FieldByName("TemplateID").String(),
				"node_id":     req.FieldByName("NodeID").String(),
			}),
			reflect.Zero(createField.Type().Out(1)),
		}
	})
	createField.Set(createFunc)
}

func callServicesHandler(t *testing.T, handler Handlers, method string, w http.ResponseWriter, r *http.Request, actorID string) {
	t.Helper()
	m := reflect.ValueOf(handler).MethodByName(method)
	if !m.IsValid() {
		t.Fatalf("expected services.Handlers.%s to exist", method)
	}
	m.Call([]reflect.Value{reflect.ValueOf(w), reflect.ValueOf(r), reflect.ValueOf(actorID)})
}
