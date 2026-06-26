package compute

import (
	"database/sql"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"workstation-cfn/internal/server/httpapi"
)

func TestTaskRequestAPIErrorMapsValidationCodes(t *testing.T) {
	tests := []struct {
		name    string
		input   error
		want    httpapi.HTTPError
		wantRaw bool
	}{
		{
			name:  "default queue missing becomes internal error",
			input: RequestValidationError{Code: "DEFAULT_QUEUE_MISSING", Message: "default queue missing"},
			want:  httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "DEFAULT_QUEUE_MISSING", Message: "default queue missing"},
		},
		{
			name:  "queue missing becomes not found",
			input: RequestValidationError{Code: "QUEUE_NOT_FOUND", Message: "queue missing"},
			want:  httpapi.HTTPError{Status: http.StatusNotFound, Code: "QUEUE_NOT_FOUND", Message: "queue missing"},
		},
		{
			name:  "pool conflict becomes conflict",
			input: RequestValidationError{Code: "QUEUE_POOL_CONFLICT", Message: "pool conflict"},
			want:  httpapi.HTTPError{Status: http.StatusConflict, Code: "QUEUE_POOL_CONFLICT", Message: "pool conflict"},
		},
		{
			name:  "blank code falls back to validation error",
			input: RequestValidationError{Message: "invalid request"},
			want:  httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid request"},
		},
		{
			name:    "non validation error passes through",
			input:   errors.New("boom"),
			wantRaw: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := TaskRequestAPIError(tt.input)
			if tt.wantRaw {
				if !errors.Is(err, tt.input) {
					t.Fatalf("expected original error passthrough, got %v", err)
				}
				return
			}
			var apiErr httpapi.HTTPError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected httpapi.HTTPError, got %#v", err)
			}
			if !reflect.DeepEqual(apiErr, tt.want) {
				t.Fatalf("unexpected api error: got %+v want %+v", apiErr, tt.want)
			}
		})
	}
}

func TestTaskSubmissionAPIErrorMapsSubmissionAndLookupErrors(t *testing.T) {
	tests := []struct {
		name    string
		input   error
		want    httpapi.HTTPError
		wantRaw bool
	}{
		{
			name:  "missing task row becomes not found",
			input: sql.ErrNoRows,
			want:  httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "compute task not found"},
		},
		{
			name:  "no feasible node becomes conflict",
			input: RequestValidationError{Code: "NO_FEASIBLE_NODE", Message: "no feasible node"},
			want:  httpapi.HTTPError{Status: http.StatusConflict, Code: "NO_FEASIBLE_NODE", Message: "no feasible node"},
		},
		{
			name:  "task not queued becomes conflict",
			input: RequestValidationError{Code: "TASK_NOT_QUEUED", Message: "only queued task priority can be updated"},
			want:  httpapi.HTTPError{Status: http.StatusConflict, Code: "TASK_NOT_QUEUED", Message: "only queued task priority can be updated"},
		},
		{
			name:  "blank code falls back to validation error",
			input: RequestValidationError{Message: "invalid submission"},
			want:  httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "invalid submission"},
		},
		{
			name:    "non validation error passes through",
			input:   errors.New("boom"),
			wantRaw: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := TaskSubmissionAPIError(tt.input)
			if tt.wantRaw {
				if !errors.Is(err, tt.input) {
					t.Fatalf("expected original error passthrough, got %v", err)
				}
				return
			}
			var apiErr httpapi.HTTPError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected httpapi.HTTPError, got %#v", err)
			}
			if !reflect.DeepEqual(apiErr, tt.want) {
				t.Fatalf("unexpected api error: got %+v want %+v", apiErr, tt.want)
			}
		})
	}
}
