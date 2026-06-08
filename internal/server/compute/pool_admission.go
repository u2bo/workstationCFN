package compute

import (
	"strings"
	"time"
)

const (
	PoolAdmissionNotFound                = "POOL_NOT_FOUND"
	PoolAdmissionDisabled                = "POOL_DISABLED"
	PoolAdmissionNotSchedulable          = "POOL_NOT_SCHEDULABLE"
	PoolAdmissionInMaintenance           = "POOL_IN_MAINTENANCE"
	PoolAdmissionTaskTypeNotAllowed      = "TASK_TYPE_NOT_ALLOWED"
	PoolAdmissionDefaultQueueUnavailable = "DEFAULT_QUEUE_UNAVAILABLE"
)

type PoolAdmissionPool struct {
	ID                  string
	Name                string
	Status              string
	Schedulable         bool
	MaintenanceEnabled  bool
	MaintenanceStartsAt string
	MaintenanceEndsAt   string
	AllowedTaskTypes    []string
	DefaultQueueID      string
}

type PoolAdmissionInput struct {
	Pool               PoolAdmissionPool
	TaskType           string
	DefaultQueueExists bool
	Now                time.Time
}

type PoolAdmissionResult struct {
	Allowed           bool     `json:"allowed"`
	ReasonCode        string   `json:"reason_code,omitempty"`
	Message           string   `json:"message"`
	MaintenanceEndsAt string   `json:"maintenance_ends_at,omitempty"`
	DefaultQueueID    string   `json:"default_queue_id,omitempty"`
	AllowedTaskTypes  []string `json:"allowed_task_types,omitempty"`
}

func EvaluatePoolAdmission(input PoolAdmissionInput) PoolAdmissionResult {
	pool := input.Pool
	if strings.TrimSpace(pool.ID) == "" {
		return blockedPoolAdmission(PoolAdmissionNotFound, "算力池不存在")
	}
	if pool.Status == "disabled" {
		return blockedPoolAdmission(PoolAdmissionDisabled, "算力池已禁用")
	}
	if pool.Status == "maintenance" {
		result := blockedPoolAdmission(PoolAdmissionInMaintenance, "算力池处于维护状态")
		result.MaintenanceEndsAt = pool.MaintenanceEndsAt
		return result
	}
	if pool.Status != "" && pool.Status != "active" {
		return blockedPoolAdmission(PoolAdmissionDisabled, "算力池状态不可用")
	}
	if !pool.Schedulable {
		return blockedPoolAdmission(PoolAdmissionNotSchedulable, "算力池已关闭调度")
	}
	now := input.Now
	if now.IsZero() {
		now = time.Now()
	}
	if pool.MaintenanceEnabled && timeWithinWindow(now, pool.MaintenanceStartsAt, pool.MaintenanceEndsAt) {
		result := blockedPoolAdmission(PoolAdmissionInMaintenance, "算力池处于维护窗口")
		result.MaintenanceEndsAt = pool.MaintenanceEndsAt
		return result
	}
	allowedTaskTypes := normalizeStringSlice(pool.AllowedTaskTypes)
	taskType := strings.ToLower(strings.TrimSpace(input.TaskType))
	if len(allowedTaskTypes) > 0 && taskType != "" && !stringSliceContains(allowedTaskTypes, taskType) {
		result := blockedPoolAdmission(PoolAdmissionTaskTypeNotAllowed, "任务类型不在算力池允许范围内")
		result.AllowedTaskTypes = allowedTaskTypes
		return result
	}
	if strings.TrimSpace(pool.DefaultQueueID) != "" && !input.DefaultQueueExists {
		result := blockedPoolAdmission(PoolAdmissionDefaultQueueUnavailable, "算力池默认队列不可用")
		result.DefaultQueueID = strings.TrimSpace(pool.DefaultQueueID)
		return result
	}
	return PoolAdmissionResult{
		Allowed:          true,
		Message:          "算力池可调度",
		DefaultQueueID:   strings.TrimSpace(pool.DefaultQueueID),
		AllowedTaskTypes: allowedTaskTypes,
	}
}

func PoolAdmissionPoolFromRecord(row ComputePoolRecord) PoolAdmissionPool {
	return PoolAdmissionPool{
		ID:                  row.ID,
		Name:                row.Name,
		Status:              row.Status,
		Schedulable:         row.Schedulable,
		MaintenanceEnabled:  row.MaintenanceEnabled,
		MaintenanceStartsAt: row.MaintenanceStartsAt,
		MaintenanceEndsAt:   row.MaintenanceEndsAt,
		AllowedTaskTypes:    allowedTaskTypesFromJSON(row.AllowedTaskTypesJSON),
		DefaultQueueID:      row.DefaultQueueID,
	}
}

func blockedPoolAdmission(code, message string) PoolAdmissionResult {
	return PoolAdmissionResult{Allowed: false, ReasonCode: code, Message: message}
}

func timeWithinWindow(now time.Time, startsAt, endsAt string) bool {
	start, startOK := parseAdmissionTime(startsAt)
	end, endOK := parseAdmissionTime(endsAt)
	switch {
	case startOK && endOK:
		return !now.Before(start) && now.Before(end)
	case startOK:
		return !now.Before(start)
	case endOK:
		return now.Before(end)
	default:
		return false
	}
}

func parseAdmissionTime(value string) (time.Time, bool) {
	parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}

func allowedTaskTypesFromJSON(raw string) []string {
	values, ok := JSONAny(raw, []any{}).([]any)
	if !ok {
		return []string{}
	}
	return stringsFromAnySlice(values)
}

func stringSliceContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
