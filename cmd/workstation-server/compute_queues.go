package main

import (
	servercompute "workstation-cfn/internal/server/compute"
)

const defaultComputeQueueID = "cqueue_default"

type computeQueueRequest struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	Status         string `json:"status"`
	Priority       int64  `json:"priority"`
	MaxActiveTasks int64  `json:"max_active_tasks"`
	ComputePoolID  string `json:"compute_pool_id"`
}

func computeQueueRequestToDomain(req computeQueueRequest) servercompute.QueueRequest {
	return servercompute.QueueRequest{
		Name:           req.Name,
		Description:    req.Description,
		Status:         req.Status,
		Priority:       req.Priority,
		MaxActiveTasks: req.MaxActiveTasks,
		ComputePoolID:  req.ComputePoolID,
	}
}

func computeQueueRequestFromDomain(req servercompute.QueueRequest) computeQueueRequest {
	return computeQueueRequest{
		Name:           req.Name,
		Description:    req.Description,
		Status:         req.Status,
		Priority:       req.Priority,
		MaxActiveTasks: req.MaxActiveTasks,
		ComputePoolID:  req.ComputePoolID,
	}
}
