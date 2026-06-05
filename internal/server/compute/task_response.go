package compute

func ComputeTaskTemplateResponseFromRecord(record ComputeTaskTemplateRecord) map[string]any {
	return map[string]any{
		"id":                    record.ID,
		"name":                  record.Name,
		"type":                  record.Type,
		"version":               record.Version,
		"description":           record.Description,
		"default_image":         record.DefaultImage,
		"parameters_schema":     JSONAny(record.ParametersSchemaJSON, []any{}),
		"default_values":        JSONAny(record.DefaultValuesJSON, map[string]any{}),
		"resource_requirements": JSONAny(record.ResourceRequirementsJSON, map[string]any{}),
		"enabled":               record.Enabled,
		"created_at":            isoMillis(record.CreatedAt),
		"updated_at":            isoMillis(record.UpdatedAt),
	}
}

func ReservationResponseFromRecord(record ReservationRecord) map[string]any {
	return map[string]any{
		"id":           record.ID,
		"task_id":      record.TaskID,
		"run_id":       nullableString(record.RunID),
		"node_id":      record.NodeID,
		"status":       record.Status,
		"cpu_milli":    record.CPUMilli,
		"memory_bytes": record.MemoryBytes,
		"gpu_count":    record.GPUCount,
		"npu_count":    record.NPUCount,
		"reason":       nullableString(record.Reason),
		"reserved_at":  isoMillis(record.ReservedAt),
		"released_at":  isoMillisPtr(record.ReleasedAt),
		"created_at":   isoMillis(record.CreatedAt),
		"updated_at":   isoMillis(record.UpdatedAt),
	}
}
