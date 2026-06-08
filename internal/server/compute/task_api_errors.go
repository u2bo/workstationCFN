package compute

import (
	"database/sql"
	"errors"
	"net/http"

	"workstation-cfn/internal/server/httpapi"
)

func TaskRequestAPIError(err error) error {
	if err == nil {
		return nil
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) {
		return err
	}
	code := validationErr.Code
	if code == "" {
		code = "VALIDATION_ERROR"
	}
	status := http.StatusBadRequest
	switch code {
	case "DEFAULT_QUEUE_MISSING":
		status = http.StatusInternalServerError
	case "QUEUE_NOT_FOUND", "NOT_FOUND":
		status = http.StatusNotFound
	case "QUEUE_POOL_CONFLICT", "POOL_NOT_ACTIVE":
		status = http.StatusConflict
	}
	return httpapi.HTTPError{Status: status, Code: code, Message: validationErr.Message}
}

func TaskSubmissionAPIError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute task not found"}
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) {
		return err
	}
	status := http.StatusBadRequest
	switch validationErr.Code {
	case "DEFAULT_QUEUE_MISSING":
		status = http.StatusInternalServerError
	case "QUEUE_NOT_FOUND", "NOT_FOUND":
		status = http.StatusNotFound
	case "QUEUE_POOL_CONFLICT", "POOL_NOT_ACTIVE", "NO_FEASIBLE_NODE", "TASK_NOT_QUEUED",
		PoolAdmissionDisabled, PoolAdmissionNotSchedulable, PoolAdmissionInMaintenance,
		PoolAdmissionTaskTypeNotAllowed, PoolAdmissionDefaultQueueUnavailable:
		status = http.StatusConflict
	}
	code := validationErr.Code
	if code == "" {
		code = "VALIDATION_ERROR"
	}
	return httpapi.HTTPError{Status: status, Code: code, Message: validationErr.Message}
}
