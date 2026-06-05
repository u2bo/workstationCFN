package main

import (
	"path/filepath"
	"testing"

	servernodes "workstation-cfn/internal/server/nodes"
)

func TestClassifyDiscoveryPorts(t *testing.T) {
	for _, tc := range []struct {
		name      string
		openPorts map[int]bool
		wantOS    string
		wantNote  string
		wantOK    bool
	}{
		{
			name:      "linux via ssh",
			openPorts: map[int]bool{22: true},
			wantOS:    "linux",
			wantNote:  "ssh reachable",
			wantOK:    true,
		},
		{
			name:      "windows via rdp",
			openPorts: map[int]bool{3389: true},
			wantOS:    "windows",
			wantNote:  "rdp reachable",
			wantOK:    true,
		},
		{
			name:      "windows via winrm",
			openPorts: map[int]bool{5985: true},
			wantOS:    "windows",
			wantNote:  "winrm reachable",
			wantOK:    true,
		},
		{
			name:      "windows via rpc smb",
			openPorts: map[int]bool{135: true, 445: true},
			wantOS:    "windows",
			wantNote:  "rpc and smb reachable",
			wantOK:    true,
		},
		{
			name:      "smb alone not enough",
			openPorts: map[int]bool{445: true},
			wantOS:    "",
			wantNote:  "",
			wantOK:    false,
		},
		{
			name:      "web ports not enough",
			openPorts: map[int]bool{80: true, 443: true},
			wantOS:    "",
			wantNote:  "",
			wantOK:    false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotOS, gotNote, gotOK := servernodes.ClassifyDiscoveryPorts(tc.openPorts)
			if gotOS != tc.wantOS || gotNote != tc.wantNote || gotOK != tc.wantOK {
				t.Fatalf("classifyDiscoveryPorts(%v) = (%q, %q, %v), want (%q, %q, %v)", tc.openPorts, gotOS, gotNote, gotOK, tc.wantOS, tc.wantNote, tc.wantOK)
			}
		})
	}
}

func TestDiscoveryCandidatesListPagination(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	for i, candidate := range []map[string]any{
		{"ip": "10.0.0.11", "hostname": "linux-01", "os_type": "linux", "node_type": "gpu", "notes": "first"},
		{"ip": "10.0.0.12", "hostname": "windows-01", "os_type": "windows", "node_type": "cpu", "notes": "second"},
		{"ip": "10.0.0.13", "hostname": "linux-02", "os_type": "linux", "node_type": "npu", "notes": "third"},
	} {
		postJSON(t, handler, "/api/v1/nodes/discovery/candidates", adminToken, candidate, 201, nil)
		if i == 1 {
			postJSON(t, handler, "/api/v1/nodes/discovery/candidates", adminToken, map[string]any{
				"ip":        "10.0.0.12",
				"hostname":  "windows-01-updated",
				"os_type":   "windows",
				"node_type": "cpu",
				"notes":     "updated",
			}, 201, nil)
		}
	}

	var result discoveryCandidateList
	getJSON(t, handler, "/api/v1/nodes/discovery/candidates?page=2&page_size=2", adminToken, &result)

	if len(result.Items) != 1 {
		t.Fatalf("expected 1 item on page 2, got %+v", result)
	}
	if result.Pagination.Page != 2 || result.Pagination.PageSize != 2 || result.Pagination.Total != 3 || result.Pagination.TotalPages != 2 {
		t.Fatalf("unexpected pagination: %+v", result.Pagination)
	}
	if result.Items[0].IP != "10.0.0.11" {
		t.Fatalf("expected oldest candidate on page 2, got %+v", result.Items[0])
	}
}

func TestDiscoveryCandidatesListDefaultsToLatestScanPlusManualCandidates(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	scanRound := 0
	app, err := newApp(appConfig{
		DBPath:    dbPath,
		PublicDir: filepath.Join("..", "..", "frontend"),
		DiscoveryScanner: func(req discoveryScanRequest) ([]discoveryCandidate, error) {
			scanRound++
			switch scanRound {
			case 1:
				return []discoveryCandidate{
					{Hostname: "edge-a", IP: "192.168.1.21", OSType: "linux", NodeType: "gpu", Reachability: "reachable", Notes: "ssh reachable"},
					{Hostname: "edge-b", IP: "192.168.1.22", OSType: "linux", NodeType: "gpu", Reachability: "reachable", Notes: "ssh reachable"},
					{Hostname: "edge-c", IP: "192.168.1.23", OSType: "windows", NodeType: "gpu", Reachability: "reachable", Notes: "rdp reachable"},
				}, nil
			case 2:
				return []discoveryCandidate{
					{Hostname: "edge-d", IP: "192.168.1.31", OSType: "linux", NodeType: "gpu", Reachability: "reachable", Notes: "ssh reachable"},
				}, nil
			default:
				return []discoveryCandidate{}, nil
			}
		},
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	postJSON(t, handler, "/api/v1/nodes/discovery/scan", adminToken, map[string]any{
		"subnet": "192.168.1.0/24",
	}, 200, nil)

	postJSON(t, handler, "/api/v1/nodes/discovery/candidates", adminToken, map[string]any{
		"ip":        "10.10.0.50",
		"hostname":  "manual-win-01",
		"os_type":   "windows",
		"node_type": "cpu",
		"notes":     "manual candidate",
	}, 201, nil)

	postJSON(t, handler, "/api/v1/nodes/discovery/scan", adminToken, map[string]any{
		"subnet": "192.168.1.0/24",
	}, 200, nil)

	var result discoveryCandidateList
	getJSON(t, handler, "/api/v1/nodes/discovery/candidates?page=1&page_size=10", adminToken, &result)

	if result.Pagination.Total != 2 || len(result.Items) != 2 {
		t.Fatalf("expected latest scan candidate plus manual candidate, got %+v", result)
	}

	ips := map[string]bool{}
	for _, item := range result.Items {
		ips[item.IP] = true
	}
	if !ips["192.168.1.31"] || !ips["10.10.0.50"] {
		t.Fatalf("expected latest scan and manual candidate only, got %+v", result.Items)
	}
	if ips["192.168.1.21"] || ips["192.168.1.22"] || ips["192.168.1.23"] {
		t.Fatalf("expected stale scan candidates to be hidden, got %+v", result.Items)
	}
}
