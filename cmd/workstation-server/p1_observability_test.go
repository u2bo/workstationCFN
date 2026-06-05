package main

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

func TestP1DiscoveryStoresEvidenceAndJobHistory(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:    dbPath,
		PublicDir: filepath.Join("..", "..", "frontend"),
		DiscoveryScanner: func(req discoveryScanRequest) ([]discoveryCandidate, error) {
			return []discoveryCandidate{{
				IP:           "10.10.0.11",
				Hostname:     "gpu-linux-01",
				OSType:       "linux",
				NodeType:     "gpu",
				Reachability: "reachable",
				Notes:        "ssh, docker and k3s reachable",
				Metadata: map[string]any{
					"open_ports":           []int{22, 2375, 6443, 10250},
					"management_protocols": []string{"ssh"},
					"accelerator_hints":    []string{"nvidia"},
				},
			}}, nil
		},
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	postJSON(t, handler, "/api/v1/nodes/discovery/scan", adminToken, map[string]any{
		"subnet":    "10.10.0.0/24",
		"node_type": "gpu",
	}, http.StatusOK, nil)

	var jobs struct {
		Items []map[string]any `json:"items"`
	}
	getJSON(t, handler, "/api/v1/nodes/discovery/jobs", adminToken, &jobs)
	if len(jobs.Items) != 1 {
		t.Fatalf("expected 1 discovery job, got %+v", jobs)
	}
	if jobs.Items[0]["candidate_count"].(float64) != 1 {
		t.Fatalf("expected candidate_count=1, got %+v", jobs.Items[0])
	}

	var candidates discoveryCandidateList
	getJSON(t, handler, "/api/v1/nodes/discovery/candidates?page=1&page_size=10", adminToken, &candidates)
	if len(candidates.Items) != 1 {
		t.Fatalf("expected one candidate, got %+v", candidates)
	}

	var detail map[string]any
	getJSON(t, handler, "/api/v1/nodes/discovery/candidates/"+candidates.Items[0].ID, adminToken, &detail)
	if detail["confidence_score"].(float64) < 0.7 {
		t.Fatalf("expected confidence score >= 0.7, got %+v", detail)
	}
	if detail["management_protocol"] != "ssh" {
		t.Fatalf("expected management protocol ssh, got %+v", detail)
	}
}

func TestP1AlertCenterAggregatesAndAllowsAckResolve(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:     dbPath,
		PublicDir:  filepath.Join("..", "..", "frontend"),
		Deployer:   failingDeployer{},
		K3sChecker: okK3sChecker,
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name":       "ollama-alert",
			"image":      "ollama/ollama:latest",
			"port":       31434,
			"model_name": "llama3.1:8b",
			"data_dir":   "/data/ollama",
		},
	}, http.StatusCreated, nil)

	var alerts []map[string]any
	getJSON(t, handler, "/api/v1/alerts", adminToken, &alerts)
	if len(alerts) == 0 {
		t.Fatalf("expected at least one alert, got %+v", alerts)
	}
	alertID, _ := alerts[0]["id"].(string)
	if alertID == "" {
		t.Fatalf("expected alert id, got %+v", alerts[0])
	}

	postJSON(t, handler, "/api/v1/alerts/"+alertID+"/ack", adminToken, map[string]any{}, http.StatusOK, nil)
	var detail map[string]any
	getJSON(t, handler, "/api/v1/alerts/"+alertID, adminToken, &detail)
	if detail["status"] != "acknowledged" {
		t.Fatalf("expected acknowledged alert, got %+v", detail)
	}

	postJSON(t, handler, "/api/v1/alerts/"+alertID+"/resolve", adminToken, map[string]any{}, http.StatusOK, nil)
	getJSON(t, handler, "/api/v1/alerts/"+alertID, adminToken, &detail)
	if detail["status"] != "resolved" {
		t.Fatalf("expected resolved alert, got %+v", detail)
	}
}

func TestSyncAlertsSnapshotDoesNotBlockWhenResolvingStaleAlerts(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	now := contextNow(contextBackground())
	if _, err := app.sqlDB.Exec(`
INSERT INTO alerts (
  id, severity, category, source_type, source_id, source_name, title, message,
  status, dedupe_key, occurrence_count, payload_json, first_seen_at, last_seen_at, created_at, updated_at
) VALUES (?, 'warning', 'service', 'service', 'svc_missing', 'stale service', 'stale alert', 'stale alert message',
  'open', 'service::svc_missing::stale alert', 1, '{}', ?, ?, ?, ?)
`, "alert_stale", now, now, now, now); err != nil {
		t.Fatalf("insert stale alert: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- app.observabilityHandlers().SyncAlertsSnapshot()
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("sync alerts snapshot: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("syncAlertsSnapshot blocked while updating alerts during row iteration")
	}
}

func TestP1PlatformLogSearchCombinesServiceAndDiagnosticSources(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:    dbPath,
		PublicDir: filepath.Join("..", "..", "frontend"),
		DryRun:    true,
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var created struct {
		ServiceID string `json:"service_id"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name":       "ollama-log",
			"image":      "ollama/ollama:latest",
			"port":       31434,
			"model_name": "llama3.1:8b",
			"data_dir":   "/data/ollama",
		},
	}, http.StatusCreated, &created)

	postJSON(t, handler, "/api/agent/v1/diagnostics", registered.AgentToken, map[string]any{
		"node_id": registered.NodeID,
		"checks": []map[string]any{{
			"key":      "runtime.docker",
			"status":   "failing",
			"severity": "warning",
			"message":  "docker service is not healthy",
			"raw":      map[string]any{"state": "inactive"},
		}},
	}, http.StatusOK, nil)

	var logs struct {
		Items []map[string]any `json:"items"`
	}
	getJSON(t, handler, "/api/v1/logs?keyword=docker&page=1&page_size=20", adminToken, &logs)
	if len(logs.Items) == 0 {
		t.Fatalf("expected docker related logs, got %+v", logs)
	}

	var summary map[string]any
	getJSON(t, handler, "/api/v1/logs/summary", adminToken, &summary)
	if summary["total"].(float64) < 2 {
		t.Fatalf("expected total platform logs >= 2, got %+v", summary)
	}
}

func TestP1OpsWorkbenchSummarizesAlertsTasksAndEntities(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:     dbPath,
		PublicDir:  filepath.Join("..", "..", "frontend"),
		Deployer:   failingDeployer{},
		K3sChecker: okK3sChecker,
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name":       "ollama-workbench",
			"image":      "ollama/ollama:latest",
			"port":       31434,
			"model_name": "llama3.1:8b",
			"data_dir":   "/data/ollama",
		},
	}, http.StatusCreated, nil)

	if _, err := app.sqlDB.Exec(`UPDATE nodes SET last_heartbeat_at = ?, updated_at = ? WHERE id = ?`, 1, 1, registered.NodeID); err != nil {
		t.Fatalf("expire node heartbeat: %v", err)
	}

	var workbench map[string]any
	getJSON(t, handler, "/api/v1/ops/workbench", adminToken, &workbench)

	alerts, ok := workbench["open_alerts"].([]any)
	if !ok || len(alerts) == 0 {
		t.Fatalf("expected open alerts in workbench, got %+v", workbench)
	}
	tasks, ok := workbench["recent_failed_tasks"].([]any)
	if !ok || len(tasks) == 0 {
		t.Fatalf("expected recent failed tasks in workbench, got %+v", workbench)
	}
}

