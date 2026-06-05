package app

import "net/http"

func (a *App) Routes() http.Handler {
	if a == nil || a.runtime == nil {
		return http.NotFoundHandler()
	}
	return a.runtime.Routes()
}
