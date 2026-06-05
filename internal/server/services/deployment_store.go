package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

type CreateServiceDeploymentRequest struct {
	ServiceID      string
	TaskID         string
	LogID          string
	Name           string
	TemplateID     string
	TemplateType   string
	NodeID         string
	PoolID         string
	SchedulingMode string
	Image          string
	Version        string
	Ports          []map[string]any
	Volumes        []map[string]any
	Env            map[string]any
	Parameters     map[string]any
	AccessURL      string
	Namespace      string
	WorkloadKind   string
	WorkloadName   string
	ServiceName    string
	CreatedBy      string
	RequestJSON    string
	NowMillis      int64
}

type FinishServiceDeploymentRequest struct {
	ServiceID  string
	TaskID     string
	LogID      string
	Code       string
	Message    string
	ResultJSON string
	NowMillis  int64
}

type ServiceActionTaskRequest struct {
	TaskID    string
	ServiceID string
	Action    string
	CreatedBy string
	NowMillis int64
}

type FinishServiceActionRequest struct {
	ServiceID  string
	TaskID     string
	LogID      string
	Action     string
	Code       string
	Message    string
	ResultJSON string
	NowMillis  int64
}

type ServiceRuntimeStatusRecord struct {
	RuntimeID               string
	ServiceID               string
	PodName                 string
	Phase                   string
	Ready                   bool
	RestartCount            int64
	CPUUsagePercent         float64
	MemoryUsedBytes         int64
	AcceleratorUsagePercent float64
	Reason                  string
	Message                 string
	CheckedAt               int64
}

type ServiceRuntimeTransitionRequest struct {
	ServiceID string
	LogID     string
	Code      string
	Message   string
	NowMillis int64
}

type ServiceHealthTransitionRequest struct {
	ServiceID string
	NodeID    string
	LogID     string
	EventID   string
	Message   string
	NowMillis int64
}

func CreateServiceDeployment(sqlDB *sql.DB, req CreateServiceDeploymentRequest) (err error) {
	if strings.TrimSpace(req.ServiceID) == "" {
		return fmt.Errorf("service id is required")
	}
	if strings.TrimSpace(req.TaskID) == "" {
		return fmt.Errorf("task id is required")
	}
	if strings.TrimSpace(req.LogID) == "" {
		return fmt.Errorf("log id is required")
	}
	if req.NowMillis <= 0 {
		return fmt.Errorf("now millis is required")
	}
	portsJSON, err := deploymentJSON(req.Ports, []map[string]any{})
	if err != nil {
		return err
	}
	volumesJSON, err := deploymentJSON(req.Volumes, []map[string]any{})
	if err != nil {
		return err
	}
	envJSON, err := deploymentJSON(req.Env, map[string]any{})
	if err != nil {
		return err
	}
	parametersJSON, err := deploymentJSON(req.Parameters, map[string]any{})
	if err != nil {
		return err
	}
	tx, err := sqlDB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if _, err = tx.Exec(`INSERT INTO service_instances (id, name, template_id, template_type, node_id, pool_id, scheduling_mode, status, desired_status, image, version, ports_json, volumes_json, env_json, parameters_json, access_url, namespace, workload_kind, workload_name, service_name, health_status, created_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, 'deploying', 'running', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'checking', ?, ?, ?)`,
		req.ServiceID,
		req.Name,
		req.TemplateID,
		req.TemplateType,
		req.NodeID,
		deploymentNullString(req.PoolID),
		req.SchedulingMode,
		req.Image,
		req.Version,
		portsJSON,
		volumesJSON,
		envJSON,
		parametersJSON,
		req.AccessURL,
		req.Namespace,
		req.WorkloadKind,
		req.WorkloadName,
		req.ServiceName,
		req.CreatedBy,
		req.NowMillis,
		req.NowMillis,
	); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, request_json, created_by, created_at, started_at) VALUES (?, 'deploy', 'service', ?, 'running', 40, 'submitting to k3s', ?, ?, ?, ?)`,
		req.TaskID,
		req.ServiceID,
		req.RequestJSON,
		req.CreatedBy,
		req.NowMillis,
		req.NowMillis,
	); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT INTO service_logs (id, service_id, source, message, created_at) VALUES (?, ?, 'task', 'deployment task created', ?)`,
		req.LogID,
		req.ServiceID,
		req.NowMillis,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func CreateServiceActionTask(sqlDB *sql.DB, req ServiceActionTaskRequest) error {
	if strings.TrimSpace(req.TaskID) == "" {
		return fmt.Errorf("task id is required")
	}
	if strings.TrimSpace(req.ServiceID) == "" {
		return fmt.Errorf("service id is required")
	}
	if strings.TrimSpace(req.Action) == "" {
		return fmt.Errorf("action is required")
	}
	if req.NowMillis <= 0 {
		return fmt.Errorf("now millis is required")
	}
	_, err := sqlDB.Exec(`INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, created_by, created_at, started_at) VALUES (?, ?, 'service', ?, 'running', 40, ?, ?, ?, ?)`,
		req.TaskID,
		req.Action,
		req.ServiceID,
		"running "+req.Action,
		req.CreatedBy,
		req.NowMillis,
		req.NowMillis,
	)
	return err
}

func FinishServiceActionDelete(sqlDB *sql.DB, req FinishServiceActionRequest) error {
	req.Action = firstNonEmpty(req.Action, "delete")
	warning := firstNonEmpty(req.Message, req.Code)
	currentStep := "delete complete"
	logMessage := "delete complete"
	lastError := sql.NullString{}
	if warning != "" {
		currentStep = "delete recorded after cleanup warning"
		logMessage = "delete recorded; cleanup warning: " + warning
		lastError = deploymentNullString(warning)
	}
	return finishServiceAction(sqlDB, req, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE service_instances SET status='deleted', desired_status='deleted', health_status='not_configured', deleted_at=?, last_error=?, updated_at=? WHERE id=?`,
			req.NowMillis,
			lastError,
			req.NowMillis,
			req.ServiceID,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE deploy_tasks SET status='succeeded', progress_percent=100, current_step=?, result_json=?, finished_at=? WHERE id=?`,
			currentStep,
			deploymentNullString(req.ResultJSON),
			req.NowMillis,
			req.TaskID,
		); err != nil {
			return err
		}
		return insertDeploymentLog(tx, req.LogID, req.ServiceID, logMessage, req.NowMillis)
	})
}

func FinishServiceActionSuccess(sqlDB *sql.DB, req FinishServiceActionRequest) error {
	status := "running"
	desired := "running"
	health := "passing"
	if req.Action == "stop" {
		status, desired, health = "stopped", "stopped", "not_configured"
	}
	return finishServiceAction(sqlDB, req, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE service_instances SET status=?, desired_status=?, health_status=?, deleted_at=?, updated_at=? WHERE id=?`,
			status,
			desired,
			health,
			sql.NullInt64{},
			req.NowMillis,
			req.ServiceID,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE deploy_tasks SET status='succeeded', progress_percent=100, current_step=?, result_json=?, finished_at=? WHERE id=?`,
			req.Action+" complete",
			deploymentNullString(req.ResultJSON),
			req.NowMillis,
			req.TaskID,
		); err != nil {
			return err
		}
		return insertDeploymentLog(tx, req.LogID, req.ServiceID, req.Action+" complete", req.NowMillis)
	})
}

func FinishServiceActionFailed(sqlDB *sql.DB, req FinishServiceActionRequest) error {
	return finishServiceAction(sqlDB, req, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE service_instances SET status='abnormal', health_status='failing', last_error=?, updated_at=? WHERE id=?`,
			req.Message,
			req.NowMillis,
			req.ServiceID,
		); err != nil {
			return err
		}
		_, err := tx.Exec(`UPDATE deploy_tasks SET status='failed', progress_percent=100, current_step=?, error_code=?, error_message=?, finished_at=? WHERE id=?`,
			req.Action+" failed",
			deploymentNullString(req.Code),
			deploymentNullString(req.Message),
			req.NowMillis,
			req.TaskID,
		)
		return err
	})
}

func FinishServiceDeploymentSucceeded(sqlDB *sql.DB, req FinishServiceDeploymentRequest) error {
	return finishServiceDeployment(sqlDB, req, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE service_instances SET status='running', health_status='passing', last_error=NULL, updated_at=? WHERE id=?`, req.NowMillis, req.ServiceID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE deploy_tasks SET status='succeeded', progress_percent=100, current_step='deployment complete', result_json=?, finished_at=? WHERE id=?`,
			deploymentNullString(req.ResultJSON),
			req.NowMillis,
			req.TaskID,
		); err != nil {
			return err
		}
		return insertDeploymentLog(tx, req.LogID, req.ServiceID, "deployment complete", req.NowMillis)
	})
}

func FinishServiceDeploymentProgressing(sqlDB *sql.DB, req FinishServiceDeploymentRequest) error {
	return finishServiceDeployment(sqlDB, req, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE service_instances SET status='deploying', health_status='checking', last_error=NULL, updated_at=? WHERE id=?`, req.NowMillis, req.ServiceID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE deploy_tasks SET status='running', progress_percent=70, current_step=?, result_json=? WHERE id=?`,
			req.Message,
			deploymentNullString(req.ResultJSON),
			req.TaskID,
		); err != nil {
			return err
		}
		return insertDeploymentLog(tx, req.LogID, req.ServiceID, "deployment still in progress: "+req.Message, req.NowMillis)
	})
}

func FinishServiceDeploymentFailed(sqlDB *sql.DB, req FinishServiceDeploymentRequest) error {
	return finishServiceDeployment(sqlDB, req, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE service_instances SET status='abnormal', health_status='failing', last_error=?, updated_at=? WHERE id=?`, req.Message, req.NowMillis, req.ServiceID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE deploy_tasks SET status='failed', progress_percent=100, current_step='deployment failed', error_code=?, error_message=?, result_json=?, finished_at=? WHERE id=?`,
			deploymentNullString(req.Code),
			deploymentNullString(req.Message),
			deploymentNullString(req.ResultJSON),
			req.NowMillis,
			req.TaskID,
		); err != nil {
			return err
		}
		return insertDeploymentLog(tx, req.LogID, req.ServiceID, "deployment failed: "+req.Message, req.NowMillis)
	})
}

func RecordServiceRuntimeStatus(sqlDB *sql.DB, req ServiceRuntimeStatusRecord) error {
	if strings.TrimSpace(req.RuntimeID) == "" {
		return fmt.Errorf("runtime id is required")
	}
	if strings.TrimSpace(req.ServiceID) == "" {
		return fmt.Errorf("service id is required")
	}
	if req.CheckedAt <= 0 {
		return fmt.Errorf("checked at millis is required")
	}
	ready := int64(0)
	if req.Ready {
		ready = 1
	}
	runtimeJSON := map[string]any{}
	if req.AcceleratorUsagePercent > 0 {
		runtimeJSON["accelerator_usage_percent"] = req.AcceleratorUsagePercent
	}
	if strings.TrimSpace(req.Reason) != "" {
		runtimeJSON["reason"] = strings.TrimSpace(req.Reason)
	}
	if strings.TrimSpace(req.Message) != "" {
		runtimeJSON["message"] = strings.TrimSpace(req.Message)
	}
	runtimeJSONString, err := deploymentJSON(runtimeJSON, map[string]any{})
	if err != nil {
		return err
	}
	_, err = sqlDB.Exec(`INSERT INTO service_runtime_status (id, service_id, pod_name, phase, ready, restart_count, cpu_usage_percent, memory_used_bytes, accelerator_usage_json, checked_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.RuntimeID,
		req.ServiceID,
		req.PodName,
		req.Phase,
		ready,
		req.RestartCount,
		req.CPUUsagePercent,
		req.MemoryUsedBytes,
		runtimeJSONString,
		req.CheckedAt,
		req.CheckedAt,
	)
	return err
}

func MarkServiceRuntimeDeployProgressing(sqlDB *sql.DB, req ServiceRuntimeTransitionRequest) error {
	req.Code = ""
	req.LogID = ""
	return serviceRuntimeTransition(sqlDB, req, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE service_instances SET status='deploying', health_status='checking', last_error=NULL, updated_at=? WHERE id=?`, req.NowMillis, req.ServiceID); err != nil {
			return err
		}
		_, err := tx.Exec(`UPDATE deploy_tasks SET status='running', progress_percent=70, current_step=? WHERE target_id=? AND target_type='service' AND type='deploy' AND status='running'`,
			req.Message,
			req.ServiceID,
		)
		return err
	})
}

func MarkServiceRuntimeDeployFailed(sqlDB *sql.DB, req ServiceRuntimeTransitionRequest) error {
	return serviceRuntimeTransition(sqlDB, req, func(tx *sql.Tx) error {
		if strings.TrimSpace(req.LogID) == "" {
			return fmt.Errorf("log id is required")
		}
		if _, err := tx.Exec(`UPDATE service_instances SET status='abnormal', health_status='failing', last_error=?, updated_at=? WHERE id=?`,
			req.Message,
			req.NowMillis,
			req.ServiceID,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE deploy_tasks SET status='failed', progress_percent=100, current_step='deployment failed', error_code=?, error_message=?, finished_at=? WHERE target_id=? AND target_type='service' AND type='deploy' AND status='running'`,
			deploymentNullString(firstNonEmpty(req.Code, "KUBE_RUNTIME_FAILED")),
			deploymentNullString(req.Message),
			req.NowMillis,
			req.ServiceID,
		); err != nil {
			return err
		}
		return insertServiceLog(tx, req.LogID, req.ServiceID, "runtime", "runtime failed: "+req.Message, req.NowMillis)
	})
}

func MarkServiceHealthPassing(sqlDB *sql.DB, req ServiceHealthTransitionRequest) error {
	return serviceHealthTransition(sqlDB, req, false, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE service_instances SET status='running', health_status='passing', last_error=NULL, updated_at=? WHERE id=?`,
			req.NowMillis,
			req.ServiceID,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE deploy_tasks SET status='succeeded', progress_percent=100, current_step='deployment complete', finished_at=? WHERE target_id=? AND target_type='service' AND type='deploy' AND status='running'`,
			req.NowMillis,
			req.ServiceID,
		); err != nil {
			return err
		}
		return insertServiceLog(tx, req.LogID, req.ServiceID, "health", req.Message, req.NowMillis)
	})
}

func MarkServiceHealthFailed(sqlDB *sql.DB, req ServiceHealthTransitionRequest) error {
	return serviceHealthTransition(sqlDB, req, true, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE service_instances SET status='abnormal', health_status='failing', last_error=?, updated_at=? WHERE id=?`,
			req.Message,
			req.NowMillis,
			req.ServiceID,
		); err != nil {
			return err
		}
		if err := insertServiceLog(tx, req.LogID, req.ServiceID, "health", "health check failed: "+req.Message, req.NowMillis); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO service_events (id, service_id, node_id, severity, reason, message, source, occurred_at, created_at) VALUES (?, ?, ?, 'error', 'SERVICE_HEALTHCHECK_FAILED', ?, 'health', ?, ?)`,
			req.EventID,
			req.ServiceID,
			deploymentNullString(req.NodeID),
			req.Message,
			req.NowMillis,
			req.NowMillis,
		)
		return err
	})
}

func finishServiceAction(sqlDB *sql.DB, req FinishServiceActionRequest, apply func(*sql.Tx) error) (err error) {
	if strings.TrimSpace(req.ServiceID) == "" {
		return fmt.Errorf("service id is required")
	}
	if strings.TrimSpace(req.TaskID) == "" {
		return fmt.Errorf("task id is required")
	}
	if strings.TrimSpace(req.Action) == "" && apply != nil {
		return fmt.Errorf("action is required")
	}
	if req.NowMillis <= 0 {
		return fmt.Errorf("now millis is required")
	}
	tx, err := sqlDB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = apply(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func finishServiceDeployment(sqlDB *sql.DB, req FinishServiceDeploymentRequest, apply func(*sql.Tx) error) (err error) {
	if strings.TrimSpace(req.ServiceID) == "" {
		return fmt.Errorf("service id is required")
	}
	if strings.TrimSpace(req.TaskID) == "" {
		return fmt.Errorf("task id is required")
	}
	if strings.TrimSpace(req.LogID) == "" {
		return fmt.Errorf("log id is required")
	}
	if req.NowMillis <= 0 {
		return fmt.Errorf("now millis is required")
	}
	tx, err := sqlDB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = apply(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func insertDeploymentLog(tx *sql.Tx, logID, serviceID, message string, nowMillis int64) error {
	return insertServiceLog(tx, logID, serviceID, "task", message, nowMillis)
}

func insertServiceLog(tx *sql.Tx, logID, serviceID, source, message string, nowMillis int64) error {
	_, err := tx.Exec(`INSERT INTO service_logs (id, service_id, source, message, created_at) VALUES (?, ?, ?, ?, ?)`, logID, serviceID, source, message, nowMillis)
	return err
}

func serviceRuntimeTransition(sqlDB *sql.DB, req ServiceRuntimeTransitionRequest, apply func(*sql.Tx) error) (err error) {
	if strings.TrimSpace(req.ServiceID) == "" {
		return fmt.Errorf("service id is required")
	}
	if req.NowMillis <= 0 {
		return fmt.Errorf("now millis is required")
	}
	tx, err := sqlDB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = apply(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func serviceHealthTransition(sqlDB *sql.DB, req ServiceHealthTransitionRequest, requireEventID bool, apply func(*sql.Tx) error) (err error) {
	if strings.TrimSpace(req.ServiceID) == "" {
		return fmt.Errorf("service id is required")
	}
	if strings.TrimSpace(req.LogID) == "" {
		return fmt.Errorf("log id is required")
	}
	if requireEventID && strings.TrimSpace(req.EventID) == "" {
		return fmt.Errorf("event id is required")
	}
	if strings.TrimSpace(req.Message) == "" {
		return fmt.Errorf("message is required")
	}
	if req.NowMillis <= 0 {
		return fmt.Errorf("now millis is required")
	}
	tx, err := sqlDB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = apply(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func deploymentJSON(value any, fallback any) (string, error) {
	if value == nil {
		value = fallback
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func deploymentNullString(value string) sql.NullString {
	value = strings.TrimSpace(value)
	return sql.NullString{String: value, Valid: value != ""}
}
