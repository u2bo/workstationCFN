package compute

import (
	"errors"
	"strings"
	"time"
)

type QueueRequest struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	Status         string `json:"status"`
	Priority       int64  `json:"priority"`
	MaxActiveTasks int64  `json:"max_active_tasks"`
	ComputePoolID  string `json:"compute_pool_id"`
}

type PoolRequest struct {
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

type QuotaRequest struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	SubjectType    string `json:"subject_type"`
	SubjectID      string `json:"subject_id"`
	ScopeType      string `json:"scope_type"`
	QueueID        string `json:"queue_id"`
	PoolID         string `json:"pool_id"`
	MaxActiveTasks *int64 `json:"max_active_tasks"`
	MaxQueuedTasks *int64 `json:"max_queued_tasks"`
	MaxGPUCount    *int64 `json:"max_gpu_count"`
	MaxNPUCount    *int64 `json:"max_npu_count"`
	MaxCPUMilli    *int64 `json:"max_cpu_milli"`
	MaxMemoryBytes *int64 `json:"max_memory_bytes"`
	Status         string `json:"status"`
}

type RequestValidationError struct {
	Code    string
	Message string
}

func (e RequestValidationError) Error() string {
	return e.Message
}

func AsRequestValidationError(err error, target *RequestValidationError) bool {
	return errors.As(err, target)
}

func ValidateQueueRequest(req QueueRequest, current *QueueRequest) (QueueRequest, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	req.Status = strings.ToLower(strings.TrimSpace(req.Status))
	req.ComputePoolID = strings.TrimSpace(req.ComputePoolID)
	if current != nil {
		if req.Name == "" {
			req.Name = current.Name
		}
		if req.Description == "" {
			req.Description = current.Description
		}
		if req.Status == "" {
			req.Status = current.Status
		}
		if req.Priority == 0 {
			req.Priority = current.Priority
		}
		if req.MaxActiveTasks == 0 {
			req.MaxActiveTasks = current.MaxActiveTasks
		}
		if req.ComputePoolID == "" {
			req.ComputePoolID = current.ComputePoolID
		}
	}
	if req.Status == "" {
		req.Status = "active"
	}
	if req.Priority == 0 {
		req.Priority = 50
	}
	if len([]rune(req.Name)) < 2 || len([]rune(req.Name)) > 64 {
		return req, RequestValidationError{Message: "compute queue name must be 2-64 characters"}
	}
	if !allowedQueueStatuses[req.Status] {
		return req, RequestValidationError{Message: "invalid compute queue status"}
	}
	if req.Priority < 1 || req.Priority > 100 {
		return req, RequestValidationError{Message: "priority must be between 1 and 100"}
	}
	if req.MaxActiveTasks < 0 {
		return req, RequestValidationError{Message: "max_active_tasks cannot be negative"}
	}
	return req, nil
}

func ValidatePoolRequest(req PoolRequest, current *PoolRequest) (PoolRequest, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	req.PoolType = strings.ToLower(strings.TrimSpace(req.PoolType))
	req.Status = strings.ToLower(strings.TrimSpace(req.Status))
	req.MaintenanceStartsAt = strings.TrimSpace(req.MaintenanceStartsAt)
	req.MaintenanceEndsAt = strings.TrimSpace(req.MaintenanceEndsAt)
	req.AllowedTaskTypes = normalizeStringSlice(req.AllowedTaskTypes)
	req.DefaultQueueID = strings.TrimSpace(req.DefaultQueueID)
	if current != nil {
		if req.Name == "" {
			req.Name = current.Name
		}
		if req.Description == "" {
			req.Description = current.Description
		}
		if req.PoolType == "" {
			req.PoolType = current.PoolType
		}
		if req.Status == "" {
			req.Status = current.Status
		}
		if req.MaxActiveTasks == nil {
			req.MaxActiveTasks = current.MaxActiveTasks
		}
		if req.Labels == nil {
			req.Labels = current.Labels
		}
		if req.Schedulable == nil {
			req.Schedulable = current.Schedulable
		}
		if req.MaintenanceStartsAt == "" {
			req.MaintenanceStartsAt = current.MaintenanceStartsAt
		}
		if req.MaintenanceEndsAt == "" {
			req.MaintenanceEndsAt = current.MaintenanceEndsAt
		}
		if req.AllowedTaskTypes == nil {
			req.AllowedTaskTypes = current.AllowedTaskTypes
		}
		if req.DefaultQueueID == "" {
			req.DefaultQueueID = current.DefaultQueueID
		}
		if req.AdmissionRules == nil {
			req.AdmissionRules = current.AdmissionRules
		}
		if req.ResourceMapping == nil {
			req.ResourceMapping = current.ResourceMapping
		}
	}
	if req.PoolType == "" {
		req.PoolType = "mixed"
	}
	if req.Status == "" {
		req.Status = "active"
	}
	if req.Labels == nil {
		req.Labels = map[string]any{}
	}
	if req.Schedulable == nil {
		req.Schedulable = boolPtr(true)
	}
	if req.AdmissionRules == nil {
		req.AdmissionRules = map[string]any{}
	}
	if req.ResourceMapping == nil {
		req.ResourceMapping = map[string]any{}
	}
	if len([]rune(req.Name)) < 2 || len([]rune(req.Name)) > 64 {
		return req, RequestValidationError{Message: "compute pool name must be 2-64 characters"}
	}
	if !allowedPoolTypes[req.PoolType] {
		return req, RequestValidationError{Message: "invalid compute pool type"}
	}
	if !allowedPoolStatuses[req.Status] {
		return req, RequestValidationError{Message: "invalid compute pool status"}
	}
	if req.MaxActiveTasks != nil && *req.MaxActiveTasks <= 0 {
		return req, RequestValidationError{Message: "max_active_tasks must be greater than 0"}
	}
	if req.MaintenanceEnabled {
		startsAt, err := parseOptionalRFC3339(req.MaintenanceStartsAt)
		if err != nil {
			return req, RequestValidationError{Message: "maintenance_starts_at must be RFC3339"}
		}
		endsAt, err := parseOptionalRFC3339(req.MaintenanceEndsAt)
		if err != nil {
			return req, RequestValidationError{Message: "maintenance_ends_at must be RFC3339"}
		}
		if req.MaintenanceStartsAt != "" && req.MaintenanceEndsAt != "" && !endsAt.After(startsAt) {
			return req, RequestValidationError{Message: "maintenance_ends_at must be after maintenance_starts_at"}
		}
	}
	return req, nil
}

func normalizeStringSlice(values []string) []string {
	if values == nil {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		key := strings.ToLower(strings.TrimSpace(value))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, key)
	}
	return out
}

func parseOptionalRFC3339(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, value)
}

func boolPtr(value bool) *bool {
	return &value
}

func NormalizeQuotaRequest(req QuotaRequest) QuotaRequest {
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	req.SubjectType = strings.ToLower(strings.TrimSpace(req.SubjectType))
	req.SubjectID = strings.TrimSpace(req.SubjectID)
	req.ScopeType = strings.ToLower(strings.TrimSpace(req.ScopeType))
	req.QueueID = strings.TrimSpace(req.QueueID)
	req.PoolID = strings.TrimSpace(req.PoolID)
	req.Status = strings.ToLower(strings.TrimSpace(req.Status))
	if req.SubjectType == "" {
		req.SubjectType = "user"
	}
	if req.Status == "" {
		req.Status = "active"
	}
	return req
}

func ValidateQuotaRequestBasics(req QuotaRequest) error {
	if len([]rune(req.Name)) < 2 || len([]rune(req.Name)) > 64 {
		return RequestValidationError{Code: "VALIDATION_FAILED", Message: "quota policy name must be 2-64 characters"}
	}
	if req.SubjectType != "user" {
		return RequestValidationError{Code: "VALIDATION_FAILED", Message: "subject_type must be user"}
	}
	if req.SubjectID == "" {
		return RequestValidationError{Code: "VALIDATION_FAILED", Message: "subject_id is required"}
	}
	return nil
}

func ValidateQuotaRequestScope(req QuotaRequest) (QuotaRequest, error) {
	if !allowedQuotaScopes[req.ScopeType] {
		return req, RequestValidationError{Code: "QUOTA_POLICY_INVALID_SCOPE", Message: "invalid quota scope"}
	}
	switch req.ScopeType {
	case "global":
		req.QueueID = ""
		req.PoolID = ""
	case "queue":
		req.PoolID = ""
		if req.QueueID == "" {
			return req, RequestValidationError{Code: "QUOTA_POLICY_INVALID_SCOPE", Message: "queue_id is required for queue quota"}
		}
	case "pool":
		req.QueueID = ""
		if req.PoolID == "" {
			return req, RequestValidationError{Code: "QUOTA_POLICY_INVALID_SCOPE", Message: "pool_id is required for pool quota"}
		}
	}
	return req, nil
}

func ValidateQuotaRequestLimits(req QuotaRequest) error {
	if !allowedQuotaStatuses[req.Status] {
		return RequestValidationError{Code: "VALIDATION_FAILED", Message: "invalid quota policy status"}
	}
	for _, item := range []*int64{req.MaxActiveTasks, req.MaxQueuedTasks, req.MaxGPUCount, req.MaxNPUCount, req.MaxCPUMilli, req.MaxMemoryBytes} {
		if item != nil && *item < 0 {
			return RequestValidationError{Code: "VALIDATION_FAILED", Message: "quota limits cannot be negative"}
		}
	}
	if req.MaxActiveTasks == nil && req.MaxQueuedTasks == nil && req.MaxGPUCount == nil && req.MaxNPUCount == nil && req.MaxCPUMilli == nil && req.MaxMemoryBytes == nil {
		return RequestValidationError{Code: "VALIDATION_FAILED", Message: "at least one quota limit is required"}
	}
	return nil
}

func MergeQuotaRequest(current QuotaRequest, req QuotaRequest) QuotaRequest {
	if strings.TrimSpace(req.Name) == "" {
		req.Name = current.Name
	}
	if strings.TrimSpace(req.Description) == "" {
		req.Description = current.Description
	}
	if strings.TrimSpace(req.SubjectType) == "" {
		req.SubjectType = current.SubjectType
	}
	if strings.TrimSpace(req.SubjectID) == "" {
		req.SubjectID = current.SubjectID
	}
	if strings.TrimSpace(req.ScopeType) == "" {
		req.ScopeType = current.ScopeType
	}
	if strings.TrimSpace(req.QueueID) == "" {
		req.QueueID = current.QueueID
	}
	if strings.TrimSpace(req.PoolID) == "" {
		req.PoolID = current.PoolID
	}
	if strings.TrimSpace(req.Status) == "" {
		req.Status = current.Status
	}
	if req.MaxActiveTasks == nil {
		req.MaxActiveTasks = current.MaxActiveTasks
	}
	if req.MaxQueuedTasks == nil {
		req.MaxQueuedTasks = current.MaxQueuedTasks
	}
	if req.MaxGPUCount == nil {
		req.MaxGPUCount = current.MaxGPUCount
	}
	if req.MaxNPUCount == nil {
		req.MaxNPUCount = current.MaxNPUCount
	}
	if req.MaxCPUMilli == nil {
		req.MaxCPUMilli = current.MaxCPUMilli
	}
	if req.MaxMemoryBytes == nil {
		req.MaxMemoryBytes = current.MaxMemoryBytes
	}
	return req
}

var allowedQueueStatuses = map[string]bool{"active": true, "paused": true}
var allowedPoolTypes = map[string]bool{"cpu": true, "gpu": true, "npu": true, "mixed": true}
var allowedPoolStatuses = map[string]bool{"active": true, "disabled": true, "maintenance": true}
var allowedQuotaStatuses = map[string]bool{"active": true, "disabled": true}
var allowedQuotaScopes = map[string]bool{"global": true, "queue": true, "pool": true}
