package services

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	servercompute "workstation-cfn/internal/server/compute"
	"workstation-cfn/internal/server/httpapi"
)

type DeployRequestNormalizer struct {
	EnsurePoolExists func(context.Context, string) error
}

func NewDBDeployRequestNormalizer(sqlDB *sql.DB) DeployRequestNormalizer {
	return DeployRequestNormalizer{
		EnsurePoolExists: func(_ context.Context, poolID string) error {
			_, err := servercompute.GetComputePool(sqlDB, poolID)
			return err
		},
	}
}

func (n DeployRequestNormalizer) Normalize(ctx context.Context, req DeployRequestInput) (DeployRequestInput, error) {
	normalized, validationErr := NormalizeDeployRequest(req)
	if validationErr != nil {
		return normalized, httpapi.HTTPError{
			Status:  http.StatusBadRequest,
			Code:    validationErr.Code,
			Message: validationErr.Message,
		}
	}
	if normalized.SchedulingMode != "pool" || n.EnsurePoolExists == nil {
		return normalized, nil
	}
	if err := n.EnsurePoolExists(ctx, normalized.PoolID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return normalized, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute pool not found"}
		}
		return normalized, err
	}
	return normalized, nil
}
