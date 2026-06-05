package nodes

import (
	"database/sql"
	"encoding/json"
)

const ControlPlaneNodeID = "node_control_plane"

type ControlPlaneNodeSeed struct {
	Hostname    string
	IP          string
	OS          string
	OSVersion   string
	Arch        string
	K3sNodeName string
	K3sReady    bool
	NowMillis   int64
}

func SeedControlPlaneNode(sqlDB *sql.DB, seed ControlPlaneNodeSeed) error {
	k3sReady := int64(0)
	if seed.K3sReady {
		k3sReady = 1
	}
	labels := mustJSON(map[string]any{
		"role":       "control-plane",
		"managed_by": "workstation-cfn",
	})
	_, err := sqlDB.Exec(`
INSERT INTO nodes (
  id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json,
  k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
  last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at,
  isolated_by, created_at, updated_at
) VALUES (
  'node_control_plane', ?, ?, ?, ?, ?, ?, 'cpu', 'control-plane', 'online', ?,
  ?, ?, NULL, 0, NULL, ?, ?, 'active', NULL, NULL, NULL, ?, ?
)
ON CONFLICT(id) DO UPDATE SET
  name = excluded.name,
  hostname = excluded.hostname,
  ip = excluded.ip,
  os = excluded.os,
  os_version = excluded.os_version,
  arch = excluded.arch,
  node_type = 'cpu',
  node_role = 'control-plane',
  status = 'online',
  labels_json = excluded.labels_json,
  k8s_node_name = excluded.k8s_node_name,
  k8s_ready = excluded.k8s_ready,
  agent_online = 0,
  agent_token_hash = NULL,
  last_heartbeat_at = excluded.last_heartbeat_at,
  scheduling_state = 'active',
  isolation_reason = NULL,
  isolated_at = NULL,
  isolated_by = NULL,
  updated_at = excluded.updated_at
`, seed.Hostname, seed.Hostname, sqlNullString(seed.IP), seed.OS, seed.OSVersion, seed.Arch, labels, seed.K3sNodeName, k3sReady, seed.NowMillis, seed.NowMillis, seed.NowMillis, seed.NowMillis)
	return err
}

func sqlNullString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func mustJSON(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(raw)
}
