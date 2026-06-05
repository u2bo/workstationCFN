package observability

import (
	"database/sql"
	"strings"
)

type OpsNodeRecord struct {
	ID              string
	Name            string
	Status          string
	LastHeartbeatAt *int64
}

type OpsServiceRecord struct {
	ID           string
	Name         string
	Status       string
	HealthStatus string
	LastError    string
}

type OpsTaskRecord struct {
	ID              string
	Name            string
	Type            string
	Action          string
	TargetType      string
	TargetID        string
	Status          string
	ProgressPercent int64
	CurrentStep     string
	ErrorCode       string
	ErrorMessage    string
	CreatedAt       int64
	StartedAt       *int64
	FinishedAt      *int64
}

type OpsSnapshotRecord struct {
	Nodes    []OpsNodeRecord
	Services []OpsServiceRecord
	Tasks    []OpsTaskRecord
}

func LoadOpsSnapshot(sqlDB *sql.DB, taskLimit int64) (OpsSnapshotRecord, error) {
	if taskLimit <= 0 {
		taskLimit = 20
	}
	nodes, err := listOpsNodes(sqlDB)
	if err != nil {
		return OpsSnapshotRecord{}, err
	}
	services, err := listOpsServices(sqlDB)
	if err != nil {
		return OpsSnapshotRecord{}, err
	}
	tasks, err := listOpsTasks(sqlDB, taskLimit)
	if err != nil {
		return OpsSnapshotRecord{}, err
	}
	return OpsSnapshotRecord{Nodes: nodes, Services: services, Tasks: tasks}, nil
}

func UnhealthyNodes(snapshot OpsSnapshotRecord, nowMillis int64) []map[string]any {
	items := make([]map[string]any, 0)
	for _, node := range snapshot.Nodes {
		if node.LastHeartbeatAt != nil && nowMillis-*node.LastHeartbeatAt > 60_000 {
			items = append(items, map[string]any{
				"id":                node.ID,
				"name":              node.Name,
				"status":            "offline",
				"last_heartbeat_at": *node.LastHeartbeatAt,
			})
			continue
		}
		if node.Status == "abnormal" || node.Status == "high_load" {
			items = append(items, map[string]any{
				"id":     node.ID,
				"name":   node.Name,
				"status": node.Status,
			})
		}
	}
	return items
}

func UnhealthyServices(snapshot OpsSnapshotRecord) []map[string]any {
	items := make([]map[string]any, 0)
	for _, service := range snapshot.Services {
		if service.Status == "abnormal" || service.HealthStatus == "failing" {
			items = append(items, map[string]any{
				"id":            service.ID,
				"name":          service.Name,
				"status":        service.Status,
				"health_status": service.HealthStatus,
				"last_error":    service.LastError,
			})
		}
	}
	return items
}

func RecentFailedTasks(snapshot OpsSnapshotRecord) []map[string]any {
	items := make([]map[string]any, 0)
	for _, task := range snapshot.Tasks {
		if task.Status == "failed" {
			items = append(items, OpsTaskToMap(task))
		}
	}
	return items
}

func OpsTaskToMap(task OpsTaskRecord) map[string]any {
	return map[string]any{
		"id":               task.ID,
		"name":             task.Name,
		"type":             task.Type,
		"action":           task.Action,
		"target_type":      task.TargetType,
		"target_id":        task.TargetID,
		"status":           task.Status,
		"progress_percent": task.ProgressPercent,
		"current_step":     task.CurrentStep,
		"error_code":       task.ErrorCode,
		"error_message":    task.ErrorMessage,
		"created_at":       task.CreatedAt,
		"started_at":       task.StartedAt,
		"finished_at":      task.FinishedAt,
	}
}

func DashboardIncidents(snapshot OpsSnapshotRecord, nowMillis int64) []map[string]any {
	incidents := make([]map[string]any, 0)
	for _, node := range snapshot.Nodes {
		if node.LastHeartbeatAt != nil && nowMillis-*node.LastHeartbeatAt > 60_000 {
			incidents = append(incidents, map[string]any{
				"severity":    "critical",
				"object_type": "node",
				"object_id":   node.ID,
				"title":       node.Name,
				"message":     "node heartbeat timeout",
			})
			continue
		}
		if node.Status == "abnormal" || node.Status == "high_load" {
			incidents = append(incidents, map[string]any{
				"severity":    "warning",
				"object_type": "node",
				"object_id":   node.ID,
				"title":       node.Name,
				"message":     "node status is " + node.Status,
			})
		}
	}
	for _, service := range snapshot.Services {
		if service.Status == "abnormal" || service.HealthStatus == "failing" {
			message := firstNonEmpty(service.LastError, "service health is "+service.HealthStatus)
			incidents = append(incidents, map[string]any{
				"severity":    "warning",
				"object_type": "service",
				"object_id":   service.ID,
				"title":       service.Name,
				"message":     message,
			})
		}
	}
	for _, task := range snapshot.Tasks {
		if task.Status == "failed" {
			message := firstNonEmpty(task.ErrorMessage, "deploy task failed")
			incidents = append(incidents, map[string]any{
				"severity":    "warning",
				"object_type": "task",
				"object_id":   task.ID,
				"title":       task.Name,
				"message":     message,
			})
		}
	}
	return incidents
}

func listOpsNodes(sqlDB *sql.DB) ([]OpsNodeRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, status, last_heartbeat_at
FROM nodes
ORDER BY created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []OpsNodeRecord{}
	for rows.Next() {
		var item OpsNodeRecord
		var lastHeartbeatAt sql.NullInt64
		if err := rows.Scan(&item.ID, &item.Name, &item.Status, &lastHeartbeatAt); err != nil {
			return nil, err
		}
		item.LastHeartbeatAt = nullableInt64Ptr(lastHeartbeatAt)
		items = append(items, item)
	}
	return items, rows.Err()
}

func listOpsServices(sqlDB *sql.DB) ([]OpsServiceRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, status, health_status, last_error
FROM service_instances
WHERE deleted_at IS NULL
ORDER BY created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []OpsServiceRecord{}
	for rows.Next() {
		var item OpsServiceRecord
		var lastError sql.NullString
		if err := rows.Scan(&item.ID, &item.Name, &item.Status, &item.HealthStatus, &lastError); err != nil {
			return nil, err
		}
		item.LastError = nullString(lastError)
		items = append(items, item)
	}
	return items, rows.Err()
}

func listOpsTasks(sqlDB *sql.DB, limit int64) ([]OpsTaskRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, type, target_type, target_id, status, progress_percent, current_step,
       error_code, error_message, created_at, started_at, finished_at
FROM deploy_tasks
ORDER BY created_at DESC
LIMIT ?
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []OpsTaskRecord{}
	for rows.Next() {
		var item OpsTaskRecord
		var targetID, currentStep, errorCode, errorMessage sql.NullString
		var startedAt, finishedAt sql.NullInt64
		if err := rows.Scan(
			&item.ID,
			&item.Type,
			&item.TargetType,
			&targetID,
			&item.Status,
			&item.ProgressPercent,
			&currentStep,
			&errorCode,
			&errorMessage,
			&item.CreatedAt,
			&startedAt,
			&finishedAt,
		); err != nil {
			return nil, err
		}
		item.TargetID = nullString(targetID)
		item.CurrentStep = nullString(currentStep)
		item.ErrorCode = nullString(errorCode)
		item.ErrorMessage = nullString(errorMessage)
		item.StartedAt = nullableInt64Ptr(startedAt)
		item.FinishedAt = nullableInt64Ptr(finishedAt)
		item.Action = item.Type
		item.Name = strings.TrimSpace(item.Type + " " + item.TargetID)
		items = append(items, item)
	}
	return items, rows.Err()
}
