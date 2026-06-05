package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestHandleServiceRouteReturnsDetailLogsAndEvents(t *testing.T) {
	handler := Handlers{}
	assignServiceRouteCallbacks(t, &handler)

	t.Run("detail", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/services/svc_1", nil)
		res := httptest.NewRecorder()

		callServiceRouteHandler(t, handler, res, req, "usr_admin")

		if res.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
		}
		var envelope struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("decode detail response: %v body=%s", err, res.Body.String())
		}
		if envelope.Data["id"] != "svc_1" || envelope.Data["kind"] != "detail" {
			t.Fatalf("unexpected detail payload: %+v", envelope.Data)
		}
	})

	t.Run("logs", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/services/svc_1/logs?tail=20", nil)
		res := httptest.NewRecorder()

		callServiceRouteHandler(t, handler, res, req, "usr_admin")

		if res.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
		}
		var envelope struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("decode logs response: %v body=%s", err, res.Body.String())
		}
		lines := envelope.Data["lines"].([]any)
		first := lines[0].(map[string]any)
		if len(lines) != 1 || first["tail"] != float64(20) || first["service_id"] != "svc_1" {
			t.Fatalf("unexpected logs payload: %+v", envelope.Data)
		}
	})

	t.Run("events", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/services/svc_1/events", nil)
		res := httptest.NewRecorder()

		callServiceRouteHandler(t, handler, res, req, "usr_admin")

		if res.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
		}
		var envelope struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("decode events response: %v body=%s", err, res.Body.String())
		}
		if len(envelope.Data) != 1 || envelope.Data[0]["service_id"] != "svc_1" {
			t.Fatalf("unexpected events payload: %+v", envelope.Data)
		}
	})
}

func TestHandleServiceRouteDispatchesActionsAndDelete(t *testing.T) {
	handler := Handlers{}
	assignServiceRouteCallbacks(t, &handler)

	for _, tc := range []struct {
		name   string
		method string
		path   string
		action string
	}{
		{name: "restart", method: http.MethodPost, path: "/api/v1/services/svc_1/restart", action: "restart"},
		{name: "delete", method: http.MethodDelete, path: "/api/v1/services/svc_1", action: "delete"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			res := httptest.NewRecorder()

			callServiceRouteHandler(t, handler, res, req, "usr_admin")

			if res.Code != http.StatusOK {
				t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
			}
			var envelope struct {
				Data map[string]any `json:"data"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("decode action response: %v body=%s", err, res.Body.String())
			}
			if envelope.Data["service_id"] != "svc_1" || envelope.Data["action"] != tc.action || envelope.Data["actor_id"] != "usr_admin" {
				t.Fatalf("unexpected action payload: %+v", envelope.Data)
			}
		})
	}
}

func TestHandleServiceRouteRejectsUnsupportedRoute(t *testing.T) {
	handler := Handlers{}
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/services/svc_1/logs", nil)
	res := httptest.NewRecorder()

	callServiceRouteHandler(t, handler, res, req, "usr_admin")

	if res.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", res.Code, res.Body.String())
	}
}

func assignServiceRouteCallbacks(t *testing.T, handler *Handlers) {
	t.Helper()
	value := reflect.ValueOf(handler).Elem()

	setFuncField(t, value.FieldByName("ServiceDetail"), func(args []reflect.Value, outType reflect.Type) []reflect.Value {
		serviceID := args[0].String()
		return []reflect.Value{
			reflect.ValueOf(map[string]any{"id": serviceID, "kind": "detail"}),
			reflect.Zero(outType.Out(1)),
		}
	})

	setFuncField(t, value.FieldByName("ServiceLogs"), func(args []reflect.Value, outType reflect.Type) []reflect.Value {
		serviceID := args[0].String()
		tail := args[1].Int()
		return []reflect.Value{
			reflect.ValueOf([]map[string]any{{"service_id": serviceID, "tail": tail}}),
			reflect.Zero(outType.Out(1)),
		}
	})

	setFuncField(t, value.FieldByName("ServiceEvents"), func(args []reflect.Value, outType reflect.Type) []reflect.Value {
		serviceID := args[0].String()
		return []reflect.Value{
			reflect.ValueOf([]map[string]any{{"service_id": serviceID, "kind": "event"}}),
			reflect.Zero(outType.Out(1)),
		}
	})

	setFuncField(t, value.FieldByName("ServiceAction"), func(args []reflect.Value, outType reflect.Type) []reflect.Value {
		serviceID := args[0].String()
		action := args[1].String()
		actorID := args[2].String()
		return []reflect.Value{
			reflect.ValueOf(map[string]any{"service_id": serviceID, "action": action, "actor_id": actorID}),
			reflect.Zero(outType.Out(1)),
		}
	})
}

func setFuncField(t *testing.T, field reflect.Value, impl func([]reflect.Value, reflect.Type) []reflect.Value) {
	t.Helper()
	if !field.IsValid() {
		t.Fatal("expected service route callback field to exist")
	}
	fn := reflect.MakeFunc(field.Type(), func(args []reflect.Value) []reflect.Value {
		return impl(args, field.Type())
	})
	field.Set(fn)
}

func callServiceRouteHandler(t *testing.T, handler Handlers, w http.ResponseWriter, r *http.Request, actorID string) {
	t.Helper()
	m := reflect.ValueOf(handler).MethodByName("HandleServiceRoute")
	if !m.IsValid() {
		t.Fatal("expected services.Handlers.HandleServiceRoute to exist")
	}
	m.Call([]reflect.Value{reflect.ValueOf(w), reflect.ValueOf(r), reflect.ValueOf(actorID)})
}
