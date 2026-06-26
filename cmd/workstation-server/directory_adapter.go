package main

import (
	"net/http"

	serverdirectory "workstation-cfn/internal/server/directory"
	serveriam "workstation-cfn/internal/server/iam"
)

type controlPlaneDirectoryBindings struct {
	Settings         http.Handler
	TestConnection   http.Handler
	TestLogin        http.Handler
	RoleMappings     http.Handler
	RoleMappingRoute http.Handler
}

func (a *app) directoryStore() *serverdirectory.Store {
	return serverdirectory.NewStore(
		a.sqlDB,
		serverdirectory.NewAESGCMSecretCodec(a.authRuntime.DirectorySecret),
		contextNow,
	)
}

func (a *app) directoryHandlers() serverdirectory.Handlers {
	store := a.directoryStore()
	return serverdirectory.Handlers{
		Store: store,
		DirectoryAuth: serverdirectory.AuthService{
			Store:     store,
			DB:        a.sqlDB,
			Client:    serverdirectory.NewLDAPClient(),
			NowMillis: contextNow,
			RandomID:  randomID,
		},
		SessionAuth: a.authService(),
		CookieConfig: serveriam.RefreshCookieConfig{
			Secure:          a.authRuntime.CookieSecure,
			SameSite:        a.authRuntime.CookieSameSite,
			RefreshTokenTTL: a.authRuntime.RefreshTokenTTL,
		},
		RandomID:       randomID,
		AuditRecorder:  a.auditRecorder(),
		LoginProviders: a.identityLoginProviderLister(),
	}
}

func controlPlaneDirectoryRouteBindings(a *app) controlPlaneDirectoryBindings {
	handlers := a.directoryHandlers()
	return controlPlaneDirectoryBindings{
		Settings:         a.withDirectoryAccess(handlers.HandleSettings),
		TestConnection:   a.withDirectoryAccess(handlers.HandleTestConnection),
		TestLogin:        a.withDirectoryAccess(handlers.HandleTestLogin),
		RoleMappings:     a.withDirectoryAccess(handlers.HandleRoleMappings),
		RoleMappingRoute: a.withDirectoryAccess(handlers.HandleRoleMappingRoute),
	}
}

func (a *app) withDirectoryAccess(next func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return a.withResolvedPermission(serveriam.DirectoryPermission, func(w http.ResponseWriter, r *http.Request, _ apiUser) {
		next(w, r)
	})
}
