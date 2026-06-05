package compute

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type QuotaManagement struct {
	DB            *sql.DB
	Now           func(context.Context) int64
	NewID         func(string) string
	Detail        func(context.Context, string) (map[string]any, error)
	SubjectExists func(context.Context, string) (bool, error)
}

func (m QuotaManagement) CreateQuota(ctx context.Context, req QuotaRequest, actorID string) (map[string]any, error) {
	validated, err := m.validateQuotaRequest(ctx, req, nil)
	if err != nil {
		return nil, err
	}
	if err := m.ensureNoActiveConflict(validated, ""); err != nil {
		return nil, err
	}
	id := m.nextID("cquota")
	if err := CreateComputeQuotaPolicy(ctx, m.DB, SaveComputeQuotaPolicyRequest{
		ID:             id,
		Name:           validated.Name,
		Description:    validated.Description,
		SubjectType:    validated.SubjectType,
		SubjectID:      validated.SubjectID,
		ScopeType:      validated.ScopeType,
		QueueID:        validated.QueueID,
		PoolID:         validated.PoolID,
		MaxActiveTasks: validated.MaxActiveTasks,
		MaxQueuedTasks: validated.MaxQueuedTasks,
		MaxGPUCount:    validated.MaxGPUCount,
		MaxNPUCount:    validated.MaxNPUCount,
		MaxCPUMilli:    validated.MaxCPUMilli,
		MaxMemoryBytes: validated.MaxMemoryBytes,
		Status:         validated.Status,
		CreatedBy:      actorID,
		NowMillis:      m.now(ctx),
	}); err != nil {
		return nil, err
	}
	return m.detail(ctx, id)
}

func (m QuotaManagement) UpdateQuota(ctx context.Context, id string, req QuotaRequest) (map[string]any, error) {
	current, err := GetComputeQuotaPolicy(m.DB, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, RequestValidationError{Code: "NOT_FOUND", Message: "compute quota policy not found"}
		}
		return nil, err
	}
	validated, err := m.validateQuotaRequest(ctx, req, &current)
	if err != nil {
		return nil, err
	}
	if err := m.ensureNoActiveConflict(validated, id); err != nil {
		return nil, err
	}
	if err := UpdateComputeQuotaPolicy(ctx, m.DB, SaveComputeQuotaPolicyRequest{
		ID:             id,
		Name:           validated.Name,
		Description:    validated.Description,
		SubjectType:    validated.SubjectType,
		SubjectID:      validated.SubjectID,
		ScopeType:      validated.ScopeType,
		QueueID:        validated.QueueID,
		PoolID:         validated.PoolID,
		MaxActiveTasks: validated.MaxActiveTasks,
		MaxQueuedTasks: validated.MaxQueuedTasks,
		MaxGPUCount:    validated.MaxGPUCount,
		MaxNPUCount:    validated.MaxNPUCount,
		MaxCPUMilli:    validated.MaxCPUMilli,
		MaxMemoryBytes: validated.MaxMemoryBytes,
		Status:         validated.Status,
		NowMillis:      m.now(ctx),
	}); err != nil {
		return nil, err
	}
	return m.detail(ctx, id)
}

func (m QuotaManagement) DeleteQuota(ctx context.Context, id string) error {
	if _, err := GetComputeQuotaPolicy(m.DB, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RequestValidationError{Code: "NOT_FOUND", Message: "compute quota policy not found"}
		}
		return err
	}
	return SoftDeleteComputeQuotaPolicy(ctx, m.DB, id, m.now(ctx))
}

func (m QuotaManagement) validateQuotaRequest(ctx context.Context, req QuotaRequest, current *QuotaPolicyRecord) (QuotaRequest, error) {
	if current != nil {
		req = MergeQuotaRequest(QuotaRequestFromPolicyRecord(*current), req)
	}
	validated := NormalizeQuotaRequest(req)
	if err := ValidateQuotaRequestBasics(validated); err != nil {
		return validated, err
	}
	if m.SubjectExists != nil {
		exists, err := m.SubjectExists(ctx, validated.SubjectID)
		if err != nil {
			return validated, err
		}
		if !exists {
			return validated, RequestValidationError{Code: "NOT_FOUND", Message: "quota subject user not found"}
		}
	}
	validated, err := ValidateQuotaRequestScope(validated)
	if err != nil {
		return validated, err
	}
	switch validated.ScopeType {
	case "queue":
		if _, err := GetComputeQueue(m.DB, validated.QueueID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return validated, RequestValidationError{Code: "NOT_FOUND", Message: "compute queue not found"}
			}
			return validated, err
		}
	case "pool":
		if _, err := GetComputePool(m.DB, validated.PoolID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return validated, RequestValidationError{Code: "NOT_FOUND", Message: "compute pool not found"}
			}
			return validated, err
		}
	}
	if err := ValidateQuotaRequestLimits(validated); err != nil {
		return validated, err
	}
	return validated, nil
}

func (m QuotaManagement) ensureNoActiveConflict(req QuotaRequest, currentID string) error {
	if req.Status != "active" {
		return nil
	}
	conflict, err := ActiveComputeQuotaConflictExists(m.DB, QuotaConflictCheckRequest{
		CurrentID:   currentID,
		SubjectType: req.SubjectType,
		SubjectID:   req.SubjectID,
		ScopeType:   req.ScopeType,
		QueueID:     req.QueueID,
		PoolID:      req.PoolID,
	})
	if err != nil {
		return err
	}
	if conflict {
		return RequestValidationError{Code: "QUOTA_POLICY_CONFLICT", Message: "active quota policy already exists for subject and scope"}
	}
	return nil
}

func QuotaRequestFromPolicyRecord(record QuotaPolicyRecord) QuotaRequest {
	return QuotaRequest{
		Name:           record.Name,
		Description:    record.Description,
		SubjectType:    record.SubjectType,
		SubjectID:      record.SubjectID,
		ScopeType:      record.ScopeType,
		QueueID:        record.QueueID,
		PoolID:         record.PoolID,
		MaxActiveTasks: record.MaxActiveTasks,
		MaxQueuedTasks: record.MaxQueuedTasks,
		MaxGPUCount:    record.MaxGPUCount,
		MaxNPUCount:    record.MaxNPUCount,
		MaxCPUMilli:    record.MaxCPUMilli,
		MaxMemoryBytes: record.MaxMemoryBytes,
		Status:         record.Status,
	}
}

func (m QuotaManagement) now(ctx context.Context) int64 {
	if m.Now != nil {
		return m.Now(ctx)
	}
	return time.Now().UnixMilli()
}

func (m QuotaManagement) nextID(prefix string) string {
	if m.NewID != nil {
		return m.NewID(prefix)
	}
	return prefix
}

func (m QuotaManagement) detail(ctx context.Context, id string) (map[string]any, error) {
	if m.Detail == nil {
		return map[string]any{"id": id}, nil
	}
	return m.Detail(ctx, id)
}
