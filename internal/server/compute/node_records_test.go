package compute

import (
	"testing"

	servernodes "workstation-cfn/internal/server/nodes"
)

func TestComputePoolNodeRecordToNodeRecord(t *testing.T) {
	row := ComputePoolNodeRecord{
		ID:              "node_1",
		Name:            "worker-1",
		Hostname:        "worker-1.local",
		IP:              "10.0.0.10",
		OS:              "linux",
		OSVersion:       "ubuntu 24.04",
		Arch:            "amd64",
		NodeType:        "gpu",
		NodeRole:        "worker",
		Status:          "online",
		LabelsJSON:      `{"rack":"a1"}`,
		K8sNodeName:     "k3s-worker-1",
		K8sReady:        1,
		AgentVersion:    "1.0.0",
		AgentOnline:     1,
		AgentTokenHash:  "hash",
		LastHeartbeatAt: int64PtrComputeNode(1000),
		JoinedAt:        int64PtrComputeNode(2000),
		SchedulingState: "active",
		IsolationReason: "maintenance",
		IsolatedAt:      int64PtrComputeNode(3000),
		IsolatedBy:      "admin_1",
		CreatedAt:       4000,
		UpdatedAt:       5000,
	}

	got := ComputePoolNodeRecordToNodeRecord(row)
	want := servernodes.NodeRecord{
		ID:              "node_1",
		Name:            "worker-1",
		Hostname:        "worker-1.local",
		IP:              "10.0.0.10",
		OS:              "linux",
		OSVersion:       "ubuntu 24.04",
		Arch:            "amd64",
		NodeType:        "gpu",
		NodeRole:        "worker",
		Status:          "online",
		LabelsJSON:      `{"rack":"a1"}`,
		K8sNodeName:     "k3s-worker-1",
		K8sReady:        1,
		AgentVersion:    "1.0.0",
		AgentOnline:     1,
		AgentTokenHash:  "hash",
		LastHeartbeatAt: got.LastHeartbeatAt,
		JoinedAt:        got.JoinedAt,
		SchedulingState: "active",
		IsolationReason: "maintenance",
		IsolatedAt:      got.IsolatedAt,
		IsolatedBy:      "admin_1",
		CreatedAt:       4000,
		UpdatedAt:       5000,
	}
	if got != want {
		t.Fatalf("ComputePoolNodeRecordToNodeRecord() = %+v, want %+v", got, want)
	}
	if got.LastHeartbeatAt == nil || *got.LastHeartbeatAt != 1000 || got.JoinedAt == nil || *got.JoinedAt != 2000 || got.IsolatedAt == nil || *got.IsolatedAt != 3000 {
		t.Fatalf("ComputePoolNodeRecordToNodeRecord() pointer fields = %+v", got)
	}
}

func int64PtrComputeNode(value int64) *int64 {
	return &value
}
