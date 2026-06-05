package nodes

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"workstation-cfn/internal/server/httpapi"
)

type NodeManagement struct {
	DB                 *sql.DB
	Now                func(context.Context) int64
	Detail             func(string) (any, error)
	SetSchedulingState func(context.Context, string, bool, string, string) error
}

func (m NodeManagement) UpdateLabels(ctx context.Context, nodeID string, labels map[string]any) (any, error) {
	labelsJSON, err := json.Marshal(labels)
	if err != nil {
		return nil, err
	}
	if err := UpdateNodeLabels(m.DB, nodeID, string(labelsJSON), m.now(ctx)); err != nil {
		return nil, err
	}
	return m.detail(nodeID)
}

func (m NodeManagement) SetScheduling(ctx context.Context, nodeID string, isolate bool, reason, actorID string) (any, error) {
	setState := m.SetSchedulingState
	if setState == nil {
		setState = DiscoveryManager{DB: m.DB, Now: m.Now}.SetSchedulingState
	}
	if err := setState(ctx, nodeID, isolate, reason, actorID); err != nil {
		return nil, NodeSchedulingStateAPIError(err)
	}
	return m.detail(nodeID)
}

func (m NodeManagement) Delete(nodeID string) error {
	nodeID = strings.TrimSpace(nodeID)
	if nodeID == "" || strings.Contains(nodeID, "/") {
		return httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "node not found"}
	}
	row, err := GetNode(m.DB, nodeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "node not found"}
		}
		return err
	}
	if IsControlPlaneRole(row.NodeRole) {
		return httpapi.HTTPError{Status: http.StatusConflict, Code: "CONTROL_PLANE_PROTECTED", Message: "control-plane node cannot be deleted"}
	}
	if err := DeleteNodeData(m.DB, nodeID); err != nil {
		if errors.Is(err, ErrNodeHasActiveServices) {
			return httpapi.HTTPError{Status: http.StatusConflict, Code: "NODE_HAS_SERVICES", Message: "node still has active services"}
		}
		return err
	}
	return nil
}

func (m NodeManagement) detail(nodeID string) (any, error) {
	if m.Detail == nil {
		return nil, errors.New("node detail loader is not configured")
	}
	return m.Detail(nodeID)
}

func (m NodeManagement) now(ctx context.Context) int64 {
	if m.Now != nil {
		return m.Now(ctx)
	}
	return time.Now().UnixMilli()
}
