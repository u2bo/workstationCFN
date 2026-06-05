package nodes

import (
	"database/sql"
	"testing"

	dbq "workstation-cfn/internal/db"
)

func TestDBNodeConverters(t *testing.T) {
	row := dbq.Node{
		ID:              "node_1",
		Name:            "worker-1",
		Hostname:        sql.NullString{String: "worker-1.local", Valid: true},
		Ip:              sql.NullString{String: "10.0.0.10", Valid: true},
		Os:              sql.NullString{String: "linux", Valid: true},
		OsVersion:       sql.NullString{String: "ubuntu 24.04", Valid: true},
		Arch:            sql.NullString{String: "amd64", Valid: true},
		NodeType:        "gpu",
		NodeRole:        "worker",
		Status:          "online",
		LabelsJson:      `{"rack":"a1"}`,
		K8sNodeName:     sql.NullString{String: "worker-1", Valid: true},
		K8sReady:        1,
		AgentVersion:    sql.NullString{String: "v0.2.0", Valid: true},
		AgentOnline:     1,
		AgentTokenHash:  sql.NullString{String: "hash", Valid: true},
		LastHeartbeatAt: sql.NullInt64{Int64: 111, Valid: true},
		JoinedAt:        sql.NullInt64{Int64: 222, Valid: true},
		SchedulingState: "schedulable",
		IsolationReason: sql.NullString{String: "maintenance", Valid: true},
		IsolatedAt:      sql.NullInt64{Int64: 333, Valid: true},
		IsolatedBy:      sql.NullString{String: "admin_1", Valid: true},
		CreatedAt:       444,
		UpdatedAt:       555,
	}

	record := DBNodeToNodeRecord(row)
	if record.ID != "node_1" || record.Hostname != "worker-1.local" || record.LastHeartbeatAt == nil || *record.LastHeartbeatAt != 111 {
		t.Fatalf("DBNodeToNodeRecord() = %+v", record)
	}
	if record.IsolationReason != "maintenance" || record.IsolatedAt == nil || *record.IsolatedAt != 333 {
		t.Fatalf("DBNodeToNodeRecord() isolation = %+v", record)
	}

	roundtrip := NodeRecordToDBNode(record)
	if !roundtrip.Hostname.Valid || roundtrip.Hostname.String != "worker-1.local" {
		t.Fatalf("NodeRecordToDBNode() hostname = %+v", roundtrip.Hostname)
	}
	if !roundtrip.LastHeartbeatAt.Valid || roundtrip.LastHeartbeatAt.Int64 != 111 {
		t.Fatalf("NodeRecordToDBNode() last_heartbeat_at = %+v", roundtrip.LastHeartbeatAt)
	}
	if !roundtrip.IsolatedAt.Valid || roundtrip.IsolatedAt.Int64 != 333 {
		t.Fatalf("NodeRecordToDBNode() isolated_at = %+v", roundtrip.IsolatedAt)
	}
}
