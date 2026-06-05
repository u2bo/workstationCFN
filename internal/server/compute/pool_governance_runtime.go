package compute

import (
	"context"
	"database/sql"
	"errors"
	"time"

	servernodes "workstation-cfn/internal/server/nodes"
)

type PoolGovernanceRuntime struct {
	DB  *sql.DB
	Now func(context.Context) int64
}

func NewDBPoolGovernanceRuntime(sqlDB *sql.DB, now func(context.Context) int64) PoolGovernanceRuntime {
	return PoolGovernanceRuntime{DB: sqlDB, Now: now}
}

func (r PoolGovernanceRuntime) DeleteReferences(_ context.Context, poolID string) (ComputePoolDeleteReferencesRecord, error) {
	return ComputePoolDeleteReferences(r.DB, poolID)
}

func (r PoolGovernanceRuntime) CountActiveTasks(_ context.Context, poolID string) (int64, error) {
	return CountActiveTasksForPool(r.DB, poolID)
}

func (r PoolGovernanceRuntime) Availability(ctx context.Context, poolID string) (bool, map[string]any, error) {
	pool, err := GetComputePool(r.DB, poolID)
	if err != nil {
		return false, nil, err
	}
	activeCount, err := r.CountActiveTasks(ctx, poolID)
	if err != nil {
		return false, nil, err
	}
	available, result := PoolGovernanceAvailability(pool, activeCount)
	return available, result, nil
}

func (r PoolGovernanceRuntime) EnsureNodeInDefaultPool(ctx context.Context, nodeID string) error {
	row, err := GetComputeNode(r.DB, nodeID)
	if err != nil {
		return err
	}
	node := ComputePoolNodeRecordToNodeRecord(row)
	if servernodes.IsControlPlaneRole(node.NodeRole) {
		return nil
	}
	if _, err := GetComputePoolForNode(r.DB, nodeID); err == nil {
		return nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return UpsertComputePoolNode(ctx, r.DB, DefaultPoolID, nodeID, r.now(ctx))
}

func (r PoolGovernanceRuntime) now(ctx context.Context) int64 {
	if r.Now != nil {
		return r.Now(ctx)
	}
	return time.Now().UnixMilli()
}
