package services

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
)

func (h Handlers) HandleTemplates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.DB == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service template store is not configured"})
		return
	}
	rows, err := ListServiceTemplates(h.DB)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	items := make([]TemplateResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, TemplateResponseFromRecord(row))
	}
	httpapi.WriteJSON(w, http.StatusOK, items)
}

func (h Handlers) HandleTemplateDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.DB == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "service template store is not configured"})
		return
	}
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/service-templates/"), "/")
	if id == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "template not found"})
		return
	}
	row, err := GetServiceTemplate(h.DB, id)
	if errors.Is(err, sql.ErrNoRows) {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "template not found"})
		return
	}
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, TemplateResponseFromRecord(row))
}

func (h Handlers) HandleDeployTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.DB == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "deploy task store is not configured"})
		return
	}
	rows, err := ListDeployTasks(h.DB, 50)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	items := make([]DeployTaskResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, DeployTaskResponseFromRecord(row))
	}
	httpapi.WriteJSON(w, http.StatusOK, items)
}

func (h Handlers) HandleDeployTaskDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if h.DB == nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusInternalServerError, Code: "INTERNAL_ERROR", Message: "deploy task store is not configured"})
		return
	}
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/tasks/"), "/")
	if id == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "task not found"})
		return
	}
	row, err := GetDeployTask(h.DB, id)
	if errors.Is(err, sql.ErrNoRows) {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "task not found"})
		return
	}
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, DeployTaskResponseFromRecord(row))
}
