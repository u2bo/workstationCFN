package nodes

import (
	"encoding/json"
	"strings"
)

type K3sNodeMatchInput struct {
	Role        string
	K3sNodeName string
	Hostname    string
	Name        string
	OS          string
	OSVersion   string
}

type K3sNodeStatus struct {
	Name  string
	Ready bool
	OS    string
	Role  string
}

func K3sNodeStatusForNode(row K3sNodeMatchInput, nodes map[string]K3sNodeStatus) (K3sNodeStatus, bool) {
	if IsControlPlaneRole(row.Role) {
		for _, node := range nodes {
			if IsControlPlaneRole(node.Role) && node.Ready {
				return node, true
			}
		}
		for _, node := range nodes {
			if IsControlPlaneRole(node.Role) {
				return node, true
			}
		}
	}
	for _, candidate := range []string{row.K3sNodeName, row.Hostname, row.Name} {
		key := strings.ToLower(strings.TrimSpace(candidate))
		if key == "" {
			continue
		}
		node, ok := nodes[key]
		if !ok || !K3sNodeCompatibleWithNode(row, node) {
			continue
		}
		return node, true
	}
	return K3sNodeStatus{}, false
}

func K3sNodeCompatibleWithNode(row K3sNodeMatchInput, node K3sNodeStatus) bool {
	if node.OS == "" || IsControlPlaneRole(row.Role) {
		return true
	}
	nodeOS := strings.ToLower(strings.TrimSpace(node.OS))
	rowOS := strings.ToLower(firstNonEmpty(row.OS, row.OSVersion))
	if rowOS == "" {
		return true
	}
	if strings.Contains(rowOS, "windows") {
		return nodeOS == "windows"
	}
	if strings.Contains(rowOS, "linux") || strings.Contains(rowOS, "ubuntu") || strings.Contains(rowOS, "debian") {
		return nodeOS == "" || nodeOS == "linux"
	}
	return true
}

func ParseKubectlNodeJSON(raw []byte) map[string]K3sNodeStatus {
	var payload struct {
		Items []struct {
			Metadata struct {
				Name   string            `json:"name"`
				Labels map[string]string `json:"labels"`
			} `json:"metadata"`
			Status struct {
				Conditions []struct {
					Type   string `json:"type"`
					Status string `json:"status"`
				} `json:"conditions"`
			} `json:"status"`
		} `json:"items"`
	}
	if json.Unmarshal(raw, &payload) != nil || len(payload.Items) == 0 {
		return nil
	}
	nodes := map[string]K3sNodeStatus{}
	for _, item := range payload.Items {
		name := strings.TrimSpace(item.Metadata.Name)
		if name == "" {
			continue
		}
		ready := false
		for _, condition := range item.Status.Conditions {
			if condition.Type == "Ready" && condition.Status == "True" {
				ready = true
				break
			}
		}
		nodeOS := strings.TrimSpace(item.Metadata.Labels["kubernetes.io/os"])
		if nodeOS == "" {
			nodeOS = strings.TrimSpace(item.Metadata.Labels["beta.kubernetes.io/os"])
		}
		nodes[strings.ToLower(name)] = K3sNodeStatus{Name: name, Ready: ready, OS: strings.ToLower(nodeOS), Role: K3sNodeRole(item.Metadata.Labels)}
	}
	return nodes
}

func K3sNodeRole(labels map[string]string) string {
	for _, key := range []string{
		"node-role.kubernetes.io/control-plane",
		"node-role.kubernetes.io/master",
	} {
		if _, ok := labels[key]; ok {
			return "control-plane"
		}
	}
	return "worker"
}
