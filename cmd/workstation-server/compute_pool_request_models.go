package main

type computePoolRequest struct {
	Name                string         `json:"name"`
	Description         string         `json:"description"`
	PoolType            string         `json:"pool_type"`
	Status              string         `json:"status"`
	MaxActiveTasks      *int64         `json:"max_active_tasks"`
	Labels              map[string]any `json:"labels"`
	Schedulable         *bool          `json:"schedulable"`
	MaintenanceEnabled  bool           `json:"maintenance_enabled"`
	MaintenanceStartsAt string         `json:"maintenance_starts_at"`
	MaintenanceEndsAt   string         `json:"maintenance_ends_at"`
	AllowedTaskTypes    []string       `json:"allowed_task_types"`
	DefaultQueueID      string         `json:"default_queue_id"`
	AdmissionRules      map[string]any `json:"admission_rules"`
	ResourceMapping     map[string]any `json:"resource_mapping"`
}
