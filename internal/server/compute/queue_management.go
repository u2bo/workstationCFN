package compute

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type QueueManagement struct {
	DB     *sql.DB
	Now    func(context.Context) int64
	NewID  func(string) string
	Detail func(context.Context, string) (map[string]any, error)
}

func (m QueueManagement) CreateQueue(ctx context.Context, req QueueRequest) (map[string]any, error) {
	validated, err := m.validateQueueRequest(req, nil)
	if err != nil {
		return nil, err
	}
	id := m.nextID("cqueue")
	if err := CreateComputeQueue(ctx, m.DB, SaveComputeQueueRequest{
		ID:             id,
		Name:           validated.Name,
		Description:    validated.Description,
		Status:         validated.Status,
		Priority:       validated.Priority,
		MaxActiveTasks: validated.MaxActiveTasks,
		ComputePoolID:  validated.ComputePoolID,
		IsDefault:      false,
		NowMillis:      m.now(ctx),
	}); err != nil {
		return nil, err
	}
	return m.detail(ctx, id)
}

func (m QueueManagement) UpdateQueue(ctx context.Context, id string, req QueueRequest) (map[string]any, error) {
	current, err := GetComputeQueue(m.DB, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, RequestValidationError{Code: "NOT_FOUND", Message: "compute queue not found"}
		}
		return nil, err
	}
	validated, err := m.validateQueueRequest(req, &current)
	if err != nil {
		return nil, err
	}
	if current.IsDefault && validated.Name != current.Name {
		return nil, RequestValidationError{Code: "DEFAULT_QUEUE_PROTECTED", Message: "default compute queue name cannot be changed"}
	}
	if err := UpdateComputeQueue(ctx, m.DB, SaveComputeQueueRequest{
		ID:             id,
		Name:           validated.Name,
		Description:    validated.Description,
		Status:         validated.Status,
		Priority:       validated.Priority,
		MaxActiveTasks: validated.MaxActiveTasks,
		ComputePoolID:  validated.ComputePoolID,
		NowMillis:      m.now(ctx),
	}); err != nil {
		return nil, err
	}
	return m.detail(ctx, id)
}

func (m QueueManagement) SetQueueStatus(ctx context.Context, id, status string) (map[string]any, error) {
	current, err := GetComputeQueue(m.DB, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, RequestValidationError{Code: "NOT_FOUND", Message: "compute queue not found"}
		}
		return nil, err
	}
	return m.UpdateQueue(ctx, id, QueueRequest{
		Name:           current.Name,
		Description:    current.Description,
		Status:         status,
		Priority:       current.Priority,
		MaxActiveTasks: current.MaxActiveTasks,
		ComputePoolID:  current.ComputePoolID,
	})
}

func (m QueueManagement) DeleteQueue(ctx context.Context, id string) error {
	current, err := GetComputeQueue(m.DB, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RequestValidationError{Code: "NOT_FOUND", Message: "compute queue not found"}
		}
		return err
	}
	if current.IsDefault {
		return RequestValidationError{Code: "DEFAULT_QUEUE_PROTECTED", Message: "default compute queue cannot be deleted"}
	}
	count, err := CountComputeTasksByQueue(m.DB, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return RequestValidationError{Code: "QUEUE_EMPTY_REQUIRED", Message: "compute queue still contains tasks"}
	}
	return DeleteComputeQueue(ctx, m.DB, id)
}

func (m QueueManagement) validateQueueRequest(req QueueRequest, current *QueueRecord) (QueueRequest, error) {
	validated, err := ValidateQueueRequest(req, currentQueueRequest(current))
	if err != nil {
		return validated, RequestValidationError{Code: "VALIDATION_FAILED", Message: err.Error()}
	}
	if validated.ComputePoolID != "" {
		exists, err := ComputePoolExists(m.DB, validated.ComputePoolID)
		if err != nil {
			return validated, err
		}
		if !exists {
			return validated, RequestValidationError{Code: "NOT_FOUND", Message: "compute pool not found"}
		}
	}
	return validated, nil
}

func currentQueueRequest(current *QueueRecord) *QueueRequest {
	if current == nil {
		return nil
	}
	return &QueueRequest{
		Name:           current.Name,
		Description:    current.Description,
		Status:         current.Status,
		Priority:       current.Priority,
		MaxActiveTasks: current.MaxActiveTasks,
		ComputePoolID:  current.ComputePoolID,
	}
}

func (m QueueManagement) now(ctx context.Context) int64 {
	if m.Now != nil {
		return m.Now(ctx)
	}
	return time.Now().UnixMilli()
}

func (m QueueManagement) nextID(prefix string) string {
	if m.NewID != nil {
		return m.NewID(prefix)
	}
	return prefix
}

func (m QueueManagement) detail(ctx context.Context, id string) (map[string]any, error) {
	if m.Detail == nil {
		return map[string]any{"id": id}, nil
	}
	return m.Detail(ctx, id)
}
