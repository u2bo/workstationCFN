package main

import servershared "workstation-cfn/internal/server/shared"

func (a *app) Close() error {
	return a.sqlDB.Close()
}

var (
	mustJSON      = servershared.MustJSON
	randomToken   = servershared.RandomToken
	randomID      = servershared.RandomID
	hash          = servershared.Hash
	passwordHash  = servershared.PasswordHash
	contextNow    = servershared.ContextNow
	sqlNullString = servershared.SQLNullString
	sqlNullInt    = servershared.SQLNullInt
	wrapErr       = servershared.WrapErr
	getenv        = servershared.Getenv
)
