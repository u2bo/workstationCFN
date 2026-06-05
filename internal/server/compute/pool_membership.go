package compute

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

type PoolMembership struct {
	DB     *sql.DB
	Now    func(context.Context) int64
	Detail func(context.Context, string) (map[string]any, error)
}

func (m PoolMembership) ReplaceNodes(ctx context.Context, poolID string, nodeIDs []string) (map[string]any, error) {
	pool, err := GetComputePool(m.DB, poolID)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	cleaned := make([]string, 0, len(nodeIDs))
	for _, nodeID := range nodeIDs {
		nodeID = strings.TrimSpace(nodeID)
		if nodeID == "" {
			continue
		}
		if _, ok := seen[nodeID]; ok {
			continue
		}
		seen[nodeID] = struct{}{}
		if err := m.validateNodeMove(ctx, pool, nodeID); err != nil {
			return nil, err
		}
		cleaned = append(cleaned, nodeID)
	}
	if err := ReplaceComputePoolNodes(ctx, m.DB, ReplaceComputePoolNodesRequest{
		PoolID:    poolID,
		NodeIDs:   cleaned,
		CreatedAt: m.now(ctx),
	}); err != nil {
		return nil, err
	}
	return m.detail(ctx, poolID)
}

func (m PoolMembership) AddNode(ctx context.Context, poolID, nodeID string) (map[string]any, error) {
	pool, err := GetComputePool(m.DB, poolID)
	if err != nil {
		return nil, err
	}
	if err := m.validateNodeMove(ctx, pool, nodeID); err != nil {
		return nil, err
	}
	if err := UpsertComputePoolNode(ctx, m.DB, poolID, nodeID, m.now(ctx)); err != nil {
		return nil, err
	}
	return m.detail(ctx, poolID)
}

func (m PoolMembership) RemoveNode(ctx context.Context, poolID, nodeID string) (map[string]any, error) {
	if _, err := GetComputePool(m.DB, poolID); err != nil {
		return nil, err
	}
	busy, err := m.nodeHasActiveReservation(nodeID)
	if err != nil {
		return nil, err
	}
	if decision := EvaluatePoolNodeRemovalGuard(busy); !decision.Allowed {
		return nil, poolNodeGuardValidationError(decision.Code)
	}
	if err := RemoveComputePoolNode(ctx, m.DB, poolID, nodeID); err != nil {
		return nil, err
	}
	return m.detail(ctx, poolID)
}

func (m PoolMembership) validateNodeMove(ctx context.Context, pool ComputePoolRecord, nodeID string) error {
	row, err := GetComputeNode(m.DB, nodeID)
	if err != nil {
		return err
	}
	busy, err := m.nodeHasActiveReservation(nodeID)
	if err != nil {
		return err
	}
	if decision := EvaluatePoolNodeMoveGuard(pool.Status, row.NodeRole, busy); !decision.Allowed {
		return poolNodeGuardValidationError(decision.Code)
	}
	return nil
}

func (m PoolMembership) nodeHasActiveReservation(nodeID string) (bool, error) {
	count, err := CountActiveReservationsForNode(m.DB, nodeID)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (m PoolMembership) detail(ctx context.Context, poolID string) (map[string]any, error) {
	if m.Detail == nil {
		return map[string]any{"id": poolID}, nil
	}
	return m.Detail(ctx, poolID)
}

func (m PoolMembership) now(ctx context.Context) int64 {
	if m.Now != nil {
		return m.Now(ctx)
	}
	return time.Now().UnixMilli()
}

func poolNodeGuardValidationError(code string) error {
	switch code {
	case PoolGuardPoolNotActive:
		return RequestValidationError{Code: code, Message: "compute pool is not active"}
	case PoolGuardControlPlaneNode:
		return RequestValidationError{Code: code, Message: "control-plane node cannot join compute pool"}
	case PoolGuardNodeHasReservation:
		return RequestValidationError{Code: code, Message: "node has active compute reservation"}
	default:
		return RequestValidationError{Code: code, Message: "compute pool node operation is not allowed"}
	}
}
