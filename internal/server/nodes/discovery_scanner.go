package nodes

import (
	"sort"
	"sync"
)

type DiscoveryScanRequest struct {
	Subnet      string
	NodeType    string
	Limit       int
	Concurrency int
}

type DiscoveryProbeResult struct {
	OK                 bool
	OpenPorts          []int
	OSType             string
	Notes              string
	ManagementProtocol string
}

func ScanDiscoverySubnet(req DiscoveryScanRequest, probe func(string) DiscoveryProbeResult) ([]DiscoveryCandidateInput, error) {
	hosts, err := EnumerateIPv4CIDRHosts(req.Subnet, req.Limit)
	if err != nil {
		return nil, err
	}
	if probe == nil {
		return []DiscoveryCandidateInput{}, nil
	}
	concurrency := req.Concurrency
	if concurrency <= 0 {
		concurrency = 32
	}
	nodeType := NormalizeNodeType(req.NodeType)
	results := make([]DiscoveryCandidateInput, 0, len(hosts))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrency)
	for _, host := range hosts {
		host := host
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			probeResult := probe(host)
			if !probeResult.OK {
				return
			}
			candidate := DiscoveryCandidateInput{
				IP:                 host,
				OSType:             probeResult.OSType,
				NodeType:           nodeType,
				Reachability:       "reachable",
				Notes:              probeResult.Notes,
				ManagementProtocol: probeResult.ManagementProtocol,
				OpenPorts:          probeResult.OpenPorts,
				Metadata: map[string]any{
					"open_ports":           probeResult.OpenPorts,
					"management_protocols": []string{probeResult.ManagementProtocol},
				},
			}
			mu.Lock()
			results = append(results, candidate)
			mu.Unlock()
		}()
	}
	wg.Wait()
	sort.Slice(results, func(i, j int) bool {
		return results[i].IP < results[j].IP
	})
	return results, nil
}
