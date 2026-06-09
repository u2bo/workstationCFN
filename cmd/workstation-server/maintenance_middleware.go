package main

import (
	"fmt"
	"net/http"
)

type maintenanceState interface {
	Active() bool
	Reason() string
}

func MaintenanceWriteBlocker(lock maintenanceState, next http.Handler) http.Handler {
	if next == nil {
		next = http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if lock != nil && lock.Active() && maintenanceWriteMethod(r.Method) {
			reason := lock.Reason()
			if reason == "" {
				reason = "maintenance"
			}
			writeError(w, httpError{
				status:  http.StatusServiceUnavailable,
				code:    "MAINTENANCE_LOCK_ACTIVE",
				message: fmt.Sprintf("maintenance lock active: %s", reason),
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func maintenanceWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}
