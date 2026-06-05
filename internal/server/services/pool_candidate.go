package services

import "sort"

type ServiceDeployPoolCandidateRank struct {
	Feasible         bool
	ServiceCount     int64
	ReservationCount int64
	NodeName         string
}

type ServiceDeployPoolCandidate struct {
	NodeSummary        ServiceDeployNodeSummaryInput
	PoolID             string
	PoolName           string
	Feasible           bool
	Reason             string
	ServiceCount       int64
	ReservationCount   int64
	DeviceTypeRequired string
}

func ServiceDeployPoolCandidateLess(left, right ServiceDeployPoolCandidateRank) bool {
	if left.Feasible != right.Feasible {
		return left.Feasible
	}
	if left.ServiceCount != right.ServiceCount {
		return left.ServiceCount < right.ServiceCount
	}
	if left.ReservationCount != right.ReservationCount {
		return left.ReservationCount < right.ReservationCount
	}
	return left.NodeName < right.NodeName
}

func BuildServiceDeployPoolCandidateResults(candidates []ServiceDeployPoolCandidate) ([]map[string]any, string) {
	sorted := append([]ServiceDeployPoolCandidate(nil), candidates...)
	sort.SliceStable(sorted, func(i, j int) bool {
		left, right := sorted[i], sorted[j]
		return ServiceDeployPoolCandidateLess(
			ServiceDeployPoolCandidateRank{
				Feasible:         left.Feasible,
				ServiceCount:     left.ServiceCount,
				ReservationCount: left.ReservationCount,
				NodeName:         left.NodeSummary.Name,
			},
			ServiceDeployPoolCandidateRank{
				Feasible:         right.Feasible,
				ServiceCount:     right.ServiceCount,
				ReservationCount: right.ReservationCount,
				NodeName:         right.NodeSummary.Name,
			},
		)
	})
	items := make([]map[string]any, 0, len(sorted))
	selectedID := ""
	for _, candidate := range sorted {
		item := ServiceDeployNodeSummary(candidate.NodeSummary)
		item["pool_id"] = candidate.PoolID
		item["pool_name"] = candidate.PoolName
		item["feasible"] = candidate.Feasible
		item["reason"] = candidate.Reason
		item["service_count"] = candidate.ServiceCount
		item["active_reservation_count"] = candidate.ReservationCount
		item["device_type_required"] = candidate.DeviceTypeRequired
		items = append(items, item)
		if selectedID == "" && candidate.Feasible {
			selectedID = candidate.NodeSummary.ID
		}
	}
	return items, selectedID
}
