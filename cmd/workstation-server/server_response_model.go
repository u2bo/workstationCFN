package main

type apiError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details"`
}

type envelope struct {
	Data       any       `json:"data,omitempty"`
	Error      *apiError `json:"error,omitempty"`
	RequestID  string    `json:"request_id"`
	Pagination any       `json:"pagination,omitempty"`
}
