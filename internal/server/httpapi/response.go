package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
)

type APIError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details"`
}

type Envelope struct {
	Data       any       `json:"data,omitempty"`
	Error      *APIError `json:"error,omitempty"`
	RequestID  string    `json:"request_id"`
	Pagination any       `json:"pagination,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	WriteJSONStatus(w, status, data)
}

func WriteJSONStatus(w http.ResponseWriter, status int, data any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{Data: data, RequestID: "req_go"})
}

func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "INTERNAL_ERROR"
	message := err.Error()
	details := map[string]any{}
	var apiErr HTTPError
	if errors.As(err, &apiErr) {
		status = apiErr.Status
		code = apiErr.Code
		message = apiErr.Message
		if apiErr.Details != nil {
			details = apiErr.Details
		}
	}
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{Error: &APIError{Code: code, Message: message, Details: details}, RequestID: "req_go"})
}
