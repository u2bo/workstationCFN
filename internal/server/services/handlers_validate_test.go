package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestHandleDeployValidateReturnsValidationResult(t *testing.T) {
	handler := Handlers{}
	assignDeployValidateCallback(t, &handler)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/services/deploy/validate", strings.NewReader(`{"template_id":"tpl_ollama","node_id":"node_1","parameters":{"name":"ollama-01"}}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	callServiceValidateHandler(t, handler, "HandleDeployValidate", res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}

	var envelope struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v body=%s", err, res.Body.String())
	}
	if envelope.Data["valid"] != true || envelope.Data["template_id"] != "tpl_ollama" || envelope.Data["node_id"] != "node_1" {
		t.Fatalf("unexpected validate payload: %+v", envelope.Data)
	}
}

func TestHandleDeployValidateRejectsUnsupportedMethod(t *testing.T) {
	handler := Handlers{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/services/deploy/validate", nil)
	res := httptest.NewRecorder()

	callServiceValidateHandler(t, handler, "HandleDeployValidate", res, req)

	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d body=%s", res.Code, res.Body.String())
	}
}

func assignDeployValidateCallback(t *testing.T, handler *Handlers) {
	t.Helper()
	field := reflect.ValueOf(handler).Elem().FieldByName("ValidateDeploy")
	if !field.IsValid() {
		t.Fatal("expected Handlers.ValidateDeploy field to exist")
	}
	fn := reflect.MakeFunc(field.Type(), func(args []reflect.Value) []reflect.Value {
		req := args[1].Interface().(DeployRequestInput)
		return []reflect.Value{
			reflect.ValueOf(map[string]any{
				"valid":       true,
				"template_id": req.TemplateID,
				"node_id":     req.NodeID,
			}),
			reflect.Zero(field.Type().Out(1)),
		}
	})
	field.Set(fn)
}

func callServiceValidateHandler(t *testing.T, handler Handlers, method string, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	m := reflect.ValueOf(handler).MethodByName(method)
	if !m.IsValid() {
		t.Fatalf("expected services.Handlers.%s to exist", method)
	}
	m.Call([]reflect.Value{reflect.ValueOf(w), reflect.ValueOf(r)})
}
