package main

import (
	"context"
	"database/sql"
	"errors"

	servercompute "workstation-cfn/internal/server/compute"
	servernodes "workstation-cfn/internal/server/nodes"
	serverservices "workstation-cfn/internal/server/services"
)

func (a *app) enrichNode(row servernodes.NodeRecord, includeDetail bool, k3s k3sCheckResult) (apiNode, error) {
	view, err := a.nodeRead().Build(row, includeDetail, nodeSchedulerCheckResult(k3s))
	if err != nil {
		return apiNode{}, err
	}
	return servernodes.NodeResponseFromView(view), nil
}

func (a *app) nodeRead() servernodes.NodeRead {
	return servernodes.NodeRead{
		GetNode: func(nodeID string) (servernodes.NodeRecord, error) {
			return servernodes.GetNode(a.sqlDB, nodeID)
		},
		NowMillis: func() int64 {
			return contextNow(context.Background())
		},
		ServiceCount: func(nodeID string) (int64, error) {
			return serverservices.CountActiveServicesForNode(a.sqlDB, nodeID)
		},
		ListInstallReportSummaries: func(nodeID string, limit int) ([]servernodes.InstallReportSummary, error) {
			records, err := servernodes.ListAgentInstallReportsByNode(a.sqlDB, nodeID, limit)
			if err != nil {
				return nil, err
			}
			return servernodes.InstallReportSummariesFromRecords(records), nil
		},
		PoolByNode: func(nodeID string) (servernodes.NodePoolSummary, bool, error) {
			pool, err := servercompute.GetComputePoolForNode(a.sqlDB, nodeID)
			if errors.Is(err, sql.ErrNoRows) {
				return servernodes.NodePoolSummary{}, false, nil
			}
			if err != nil {
				return servernodes.NodePoolSummary{}, false, err
			}
			return servernodes.NodePoolSummary{ID: pool.ID, Name: pool.Name}, true, nil
		},
		MetricSummary: func(nodeID string) map[string]any {
			return servernodes.NodeMetricMap(a.latestNodeMetric(nodeID))
		},
		Accelerators:            a.nodeAccelerators,
		Diagnostics:             a.nodeDiagnostics,
		HardwareTopologySummary: a.nodeHardwareTopologySummary,
		NetworkInterfaces:       a.nodeNetworkInterfaces,
		DeviceLinks:             a.nodeDeviceLinks,
		Services: func(nodeID string) any {
			return a.servicesForNode(nodeID)
		},
		SchedulerStatus: servernodes.SchedulerStatusForNode,
	}
}

func nodeSchedulerCheckResult(check k3sCheckResult) servernodes.SchedulerCheckResult {
	return servernodes.SchedulerCheckResult{
		OK:      check.OK,
		Status:  check.Status,
		Message: check.Message,
		Nodes:   check.Nodes,
	}
}

func (a *app) nodeDetail(nodeID string) (apiNode, error) {
	view, err := a.nodeRead().Detail(nodeID, nodeSchedulerCheckResult(a.k3sChecker()))
	if err != nil {
		return apiNode{}, err
	}
	return servernodes.NodeResponseFromView(view), nil
}

func (a *app) deleteNode(nodeID string) error {
	return servernodes.NodeManagement{DB: a.sqlDB}.Delete(nodeID)
}

func (a *app) nodeAccelerators(nodeID string) []map[string]any {
	records, err := servernodes.ListNodeAccelerators(a.sqlDB, nodeID)
	if err != nil {
		return []map[string]any{}
	}
	items := []map[string]any{}
	for _, record := range records {
		items = append(items, servernodes.NodeAcceleratorRecordMap(record))
	}
	return items
}

func (a *app) nodeDiagnostics(nodeID string) []map[string]any {
	records, err := servernodes.ListNodeDiagnostics(a.sqlDB, nodeID)
	if err != nil {
		return []map[string]any{}
	}
	items := []map[string]any{}
	for _, record := range records {
		items = append(items, servernodes.NodeDiagnosticRecordMap(record))
	}
	return items
}

func (a *app) nodeHardwareTopologySummary(nodeID string) map[string]any {
	summary, ok, err := servernodes.LatestHardwareTopologySummary(a.sqlDB, nodeID)
	if err != nil || !ok {
		return map[string]any{}
	}
	return summary
}

func (a *app) nodeNetworkInterfaces(nodeID string) []map[string]any {
	items, err := servernodes.ListNodeNetworkInterfaces(a.sqlDB, nodeID)
	if err != nil {
		return []map[string]any{}
	}
	return items
}

func (a *app) nodeDeviceLinks(nodeID string) []map[string]any {
	items, err := servernodes.ListNodeDeviceLinks(a.sqlDB, nodeID)
	if err != nil {
		return []map[string]any{}
	}
	return items
}

func (a *app) latestNodeMetric(nodeID string) (servernodes.NodeMetricRecord, bool) {
	record, ok, err := servernodes.LatestNodeMetric(a.sqlDB, nodeID)
	if err != nil {
		return servernodes.NodeMetricRecord{}, false
	}
	return record, ok
}

func nodeSchedulerReadyForWorkloads(node apiNode) bool {
	return servernodes.SchedulerReadyForWorkloads(servernodes.SchedulerReadinessInput{
		K8sReady:        node.K8sReady,
		SchedulerStatus: stringValue(node.SchedulerStatus["status"]),
	})
}
