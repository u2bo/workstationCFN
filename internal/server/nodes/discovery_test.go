package nodes

import (
	"database/sql"
	"errors"
	"testing"

	"workstation-cfn/internal/server/httpapi"
)

func TestClassifyDiscoveryPorts(t *testing.T) {
	tests := []struct {
		name       string
		openPorts  map[int]bool
		wantOS     string
		wantNote   string
		wantOK     bool
		wantProto  string
		wantSorted []int
	}{
		{
			name:       "ssh means linux",
			openPorts:  map[int]bool{22: true, 3389: false},
			wantOS:     "linux",
			wantNote:   "ssh reachable",
			wantOK:     true,
			wantProto:  "ssh",
			wantSorted: []int{22},
		},
		{
			name:       "rdp wins for windows",
			openPorts:  map[int]bool{22: true, 3389: true},
			wantOS:     "windows",
			wantNote:   "rdp reachable",
			wantOK:     true,
			wantProto:  "ssh",
			wantSorted: []int{22, 3389},
		},
		{
			name:       "unrecognized ports are ignored",
			openPorts:  map[int]bool{80: true},
			wantOK:     false,
			wantSorted: []int{80},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotOS, gotNote, gotOK := ClassifyDiscoveryPorts(tt.openPorts)
			if gotOS != tt.wantOS || gotNote != tt.wantNote || gotOK != tt.wantOK {
				t.Fatalf("classification=(%q,%q,%v), want (%q,%q,%v)", gotOS, gotNote, gotOK, tt.wantOS, tt.wantNote, tt.wantOK)
			}
			if got := DiscoveryManagementProtocol(tt.openPorts); got != tt.wantProto {
				t.Fatalf("protocol=%q, want %q", got, tt.wantProto)
			}
			assertIntSlice(t, SortedOpenPorts(tt.openPorts), tt.wantSorted)
		})
	}
}

func TestDiscoverySourceDefaults(t *testing.T) {
	if got := NormalizeDiscoverySource(" manual "); got != "manual" {
		t.Fatalf("manual source normalized to %q", got)
	}
	if got := NormalizeDiscoverySource("bad"); got != "scan" {
		t.Fatalf("unknown source normalized to %q", got)
	}
	if got := DefaultDiscoveryStatus("manual"); got != "manual" {
		t.Fatalf("manual status=%q", got)
	}
	if got := DefaultDiscoveryStatus("scan"); got != "discovered" {
		t.Fatalf("scan status=%q", got)
	}
}

func TestEnumerateIPv4CIDRHosts(t *testing.T) {
	got, err := EnumerateIPv4CIDRHosts(" 10.0.0.0/30 ", 10)
	if err != nil {
		t.Fatalf("enumerate subnet: %v", err)
	}
	assertStringSlice(t, got, []string{"10.0.0.1", "10.0.0.2", "10.0.0.3"})
}

func TestEnumerateIPv4CIDRHostsAppliesDefaultLimit(t *testing.T) {
	got, err := EnumerateIPv4CIDRHosts("10.0.0.0/24", 0)
	if err != nil {
		t.Fatalf("enumerate subnet: %v", err)
	}
	if len(got) != 255 {
		t.Fatalf("expected /24 host enumeration to return 255 addresses with default limit, got %d", len(got))
	}
}

func TestEnumerateIPv4CIDRHostsRejectsInvalidInput(t *testing.T) {
	cases := []string{"", "bad", "2001:db8::/120"}
	for _, input := range cases {
		if _, err := EnumerateIPv4CIDRHosts(input, 10); err == nil {
			t.Fatalf("expected %q to be rejected", input)
		}
	}
}

func TestDeriveDiscoveryEvidence(t *testing.T) {
	got := DeriveDiscoveryEvidence(DiscoveryEvidenceInput{
		Metadata: map[string]any{
			"open_ports":           []any{float64(5985), 445},
			"management_protocols": []any{"winrm"},
			"accelerator_hints":    []string{"gpu"},
		},
		Notes:    "WinRM reachable",
		OSType:   "windows",
		NodeType: "gpu",
	})

	if got.ManagementProtocol != "winrm" {
		t.Fatalf("protocol=%q, want winrm", got.ManagementProtocol)
	}
	assertIntSlice(t, got.OpenPorts, []int{445, 5985})
	if got.ConfidenceScore != 0.95 {
		t.Fatalf("confidence=%v, want 0.95", got.ConfidenceScore)
	}
	if got.Evidence["note"] != "WinRM reachable" || got.Evidence["os_type"] != "windows" || got.Evidence["node_type"] != "gpu" {
		t.Fatalf("expected enriched evidence, got %+v", got.Evidence)
	}
}

func TestDeriveDiscoveryEvidenceInfersProtocolFromNotes(t *testing.T) {
	got := DeriveDiscoveryEvidence(DiscoveryEvidenceInput{
		Notes:    "ssh reachable",
		OSType:   "linux",
		NodeType: "cpu",
	})
	if got.ManagementProtocol != "ssh" {
		t.Fatalf("protocol=%q, want ssh", got.ManagementProtocol)
	}
	if got.ConfidenceScore != 0.75 {
		t.Fatalf("confidence=%v, want 0.75", got.ConfidenceScore)
	}
}

func TestNormalizeDiscoveryCandidate(t *testing.T) {
	got := NormalizeDiscoveryCandidate(DiscoveryCandidateInput{
		ScanJobID:        " scan_1 ",
		Source:           "manual",
		Hostname:         " worker-1 ",
		IP:               " 10.1.1.10 ",
		OSType:           "win",
		NodeType:         "bad",
		Status:           "",
		Reachability:     "",
		Notes:            "ssh reachable",
		LastError:        " old error ",
		LastJoinTokenID:  " join_1 ",
		RegisteredNodeID: " node_1 ",
		Metadata: map[string]any{
			"open_ports": []any{float64(22)},
		},
	})

	if got.ScanJobID != " scan_1 " || got.Hostname != " worker-1 " {
		t.Fatalf("fields outside normalization scope should remain unchanged, got %+v", got)
	}
	if got.Source != "manual" || got.OSType != "windows" || got.NodeType != "gpu" {
		t.Fatalf("expected source/os/node type normalization, got %+v", got)
	}
	if got.IP != "10.1.1.10" {
		t.Fatalf("expected IP to be trimmed, got %+v", got)
	}
	if got.Status != "manual" || got.Reachability != "unknown" {
		t.Fatalf("expected default status/reachability, got %+v", got)
	}
	if got.ManagementProtocol != "ssh" || got.ConfidenceScore <= 0 {
		t.Fatalf("expected evidence enrichment, got %+v", got)
	}
	if got.InvalidIP {
		t.Fatalf("expected valid IP, got %+v", got)
	}
}

func TestNormalizeDiscoveryCandidateRejectsBlankIP(t *testing.T) {
	got := NormalizeDiscoveryCandidate(DiscoveryCandidateInput{
		Source:   "scan",
		IP:       " ",
		OSType:   "linux",
		NodeType: "cpu",
	})
	if !got.InvalidIP {
		t.Fatalf("expected blank IP to be invalid, got %+v", got)
	}
	if got.Source != "scan" || got.Status != "discovered" || got.Reachability != "unknown" {
		t.Fatalf("expected other defaults to still be applied, got %+v", got)
	}
}

func TestNewDiscoveryScanJobDraft(t *testing.T) {
	got := NewDiscoveryScanJobDraft("scan_1", " 10.1.1.0/24 ", "bad", "2026-06-02T12:00:00Z")
	if got.ID != "scan_1" || got.Subnet != "10.1.1.0/24" || got.NodeType != "gpu" {
		t.Fatalf("unexpected draft identity fields: %+v", got)
	}
	if got.Status != "running" || got.CandidateCount != 0 || got.ScannedCount != 0 || got.FailedCount != 0 || got.ProgressPercent != 0 {
		t.Fatalf("unexpected draft state: %+v", got)
	}
	if got.CreatedAt != "2026-06-02T12:00:00Z" {
		t.Fatalf("created_at=%q", got.CreatedAt)
	}
}

func TestFinishDiscoveryScanJobState(t *testing.T) {
	completed := FinishDiscoveryScanJobState("", 3, " done ")
	if completed.Status != "completed" || completed.CandidateCount != 3 || completed.ScannedCount != 3 || completed.FailedCount != 0 || completed.ProgressPercent != 100 {
		t.Fatalf("unexpected completed state: %+v", completed)
	}
	if completed.ErrorMessage != "done" {
		t.Fatalf("error message=%q", completed.ErrorMessage)
	}

	failed := FinishDiscoveryScanJobState("failed", 2, " failed ")
	if failed.Status != "failed" || failed.FailedCount != 1 {
		t.Fatalf("unexpected failed state: %+v", failed)
	}
}

func TestDiscoveryCandidateUpsertAPIError(t *testing.T) {
	if err := DiscoveryCandidateUpsertAPIError(UpsertDiscoveryCandidateResult{}); err != nil {
		t.Fatalf("expected nil error for valid result, got %v", err)
	}
	err := DiscoveryCandidateUpsertAPIError(UpsertDiscoveryCandidateResult{InvalidIP: true})
	var apiErr httpapi.HTTPError
	if !errors.As(err, &apiErr) || apiErr.Status != 400 || apiErr.Code != "INVALID_IP" {
		t.Fatalf("unexpected api error: %#v", err)
	}
}

func TestDiscoveryScanJobMutationAPIError(t *testing.T) {
	original := errors.New("boom")
	if !errors.Is(DiscoveryScanJobMutationAPIError(original), original) {
		t.Fatalf("expected non-sql error to pass through")
	}
	err := DiscoveryScanJobMutationAPIError(sql.ErrNoRows)
	var apiErr httpapi.HTTPError
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Code != "NOT_FOUND" || apiErr.Message != "scan job not found" {
		t.Fatalf("unexpected api error: %#v", err)
	}
}

func assertIntSlice(t *testing.T, got, want []int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("slice=%v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("slice=%v, want %v", got, want)
		}
	}
}

func assertStringSlice(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("slice=%v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("slice=%v, want %v", got, want)
		}
	}
}
