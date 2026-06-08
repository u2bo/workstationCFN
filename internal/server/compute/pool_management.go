package compute

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type PoolManagement struct {
	DB               *sql.DB
	Now              func(context.Context) int64
	NewID            func(string) string
	Detail           func(context.Context, string) (map[string]any, error)
	DeleteReferences func(context.Context, string) (ComputePoolDeleteReferencesRecord, error)
}

func (m PoolManagement) CreatePool(ctx context.Context, req PoolRequest, actorID string) (map[string]any, error) {
	validated, err := m.validatePoolRequest(req, nil)
	if err != nil {
		return nil, err
	}
	id := m.nextID("cpool")
	if err := CreateComputePool(ctx, m.DB, SaveComputePoolRequest{
		ID:                   id,
		Name:                 validated.Name,
		Description:          validated.Description,
		PoolType:             validated.PoolType,
		Status:               validated.Status,
		MaxActiveTasks:       validated.MaxActiveTasks,
		LabelsJSON:           mustMarshalJSON(validated.Labels),
		Schedulable:          boolPtrValue(validated.Schedulable, true),
		MaintenanceEnabled:   validated.MaintenanceEnabled,
		MaintenanceStartsAt:  validated.MaintenanceStartsAt,
		MaintenanceEndsAt:    validated.MaintenanceEndsAt,
		AllowedTaskTypesJSON: mustMarshalJSON(validated.AllowedTaskTypes),
		DefaultQueueID:       validated.DefaultQueueID,
		AdmissionRulesJSON:   mustMarshalJSON(validated.AdmissionRules),
		ResourceMappingJSON:  mustMarshalJSON(validated.ResourceMapping),
		CreatedBy:            actorID,
		NowMillis:            m.now(ctx),
	}); err != nil {
		return nil, err
	}
	return m.detail(ctx, id)
}

func (m PoolManagement) UpdatePool(ctx context.Context, id string, req PoolRequest) (map[string]any, error) {
	current, err := GetComputePool(m.DB, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, RequestValidationError{Code: "NOT_FOUND", Message: "compute pool not found"}
		}
		return nil, err
	}
	validated, err := m.validatePoolRequest(req, &current)
	if err != nil {
		return nil, err
	}
	if id == DefaultPoolID && validated.Status != "active" {
		return nil, RequestValidationError{Code: PoolGuardDefaultPoolProtected, Message: "default compute pool must stay active"}
	}
	if err := UpdateComputePool(ctx, m.DB, SaveComputePoolRequest{
		ID:                   id,
		Name:                 validated.Name,
		Description:          validated.Description,
		PoolType:             validated.PoolType,
		Status:               validated.Status,
		MaxActiveTasks:       validated.MaxActiveTasks,
		LabelsJSON:           mustMarshalJSON(validated.Labels),
		Schedulable:          boolPtrValue(validated.Schedulable, true),
		MaintenanceEnabled:   validated.MaintenanceEnabled,
		MaintenanceStartsAt:  validated.MaintenanceStartsAt,
		MaintenanceEndsAt:    validated.MaintenanceEndsAt,
		AllowedTaskTypesJSON: mustMarshalJSON(validated.AllowedTaskTypes),
		DefaultQueueID:       validated.DefaultQueueID,
		AdmissionRulesJSON:   mustMarshalJSON(validated.AdmissionRules),
		ResourceMappingJSON:  mustMarshalJSON(validated.ResourceMapping),
		NowMillis:            m.now(ctx),
	}); err != nil {
		return nil, err
	}
	return m.detail(ctx, id)
}

func (m PoolManagement) DeletePool(ctx context.Context, id string) error {
	if decision := EvaluatePoolDeletionGuard(id, 0, ComputePoolDeleteReferencesRecord{}); !decision.Allowed {
		return poolGuardValidationError(decision.Code)
	}
	if _, err := GetComputePool(m.DB, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RequestValidationError{Code: "NOT_FOUND", Message: "compute pool not found"}
		}
		return err
	}
	count, err := CountComputePoolNodes(m.DB, id)
	if err != nil {
		return err
	}
	refs := ComputePoolDeleteReferencesRecord{}
	if m.DeleteReferences != nil {
		refs, err = m.DeleteReferences(ctx, id)
		if err != nil {
			return err
		}
	}
	if decision := EvaluatePoolDeletionGuard(id, count, refs); !decision.Allowed {
		return poolGuardValidationError(decision.Code)
	}
	return DeleteComputePool(ctx, m.DB, id)
}

func (m PoolManagement) validatePoolRequest(req PoolRequest, current *ComputePoolRecord) (PoolRequest, error) {
	validated, err := ValidatePoolRequest(req, currentPoolRequest(current))
	if err != nil {
		return validated, RequestValidationError{Code: "VALIDATION_FAILED", Message: err.Error()}
	}
	return validated, nil
}

func currentPoolRequest(current *ComputePoolRecord) *PoolRequest {
	if current == nil {
		return nil
	}
	req := &PoolRequest{
		Name:                current.Name,
		Description:         current.Description,
		PoolType:            current.PoolType,
		Status:              current.Status,
		MaxActiveTasks:      current.MaxActiveTasks,
		Labels:              map[string]any{},
		Schedulable:         boolPtr(current.Schedulable),
		MaintenanceEnabled:  current.MaintenanceEnabled,
		MaintenanceStartsAt: current.MaintenanceStartsAt,
		MaintenanceEndsAt:   current.MaintenanceEndsAt,
		DefaultQueueID:      current.DefaultQueueID,
		AdmissionRules:      map[string]any{},
		ResourceMapping:     map[string]any{},
	}
	if labels, ok := JSONAny(current.LabelsJSON, map[string]any{}).(map[string]any); ok {
		req.Labels = labels
	}
	if allowed, ok := JSONAny(current.AllowedTaskTypesJSON, []any{}).([]any); ok {
		req.AllowedTaskTypes = stringsFromAnySlice(allowed)
	}
	if admissionRules, ok := JSONAny(current.AdmissionRulesJSON, map[string]any{}).(map[string]any); ok {
		req.AdmissionRules = admissionRules
	}
	if resourceMapping, ok := JSONAny(current.ResourceMappingJSON, map[string]any{}).(map[string]any); ok {
		req.ResourceMapping = resourceMapping
	}
	return req
}

func poolGuardValidationError(code string) error {
	switch code {
	case PoolGuardDefaultPoolProtected:
		return RequestValidationError{Code: code, Message: "default compute pool cannot be deleted"}
	case PoolGuardPoolNotEmpty:
		return RequestValidationError{Code: code, Message: "compute pool still contains nodes"}
	case PoolGuardPoolInUseByQueue:
		return RequestValidationError{Code: code, Message: "compute pool is still referenced by compute queues"}
	case PoolGuardPoolInUseByService:
		return RequestValidationError{Code: code, Message: "compute pool is still referenced by services"}
	case PoolGuardPoolInUseByTask:
		return RequestValidationError{Code: code, Message: "compute pool is still referenced by tasks"}
	default:
		return RequestValidationError{Code: code, Message: "compute pool operation is not allowed"}
	}
}

func (m PoolManagement) now(ctx context.Context) int64 {
	if m.Now != nil {
		return m.Now(ctx)
	}
	return time.Now().UnixMilli()
}

func (m PoolManagement) nextID(prefix string) string {
	if m.NewID != nil {
		return m.NewID(prefix)
	}
	return prefix
}

func (m PoolManagement) detail(ctx context.Context, id string) (map[string]any, error) {
	if m.Detail == nil {
		return map[string]any{"id": id}, nil
	}
	return m.Detail(ctx, id)
}

func boolPtrValue(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}

func stringsFromAnySlice(values []any) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		text, ok := value.(string)
		if !ok {
			continue
		}
		out = append(out, text)
	}
	return normalizeStringSlice(out)
}
