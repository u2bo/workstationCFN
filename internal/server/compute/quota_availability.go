package compute

import (
	"context"
	"database/sql"
	"strings"
)

type QuotaAvailability struct {
	DB                 *sql.DB
	ResolveSubjectName func(context.Context, string) (string, error)
}

func (q QuotaAvailability) CheckTask(ctx context.Context, task ComputeTaskRecord, resource ResourceRequest, queueID, poolID string) (TaskQuotaCheck, error) {
	subjectID := strings.TrimSpace(task.CreatedBy)
	queueID = strings.TrimSpace(queueID)
	poolID = strings.TrimSpace(poolID)
	details := map[string]any{
		"subject_type": "user",
		"subject_id":   subjectID,
		"queue_id":     queueID,
		"pool_id":      poolID,
		"checks":       []map[string]any{},
	}
	if subjectID == "" {
		details["quota_subject_missing"] = true
		details["result"] = "passing"
		details["reason"] = "task creator is missing; user quota not matched"
		return TaskQuotaCheck{Available: true, Details: details}, nil
	}
	if q.ResolveSubjectName != nil {
		if name, err := q.ResolveSubjectName(ctx, subjectID); err == nil && strings.TrimSpace(name) != "" {
			details["subject_name"] = name
		}
	}
	policies, err := ListActiveComputeQuotaPoliciesForUser(q.DB, subjectID, queueID, poolID)
	if err != nil {
		details["result"] = "error"
		details["reason"] = "quota check failed"
		details["error"] = err.Error()
		return TaskQuotaCheck{Available: false, Code: "QUOTA_CHECK_ERROR", Reason: "quota check failed", Details: details}, err
	}
	checks := make([]map[string]any, 0, len(policies))
	result := TaskQuotaCheck{Available: true, Details: details}
	for _, policyRecord := range policies {
		queueScope, poolScope := quotaScopeIDs(policyRecord)
		usage, err := ComputeQuotaUsageForUserScope(q.DB, policyRecord.SubjectID, queueScope, poolScope)
		if err != nil {
			details["result"] = "error"
			details["reason"] = "quota check failed"
			details["error"] = err.Error()
			return TaskQuotaCheck{Available: false, Code: "QUOTA_CHECK_ERROR", Reason: "quota check failed", Details: details}, err
		}
		if task.Status == "queued" && usage.QueuedTasks > 0 {
			usage.QueuedTasks--
		}
		check := QuotaPolicyCheck(quotaPolicyFromRecord(policyRecord), usage, resource)
		checks = append(checks, check)
		checkResult := stringValue(check["result"])
		if checkResult == "blocked" {
			result.Available = false
			result.Blocked = true
			result.Code = stringValue(check["blocked_by"])
			result.Reason = stringValue(check["reason"])
			continue
		}
		if checkResult == "waiting" && !result.Blocked && result.Code == "" {
			result.Available = false
			result.Code = stringValue(check["blocked_by"])
			result.Reason = stringValue(check["reason"])
		}
	}
	details["checks"] = checks
	if result.Available {
		details["result"] = "passing"
		details["reason"] = "quota available"
		result.Reason = "quota available"
		return result, nil
	}
	if result.Blocked {
		details["result"] = "blocked"
	} else {
		details["result"] = "waiting"
	}
	details["blocked_by"] = result.Code
	details["reason"] = result.Reason
	return result, nil
}

func quotaPolicyFromRecord(record QuotaPolicyRecord) QuotaPolicy {
	return QuotaPolicy{
		ID:             record.ID,
		Name:           record.Name,
		ScopeType:      record.ScopeType,
		QueueID:        record.QueueID,
		PoolID:         record.PoolID,
		MaxActiveTasks: record.MaxActiveTasks,
		MaxQueuedTasks: record.MaxQueuedTasks,
		MaxGPUCount:    record.MaxGPUCount,
		MaxNPUCount:    record.MaxNPUCount,
		MaxCPUMilli:    record.MaxCPUMilli,
		MaxMemoryBytes: record.MaxMemoryBytes,
	}
}

func quotaScopeIDs(record QuotaPolicyRecord) (string, string) {
	switch record.ScopeType {
	case "queue":
		return record.QueueID, ""
	case "pool":
		return "", record.PoolID
	default:
		return "", ""
	}
}
