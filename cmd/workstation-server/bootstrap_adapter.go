package main

import (
	"database/sql"

	serveriam "workstation-cfn/internal/server/iam"
	serverservices "workstation-cfn/internal/server/services"
)

func seedBuiltinRoles(sqlDB *sql.DB) error {
	return serveriam.SeedBuiltinRoles(sqlDB, serveriam.BuiltinRoles())
}

func seedServiceTemplates(sqlDB *sql.DB) error {
	return serverservices.SeedServiceTemplates(sqlDB)
}
