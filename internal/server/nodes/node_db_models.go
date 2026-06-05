package nodes

import (
	"database/sql"

	dbq "workstation-cfn/internal/db"
	servershared "workstation-cfn/internal/server/shared"
)

func DBNodeToNodeRecord(row dbq.Node) NodeRecord {
	return NodeRecord{
		ID:              row.ID,
		Name:            row.Name,
		Hostname:        nullString(row.Hostname),
		IP:              nullString(row.Ip),
		OS:              nullString(row.Os),
		OSVersion:       nullString(row.OsVersion),
		Arch:            nullString(row.Arch),
		NodeType:        row.NodeType,
		NodeRole:        row.NodeRole,
		Status:          row.Status,
		LabelsJSON:      row.LabelsJson,
		K8sNodeName:     nullString(row.K8sNodeName),
		K8sReady:        row.K8sReady,
		AgentVersion:    nullString(row.AgentVersion),
		AgentOnline:     row.AgentOnline,
		AgentTokenHash:  nullString(row.AgentTokenHash),
		LastHeartbeatAt: nullableInt64Ptr(row.LastHeartbeatAt),
		JoinedAt:        nullableInt64Ptr(row.JoinedAt),
		SchedulingState: row.SchedulingState,
		IsolationReason: nullString(row.IsolationReason),
		IsolatedAt:      nullableInt64Ptr(row.IsolatedAt),
		IsolatedBy:      nullString(row.IsolatedBy),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func NodeRecordToDBNode(row NodeRecord) dbq.Node {
	return dbq.Node{
		ID:              row.ID,
		Name:            row.Name,
		Hostname:        servershared.SQLNullString(row.Hostname),
		Ip:              servershared.SQLNullString(row.IP),
		Os:              servershared.SQLNullString(row.OS),
		OsVersion:       servershared.SQLNullString(row.OSVersion),
		Arch:            servershared.SQLNullString(row.Arch),
		NodeType:        row.NodeType,
		NodeRole:        row.NodeRole,
		Status:          row.Status,
		LabelsJson:      row.LabelsJSON,
		K8sNodeName:     servershared.SQLNullString(row.K8sNodeName),
		K8sReady:        row.K8sReady,
		AgentVersion:    servershared.SQLNullString(row.AgentVersion),
		AgentOnline:     row.AgentOnline,
		AgentTokenHash:  servershared.SQLNullString(row.AgentTokenHash),
		LastHeartbeatAt: int64PtrToNull(row.LastHeartbeatAt),
		JoinedAt:        int64PtrToNull(row.JoinedAt),
		SchedulingState: row.SchedulingState,
		IsolationReason: servershared.SQLNullString(row.IsolationReason),
		IsolatedAt:      int64PtrToNull(row.IsolatedAt),
		IsolatedBy:      servershared.SQLNullString(row.IsolatedBy),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func int64PtrToNull(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}
