package nodes

import (
	"database/sql"
	"fmt"
	"strings"
)

type RegisterAgentNodeRequest struct {
	NodeID             string
	Name               string
	Hostname           string
	IP                 string
	OS                 string
	OSVersion          string
	Arch               string
	NodeType           string
	K3sNodeName        string
	AgentVersion       string
	AgentTokenHash     string
	DiagnosticID       string
	DiagnosticMessage  string
	DiagnosticSeverity string
	NowMillis          int64
}

func RegisterAgentNode(sqlDB *sql.DB, req RegisterAgentNodeRequest) error {
	if strings.TrimSpace(req.NodeID) == "" {
		return fmt.Errorf("node id is required")
	}
	if strings.TrimSpace(req.AgentTokenHash) == "" {
		return fmt.Errorf("agent token hash is required")
	}
	if req.NowMillis <= 0 {
		return fmt.Errorf("now millis is required")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = req.NodeID
	}
	_, err := sqlDB.Exec(`INSERT INTO nodes (
  id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json,
  k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
  last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at,
  isolated_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'worker', 'online', '{}', ?, 1, ?, 1, ?, ?, ?, 'active', NULL, NULL, NULL, ?, ?)`,
		req.NodeID,
		name,
		req.Hostname,
		req.IP,
		req.OS,
		req.OSVersion,
		req.Arch,
		NormalizeNodeType(req.NodeType),
		req.K3sNodeName,
		req.AgentVersion,
		req.AgentTokenHash,
		req.NowMillis,
		req.NowMillis,
		req.NowMillis,
		req.NowMillis,
	)
	if err != nil {
		return err
	}
	insertInitialAgentDiagnostic(sqlDB, req)
	return nil
}

func AgentTokenHashMatches(sqlDB *sql.DB, nodeID, tokenHash string) (bool, error) {
	nodeID = strings.TrimSpace(nodeID)
	if nodeID == "" || strings.TrimSpace(tokenHash) == "" {
		return false, nil
	}
	var stored string
	err := sqlDB.QueryRow(`SELECT agent_token_hash FROM nodes WHERE id = ?`, nodeID).Scan(&stored)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return stored == tokenHash, nil
}

func insertInitialAgentDiagnostic(sqlDB *sql.DB, req RegisterAgentNodeRequest) {
	if strings.TrimSpace(req.DiagnosticID) == "" {
		return
	}
	severity := firstNonEmpty(strings.TrimSpace(req.DiagnosticSeverity), "info")
	message := firstNonEmpty(strings.TrimSpace(req.DiagnosticMessage), "Agent registered and online")
	_, _ = sqlDB.Exec(`INSERT INTO node_diagnostics (id, node_id, check_key, status, severity, message, checked_at, created_at) VALUES (?, ?, 'agent.heartbeat', 'passing', ?, ?, ?, ?)`,
		req.DiagnosticID,
		req.NodeID,
		severity,
		message,
		req.NowMillis,
		req.NowMillis,
	)
}
