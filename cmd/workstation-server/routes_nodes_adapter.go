package main

import (
	"net/http"
	"strings"
)

type controlPlaneNodeBindings struct {
	NodesJoinToken               http.Handler
	NodesJoinRecords             http.Handler
	NodesDiscoveryScan           http.Handler
	NodesDiscoveryJobs           http.Handler
	NodesDiscoveryJobRoute       http.Handler
	NodesDiscoveryCandidates     http.Handler
	NodesDiscoveryCandidateRoute http.Handler
	PlatformDeployOptions        http.Handler
	PlatformDeployPlan           http.Handler
	Nodes                        http.Handler
	NodeRoute                    http.Handler
	AgentRegister                http.Handler
	AgentK3sJoinConfig           http.Handler
	AgentInstallReports          http.Handler
	AgentHeartbeat               http.Handler
	AgentMetrics                 http.Handler
	AgentAccelerators            http.Handler
	AgentDiagnostics             http.Handler
}

func controlPlaneNodeRouteBindings(a *app) controlPlaneNodeBindings {
	bindings := controlPlaneNodeBindings{}
	nodes := a.nodeHandlers()
	platform := a.platformHandlers()

	bindings.NodesJoinToken = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) { nodes.HandleJoinToken(w, r, user.ID) })
	bindings.NodesJoinRecords = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) { nodes.HandleJoinRecords(w, r) })
	bindings.NodesDiscoveryScan = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		nodes.HandleDiscoveryScan(w, r, user.ID)
	})
	bindings.NodesDiscoveryJobs = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) { nodes.HandleDiscoveryJobs(w, r) })
	bindings.NodesDiscoveryJobRoute = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) { nodes.HandleDiscoveryJobRoute(w, r) })
	bindings.NodesDiscoveryCandidates = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		nodes.HandleDiscoveryCandidates(w, r)
	})
	bindings.NodesDiscoveryCandidateRoute = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		nodes.HandleDiscoveryCandidateRoute(w, r, user.ID)
	})
	bindings.PlatformDeployOptions = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleDeployOptions(w, r)
	})
	bindings.PlatformDeployPlan = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleDeployPlan(w, r, user.ID)
	})

	computeReservations := a.computeReservationHandlers()
	bindings.Nodes = a.withPermission(permNodesView, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		nodes.HandleNodes(w, r)
	})
	bindings.NodeRoute = a.withNodesAccess(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/v1/nodes/")
		if strings.HasSuffix(rest, "/compute-reservations") {
			computeReservations.HandleNodeReservations(w, r)
			return
		}
		nodes.HandleNodeRoute(w, r, user.ID)
	})
	bindings.AgentRegister = http.HandlerFunc(nodes.HandleAgentRegister)
	bindings.AgentK3sJoinConfig = http.HandlerFunc(nodes.HandleAgentK3sJoinConfig)
	bindings.AgentInstallReports = http.HandlerFunc(nodes.HandleAgentInstallReports)
	bindings.AgentHeartbeat = http.HandlerFunc(nodes.HandleAgentHeartbeat)
	bindings.AgentMetrics = http.HandlerFunc(nodes.HandleAgentMetrics)
	bindings.AgentAccelerators = http.HandlerFunc(nodes.HandleAgentAccelerators)
	bindings.AgentDiagnostics = http.HandlerFunc(nodes.HandleAgentDiagnostics)
	return bindings
}
