package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func DecodeJSON(w http.ResponseWriter, r *http.Request, out any) bool {
	if err := json.NewDecoder(r.Body).Decode(out); err != nil {
		WriteError(w, HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "invalid json payload"})
		return false
	}
	return true
}

func ParsePageQuery(raw string, fallback int64) int64 {
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || value <= 0 {
		return fallback
	}
	if value > 100 {
		return 100
	}
	return value
}

func PageParams(r *http.Request, defaultPageSize int64) (int64, int64) {
	if defaultPageSize <= 0 {
		defaultPageSize = 20
	}
	page := ParsePageQuery(r.URL.Query().Get("page"), 1)
	pageSize := ParsePageQuery(r.URL.Query().Get("page_size"), defaultPageSize)
	return page, pageSize
}
