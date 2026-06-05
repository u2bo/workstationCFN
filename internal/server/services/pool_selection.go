package services

import "context"

type ServiceDeployPoolNode struct {
	ID              string
	Name            string
	IP              string
	NodeType        string
	NodeRole        string
	Status          string
	AgentOnline     bool
	SchedulingState string
	K8sReady        bool
	SchedulerReady  bool
	SchedulerStatus map[string]any
	ServiceCount    int64
}

type ServicePoolSelectionInput struct {
	PoolID             string
	PoolName           string
	PoolStatus         string
	DeviceTypeRequired string
	Nodes              []ServiceDeployPoolNode
}

type ServicePoolSelector struct {
	ReservationCount func(nodeID string) (int64, error)
	DeviceAvailable  func(context.Context, ServiceDeployPoolNode) (bool, error)
}

func (s ServicePoolSelector) Select(ctx context.Context, input ServicePoolSelectionInput) (string, []map[string]any, error) {
	candidates := make([]ServiceDeployPoolCandidate, 0, len(input.Nodes))
	for _, node := range input.Nodes {
		deviceAvailable, err := s.deviceAvailable(ctx, node)
		if err != nil {
			return "", nil, err
		}
		reservationCount, err := s.reservationCount(node.ID)
		if err != nil {
			return "", nil, err
		}
		result := ServiceDeployNodeFeasibility(ServiceDeployFeasibilityInput{
			PoolStatus:      input.PoolStatus,
			NodeRole:        node.NodeRole,
			NodeStatus:      node.Status,
			AgentOnline:     node.AgentOnline,
			SchedulingState: node.SchedulingState,
			SchedulerReady:  node.SchedulerReady,
			DeviceAvailable: deviceAvailable,
		})
		candidates = append(candidates, ServiceDeployPoolCandidate{
			NodeSummary: ServiceDeployNodeSummaryInput{
				ID:              node.ID,
				Name:            node.Name,
				IP:              node.IP,
				NodeType:        node.NodeType,
				NodeRole:        node.NodeRole,
				Status:          node.Status,
				SchedulingState: node.SchedulingState,
				K8sReady:        node.K8sReady,
				SchedulerStatus: node.SchedulerStatus,
			},
			PoolID:             input.PoolID,
			PoolName:           input.PoolName,
			Feasible:           result.Feasible,
			Reason:             result.Reason,
			ServiceCount:       node.ServiceCount,
			ReservationCount:   reservationCount,
			DeviceTypeRequired: input.DeviceTypeRequired,
		})
	}
	items, selectedID := BuildServiceDeployPoolCandidateResults(candidates)
	return selectedID, items, nil
}

func (s ServicePoolSelector) reservationCount(nodeID string) (int64, error) {
	if s.ReservationCount == nil {
		return 0, nil
	}
	return s.ReservationCount(nodeID)
}

func (s ServicePoolSelector) deviceAvailable(ctx context.Context, node ServiceDeployPoolNode) (bool, error) {
	if s.DeviceAvailable == nil {
		return true, nil
	}
	return s.DeviceAvailable(ctx, node)
}
