package main

import (
	serverservices "workstation-cfn/internal/server/services"
)

func (a *app) serviceResponseFromStore(row serverservices.ServiceInstanceRecord) serverservices.ServiceInstanceResponse {
	return serverservices.BuildServiceInstanceResponse(a.sqlDB, row, a.serviceResourceSummary, computePoolFromStoreRow)
}

func apiServiceFromResponse(row serverservices.ServiceInstanceResponse) apiService {
	return apiService{
		ID:              row.ID,
		Name:            row.Name,
		TemplateID:      row.TemplateID,
		TemplateType:    row.TemplateType,
		NodeID:          row.NodeID,
		PoolID:          row.PoolID,
		SchedulingMode:  row.SchedulingMode,
		Status:          row.Status,
		DesiredStatus:   row.DesiredStatus,
		Image:           row.Image,
		Version:         row.Version,
		Ports:           row.Ports,
		Volumes:         row.Volumes,
		Env:             row.Env,
		Parameters:      row.Parameters,
		AccessURL:       row.AccessURL,
		Namespace:       row.Namespace,
		WorkloadKind:    row.WorkloadKind,
		WorkloadName:    row.WorkloadName,
		ServiceName:     row.ServiceName,
		HealthStatus:    row.HealthStatus,
		LastError:       row.LastError,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		Node:            row.Node,
		Pool:            row.Pool,
		PoolName:        row.PoolName,
		ResourceSummary: row.ResourceSummary,
	}
}
