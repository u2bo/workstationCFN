package services

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type HealthCheckTarget struct {
	AccessURL  string
	TemplateID string
}

func ProbeServiceHealth(sqlDB *sql.DB, client *http.Client, target HealthCheckTarget) (bool, string) {
	if strings.TrimSpace(target.AccessURL) == "" {
		return false, "service access URL is empty; unable to run health check"
	}
	templateRow, err := GetServiceTemplate(sqlDB, strings.TrimSpace(target.TemplateID))
	if err != nil {
		return false, "service template not found; unable to run health check"
	}
	template := TemplateResponseFromRecord(templateRow)
	path := stringDefault(template.Healthcheck["path"], "/health")
	url := strings.TrimRight(target.AccessURL, "/") + path
	httpClient := client
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return false, err.Error()
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return false, err.Error()
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 500 {
		return true, "health check passed"
	}
	return false, fmt.Sprintf("health check returned HTTP %d", resp.StatusCode)
}
