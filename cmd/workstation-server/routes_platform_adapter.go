package main

import (
	"net/http"

	serveriam "workstation-cfn/internal/server/iam"
)

type controlPlanePlatformBindings struct {
	DeployOptions          http.Handler
	DeployPlan             http.Handler
	InstallState           http.Handler
	InstallPreflight       http.Handler
	InstallValidateConfig  http.Handler
	InstallComplete        http.Handler
	ServerStatus           http.Handler
	ServerConfig           http.Handler
	ServerPreflight        http.Handler
	ServerPreflightReports http.Handler
	ServerComponents       http.Handler
	BackupsOverview        http.Handler
	Backups                http.Handler
	BackupDetail           http.Handler
	BackupDownload         http.Handler
	BackupPolicy           http.Handler
	RestoreUpload          http.Handler
	RestoreValidate        http.Handler
	RestoreDryRun          http.Handler
	RestoreExecute         http.Handler
	RestoreJobs            http.Handler
	RestoreJobDetail       http.Handler
}

func controlPlanePlatformRouteBindings(a *app) controlPlanePlatformBindings {
	bindings := controlPlanePlatformBindings{}
	platform := a.platformHandlers()
	install := a.installHandlers()
	backups := a.backupHandlers()

	bindings.DeployOptions = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleDeployOptions(w, r)
	})
	bindings.DeployPlan = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleDeployPlan(w, r, user.ID)
	})
	bindings.InstallState = http.HandlerFunc(install.HandleState)
	bindings.InstallPreflight = http.HandlerFunc(install.HandlePreflight)
	bindings.InstallValidateConfig = http.HandlerFunc(install.HandleValidateConfig)
	bindings.InstallComplete = http.HandlerFunc(install.HandleComplete)
	bindings.ServerStatus = a.withResolvedPermission(serveriam.PlatformServerPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleServerStatus(w, r)
	})
	bindings.ServerConfig = a.withResolvedPermission(serveriam.PlatformServerPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleServerConfig(w, r)
	})
	bindings.ServerPreflight = a.withResolvedPermission(serveriam.PlatformServerPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleServerPreflight(w, r)
	})
	bindings.ServerPreflightReports = a.withResolvedPermission(serveriam.PlatformServerPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleServerPreflightReports(w, r)
	})
	bindings.ServerComponents = a.withResolvedPermission(serveriam.PlatformServerPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleServerComponents(w, r)
	})
	bindings.BackupsOverview = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		backups.HandleOverview(w, r)
	})
	bindings.Backups = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		backups.HandleBackups(w, r)
	})
	bindings.BackupDetail = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		if r.Method == http.MethodDelete {
			backups.HandleBackupDelete(w, r)
			return
		}
		backups.HandleBackupDetail(w, r)
	})
	bindings.BackupDownload = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		backups.HandleBackupDownload(w, r)
	})
	bindings.BackupPolicy = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		backups.HandleBackupPolicy(w, r)
	})
	bindings.RestoreUpload = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		backups.HandleRestoreUpload(w, r)
	})
	bindings.RestoreValidate = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		backups.HandleRestoreValidate(w, r)
	})
	bindings.RestoreDryRun = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		backups.HandleRestoreDryRun(w, r)
	})
	bindings.RestoreExecute = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		backups.HandleRestoreExecute(w, r)
	})
	bindings.RestoreJobs = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		backups.HandleRestoreJobs(w, r)
	})
	bindings.RestoreJobDetail = a.withResolvedPermission(serveriam.BackupPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		backups.HandleRestoreJobDetail(w, r)
	})
	return bindings
}
