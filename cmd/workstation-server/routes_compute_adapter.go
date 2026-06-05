package main

import "net/http"

type controlPlaneComputeBindings struct {
	ComputeTaskTemplates         http.Handler
	ComputeSchedulerPolicy       http.Handler
	ComputeSchedulerReservations http.Handler
	ComputePools                 http.Handler
	ComputePoolRoute             http.Handler
	ComputeQueues                http.Handler
	ComputeQueueRoute            http.Handler
	ComputeQuotas                http.Handler
	ComputeQuotaRoute            http.Handler
	ComputeTasksOverview         http.Handler
	ComputeTasksValidate         http.Handler
	ComputeTasks                 http.Handler
	ComputeTaskRoute             http.Handler
}

func controlPlaneComputeRouteBindings(a *app) controlPlaneComputeBindings {
	auth := a.authHandlers()
	bindings := controlPlaneComputeBindings{}

	computePolicies := a.computeSchedulerPolicyHandlers()
	computeReservations := a.computeReservationHandlers()
	bindings.ComputeSchedulerPolicy = auth.WithAuth(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		computePolicies.HandlePolicy(w, r, hasPermission(user, permTasksSchedulerView), hasPermission(user, permTasksSchedulerUpdate), user.ID)
	})
	bindings.ComputeSchedulerReservations = a.withPermission(permTasksReservationsView, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		computeReservations.HandleReservations(w, r)
	})

	computeQueues := a.computeQueueHandlers()
	computePools := a.computePoolHandlers()
	computeQuotas := a.computeQuotaHandlers()
	bindings.ComputePools = auth.WithAuth(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		computePools.HandlePools(w, r, hasPermission(user, permComputePoolsView), hasPermission(user, permComputePoolsCreate), user.ID)
	})
	bindings.ComputePoolRoute = auth.WithAuth(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		computePools.HandlePoolRoute(w, r, hasPermission(user, permComputePoolsView), hasPermission(user, permComputePoolsUpdate), hasPermission(user, permComputePoolsDelete), hasPermission(user, permComputePoolsNodesUpdate))
	})
	bindings.ComputeQueues = auth.WithAuth(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		computeQueues.HandleQueues(w, r, hasPermission(user, permQueuesView), hasPermission(user, permQueuesCreate))
	})
	bindings.ComputeQueueRoute = auth.WithAuth(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		computeQueues.HandleQueueRoute(w, r, hasPermission(user, permQueuesView), hasPermission(user, permQueuesUpdate), hasPermission(user, permQueuesDelete), hasPermission(user, permQueuesPause))
	})
	bindings.ComputeQuotas = auth.WithAuth(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		computeQuotas.HandleQuotas(w, r, hasPermission(user, permComputeQuotasView), hasPermission(user, permComputeQuotasCreate), user.ID)
	})
	bindings.ComputeQuotaRoute = auth.WithAuth(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		computeQuotas.HandleQuotaRoute(w, r, hasPermission(user, permComputeQuotasView), hasPermission(user, permComputeQuotasUpdate), hasPermission(user, permComputeQuotasDelete))
	})

	computeTasks := a.computeTaskHandlers()
	bindings.ComputeTaskTemplates = a.withPermission(permTasksView, func(w http.ResponseWriter, r *http.Request, user apiUser) { computeTasks.HandleTemplates(w, r) })
	bindings.ComputeTasksOverview = a.withPermission(permTasksView, func(w http.ResponseWriter, r *http.Request, user apiUser) { computeTasks.HandleOverview(w, r) })
	bindings.ComputeTasksValidate = a.withPermission(permTasksCreate, func(w http.ResponseWriter, r *http.Request, user apiUser) { computeTasks.HandleValidate(w, r) })
	bindings.ComputeTasks = a.withComputeTasksAccess(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		computeTasks.HandleTasks(w, r, user.ID)
	})
	bindings.ComputeTaskRoute = a.withComputeTaskRouteAccess(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		computeTasks.HandleTaskRoute(w, r, hasPermission(user, permQueuesOperateTasks))
	})
	return bindings
}
