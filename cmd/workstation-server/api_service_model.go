package main

import serverservices "workstation-cfn/internal/server/services"

type apiService struct {
	ID              string                                `json:"id"`
	Name            string                                `json:"name"`
	TemplateID      string                                `json:"template_id"`
	TemplateType    string                                `json:"template_type"`
	NodeID          string                                `json:"node_id"`
	PoolID          string                                `json:"pool_id,omitempty"`
	SchedulingMode  string                                `json:"scheduling_mode"`
	Status          string                                `json:"status"`
	DesiredStatus   string                                `json:"desired_status"`
	Image           string                                `json:"image"`
	Version         string                                `json:"version"`
	Ports           []map[string]any                      `json:"ports"`
	Volumes         []map[string]any                      `json:"volumes"`
	Env             map[string]any                        `json:"env"`
	Parameters      map[string]any                        `json:"parameters"`
	AccessURL       string                                `json:"access_url"`
	Namespace       string                                `json:"namespace"`
	WorkloadKind    string                                `json:"workload_kind"`
	WorkloadName    string                                `json:"workload_name"`
	ServiceName     string                                `json:"service_name"`
	HealthStatus    string                                `json:"health_status"`
	LastError       string                                `json:"last_error"`
	CreatedAt       string                                `json:"created_at"`
	UpdatedAt       string                                `json:"updated_at"`
	Node            map[string]any                        `json:"node"`
	Pool            map[string]any                        `json:"pool,omitempty"`
	PoolName        string                                `json:"pool_name,omitempty"`
	ResourceSummary map[string]any                        `json:"resource_summary"`
	Health          map[string]any                        `json:"health,omitempty"`
	Config          map[string]any                        `json:"config,omitempty"`
	Events          []serverservices.ServiceEventResponse `json:"events,omitempty"`
}
