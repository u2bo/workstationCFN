package nodes

import "testing"

func TestScanDiscoverySubnetBuildsReachableCandidatesInIPOrder(t *testing.T) {
	candidates, err := ScanDiscoverySubnet(DiscoveryScanRequest{
		Subnet:      "10.0.0.0/30",
		NodeType:    "bad",
		Limit:       10,
		Concurrency: 2,
	}, func(ip string) DiscoveryProbeResult {
		switch ip {
		case "10.0.0.2":
			return DiscoveryProbeResult{
				OK:                 true,
				OpenPorts:          []int{22},
				OSType:             "linux",
				Notes:              "ssh reachable",
				ManagementProtocol: "ssh",
			}
		case "10.0.0.1":
			return DiscoveryProbeResult{
				OK:                 true,
				OpenPorts:          []int{3389},
				OSType:             "windows",
				Notes:              "rdp reachable",
				ManagementProtocol: "rdp",
			}
		default:
			return DiscoveryProbeResult{}
		}
	})
	if err != nil {
		t.Fatalf("scan subnet: %v", err)
	}
	if len(candidates) != 2 {
		t.Fatalf("expected two reachable candidates, got %+v", candidates)
	}
	if candidates[0].IP != "10.0.0.1" || candidates[1].IP != "10.0.0.2" {
		t.Fatalf("expected candidates sorted by IP, got %+v", candidates)
	}
	first := candidates[0]
	if first.NodeType != "gpu" || first.Reachability != "reachable" || first.OSType != "windows" || first.Notes != "rdp reachable" {
		t.Fatalf("unexpected first candidate: %+v", first)
	}
	if first.ManagementProtocol != "rdp" {
		t.Fatalf("protocol=%q, want rdp", first.ManagementProtocol)
	}
	if ports, ok := first.Metadata["open_ports"].([]int); !ok || len(ports) != 1 || ports[0] != 3389 {
		t.Fatalf("open ports metadata=%+v", first.Metadata)
	}
}

func TestScanDiscoverySubnetReturnsEnumerationError(t *testing.T) {
	_, err := ScanDiscoverySubnet(DiscoveryScanRequest{Subnet: "not-a-cidr"}, func(string) DiscoveryProbeResult {
		t.Fatal("probe should not be called for invalid subnet")
		return DiscoveryProbeResult{}
	})
	if err == nil {
		t.Fatal("expected invalid subnet error")
	}
}
