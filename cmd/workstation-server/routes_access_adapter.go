package main

import "net/http"

type controlPlaneAccessBindings struct {
	Users             http.Handler
	UserRoute         http.Handler
	Roles             http.Handler
	RoleRoute         http.Handler
	PermissionCatalog http.Handler
}

func controlPlaneAccessRouteBindings(a *app) controlPlaneAccessBindings {
	roles := a.roleHandlers()
	users := a.userHandlers()
	return controlPlaneAccessBindings{
		Users:             a.withUsersAccess(users.HandleUsers),
		UserRoute:         a.withUsersAccess(users.HandleUserRoute),
		Roles:             a.withRolesAccess(roles.HandleRoles),
		RoleRoute:         a.withRolesAccess(roles.HandleRoleRoute),
		PermissionCatalog: a.withPermission(permRolesView, roles.HandlePermissionCatalog),
	}
}
