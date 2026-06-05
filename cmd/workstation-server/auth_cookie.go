package main

import (
	"net/http"

	serveriam "workstation-cfn/internal/server/iam"
)

const refreshCookieName = serveriam.RefreshCookieName

func (a *app) setRefreshCookie(w http.ResponseWriter, token string) {
	serveriam.SetRefreshCookie(w, serveriam.RefreshCookieConfig{
		Secure:          a.authRuntime.CookieSecure,
		SameSite:        a.authRuntime.CookieSameSite,
		RefreshTokenTTL: a.authRuntime.RefreshTokenTTL,
	}, token)
}

func (a *app) clearRefreshCookie(w http.ResponseWriter) {
	serveriam.ClearRefreshCookie(w, serveriam.RefreshCookieConfig{
		Secure:          a.authRuntime.CookieSecure,
		SameSite:        a.authRuntime.CookieSameSite,
		RefreshTokenTTL: a.authRuntime.RefreshTokenTTL,
	})
}

func readRefreshCookie(r *http.Request) (string, error) {
	return serveriam.ReadRefreshCookie(r)
}
