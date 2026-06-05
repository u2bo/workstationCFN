package main

import "net/http"

type controlPlaneServiceBindings struct {
	ServiceTemplates       http.Handler
	ServiceTemplateDetail  http.Handler
	ServicesDeployValidate http.Handler
	Services               http.Handler
	ServiceRoute           http.Handler
	Tasks                  http.Handler
	TaskRoute              http.Handler
}

func controlPlaneServiceRouteBindings(a *app) controlPlaneServiceBindings {
	services := a.serviceHandlers()
	return controlPlaneServiceBindings{
		ServiceTemplates: a.withPermission(permServicesView, func(w http.ResponseWriter, r *http.Request, user apiUser) {
			services.HandleTemplates(w, r)
		}),
		ServiceTemplateDetail: a.withPermission(permServicesView, func(w http.ResponseWriter, r *http.Request, user apiUser) {
			services.HandleTemplateDetail(w, r)
		}),
		ServicesDeployValidate: a.withPermission(permServicesDeploy, func(w http.ResponseWriter, r *http.Request, user apiUser) {
			services.HandleDeployValidate(w, r)
		}),
		Services: a.withServicesAccess(func(w http.ResponseWriter, r *http.Request, user apiUser) {
			services.HandleServices(w, r, user.ID)
		}),
		ServiceRoute: a.withServiceRouteAccess(func(w http.ResponseWriter, r *http.Request, user apiUser) {
			services.HandleServiceRoute(w, r, user.ID)
		}),
		Tasks:     a.withPermission(permTasksView, func(w http.ResponseWriter, r *http.Request, user apiUser) { services.HandleDeployTasks(w, r) }),
		TaskRoute: a.withPermission(permTasksView, func(w http.ResponseWriter, r *http.Request, user apiUser) { services.HandleDeployTaskDetail(w, r) }),
	}
}
