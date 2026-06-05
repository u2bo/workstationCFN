package main

type computeTaskRequest struct {
	Name            string         `json:"name"`
	TemplateID      string         `json:"template_id"`
	QueueID         string         `json:"queue_id"`
	NodeID          string         `json:"node_id"`
	PoolID          string         `json:"pool_id"`
	SchedulingMode  string         `json:"scheduling_mode"`
	Priority        int64          `json:"priority"`
	Image           string         `json:"image"`
	Command         []string       `json:"command"`
	Env             map[string]any `json:"env"`
	Parameters      map[string]any `json:"parameters"`
	ResourceRequest map[string]any `json:"resource_request"`
}

type computeTaskRetryRequest struct {
	Parameters map[string]any `json:"parameters"`
}

type computeTaskPriorityRequest struct {
	Priority int64 `json:"priority"`
}
