package services

import "encoding/json"

type TemplateResponse struct {
	ID                string         `json:"id"`
	Name              string         `json:"name"`
	Type              string         `json:"type"`
	Version           string         `json:"version"`
	Description       string         `json:"description"`
	DefaultImage      string         `json:"default_image"`
	RecommendedDevice map[string]any `json:"recommended_device"`
	DefaultPort       any            `json:"default_port"`
	Enabled           bool           `json:"enabled"`
	Parameters        []any          `json:"parameters"`
	ParametersSchema  []any          `json:"parameters_schema"`
	DefaultValues     map[string]any `json:"default_values"`
	Healthcheck       map[string]any `json:"healthcheck"`
}

type DeployTaskResponse struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Type            string `json:"type"`
	Action          string `json:"action"`
	TargetType      string `json:"target_type"`
	TargetID        string `json:"target_id"`
	Status          string `json:"status"`
	ProgressPercent int64  `json:"progress_percent"`
	CurrentStep     string `json:"current_step"`
	ErrorCode       string `json:"error_code"`
	ErrorMessage    string `json:"error_message"`
	CreatedAt       string `json:"created_at"`
	StartedAt       any    `json:"started_at"`
	FinishedAt      any    `json:"finished_at"`
}

type ServiceEventResponse struct {
	ID         string `json:"id"`
	ServiceID  string `json:"service_id"`
	NodeID     string `json:"node_id"`
	Severity   string `json:"severity"`
	Reason     string `json:"reason"`
	Message    string `json:"message"`
	Source     string `json:"source"`
	OccurredAt string `json:"occurred_at"`
}

type ServiceLogResponse struct {
	Timestamp string `json:"timestamp"`
	Source    string `json:"source"`
	Message   string `json:"message"`
}

func TemplateResponseFromRecord(row ServiceTemplateRecord) TemplateResponse {
	defaultValues := map[string]any{}
	deviceRequirements := map[string]any{}
	healthcheck := map[string]any{}
	parameters := []any{}
	_ = json.Unmarshal([]byte(row.DefaultValuesJSON), &defaultValues)
	_ = json.Unmarshal([]byte(row.DeviceRequirementsJSON), &deviceRequirements)
	if row.HealthcheckJSON != "" {
		_ = json.Unmarshal([]byte(row.HealthcheckJSON), &healthcheck)
	}
	_ = json.Unmarshal([]byte(row.ParametersSchemaJSON), &parameters)
	return TemplateResponse{
		ID:                row.ID,
		Name:              row.Name,
		Type:              row.Type,
		Version:           row.Version,
		Description:       row.Description,
		DefaultImage:      row.DefaultImage,
		RecommendedDevice: deviceRequirements,
		DefaultPort:       defaultValues["port"],
		Enabled:           row.Enabled,
		Parameters:        parameters,
		ParametersSchema:  parameters,
		DefaultValues:     defaultValues,
		Healthcheck:       healthcheck,
	}
}

func DeployTaskResponseFromRecord(row DeployTaskRecord) DeployTaskResponse {
	return DeployTaskResponse{
		ID:              row.ID,
		Name:            buildDeployTaskName(row),
		Type:            row.Type,
		Action:          row.Type,
		TargetType:      row.TargetType,
		TargetID:        row.TargetID,
		Status:          row.Status,
		ProgressPercent: row.ProgressPercent,
		CurrentStep:     row.CurrentStep,
		ErrorCode:       row.ErrorCode,
		ErrorMessage:    row.ErrorMessage,
		CreatedAt:       formatUnixMillis(row.CreatedAt),
		StartedAt:       formatUnixMillisPtr(row.StartedAt),
		FinishedAt:      formatUnixMillisPtr(row.FinishedAt),
	}
}

func ServiceEventResponseFromRecord(row ServiceEventRecord) ServiceEventResponse {
	return ServiceEventResponse{
		ID:         row.ID,
		ServiceID:  row.ServiceID,
		NodeID:     row.NodeID,
		Severity:   row.Severity,
		Reason:     row.Reason,
		Message:    row.Message,
		Source:     row.Source,
		OccurredAt: formatUnixMillis(row.OccurredAt),
	}
}

func ServiceEventResponsesFromRecords(rows []ServiceEventRecord) []ServiceEventResponse {
	items := make([]ServiceEventResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, ServiceEventResponseFromRecord(row))
	}
	return items
}

func ServiceLogResponseFromRecord(row ServiceLogRecord) ServiceLogResponse {
	return ServiceLogResponse{
		Timestamp: formatUnixMillis(row.CreatedAt),
		Source:    row.Source,
		Message:   row.Message,
	}
}

func ServiceLogResponsesFromRecords(rows []ServiceLogRecord) []ServiceLogResponse {
	items := make([]ServiceLogResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, ServiceLogResponseFromRecord(row))
	}
	return items
}
