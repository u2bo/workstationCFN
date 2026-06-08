package main

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"

	serverservices "workstation-cfn/internal/server/services"
)

func TestServiceDeployCanSelectNodeFromComputePool(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNodeWithIdentity(t, handler, adminToken, map[string]any{
		"hostname":  "embedding-pool-worker",
		"node_type": "cpu",
	})

	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name": "Embedding CPU 池", "pool_type": "cpu", "status": "active",
	}, http.StatusCreated, &pool)
	poolID := pool["id"].(string)
	res := request(t, handler, "/api/v1/compute-pools/"+poolID+"/nodes/"+registered.NodeID, http.MethodPost, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected worker added to pool, got %d body=%s", res.Code, res.Body.String())
	}

	payload := map[string]any{
		"template_id":     "tpl_embedding",
		"scheduling_mode": "pool",
		"pool_id":         poolID,
		"parameters": map[string]any{
			"name":           "embedding-pool",
			"image":          serverservices.DomesticPythonRuntime,
			"port":           30081,
			"model_name":     serverservices.ModelScopeEmbedding,
			"model_source":   "modelscope",
			"pypi_index_url": serverservices.DomesticPyPIIndex,
			"data_dir":       "/models",
			"device_type":    "cpu",
		},
	}

	var validate map[string]any
	postJSON(t, handler, "/api/v1/services/deploy/validate", adminToken, payload, http.StatusOK, &validate)
	if validate["valid"] != true {
		t.Fatalf("expected pool deployment validation to pass, got %+v", validate)
	}
	selected, ok := validate["selected_node"].(map[string]any)
	if !ok || selected["id"] != registered.NodeID {
		t.Fatalf("expected validation to select pool worker %s, got %+v", registered.NodeID, validate["selected_node"])
	}

	var created struct {
		ServiceID string `json:"service_id"`
		Status    string `json:"status"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, payload, http.StatusCreated, &created)
	if created.ServiceID == "" {
		t.Fatalf("expected service id, got %+v", created)
	}

	var service map[string]any
	getJSON(t, handler, "/api/v1/services/"+created.ServiceID, adminToken, &service)
	if service["node_id"] != registered.NodeID {
		t.Fatalf("expected service deployed on selected pool node %s, got %+v", registered.NodeID, service["node_id"])
	}
	if service["scheduling_mode"] != "pool" || service["pool_id"] != poolID {
		t.Fatalf("expected service to keep pool scheduling metadata, got mode=%v pool=%v service=%+v", service["scheduling_mode"], service["pool_id"], service)
	}
	if service["pool_name"] != pool["name"] {
		t.Fatalf("expected service pool name %v, got %+v", pool["name"], service["pool_name"])
	}
}

func TestServicePoolDeployValidationBlocksPoolAdmissionFailure(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name":        "服务关闭调度池",
		"pool_type":   "cpu",
		"status":      "active",
		"schedulable": false,
	}, http.StatusCreated, &pool)
	poolID := pool["id"].(string)

	payload := map[string]any{
		"template_id":     "tpl_embedding",
		"scheduling_mode": "pool",
		"pool_id":         poolID,
		"parameters": map[string]any{
			"name":           "embedding-blocked",
			"image":          serverservices.DomesticPythonRuntime,
			"port":           30082,
			"model_name":     serverservices.ModelScopeEmbedding,
			"model_source":   "modelscope",
			"pypi_index_url": serverservices.DomesticPyPIIndex,
			"data_dir":       "/models",
			"device_type":    "cpu",
		},
	}

	var validate map[string]any
	postJSON(t, handler, "/api/v1/services/deploy/validate", adminToken, payload, http.StatusOK, &validate)
	if validate["valid"] == true || validate["reason"] != "POOL_NOT_SCHEDULABLE" || !contains(mustJSON(validate["pool_admission"]), "POOL_NOT_SCHEDULABLE") {
		t.Fatalf("expected pool admission to block service validation, got %+v", validate)
	}

	rawPayload, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	createRes := request(t, handler, "/api/v1/services", http.MethodPost, adminToken, rawPayload)
	if createRes.Code != http.StatusConflict {
		t.Fatalf("expected service create conflict, got %d body=%s", createRes.Code, createRes.Body.String())
	}
	var createError struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(createRes.Body.Bytes(), &createError); err != nil {
		t.Fatalf("decode create error: %v body=%s", err, createRes.Body.String())
	}
	if createError.Error.Code != "POOL_NOT_SCHEDULABLE" {
		t.Fatalf("expected service create to return pool admission reason, got %+v", createError)
	}
}
