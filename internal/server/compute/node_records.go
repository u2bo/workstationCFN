package compute

import servernodes "workstation-cfn/internal/server/nodes"

func ComputePoolNodeRecordToNodeRecord(row ComputePoolNodeRecord) servernodes.NodeRecord {
	return servernodes.NodeRecord{
		ID:              row.ID,
		Name:            row.Name,
		Hostname:        row.Hostname,
		IP:              row.IP,
		OS:              row.OS,
		OSVersion:       row.OSVersion,
		Arch:            row.Arch,
		NodeType:        row.NodeType,
		NodeRole:        row.NodeRole,
		Status:          row.Status,
		LabelsJSON:      row.LabelsJSON,
		K8sNodeName:     row.K8sNodeName,
		K8sReady:        row.K8sReady,
		AgentVersion:    row.AgentVersion,
		AgentOnline:     row.AgentOnline,
		AgentTokenHash:  row.AgentTokenHash,
		LastHeartbeatAt: row.LastHeartbeatAt,
		JoinedAt:        row.JoinedAt,
		SchedulingState: row.SchedulingState,
		IsolationReason: row.IsolationReason,
		IsolatedAt:      row.IsolatedAt,
		IsolatedBy:      row.IsolatedBy,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}
