package main

import (
	"context"

	servercompute "workstation-cfn/internal/server/compute"
	servertopology "workstation-cfn/internal/server/topology"
)

func (a *app) topologyHandlers() servertopology.Handlers {
	return servertopology.Handlers{
		Load: a.topologyLoader().Load,
	}
}

func (a *app) topologyLoader() servertopology.Loader {
	return servertopology.Loader{
		LoadPools:         a.loadTopologyPools,
		LoadQueues:        a.loadTopologyQueues,
		LoadQuotaPolicies: a.loadTopologyQuotaPolicies,
		LoadNodes:         a.loadTopologyNodes,
		LoadServices:      a.loadTopologyServices,
		LoadTasks:         a.loadTopologyTasks,
		LoadReservations:  a.loadTopologyReservations,
		LoadAlerts:        a.loadTopologyAlerts,
	}
}

func (a *app) topologyRead() servertopology.Read {
	k3s := a.k3sChecker()
	return servertopology.Read{
		DB: a.sqlDB,
		PoolItem: func(ctx context.Context, row servercompute.ComputePoolRecord) (map[string]any, error) {
			return a.computePoolDetail(ctx, row.ID)
		},
		QueueItem: func(ctx context.Context, row servercompute.QueueRecord) (map[string]any, error) {
			return a.computeQueueDetail(ctx, row.ID)
		},
		QuotaItem: func(ctx context.Context, row servercompute.QuotaPolicyRecord) (map[string]any, error) {
			return a.computeQuotaReader().FromDBRow(ctx, servercompute.QuotaPolicyRecordToDB(row), false)
		},
		NodeItem: func(_ context.Context, row servercompute.ComputePoolNodeRecord) (map[string]any, error) {
			node, err := a.enrichNode(servercompute.ComputePoolNodeRecordToNodeRecord(row), false, k3s)
			if err != nil {
				return nil, err
			}
			return servertopology.ObjectMap(node)
		},
		ServiceItem: func(_ context.Context, serviceID string) (map[string]any, error) {
			service, err := a.serviceDetail(serviceID)
			if err != nil {
				return nil, err
			}
			return servertopology.ObjectMap(service)
		},
		TaskItem: func(row servercompute.ComputeTaskRecord) map[string]any {
			return a.computeTaskFromRow(row, false)
		},
	}
}

func (a *app) loadTopologyPools(ctx context.Context) ([]map[string]any, error) {
	return a.topologyRead().LoadPools(ctx)
}

func (a *app) loadTopologyQueues(ctx context.Context) ([]map[string]any, error) {
	return a.topologyRead().LoadQueues(ctx)
}

func (a *app) loadTopologyQuotaPolicies(ctx context.Context) ([]map[string]any, error) {
	return a.topologyRead().LoadQuotaPolicies(ctx)
}

func (a *app) loadTopologyNodes(ctx context.Context) ([]map[string]any, error) {
	return a.topologyRead().LoadNodes(ctx)
}

func (a *app) loadTopologyServices(ctx context.Context) ([]map[string]any, error) {
	return a.topologyRead().LoadServices(ctx)
}

func (a *app) loadTopologyTasks(ctx context.Context) ([]map[string]any, error) {
	return a.topologyRead().LoadTasks(ctx)
}

func (a *app) loadTopologyReservations(ctx context.Context) ([]map[string]any, error) {
	return a.topologyRead().LoadReservations(ctx)
}

func (a *app) loadTopologyAlerts(ctx context.Context) ([]map[string]any, error) {
	return a.topologyRead().LoadAlerts(ctx)
}
