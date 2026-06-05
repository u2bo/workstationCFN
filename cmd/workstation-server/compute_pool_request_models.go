package main

type computePoolRequest struct {
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	PoolType       string         `json:"pool_type"`
	Status         string         `json:"status"`
	MaxActiveTasks *int64         `json:"max_active_tasks"`
	Labels         map[string]any `json:"labels"`
}
