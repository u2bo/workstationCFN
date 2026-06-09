package main

import serveriam "workstation-cfn/internal/server/iam"

type authResponse = serveriam.AuthResponse

type authSessionBundle = serveriam.SessionBundle

func (a *app) authService() serveriam.AuthService {
	return serveriam.AuthService{
		DB:              a.sqlDB,
		TokenConfig:     serveriam.TokenConfig{JWTSecret: []byte(a.authRuntime.JWTSecret), JWTIssuer: a.authRuntime.JWTIssuer, AccessTokenTTL: a.authRuntime.AccessTokenTTL},
		RefreshTokenTTL: a.authRuntime.RefreshTokenTTL,
		NowMillis:       contextNow,
		RandomToken:     randomToken,
		RandomID:        randomID,
		Hash:            hash,
	}
}

func (a *app) authHandlers() serveriam.Handlers {
	return serveriam.Handlers{
		DB:            a.sqlDB,
		AuthService:   a.authService(),
		PasswordHash:  passwordHash,
		AuditRecorder: a.auditRecorder(),
		CookieConfig: serveriam.RefreshCookieConfig{
			Secure:          a.authRuntime.CookieSecure,
			SameSite:        a.authRuntime.CookieSameSite,
			RefreshTokenTTL: a.authRuntime.RefreshTokenTTL,
		},
	}
}

func (a *app) roleHandlers() serveriam.RoleHandlers {
	return serveriam.RoleHandlers{
		DB:            a.sqlDB,
		NowMillis:     contextNow,
		RandomID:      randomID,
		AuditRecorder: a.auditRecorder(),
	}
}

func (a *app) userHandlers() serveriam.UserHandlers {
	return serveriam.UserHandlers{
		DB:            a.sqlDB,
		AuthService:   a.authService(),
		NowMillis:     contextNow,
		RandomID:      randomID,
		PasswordHash:  passwordHash,
		AuditRecorder: a.auditRecorder(),
	}
}
