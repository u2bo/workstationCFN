package nodes

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var ErrNodeHasActiveServices = errors.New("node has active services")

func DeleteNodeData(sqlDB *sql.DB, nodeID string) (err error) {
	nodeID = strings.TrimSpace(nodeID)
	if nodeID == "" {
		return fmt.Errorf("node id is required")
	}
	var activeServices int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM service_instances WHERE node_id = ? AND deleted_at IS NULL`, nodeID).Scan(&activeServices); err != nil {
		return err
	}
	if activeServices > 0 {
		return ErrNodeHasActiveServices
	}
	tx, err := sqlDB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	for _, query := range []string{
		`DELETE FROM node_heartbeats WHERE node_id = ?`,
		`DELETE FROM node_metrics WHERE node_id = ?`,
		`DELETE FROM accelerator_metrics WHERE node_id = ?`,
		`DELETE FROM accelerators WHERE node_id = ?`,
		`DELETE FROM node_diagnostics WHERE node_id = ?`,
		`DELETE FROM service_events WHERE node_id = ?`,
		`DELETE FROM system_events WHERE object_type = 'node' AND object_id = ?`,
		`DELETE FROM compute_pool_nodes WHERE node_id = ?`,
		`DELETE FROM nodes WHERE id = ?`,
	} {
		if _, err := tx.Exec(query, nodeID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
