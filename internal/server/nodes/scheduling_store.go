package nodes

import (
	"database/sql"
	"fmt"
	"strings"
)

type SetNodeSchedulingStateRequest struct {
	NodeID    string
	Isolate   bool
	Reason    string
	UserID    string
	NowMillis int64
}

func SetNodeSchedulingState(sqlDB *sql.DB, req SetNodeSchedulingStateRequest) error {
	if strings.TrimSpace(req.NodeID) == "" {
		return fmt.Errorf("node id is required")
	}
	if req.NowMillis <= 0 {
		return fmt.Errorf("now millis is required")
	}

	state := "active"
	reasonValue := sql.NullString{}
	isolatedAt := sql.NullInt64{}
	isolatedBy := sql.NullString{}
	if req.Isolate {
		state = "isolated"
		reasonValue = sqlNullString(firstNonEmpty(strings.TrimSpace(req.Reason), "manual isolation"))
		isolatedAt = sqlNullInt(req.NowMillis, true)
		isolatedBy = sqlNullString(req.UserID)
	}

	_, err := sqlDB.Exec(`UPDATE nodes
SET scheduling_state = ?, isolation_reason = ?, isolated_at = ?, isolated_by = ?, updated_at = ?
WHERE id = ?`,
		state,
		reasonValue,
		isolatedAt,
		isolatedBy,
		req.NowMillis,
		req.NodeID,
	)
	return err
}
