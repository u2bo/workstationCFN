package nodes

import (
	"fmt"
	"net"
	"time"
)

type DiscoveryDialFunc func(network, address string, timeout time.Duration) (net.Conn, error)

func NewTCPDiscoveryScanner(dial DiscoveryDialFunc) func(DiscoveryScanHTTPRequest) ([]DiscoveryCandidateResponse, error) {
	if dial == nil {
		dial = net.DialTimeout
	}
	return func(req DiscoveryScanHTTPRequest) ([]DiscoveryCandidateResponse, error) {
		candidates, err := ScanDiscoverySubnet(DiscoveryScanRequest{
			Subnet:      req.Subnet,
			NodeType:    req.NodeType,
			Limit:       256,
			Concurrency: 32,
		}, func(ip string) DiscoveryProbeResult {
			return ProbeDiscoveryHost(dial, ip)
		})
		if err != nil {
			return nil, err
		}
		results := make([]DiscoveryCandidateResponse, 0, len(candidates))
		for _, candidate := range candidates {
			results = append(results, DiscoveryCandidateResponse{
				IP:                 candidate.IP,
				OSType:             candidate.OSType,
				NodeType:           candidate.NodeType,
				Reachability:       candidate.Reachability,
				Notes:              candidate.Notes,
				ManagementProtocol: candidate.ManagementProtocol,
				OpenPorts:          candidate.OpenPorts,
				Metadata:           candidate.Metadata,
			})
		}
		return results, nil
	}
}

func ProbeDiscoveryHost(dial DiscoveryDialFunc, ip string) DiscoveryProbeResult {
	openPorts := map[int]bool{}
	for _, port := range []int{22, 135, 445, 3389, 5985, 5986} {
		conn, err := dial("tcp", fmt.Sprintf("%s:%d", ip, port), 150*time.Millisecond)
		if err != nil {
			continue
		}
		_ = conn.Close()
		openPorts[port] = true
	}
	openPortList := SortedOpenPorts(openPorts)
	osType, note, ok := ClassifyDiscoveryPorts(openPorts)
	if !ok {
		return DiscoveryProbeResult{}
	}
	return DiscoveryProbeResult{
		OK:                 true,
		OpenPorts:          openPortList,
		OSType:             osType,
		Notes:              note,
		ManagementProtocol: DiscoveryManagementProtocol(openPorts),
	}
}
