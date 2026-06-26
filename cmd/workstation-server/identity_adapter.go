package main

import (
	"context"
	"net/http"

	serverdirectory "workstation-cfn/internal/server/directory"
	serveriam "workstation-cfn/internal/server/iam"
	serveridentity "workstation-cfn/internal/server/identity"
)

type controlPlaneIdentityBindings struct {
	Providers     http.Handler
	ProviderRoute http.Handler
}

func (a *app) identityStore() *serveridentity.Store {
	return serveridentity.NewStore(
		a.sqlDB,
		serveridentity.NewAESGCMSecretCodec(a.authRuntime.IdentitySecret),
		contextNow,
	)
}

func (a *app) identityLoginProviderLister() serverdirectory.LoginProviderLister {
	return identityLoginProviderLister{store: a.identityStore()}
}

func (a *app) identityHandlers() serveridentity.Handlers {
	store := a.identityStore()
	return serveridentity.Handlers{
		Store: store,
		OIDC: serveridentity.OIDCService{
			Store:         store,
			PublicBaseURL: a.authRuntime.PublicBaseURL,
			StateTTL:      a.authRuntime.OIDCStateTTL,
			HTTPTimeout:   a.authRuntime.IdPHTTPTimeout,
			NowMillis:     contextNow,
			RandomString:  randomIdentityString,
			RandomID:      randomID,
		},
		SAML: serveridentity.SAMLService{
			Store:         store,
			PublicBaseURL: a.authRuntime.PublicBaseURL,
			StateTTL:      a.authRuntime.OIDCStateTTL,
			NowMillis:     contextNow,
			RandomString:  randomIdentityString,
			RandomID:      randomID,
		},
		LoginFlow: serveridentity.LoginFlowService{
			Store:        store,
			NowMillis:    contextNow,
			RandomString: randomIdentityString,
		},
		SessionAuth: a.authService(),
		CookieConfig: serveriam.RefreshCookieConfig{
			Secure:          a.authRuntime.CookieSecure,
			SameSite:        a.authRuntime.CookieSameSite,
			RefreshTokenTTL: a.authRuntime.RefreshTokenTTL,
		},
		RandomID:      randomID,
		AuditRecorder: a.auditRecorder(),
	}
}

func controlPlaneIdentityRouteBindings(a *app) controlPlaneIdentityBindings {
	handlers := a.identityHandlers()
	return controlPlaneIdentityBindings{
		Providers:     a.withIdentityProviderAccess(handlers.HandleProviders),
		ProviderRoute: a.withIdentityProviderAccess(handlers.HandleProviderRoute),
	}
}

func (a *app) withIdentityProviderAccess(next func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return a.withResolvedPermission(serveriam.IdentityProviderPermission, func(w http.ResponseWriter, r *http.Request, _ apiUser) {
		next(w, r)
	})
}

func randomIdentityString(int) (string, error) {
	return randomToken("idp")
}

type identityLoginProviderLister struct {
	store *serveridentity.Store
}

func (l identityLoginProviderLister) ListLoginProviders(ctx context.Context) ([]serverdirectory.LoginProviderOption, error) {
	if l.store == nil {
		return []serverdirectory.LoginProviderOption{}, nil
	}
	providers, err := l.store.ListEnabledLoginProviders(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]serverdirectory.LoginProviderOption, 0, len(providers))
	for _, provider := range providers {
		items = append(items, serverdirectory.LoginProviderOption{
			ID:        provider.ID,
			Type:      string(provider.Type),
			Label:     provider.LoginLabel,
			LoginMode: "redirect",
			Default:   provider.DefaultLogin,
		})
	}
	return items, nil
}
