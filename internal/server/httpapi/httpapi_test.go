package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestWriteJSONSetsContentTypeStatusAndEnvelope(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSON(rec, http.StatusCreated, map[string]string{"ok": "yes"})

	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("missing json content type: %s", rec.Header().Get("Content-Type"))
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["request_id"] != "req_go" {
		t.Fatalf("unexpected request id: %+v", body)
	}
	data := body["data"].(map[string]any)
	if data["ok"] != "yes" {
		t.Fatalf("unexpected envelope data: %+v", body)
	}
}

func TestWriteErrorUsesHTTPErrorDetails(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, HTTPError{Status: http.StatusConflict, Code: "CONFLICT", Message: "already exists"})

	if rec.Code != http.StatusConflict {
		t.Fatalf("status=%d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	if errBody["code"] != "CONFLICT" || errBody["message"] != "already exists" {
		t.Fatalf("unexpected error envelope: %+v", body)
	}
}

func TestDecodeJSONReturnsFalseAndWritesValidationError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{bad"))
	rec := httptest.NewRecorder()
	var target map[string]any

	if DecodeJSON(rec, req, &target) {
		t.Fatalf("expected invalid JSON decode to fail")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestParsePageQueryUsesFallbackForInvalidValues(t *testing.T) {
	if got := ParsePageQuery("20", 10); got != 20 {
		t.Fatalf("expected parsed value, got %d", got)
	}
	if got := ParsePageQuery("-1", 10); got != 10 {
		t.Fatalf("expected fallback for negative value, got %d", got)
	}
	if got := ParsePageQuery("bad", 10); got != 10 {
		t.Fatalf("expected fallback for invalid value, got %d", got)
	}
	if got := ParsePageQuery("200", 10); got != 100 {
		t.Fatalf("expected cap at 100, got %d", got)
	}
}

func TestPageParamsUsesRequestQueryDefaultsAndCaps(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?page=3&page_size=200", nil)
	page, pageSize := PageParams(req, 25)
	if page != 3 || pageSize != 100 {
		t.Fatalf("expected capped page params, got page=%d pageSize=%d", page, pageSize)
	}

	req = &http.Request{URL: &url.URL{RawQuery: "page=-1&page_size=bad"}}
	page, pageSize = PageParams(req, 25)
	if page != 1 || pageSize != 25 {
		t.Fatalf("expected fallbacks, got page=%d pageSize=%d", page, pageSize)
	}
}
