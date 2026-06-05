package nodes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestHandleAgentK3sJoinConfigUsesRequestServerOverride(t *testing.T) {
	handler := Handlers{}
	assignK3sJoinConfigResolver(t, &handler, func(ctx context.Context, req K3sJoinConfigRequest) (K3sJoinConfigResponse, error) {
		if req.RegistrationToken != "join_token_1" {
			t.Fatalf("unexpected registration token: %q", req.RegistrationToken)
		}
		if req.BaseURL != "http://10.2.3.4:63382" {
			t.Fatalf("unexpected base url: %q", req.BaseURL)
		}
		return K3sJoinConfigResponse{
			Enabled: true,
			Server:  "https://10.2.3.4:6443",
			Token:   "k3s_token",
			Version: "v1.35.5+k3s1",
		}, nil
	})

	req := httptest.NewRequest(http.MethodPost, "/api/agent/v1/k3s-join-config", strings.NewReader(`{"registration_token":"join_token_1","server":"http://10.2.3.4:63382"}`))
	rec := httptest.NewRecorder()
	callNodesHandler(t, handler, "HandleAgentK3sJoinConfig", rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	var envelope struct {
		Data K3sJoinConfigResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v body=%s", err, rec.Body.String())
	}
	if !envelope.Data.Enabled || envelope.Data.Server != "https://10.2.3.4:6443" || envelope.Data.Token != "k3s_token" {
		t.Fatalf("unexpected response: %+v", envelope.Data)
	}
}

func TestHandleAgentK3sJoinConfigDefaultsBaseURLFromHost(t *testing.T) {
	handler := Handlers{}
	assignK3sJoinConfigResolver(t, &handler, func(ctx context.Context, req K3sJoinConfigRequest) (K3sJoinConfigResponse, error) {
		if req.BaseURL != "http://example.local:63382" {
			t.Fatalf("unexpected base url: %q", req.BaseURL)
		}
		return K3sJoinConfigResponse{Enabled: false, Version: "v1.35.5+k3s1"}, nil
	})

	req := httptest.NewRequest(http.MethodPost, "/api/agent/v1/k3s-join-config", strings.NewReader(`{"registration_token":"join_token_1"}`))
	req.Host = "example.local:63382"
	rec := httptest.NewRecorder()
	callNodesHandler(t, handler, "HandleAgentK3sJoinConfig", rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandleAgentK3sJoinConfigRejectsInvalidMethod(t *testing.T) {
	handler := Handlers{}
	req := httptest.NewRequest(http.MethodGet, "/api/agent/v1/k3s-join-config", nil)
	rec := httptest.NewRecorder()

	callNodesHandler(t, handler, "HandleAgentK3sJoinConfig", rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func assignK3sJoinConfigResolver(t *testing.T, handler *Handlers, fn func(context.Context, K3sJoinConfigRequest) (K3sJoinConfigResponse, error)) {
	t.Helper()
	field := reflect.ValueOf(handler).Elem().FieldByName("ResolveK3sJoinConfig")
	if !field.IsValid() {
		t.Fatal("expected Handlers.ResolveK3sJoinConfig field to exist")
	}
	field.Set(reflect.ValueOf(fn))
}
