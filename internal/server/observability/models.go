package observability

import "time"

type AlertResponse struct {
	ID              string         `json:"id"`
	Severity        string         `json:"severity"`
	Category        string         `json:"category"`
	SourceType      string         `json:"source_type"`
	SourceID        string         `json:"source_id,omitempty"`
	SourceName      string         `json:"source_name,omitempty"`
	Title           string         `json:"title"`
	Message         string         `json:"message"`
	Status          string         `json:"status"`
	DedupeKey       string         `json:"dedupe_key"`
	FirstSeenAt     string         `json:"first_seen_at"`
	LastSeenAt      string         `json:"last_seen_at"`
	AckedAt         *string        `json:"acked_at,omitempty"`
	AckedBy         string         `json:"acked_by,omitempty"`
	ResolvedAt      *string        `json:"resolved_at,omitempty"`
	ResolvedBy      string         `json:"resolved_by,omitempty"`
	OccurrenceCount int64          `json:"occurrence_count"`
	Payload         map[string]any `json:"payload,omitempty"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`
}

type PlatformLogResponse struct {
	ID         string         `json:"id"`
	LogTime    string         `json:"log_time"`
	SourceType string         `json:"source_type"`
	SourceID   string         `json:"source_id,omitempty"`
	SourceName string         `json:"source_name,omitempty"`
	NodeID     string         `json:"node_id,omitempty"`
	ServiceID  string         `json:"service_id,omitempty"`
	Severity   string         `json:"severity"`
	Category   string         `json:"category"`
	Message    string         `json:"message"`
	Payload    map[string]any `json:"payload,omitempty"`
}

func AlertResponsesFromRecords(records []AlertRecord) []AlertResponse {
	items := make([]AlertResponse, 0, len(records))
	for _, record := range records {
		items = append(items, AlertResponseFromRecord(record))
	}
	return items
}

func AlertResponseFromRecord(record AlertRecord) AlertResponse {
	return AlertResponse{
		ID:              record.ID,
		Severity:        record.Severity,
		Category:        record.Category,
		SourceType:      record.SourceType,
		SourceID:        record.SourceID,
		SourceName:      record.SourceName,
		Title:           record.Title,
		Message:         record.Message,
		Status:          record.Status,
		DedupeKey:       record.DedupeKey,
		FirstSeenAt:     iso(record.FirstSeenAt),
		LastSeenAt:      iso(record.LastSeenAt),
		AckedAt:         isoMillisPtr(record.AckedAt),
		AckedBy:         record.AckedBy,
		ResolvedAt:      isoMillisPtr(record.ResolvedAt),
		ResolvedBy:      record.ResolvedBy,
		OccurrenceCount: record.OccurrenceCount,
		Payload:         record.Payload,
		CreatedAt:       iso(record.CreatedAt),
		UpdatedAt:       iso(record.UpdatedAt),
	}
}

func PlatformLogResponsesFromRecords(records []PlatformLogRecord) []PlatformLogResponse {
	items := make([]PlatformLogResponse, 0, len(records))
	for _, record := range records {
		items = append(items, PlatformLogResponseFromRecord(record))
	}
	return items
}

func PlatformLogResponseFromRecord(record PlatformLogRecord) PlatformLogResponse {
	return PlatformLogResponse{
		ID:         record.ID,
		LogTime:    iso(record.LogTime),
		SourceType: record.SourceType,
		SourceID:   record.SourceID,
		SourceName: record.SourceName,
		NodeID:     record.NodeID,
		ServiceID:  record.ServiceID,
		Severity:   record.Severity,
		Category:   record.Category,
		Message:    record.Message,
		Payload:    record.Payload,
	}
}

func iso(ms int64) string {
	return time.UnixMilli(ms).Format(time.RFC3339Nano)
}

func isoMillisPtr(value *int64) *string {
	if value == nil || *value <= 0 {
		return nil
	}
	text := iso(*value)
	return &text
}
