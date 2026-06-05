package nodes

import (
	"database/sql"
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"

	"workstation-cfn/internal/server/httpapi"
)

type DiscoveryEvidenceInput struct {
	Metadata map[string]any
	Notes    string
	OSType   string
	NodeType string
}

type DiscoveryCandidateInput struct {
	ScanJobID          string
	Source             string
	Hostname           string
	IP                 string
	OSType             string
	NodeType           string
	Status             string
	Reachability       string
	Notes              string
	LastError          string
	LastJoinTokenID    string
	RegisteredNodeID   string
	ManagementProtocol string
	OpenPorts          []int
	ConfidenceScore    float64
	Evidence           map[string]any
	Metadata           map[string]any
	InvalidIP          bool
}

type DiscoveryScanJobState struct {
	ID              string
	Subnet          string
	NodeType        string
	Status          string
	CandidateCount  int64
	ScannedCount    int64
	FailedCount     int64
	ProgressPercent float64
	ErrorMessage    string
	CreatedAt       string
}

type DiscoveryEvidence struct {
	ManagementProtocol string
	OpenPorts          []int
	ConfidenceScore    float64
	Evidence           map[string]any
}

func NewDiscoveryScanJobDraft(id, subnet, nodeType, createdAt string) DiscoveryScanJobState {
	return DiscoveryScanJobState{
		ID:              id,
		Subnet:          strings.TrimSpace(subnet),
		NodeType:        NormalizeNodeType(nodeType),
		Status:          "running",
		CandidateCount:  0,
		ScannedCount:    0,
		FailedCount:     0,
		ProgressPercent: 0,
		CreatedAt:       createdAt,
	}
}

func FinishDiscoveryScanJobState(status string, candidateCount int64, errorMessage string) DiscoveryScanJobState {
	normalizedStatus := firstNonEmpty(strings.TrimSpace(status), "completed")
	failedCount := int64(0)
	if normalizedStatus == "failed" {
		failedCount = 1
	}
	return DiscoveryScanJobState{
		Status:          normalizedStatus,
		CandidateCount:  candidateCount,
		ScannedCount:    candidateCount,
		FailedCount:     failedCount,
		ProgressPercent: 100,
		ErrorMessage:    strings.TrimSpace(errorMessage),
	}
}

func DiscoveryCandidateUpsertAPIError(result UpsertDiscoveryCandidateResult) error {
	if !result.InvalidIP {
		return nil
	}
	return httpapi.HTTPError{Status: 400, Code: "INVALID_IP", Message: "ip is required"}
}

func DiscoveryScanJobMutationAPIError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return httpapi.HTTPError{Status: 404, Code: "NOT_FOUND", Message: "scan job not found"}
	}
	return err
}

func ClassifyDiscoveryPorts(openPorts map[int]bool) (string, string, bool) {
	if openPorts[3389] {
		return "windows", "rdp reachable", true
	}
	if openPorts[5985] {
		return "windows", "winrm reachable", true
	}
	if openPorts[5986] {
		return "windows", "winrm tls reachable", true
	}
	if openPorts[135] && openPorts[445] {
		return "windows", "rpc and smb reachable", true
	}
	if openPorts[22] {
		return "linux", "ssh reachable", true
	}
	return "", "", false
}

func SortedOpenPorts(openPorts map[int]bool) []int {
	items := make([]int, 0, len(openPorts))
	for port, isOpen := range openPorts {
		if isOpen {
			items = append(items, port)
		}
	}
	sort.Ints(items)
	return items
}

func DiscoveryManagementProtocol(openPorts map[int]bool) string {
	switch {
	case openPorts[22]:
		return "ssh"
	case openPorts[5986]:
		return "winrm_tls"
	case openPorts[5985]:
		return "winrm"
	case openPorts[3389]:
		return "rdp"
	case openPorts[135] && openPorts[445]:
		return "rpc_smb"
	default:
		return ""
	}
}

func NormalizeDiscoverySource(source string) string {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case "manual":
		return "manual"
	default:
		return "scan"
	}
}

func DefaultDiscoveryStatus(source string) string {
	if source == "manual" {
		return "manual"
	}
	return "discovered"
}

func NormalizeDiscoveryCandidate(candidate DiscoveryCandidateInput) DiscoveryCandidateInput {
	candidate.Source = NormalizeDiscoverySource(candidate.Source)
	candidate.OSType = NormalizeOSType(candidate.OSType)
	candidate.NodeType = NormalizeNodeType(candidate.NodeType)
	candidate.IP = strings.TrimSpace(candidate.IP)
	candidate.InvalidIP = candidate.IP == ""
	if candidate.Reachability == "" {
		candidate.Reachability = "unknown"
	}
	if candidate.Status == "" {
		candidate.Status = DefaultDiscoveryStatus(candidate.Source)
	}
	evidence := DeriveDiscoveryEvidence(DiscoveryEvidenceInput{
		Metadata: candidate.Metadata,
		Notes:    candidate.Notes,
		OSType:   candidate.OSType,
		NodeType: candidate.NodeType,
	})
	candidate.ManagementProtocol = evidence.ManagementProtocol
	candidate.OpenPorts = evidence.OpenPorts
	candidate.ConfidenceScore = evidence.ConfidenceScore
	candidate.Evidence = evidence.Evidence
	return candidate
}

func EnumerateIPv4CIDRHosts(subnet string, limit int) ([]string, error) {
	subnet = strings.TrimSpace(subnet)
	if subnet == "" {
		return nil, fmt.Errorf("subnet is required")
	}
	if limit <= 0 {
		limit = 256
	}

	baseIP, network, err := net.ParseCIDR(subnet)
	if err != nil {
		return nil, fmt.Errorf("invalid subnet %q", subnet)
	}
	ipv4 := baseIP.To4()
	if ipv4 == nil {
		return nil, fmt.Errorf("only IPv4 subnet scanning is supported")
	}

	current := nextIPv4(ipv4)
	hosts := make([]string, 0, limit)
	for current != nil && network.Contains(current) && len(hosts) < limit {
		hosts = append(hosts, current.String())
		current = nextIPv4(current)
	}
	return hosts, nil
}

func DeriveDiscoveryEvidence(input DiscoveryEvidenceInput) DiscoveryEvidence {
	evidence := map[string]any{}
	for key, value := range input.Metadata {
		evidence[key] = value
	}
	if input.Notes != "" {
		evidence["note"] = input.Notes
	}
	evidence["os_type"] = input.OSType
	evidence["node_type"] = input.NodeType

	openPorts := openPortsFromEvidence(evidence)
	protocol := managementProtocolFromEvidence(evidence, input.Notes)
	score := discoveryConfidenceScore(input.OSType, protocol, openPorts, evidence)
	return DiscoveryEvidence{
		ManagementProtocol: protocol,
		OpenPorts:          openPorts,
		ConfidenceScore:    score,
		Evidence:           evidence,
	}
}

func nextIPv4(ip net.IP) net.IP {
	if ip == nil {
		return nil
	}
	next := append(net.IP(nil), ip.To4()...)
	if len(next) != 4 {
		return nil
	}
	for index := 3; index >= 0; index-- {
		next[index]++
		if next[index] != 0 {
			return next
		}
	}
	return nil
}

func openPortsFromEvidence(evidence map[string]any) []int {
	openPorts := []int{}
	if raw, ok := evidence["open_ports"].([]int); ok {
		openPorts = raw
	} else if rawAny, ok := evidence["open_ports"].([]any); ok {
		for _, item := range rawAny {
			openPorts = append(openPorts, intValue(item))
		}
	}
	sort.Ints(openPorts)
	return openPorts
}

func managementProtocolFromEvidence(evidence map[string]any, notes string) string {
	if raw, ok := evidence["management_protocols"].([]string); ok && len(raw) > 0 {
		return raw[0]
	}
	if rawAny, ok := evidence["management_protocols"].([]any); ok && len(rawAny) > 0 {
		return stringValue(rawAny[0])
	}
	note := strings.ToLower(notes)
	switch {
	case strings.Contains(note, "ssh"):
		return "ssh"
	case strings.Contains(note, "winrm tls"):
		return "winrm_tls"
	case strings.Contains(note, "winrm"):
		return "winrm"
	case strings.Contains(note, "rdp"):
		return "rdp"
	case strings.Contains(note, "rpc") || strings.Contains(note, "smb"):
		return "rpc_smb"
	default:
		return ""
	}
}

func discoveryConfidenceScore(osType, protocol string, openPorts []int, evidence map[string]any) float64 {
	score := 0.45
	if osType != "" {
		score += 0.15
	}
	if protocol != "" {
		score += 0.15
	}
	if len(openPorts) >= 1 {
		score += 0.1
	}
	if len(openPorts) >= 2 {
		score += 0.05
	}
	if rawAny, ok := evidence["accelerator_hints"].([]any); ok && len(rawAny) > 0 {
		score += 0.1
	}
	if raw, ok := evidence["accelerator_hints"].([]string); ok && len(raw) > 0 {
		score += 0.1
	}
	if score > 0.95 {
		score = 0.95
	}
	return score
}

func intValue(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case float32:
		return int(typed)
	case string:
		var parsed int
		_, _ = fmt.Sscanf(strings.TrimSpace(typed), "%d", &parsed)
		return parsed
	default:
		return 0
	}
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}
