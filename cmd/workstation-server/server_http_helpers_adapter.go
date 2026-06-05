package main

import (
	"errors"
	"net/http"

	"workstation-cfn/internal/server/httpapi"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	httpapi.WriteJSON(w, status, data)
}

func writeJSONStatus(w http.ResponseWriter, status int, data any) {
	httpapi.WriteJSONStatus(w, status, data)
}

func writeError(w http.ResponseWriter, err error) {
	var apiErr httpError
	if errors.As(err, &apiErr) {
		httpapi.WriteError(w, httpapi.HTTPError{Status: apiErr.status, Code: apiErr.code, Message: apiErr.message})
		return
	}
	httpapi.WriteError(w, err)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, out any) bool {
	return httpapi.DecodeJSON(w, r, out)
}
