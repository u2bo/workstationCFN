package nodes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleAgentInstallReportsPassesPayloadAndBearerToken(t *testing.T) {
	var gotBearer string
	handler := Handlers{
		UploadInstallReport: func(_ context.Context, req AgentInstallReportUploadRequest, bearerToken string) (InstallReportResponse, error) {
			gotBearer = bearerToken
			if req.NodeID != "node_1" || req.Phase != "install" || req.Status != "failed" {
				t.Fatalf("unexpected install report payload: %+v", req)
			}
			return InstallReportResponse{ID: "air_1", NodeID: req.NodeID, Phase: req.Phase, Status: req.Status, CreatedAt: "2026-06-04T00:00:00Z"}, nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/agent/v1/install-reports", strings.NewReader(`{"node_id":"node_1","phase":"install","status":"failed","summary":"k3s agent failed"}`))
	req.Header.Set("authorization", "Bearer agent_token_1")
	rec := httptest.NewRecorder()
	callNodesHandler(t, handler, "HandleAgentInstallReports", rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotBearer != "agent_token_1" {
		t.Fatalf("unexpected bearer token: %q", gotBearer)
	}
}

func TestHandleAgentRegisterReturnsCreatedResponse(t *testing.T) {
	handler := Handlers{
		RegisterAgent: func(_ context.Context, req AgentRegisterRequest) (AgentRegisterResponse, error) {
			if req.RegistrationToken != "join_1" || req.Hostname != "worker-1" || req.NodeType != "cpu" {
				t.Fatalf("unexpected register payload: %+v", req)
			}
			return AgentRegisterResponse{NodeID: "node_1", AgentToken: "agent_1", HeartbeatIntervalSeconds: 15, MetricsIntervalSeconds: 30}, nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/agent/v1/register", strings.NewReader(`{"registration_token":"join_1","hostname":"worker-1","node_type":"cpu"}`))
	rec := httptest.NewRecorder()
	callNodesHandler(t, handler, "HandleAgentRegister", rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	var envelope struct {
		Data AgentRegisterResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v body=%s", err, rec.Body.String())
	}
	if envelope.Data.NodeID != "node_1" || envelope.Data.AgentToken != "agent_1" {
		t.Fatalf("unexpected response: %+v", envelope.Data)
	}
}

func TestHandleAgentHeartbeatPassesPayloadAndBearerToken(t *testing.T) {
	var gotBearer string
	handler := Handlers{
		RecordAgentHeartbeat: func(_ context.Context, req AgentHeartbeatPayload, bearerToken string) error {
			gotBearer = bearerToken
			if stringValue(req["node_id"]) != "node_1" || stringValue(req["status"]) != "ok" {
				t.Fatalf("unexpected heartbeat payload: %+v", req)
			}
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/agent/v1/heartbeat", strings.NewReader(`{"node_id":"node_1","status":"ok"}`))
	req.Header.Set("authorization", "Bearer agent_token_1")
	rec := httptest.NewRecorder()
	callNodesHandler(t, handler, "HandleAgentHeartbeat", rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotBearer != "agent_token_1" {
		t.Fatalf("unexpected bearer token: %q", gotBearer)
	}
}

func TestHandleAgentMetricsPassesPayloadAndBearerToken(t *testing.T) {
	var gotBearer string
	handler := Handlers{
		RecordAgentMetrics: func(_ context.Context, req AgentMetricsPayload, bearerToken string) error {
			gotBearer = bearerToken
			cpu := mapValue(req["cpu"])
			if stringValue(req["node_id"]) != "node_1" || numberValue(cpu["usage_percent"]) != 42 {
				t.Fatalf("unexpected metrics payload: %+v", req)
			}
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/agent/v1/metrics", strings.NewReader(`{"node_id":"node_1","cpu":{"usage_percent":42}}`))
	req.Header.Set("authorization", "Bearer agent_token_1")
	rec := httptest.NewRecorder()
	callNodesHandler(t, handler, "HandleAgentMetrics", rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotBearer != "agent_token_1" {
		t.Fatalf("unexpected bearer token: %q", gotBearer)
	}
}

func TestHandleAgentAcceleratorsPassesPayloadAndBearerToken(t *testing.T) {
	var gotBearer string
	handler := Handlers{
		RecordAgentAccelerators: func(_ context.Context, req AgentAcceleratorUploadRequest, bearerToken string) error {
			gotBearer = bearerToken
			if req.NodeID != "node_1" || len(req.Accelerators) != 1 || stringValue(req.Accelerators[0]["model"]) != "RTX 4090" {
				t.Fatalf("unexpected accelerator payload: %+v", req)
			}
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/agent/v1/accelerators", strings.NewReader(`{"node_id":"node_1","accelerators":[{"model":"RTX 4090"}]}`))
	req.Header.Set("authorization", "Bearer agent_token_1")
	rec := httptest.NewRecorder()
	callNodesHandler(t, handler, "HandleAgentAccelerators", rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotBearer != "agent_token_1" {
		t.Fatalf("unexpected bearer token: %q", gotBearer)
	}
}

func TestHandleAgentDiagnosticsPassesPayloadAndBearerToken(t *testing.T) {
	var gotBearer string
	handler := Handlers{
		RecordAgentDiagnostics: func(_ context.Context, req AgentDiagnosticsUploadRequest, bearerToken string) error {
			gotBearer = bearerToken
			if req.NodeID != "node_1" || len(req.Checks) != 1 || stringValue(req.Checks[0]["key"]) != "runtime.docker" {
				t.Fatalf("unexpected diagnostic payload: %+v", req)
			}
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/agent/v1/diagnostics", strings.NewReader(`{"node_id":"node_1","checks":[{"key":"runtime.docker"}]}`))
	req.Header.Set("authorization", "Bearer agent_token_1")
	rec := httptest.NewRecorder()
	callNodesHandler(t, handler, "HandleAgentDiagnostics", rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotBearer != "agent_token_1" {
		t.Fatalf("unexpected bearer token: %q", gotBearer)
	}
}

func TestHandleAgentHardwareTopologyPassesPayloadAndBearerToken(t *testing.T) {
	var gotBearer string
	handler := Handlers{
		RecordAgentHardwareTopology: func(_ context.Context, req AgentHardwareTopologyUploadRequest, bearerToken string) error {
			gotBearer = bearerToken
			if req.NodeID != "node_1" || req.Status != "partial" || len(req.NetworkInterfaces) != 1 || len(req.DeviceLinks) != 1 {
				t.Fatalf("unexpected hardware topology payload: %+v", req)
			}
			if stringValue(req.NetworkInterfaces[0]["name"]) != "eth0" || stringValue(req.DeviceLinks[0]["relation_type"]) != "same_numa_node" {
				t.Fatalf("unexpected hardware topology nested payload: %+v", req)
			}
			return nil
		},
	}

	body := `{"node_id":"node_1","status":"partial","collector_version":"0.1.0","network_interfaces":[{"name":"eth0","status":"up"}],"device_links":[{"source_type":"accelerator","source_id":"GPU-1","target_type":"network_interface","target_id":"eth0","relation_type":"same_numa_node","status":"ok"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/agent/v1/hardware-topology", strings.NewReader(body))
	req.Header.Set("authorization", "Bearer agent_token_1")
	rec := httptest.NewRecorder()
	callNodesHandler(t, handler, "HandleAgentHardwareTopology", rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotBearer != "agent_token_1" {
		t.Fatalf("unexpected bearer token: %q", gotBearer)
	}
}
