package compute

const DefaultPoolID = "cpool_default"

const (
	PoolGuardDefaultPoolProtected = "DEFAULT_POOL_PROTECTED"
	PoolGuardPoolNotEmpty         = "POOL_NOT_EMPTY"
	PoolGuardPoolInUseByQueue     = "POOL_IN_USE_BY_QUEUE"
	PoolGuardPoolInUseByService   = "POOL_IN_USE_BY_SERVICE"
	PoolGuardPoolInUseByTask      = "POOL_IN_USE_BY_TASK"
	PoolGuardPoolNotActive        = "POOL_NOT_ACTIVE"
	PoolGuardControlPlaneNode     = "CONTROL_PLANE_PROTECTED"
	PoolGuardNodeHasReservation   = "NODE_HAS_ACTIVE_RESERVATION"
)

type PoolGuardDecision struct {
	Allowed bool
	Code    string
}

func PoolHealth(pool map[string]any) string {
	status := stringValue(pool["status"])
	if status == "disabled" || status == "maintenance" {
		return status
	}
	if intValue(pool["node_count"]) == 0 {
		return "empty"
	}
	if intValue(pool["online_node_count"]) == 0 {
		return "offline"
	}
	if intValue(pool["schedulable_node_count"]) == 0 {
		return "blocked"
	}
	return "healthy"
}

func EvaluatePoolDeletionGuard(poolID string, nodeCount int64, refs ComputePoolDeleteReferencesRecord) PoolGuardDecision {
	if poolID == DefaultPoolID {
		return PoolGuardDecision{Code: PoolGuardDefaultPoolProtected}
	}
	if nodeCount > 0 {
		return PoolGuardDecision{Code: PoolGuardPoolNotEmpty}
	}
	if refs.QueueCount > 0 {
		return PoolGuardDecision{Code: PoolGuardPoolInUseByQueue}
	}
	if refs.ServiceCount > 0 {
		return PoolGuardDecision{Code: PoolGuardPoolInUseByService}
	}
	if refs.TaskCount > 0 {
		return PoolGuardDecision{Code: PoolGuardPoolInUseByTask}
	}
	return PoolGuardDecision{Allowed: true}
}

func EvaluatePoolNodeMoveGuard(poolStatus, nodeRole string, hasReservation bool) PoolGuardDecision {
	if poolStatus != "active" {
		return PoolGuardDecision{Code: PoolGuardPoolNotActive}
	}
	if isControlPlanePoolRole(nodeRole) {
		return PoolGuardDecision{Code: PoolGuardControlPlaneNode}
	}
	if hasReservation {
		return PoolGuardDecision{Code: PoolGuardNodeHasReservation}
	}
	return PoolGuardDecision{Allowed: true}
}

func EvaluatePoolNodeRemovalGuard(hasReservation bool) PoolGuardDecision {
	if hasReservation {
		return PoolGuardDecision{Code: PoolGuardNodeHasReservation}
	}
	return PoolGuardDecision{Allowed: true}
}

func PoolGovernanceAvailability(pool ComputePoolRecord, activeCount int64) (bool, map[string]any) {
	result := map[string]any{
		"pool_id":           pool.ID,
		"pool_name":         pool.Name,
		"pool_status":       pool.Status,
		"pool_active_count": activeCount,
		"pool_active_limit": poolIntPtrValue(pool.MaxActiveTasks),
	}
	if pool.MaxActiveTasks != nil && activeCount >= *pool.MaxActiveTasks {
		result["blocked_by"] = "POOL_CONCURRENCY_LIMIT"
		result["reason"] = "compute pool active task limit reached"
		return false, result
	}
	result["reason"] = "compute pool slot available"
	return true, result
}

func PoolMap(pool ComputePoolRecord) map[string]any {
	return map[string]any{
		"id":                  pool.ID,
		"name":                pool.Name,
		"description":         pool.Description,
		"pool_type":           pool.PoolType,
		"status":              pool.Status,
		"max_active_tasks":    poolIntPtrValue(pool.MaxActiveTasks),
		"labels":              JSONAny(pool.LabelsJSON, map[string]any{}),
		"schedulable":         pool.Schedulable,
		"maintenance_enabled": pool.MaintenanceEnabled,
		"maintenance_starts_at": func() any {
			if pool.MaintenanceStartsAt == "" {
				return nil
			}
			return pool.MaintenanceStartsAt
		}(),
		"maintenance_ends_at": func() any {
			if pool.MaintenanceEndsAt == "" {
				return nil
			}
			return pool.MaintenanceEndsAt
		}(),
		"allowed_task_types": JSONAny(pool.AllowedTaskTypesJSON, []any{}),
		"default_queue_id": func() any {
			if pool.DefaultQueueID == "" {
				return nil
			}
			return pool.DefaultQueueID
		}(),
		"admission_rules":  JSONAny(pool.AdmissionRulesJSON, map[string]any{}),
		"resource_mapping": JSONAny(pool.ResourceMappingJSON, map[string]any{}),
		"created_by":       pool.CreatedBy,
		"created_at":       pool.CreatedAt,
		"updated_at":       pool.UpdatedAt,
	}
}

func isControlPlanePoolRole(role string) bool {
	switch stringValue(role) {
	case "control-plane", "control_plane", "master":
		return true
	default:
		return false
	}
}

func poolIntPtrValue(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}
