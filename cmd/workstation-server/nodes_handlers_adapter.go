package main

import (
	"context"

	servernodes "workstation-cfn/internal/server/nodes"
)

func (a *app) nodeHandlers() servernodes.Handlers {
	k3s := a.k3sChecker()
	management := servernodes.NodeManagement{
		DB:  a.sqlDB,
		Now: contextNow,
		Detail: func(nodeID string) (any, error) {
			return a.nodeDetail(nodeID)
		},
		SetSchedulingState: a.discoveryManager().SetSchedulingState,
	}
	return servernodes.Handlers{
		DB:            a.sqlDB,
		NowMillis:     contextNow,
		AuditRecorder: a.auditRecorder(),
		BuildNode: func(row servernodes.NodeRecord) (any, error) {
			return a.enrichNode(row, false, k3s)
		},
		NodeDetail: func(nodeID string) (any, error) {
			return a.nodeDetail(nodeID)
		},
		DeleteNode: func(nodeID string) error {
			return nodesAPIError(a.deleteNode(nodeID))
		},
		UpdateNodeLabels: func(ctx context.Context, nodeID string, labels map[string]any) (any, error) {
			return management.UpdateLabels(ctx, nodeID, labels)
		},
		SetNodeSchedulingState: func(nodeID string, isolate bool, reason, actorID string) (any, error) {
			return management.SetScheduling(contextBackground(), nodeID, isolate, reason, actorID)
		},
		IssueJoinToken:              a.issueNodeJoinToken,
		UploadInstallReport:         a.uploadAgentInstallReport,
		RegisterAgent:               a.registerAgent,
		RecordAgentHeartbeat:        a.recordAgentHeartbeat,
		RecordAgentMetrics:          a.recordAgentMetrics,
		RecordAgentAccelerators:     a.recordAgentAccelerators,
		RecordAgentDiagnostics:      a.recordAgentDiagnostics,
		RecordAgentHardwareTopology: a.recordAgentHardwareTopology,
		ResolveK3sJoinConfig:        a.resolveNodeK3sJoinConfig,
		ScanSubnet:                  a.scanDiscoverySubnet,
		CreateScanJob:               a.createDiscoveryScanJobRecord,
		FinishScanJob:               a.finishDiscoveryScanJobRecord,
		GetScanJob:                  a.getDiscoveryScanJobRecord,
		CancelScanJob:               a.cancelDiscoveryScanJobRecord,
		ListScanJobs:                a.listDiscoveryScanJobRecords,
		UpsertCandidate:             a.upsertDiscoveryCandidateRecord,
		GetCandidate:                a.getDiscoveryCandidateRecord,
		ListCandidates:              a.listDiscoveryCandidateRecords,
		IssueCandidateJoinToken:     a.issueDiscoveryCandidateJoinToken,
	}
}
