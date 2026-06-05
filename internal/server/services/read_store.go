package services

import (
	"database/sql"
	"encoding/json"
)

type ServiceEventRecord struct {
	ID         string
	ServiceID  string
	NodeID     string
	Severity   string
	Reason     string
	Message    string
	Source     string
	OccurredAt int64
}

type ServiceTemplateRecord struct {
	ID                     string
	Name                   string
	Type                   string
	Version                string
	Description            string
	DefaultImage           string
	DeviceRequirementsJSON string
	ParametersSchemaJSON   string
	DefaultValuesJSON      string
	HealthcheckJSON        string
	Enabled                bool
	CreatedAt              int64
	UpdatedAt              int64
}

type ServiceInstanceRecord struct {
	ID             string
	Name           string
	TemplateID     string
	TemplateType   string
	NodeID         string
	Status         string
	DesiredStatus  string
	Image          string
	Version        string
	PortsJSON      string
	VolumesJSON    string
	EnvJSON        string
	ParametersJSON string
	AccessURL      string
	Namespace      string
	WorkloadKind   string
	WorkloadName   string
	ServiceName    string
	HealthStatus   string
	LastError      string
	CreatedBy      string
	CreatedAt      int64
	UpdatedAt      int64
	DeletedAt      *int64
	PoolID         string
	SchedulingMode string
}

type DeployTaskRecord struct {
	ID              string
	Type            string
	TargetType      string
	TargetID        string
	Status          string
	ProgressPercent int64
	CurrentStep     string
	RequestJSON     string
	ResultJSON      string
	ErrorCode       string
	ErrorMessage    string
	CreatedBy       string
	CreatedAt       int64
	StartedAt       *int64
	FinishedAt      *int64
}

type ServiceLogRecord struct {
	Source    string
	Message   string
	CreatedAt int64
}

type ServiceRuntimeSnapshot struct {
	PodName          string
	Phase            string
	Ready            bool
	RestartCount     int64
	CPUUsagePercent  *float64
	MemoryUsedBytes  *int64
	AcceleratorUsage map[string]any
	CheckedAt        int64
}

func ListServiceTemplates(sqlDB *sql.DB) ([]ServiceTemplateRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, type, version, description, default_image, device_requirements_json,
       parameters_schema_json, default_values_json, healthcheck_json, enabled, created_at, updated_at
FROM service_templates
WHERE enabled = 1
ORDER BY type ASC, version DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ServiceTemplateRecord{}
	for rows.Next() {
		item, err := scanServiceTemplateRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func GetServiceTemplate(sqlDB *sql.DB, templateID string) (ServiceTemplateRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, name, type, version, description, default_image, device_requirements_json,
       parameters_schema_json, default_values_json, healthcheck_json, enabled, created_at, updated_at
FROM service_templates
WHERE id = ?
`, templateID)
	return scanServiceTemplateRecord(row)
}

func ListServiceInstances(sqlDB *sql.DB) ([]ServiceInstanceRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, template_type, node_id, status, desired_status, image,
       version, ports_json, volumes_json, env_json, parameters_json, access_url,
       namespace, workload_kind, workload_name, service_name, health_status,
       last_error, created_by, created_at, updated_at, deleted_at, pool_id, scheduling_mode
FROM service_instances
WHERE deleted_at IS NULL
ORDER BY created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ServiceInstanceRecord{}
	for rows.Next() {
		item, err := scanServiceInstanceRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func GetServiceInstance(sqlDB *sql.DB, serviceID string) (ServiceInstanceRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, name, template_id, template_type, node_id, status, desired_status, image,
       version, ports_json, volumes_json, env_json, parameters_json, access_url,
       namespace, workload_kind, workload_name, service_name, health_status,
       last_error, created_by, created_at, updated_at, deleted_at, pool_id, scheduling_mode
FROM service_instances
WHERE id = ? AND deleted_at IS NULL
`, serviceID)
	return scanServiceInstanceRecord(row)
}

func ListDeployTasks(sqlDB *sql.DB, limit int64) ([]DeployTaskRecord, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := sqlDB.Query(`
SELECT id, type, target_type, target_id, status, progress_percent, current_step,
       request_json, result_json, error_code, error_message, created_by,
       created_at, started_at, finished_at
FROM deploy_tasks
ORDER BY created_at DESC
LIMIT ?
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []DeployTaskRecord{}
	for rows.Next() {
		item, err := scanDeployTaskRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func GetDeployTask(sqlDB *sql.DB, taskID string) (DeployTaskRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, type, target_type, target_id, status, progress_percent, current_step,
       request_json, result_json, error_code, error_message, created_by,
       created_at, started_at, finished_at
FROM deploy_tasks
WHERE id = ?
`, taskID)
	return scanDeployTaskRecord(row)
}

func ListRunnableServiceIDs(sqlDB *sql.DB) ([]string, error) {
	return listServiceIDs(sqlDB, `SELECT id FROM service_instances WHERE deleted_at IS NULL AND desired_status='running' AND status IN ('running', 'deploying', 'abnormal') ORDER BY id`)
}

func ListServiceIDs(sqlDB *sql.DB) ([]string, error) {
	return listServiceIDs(sqlDB, `SELECT id FROM service_instances WHERE deleted_at IS NULL ORDER BY created_at DESC`)
}

func ListServiceIDsForNode(sqlDB *sql.DB, nodeID string) ([]string, error) {
	return listServiceIDs(sqlDB, `SELECT id FROM service_instances WHERE node_id=? AND deleted_at IS NULL ORDER BY created_at DESC`, nodeID)
}

func ListServiceIDsForTemplate(sqlDB *sql.DB, templateType string) ([]string, error) {
	return listServiceIDs(sqlDB, `SELECT id FROM service_instances WHERE template_type=? AND deleted_at IS NULL ORDER BY created_at DESC`, templateType)
}

func CountActiveServicesForNode(sqlDB *sql.DB, nodeID string) (int64, error) {
	var count int64
	err := sqlDB.QueryRow(`SELECT COUNT(*) FROM service_instances WHERE node_id=? AND deleted_at IS NULL`, nodeID).Scan(&count)
	return count, err
}

func ServiceStatusByID(sqlDB *sql.DB, serviceID string) (string, bool, error) {
	var status string
	err := sqlDB.QueryRow(`SELECT status FROM service_instances WHERE id=?`, serviceID).Scan(&status)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return status, true, nil
}

func HostPortInUse(sqlDB *sql.DB, port int) (bool, error) {
	if port <= 0 {
		return false, nil
	}
	rows, err := sqlDB.Query(`SELECT ports_json FROM service_instances WHERE deleted_at IS NULL`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return false, err
		}
		var ports []map[string]any
		if err := json.Unmarshal([]byte(raw), &ports); err != nil {
			return false, err
		}
		for _, item := range ports {
			if intValue(item["host"]) == int64(port) {
				return true, nil
			}
		}
	}
	return false, rows.Err()
}

func listServiceIDs(sqlDB *sql.DB, query string, args ...any) ([]string, error) {
	rows, err := sqlDB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		items = append(items, id)
	}
	return items, rows.Err()
}

func ListServiceEvents(sqlDB *sql.DB, serviceID string, limit int) ([]ServiceEventRecord, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := sqlDB.Query(`SELECT id, service_id, node_id, severity, reason, message, source, occurred_at FROM service_events WHERE service_id=? ORDER BY occurred_at DESC LIMIT ?`, serviceID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ServiceEventRecord{}
	for rows.Next() {
		var item ServiceEventRecord
		var nodeID sql.NullString
		if err := rows.Scan(&item.ID, &item.ServiceID, &nodeID, &item.Severity, &item.Reason, &item.Message, &item.Source, &item.OccurredAt); err != nil {
			return nil, err
		}
		item.NodeID = nullString(nodeID)
		items = append(items, item)
	}
	return items, rows.Err()
}

func ListServiceLogs(sqlDB *sql.DB, serviceID string, tail int) ([]ServiceLogRecord, error) {
	if tail <= 0 {
		tail = 200
	}
	rows, err := sqlDB.Query(`
SELECT source, message, created_at
FROM (
  SELECT source, message, created_at
  FROM service_logs
  WHERE service_id=?
  ORDER BY created_at DESC
  LIMIT ?
)
ORDER BY created_at ASC`, serviceID, tail)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ServiceLogRecord{}
	for rows.Next() {
		var item ServiceLogRecord
		if err := rows.Scan(&item.Source, &item.Message, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func LatestServiceRuntimeSnapshot(sqlDB *sql.DB, serviceID string) (ServiceRuntimeSnapshot, bool, error) {
	var podName, phase, acceleratorJSON sql.NullString
	var ready, restartCount, memoryUsed, checkedAt sql.NullInt64
	var cpu sql.NullFloat64
	err := sqlDB.QueryRow(`SELECT pod_name, phase, ready, restart_count, cpu_usage_percent, memory_used_bytes, accelerator_usage_json, checked_at FROM service_runtime_status WHERE service_id=? ORDER BY checked_at DESC LIMIT 1`, serviceID).Scan(&podName, &phase, &ready, &restartCount, &cpu, &memoryUsed, &acceleratorJSON, &checkedAt)
	if err == sql.ErrNoRows {
		return ServiceRuntimeSnapshot{}, false, nil
	}
	if err != nil {
		return ServiceRuntimeSnapshot{}, false, err
	}
	item := ServiceRuntimeSnapshot{
		PodName:          nullString(podName),
		Phase:            nullString(phase),
		Ready:            ready.Valid && ready.Int64 == 1,
		RestartCount:     int64OrZero(restartCount),
		AcceleratorUsage: map[string]any{},
		CheckedAt:        int64OrZero(checkedAt),
	}
	if cpu.Valid {
		value := cpu.Float64
		item.CPUUsagePercent = &value
	}
	if memoryUsed.Valid {
		value := memoryUsed.Int64
		item.MemoryUsedBytes = &value
	}
	if acceleratorJSON.Valid {
		_ = json.Unmarshal([]byte(acceleratorJSON.String), &item.AcceleratorUsage)
	}
	return item, true, nil
}

func scanServiceTemplateRecord(scanner interface{ Scan(dest ...any) error }) (ServiceTemplateRecord, error) {
	var item ServiceTemplateRecord
	var description, healthcheckJSON sql.NullString
	var enabled int64
	if err := scanner.Scan(
		&item.ID,
		&item.Name,
		&item.Type,
		&item.Version,
		&description,
		&item.DefaultImage,
		&item.DeviceRequirementsJSON,
		&item.ParametersSchemaJSON,
		&item.DefaultValuesJSON,
		&healthcheckJSON,
		&enabled,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return ServiceTemplateRecord{}, err
	}
	item.Description = nullString(description)
	item.HealthcheckJSON = nullString(healthcheckJSON)
	item.Enabled = enabled == 1
	return item, nil
}

func scanServiceInstanceRecord(scanner interface{ Scan(dest ...any) error }) (ServiceInstanceRecord, error) {
	var item ServiceInstanceRecord
	var nodeID, version, accessURL, workloadKind, workloadName, serviceName, lastError, createdBy, poolID sql.NullString
	var deletedAt sql.NullInt64
	if err := scanner.Scan(
		&item.ID,
		&item.Name,
		&item.TemplateID,
		&item.TemplateType,
		&nodeID,
		&item.Status,
		&item.DesiredStatus,
		&item.Image,
		&version,
		&item.PortsJSON,
		&item.VolumesJSON,
		&item.EnvJSON,
		&item.ParametersJSON,
		&accessURL,
		&item.Namespace,
		&workloadKind,
		&workloadName,
		&serviceName,
		&item.HealthStatus,
		&lastError,
		&createdBy,
		&item.CreatedAt,
		&item.UpdatedAt,
		&deletedAt,
		&poolID,
		&item.SchedulingMode,
	); err != nil {
		return ServiceInstanceRecord{}, err
	}
	item.NodeID = nullString(nodeID)
	item.Version = nullString(version)
	item.AccessURL = nullString(accessURL)
	item.WorkloadKind = nullString(workloadKind)
	item.WorkloadName = nullString(workloadName)
	item.ServiceName = nullString(serviceName)
	item.LastError = nullString(lastError)
	item.CreatedBy = nullString(createdBy)
	item.DeletedAt = nullableInt64Ptr(deletedAt)
	item.PoolID = nullString(poolID)
	return item, nil
}

func scanDeployTaskRecord(scanner interface{ Scan(dest ...any) error }) (DeployTaskRecord, error) {
	var item DeployTaskRecord
	var targetID, currentStep, requestJSON, resultJSON, errorCode, errorMessage, createdBy sql.NullString
	var startedAt, finishedAt sql.NullInt64
	if err := scanner.Scan(
		&item.ID,
		&item.Type,
		&item.TargetType,
		&targetID,
		&item.Status,
		&item.ProgressPercent,
		&currentStep,
		&requestJSON,
		&resultJSON,
		&errorCode,
		&errorMessage,
		&createdBy,
		&item.CreatedAt,
		&startedAt,
		&finishedAt,
	); err != nil {
		return DeployTaskRecord{}, err
	}
	item.TargetID = nullString(targetID)
	item.CurrentStep = nullString(currentStep)
	item.RequestJSON = nullString(requestJSON)
	item.ResultJSON = nullString(resultJSON)
	item.ErrorCode = nullString(errorCode)
	item.ErrorMessage = nullString(errorMessage)
	item.CreatedBy = nullString(createdBy)
	item.StartedAt = nullableInt64Ptr(startedAt)
	item.FinishedAt = nullableInt64Ptr(finishedAt)
	return item, nil
}

func nullString(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}

func nullableInt64Ptr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}

func int64OrZero(value sql.NullInt64) int64 {
	if value.Valid {
		return value.Int64
	}
	return 0
}
