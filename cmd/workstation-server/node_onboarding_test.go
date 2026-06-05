package main

import (
	"net/http"
	"path/filepath"
	"testing"

	servernodes "workstation-cfn/internal/server/nodes"
)

func TestAgentInstallReportUploadAndList(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	postJSON(t, handler, "/api/agent/v1/install-reports", registered.AgentToken, map[string]any{
		"node_id":     registered.NodeID,
		"phase":       "install",
		"status":      "failed",
		"summary":     "k3s agent failed to start",
		"checks":      []map[string]any{{"key": "k3s_agent", "status": "failed", "message": "service inactive"}},
		"remediation": "check journalctl -u k3s-agent.service",
	}, http.StatusOK, nil)

	var reports map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID+"/install-reports", adminToken, &reports)
	items := reports["items"].([]any)
	if len(items) != 1 || !contains(mustJSON(items), "k3s agent failed to start") {
		t.Fatalf("expected install report to be listed, got %+v", reports)
	}
}

func TestDiscoveryCandidateExposesOnboardingStage(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var candidate map[string]any
	postJSON(t, handler, "/api/v1/nodes/discovery/candidates", adminToken, map[string]any{
		"ip": "10.1.1.80", "hostname": "worker-80", "os_type": "linux", "node_type": "cpu",
	}, http.StatusCreated, &candidate)
	assertOnboardingStage(t, candidate, "discovered")

	var invite struct {
		Token     string         `json:"token"`
		Candidate map[string]any `json:"candidate"`
	}
	postJSON(t, handler, "/api/v1/nodes/discovery/candidates/"+stringValue(candidate["id"])+"/invite", adminToken, map[string]any{
		"expires_in_minutes": 60,
	}, http.StatusOK, &invite)
	assertOnboardingStage(t, invite.Candidate, "invited")

	postJSON(t, handler, "/api/agent/v1/install-reports", "", map[string]any{
		"registration_token": invite.Token,
		"phase":              "install",
		"status":             "running",
		"summary":            "installing workstation agent",
	}, http.StatusOK, nil)

	getJSON(t, handler, "/api/v1/nodes/discovery/candidates/"+stringValue(candidate["id"]), adminToken, &candidate)
	assertOnboardingStage(t, candidate, "installing")

	var registered agentRegisterResponse
	postJSON(t, handler, "/api/agent/v1/register", "", map[string]any{
		"registration_token": invite.Token,
		"hostname":           "worker-80",
		"ip":                 "10.1.1.80",
		"os":                 "linux",
		"os_version":         "Ubuntu 22.04",
		"arch":               "amd64",
		"k8s_node_name":      "worker-80",
		"agent_version":      "0.1.0",
		"node_type":          "cpu",
	}, http.StatusCreated, &registered)

	getJSON(t, handler, "/api/v1/nodes/discovery/candidates/"+stringValue(candidate["id"]), adminToken, &candidate)
	assertOnboardingStage(t, candidate, "registered")
	if candidate["registered_node_id"] != registered.NodeID {
		t.Fatalf("expected candidate to link registered node %s, got %+v", registered.NodeID, candidate)
	}
}

func TestNodeDetailExposesSchedulableOnboardingStage(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:    dbPath,
		PublicDir: filepath.Join("..", "..", "frontend"),
		DryRun:    true,
		K3sChecker: func() k3sCheckResult {
			return k3sCheckResult{
				OK:      true,
				Status:  "ready",
				Message: "test k3s ready",
				Nodes: map[string]servernodes.K3sNodeStatus{
					"worker-90": {Name: "worker-90", Ready: true, OS: "linux"},
				},
			}
		},
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	registered := registerNodeWithIdentity(t, handler, adminToken, map[string]any{
		"hostname":      "worker-90",
		"ip":            "10.1.1.90",
		"os":            "linux",
		"k8s_node_name": "worker-90",
		"node_type":     "cpu",
	})

	var detail map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID, adminToken, &detail)
	assertOnboardingStage(t, detail, "schedulable")
	onboarding := detail["onboarding"].(map[string]any)
	if onboarding["next_action"] == "" {
		t.Fatalf("expected onboarding next_action to explain current state, got %+v", onboarding)
	}
}

func TestDiscoveryScanJobProgressAndFiltering(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{
		DBPath:    dbPath,
		PublicDir: filepath.Join("..", "..", "frontend"),
		DryRun:    true,
		DiscoveryScanner: func(req discoveryScanRequest) ([]discoveryCandidate, error) {
			if req.Subnet == "10.20.1.0/30" {
				return []discoveryCandidate{{IP: "10.20.1.2", Hostname: "worker-a", OSType: "linux", NodeType: "cpu"}}, nil
			}
			return []discoveryCandidate{{IP: "10.20.2.2", Hostname: "worker-b", OSType: "linux", NodeType: "gpu"}}, nil
		},
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var firstScan map[string]any
	postJSON(t, handler, "/api/v1/nodes/discovery/scan", adminToken, map[string]any{
		"subnet": "10.20.1.0/30", "node_type": "cpu",
	}, http.StatusOK, &firstScan)
	firstJob := firstScan["job"].(map[string]any)
	firstJobID := stringValue(firstJob["id"])

	postJSON(t, handler, "/api/v1/nodes/discovery/scan", adminToken, map[string]any{
		"subnet": "10.20.2.0/30", "node_type": "gpu",
	}, http.StatusOK, nil)

	var jobs map[string]any
	getJSON(t, handler, "/api/v1/nodes/discovery/jobs", adminToken, &jobs)
	job := findScanJobByID(t, jobs["items"].([]any), firstJobID)
	if job["scanned_count"] != float64(1) || job["candidate_count"] != float64(1) || job["progress_percent"] != float64(100) {
		t.Fatalf("expected completed scan progress, got %+v", job)
	}

	var candidates discoveryCandidateList
	getJSON(t, handler, "/api/v1/nodes/discovery/candidates?scan_job_id="+firstJobID+"&page=1&page_size=10", adminToken, &candidates)
	if len(candidates.Items) != 1 || candidates.Items[0].IP != "10.20.1.2" || candidates.Items[0].ScanJobID != firstJobID {
		t.Fatalf("expected scan_job_id filter to return only first scan candidates, got %+v", candidates)
	}
}

func TestDiscoveryScanJobDetailAndCancel(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	job, err := app.createDiscoveryScanJobRecord(contextBackground(), servernodes.DiscoveryScanHTTPRequest{Subnet: "10.30.1.0/24", NodeType: "cpu"}, "usr_test")
	if err != nil {
		t.Fatalf("create scan job: %v", err)
	}

	var detail map[string]any
	getJSON(t, handler, "/api/v1/nodes/discovery/jobs/"+job.ID, adminToken, &detail)
	if detail["id"] != job.ID || detail["status"] != "running" {
		t.Fatalf("expected scan job detail, got %+v", detail)
	}

	postJSON(t, handler, "/api/v1/nodes/discovery/jobs/"+job.ID+"/cancel", adminToken, map[string]any{}, http.StatusOK, &detail)
	if detail["status"] != "cancel_requested" || detail["cancel_requested_at"] == nil {
		t.Fatalf("expected cancel_requested scan job, got %+v", detail)
	}
}

func assertOnboardingStage(t *testing.T, item map[string]any, want string) {
	t.Helper()
	onboarding, ok := item["onboarding"].(map[string]any)
	if !ok {
		t.Fatalf("expected onboarding field on %+v", item)
	}
	if onboarding["stage"] != want {
		t.Fatalf("expected onboarding stage %q, got %+v", want, onboarding)
	}
}

func findScanJobByID(t *testing.T, items []any, id string) map[string]any {
	t.Helper()
	for _, item := range items {
		job, ok := item.(map[string]any)
		if ok && job["id"] == id {
			return job
		}
	}
	t.Fatalf("expected scan job %s in %+v", id, items)
	return nil
}

