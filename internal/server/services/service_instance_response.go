package services

import (
	"database/sql"
	"encoding/json"

	servercompute "workstation-cfn/internal/server/compute"
	servernodes "workstation-cfn/internal/server/nodes"
)

type ServiceNodeSummary struct {
	ID     string
	Name   string
	Status string
	IP     string
}

type ServiceInstanceResponse struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	TemplateID      string           `json:"template_id"`
	TemplateType    string           `json:"template_type"`
	NodeID          string           `json:"node_id"`
	PoolID          string           `json:"pool_id,omitempty"`
	SchedulingMode  string           `json:"scheduling_mode"`
	Status          string           `json:"status"`
	DesiredStatus   string           `json:"desired_status"`
	Image           string           `json:"image"`
	Version         string           `json:"version"`
	Ports           []map[string]any `json:"ports"`
	Volumes         []map[string]any `json:"volumes"`
	Env             map[string]any   `json:"env"`
	Parameters      map[string]any   `json:"parameters"`
	AccessURL       string           `json:"access_url"`
	Namespace       string           `json:"namespace"`
	WorkloadKind    string           `json:"workload_kind"`
	WorkloadName    string           `json:"workload_name"`
	ServiceName     string           `json:"service_name"`
	HealthStatus    string           `json:"health_status"`
	LastError       string           `json:"last_error"`
	CreatedAt       string           `json:"created_at"`
	UpdatedAt       string           `json:"updated_at"`
	Node            map[string]any   `json:"node"`
	Pool            map[string]any   `json:"pool,omitempty"`
	PoolName        string           `json:"pool_name,omitempty"`
	ResourceSummary map[string]any   `json:"resource_summary"`
}

type ServiceInstanceResponseInput struct {
	Record          ServiceInstanceRecord
	NodeSummary     func(nodeID string) (ServiceNodeSummary, bool, error)
	PoolSummary     func(poolID string) (map[string]any, string, bool, error)
	ResourceSummary func(serviceID, nodeID string) map[string]any
}

func BuildServiceInstanceResponse(sqlDB *sql.DB, row ServiceInstanceRecord, resourceSummary func(serviceID, nodeID string) map[string]any, poolMap func(servercompute.ComputePoolRecord) map[string]any) ServiceInstanceResponse {
	return ServiceInstanceResponseFromRecord(ServiceInstanceResponseInput{
		Record: row,
		NodeSummary: func(nodeID string) (ServiceNodeSummary, bool, error) {
			summary, ok, err := servernodes.NodeSummaryByID(sqlDB, nodeID)
			if err != nil || !ok {
				return ServiceNodeSummary{}, ok, err
			}
			return ServiceNodeSummary{
				ID:     summary.ID,
				Name:   summary.Name,
				Status: summary.Status,
				IP:     summary.IP,
			}, true, nil
		},
		PoolSummary: func(poolID string) (map[string]any, string, bool, error) {
			poolRow, err := servercompute.GetComputePool(sqlDB, poolID)
			if err != nil {
				return nil, "", false, err
			}
			return poolMap(poolRow), poolRow.Name, true, nil
		},
		ResourceSummary: resourceSummary,
	})
}

func ServiceInstanceResponseFromRecord(input ServiceInstanceResponseInput) ServiceInstanceResponse {
	row := input.Record
	ports := []map[string]any{}
	volumes := []map[string]any{}
	env := map[string]any{}
	params := map[string]any{}
	_ = json.Unmarshal([]byte(row.PortsJSON), &ports)
	_ = json.Unmarshal([]byte(row.VolumesJSON), &volumes)
	_ = json.Unmarshal([]byte(row.EnvJSON), &env)
	_ = json.Unmarshal([]byte(row.ParametersJSON), &params)

	node := map[string]any{}
	if input.NodeSummary != nil {
		if summary, ok, err := input.NodeSummary(row.NodeID); err == nil && ok {
			node = map[string]any{"id": summary.ID, "name": summary.Name, "status": summary.Status, "ip": summary.IP}
		}
	}

	pool := map[string]any{}
	poolName := ""
	if row.PoolID != "" && input.PoolSummary != nil {
		if summary, name, ok, err := input.PoolSummary(row.PoolID); err == nil && ok {
			pool = summary
			poolName = name
		}
	}

	resourceSummary := map[string]any{}
	if input.ResourceSummary != nil {
		if summary := input.ResourceSummary(row.ID, row.NodeID); summary != nil {
			resourceSummary = summary
		}
	}

	return ServiceInstanceResponse{
		ID:              row.ID,
		Name:            row.Name,
		TemplateID:      row.TemplateID,
		TemplateType:    row.TemplateType,
		NodeID:          row.NodeID,
		PoolID:          row.PoolID,
		SchedulingMode:  firstNonEmpty(row.SchedulingMode, "node"),
		Status:          row.Status,
		DesiredStatus:   row.DesiredStatus,
		Image:           row.Image,
		Version:         row.Version,
		Ports:           ports,
		Volumes:         volumes,
		Env:             env,
		Parameters:      params,
		AccessURL:       row.AccessURL,
		Namespace:       row.Namespace,
		WorkloadKind:    row.WorkloadKind,
		WorkloadName:    row.WorkloadName,
		ServiceName:     row.ServiceName,
		HealthStatus:    row.HealthStatus,
		LastError:       row.LastError,
		CreatedAt:       formatUnixMillis(row.CreatedAt),
		UpdatedAt:       formatUnixMillis(row.UpdatedAt),
		Node:            node,
		Pool:            pool,
		PoolName:        poolName,
		ResourceSummary: resourceSummary,
	}
}
