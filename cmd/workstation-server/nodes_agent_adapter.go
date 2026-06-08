package main

import (
	"context"
	"strings"
	"time"

	"workstation-cfn/internal/server/httpapi"
	servernodes "workstation-cfn/internal/server/nodes"
)

func (a *app) agentRuntime() servernodes.AgentRuntime {
	return servernodes.AgentRuntime{
		DB:             a.sqlDB,
		NowMillis:      contextNow,
		TokenNowMillis: func() int64 { return time.Now().UnixMilli() },
		NewID:          randomID,
		NewToken:       randomToken,
		HashToken:      hash,
		AgentAuthorizedToken: func(nodeID, token string) bool {
			return a.agentAuthorizedToken(nodeID, token)
		},
		EnsureNodeInDefaultPool: a.ensureNodeInDefaultComputePool,
	}
}

func (a *app) validateRegistrationToken(registrationToken string) (string, error) {
	result, err := servernodes.ValidateAgentRegistrationTokenForRegistration(a.sqlDB, hash(registrationToken), time.Now().UnixMilli())
	if result.Invalid {
		return "", httpapi.HTTPError{Status: 401, Code: "INVALID_JOIN_TOKEN", Message: "invalid join token"}
	}
	if err != nil {
		return "", err
	}
	return result.ID, nil
}

func (a *app) resolveRegistrationTokenID(registrationToken string) (string, error) {
	registrationToken = strings.TrimSpace(registrationToken)
	if registrationToken == "" {
		return "", httpapi.HTTPError{Status: 401, Code: "INVALID_JOIN_TOKEN", Message: "invalid join token"}
	}
	result, err := servernodes.ResolveAgentRegistrationTokenID(a.sqlDB, hash(registrationToken), time.Now().UnixMilli())
	if result.Invalid {
		return "", httpapi.HTTPError{Status: 401, Code: "INVALID_JOIN_TOKEN", Message: "invalid join token"}
	}
	if err != nil {
		return "", err
	}
	return result.ID, nil
}

func (a *app) uploadAgentInstallReport(ctx context.Context, req servernodes.AgentInstallReportUploadRequest, bearerToken string) (servernodes.InstallReportResponse, error) {
	return a.agentRuntime().UploadInstallReport(ctx, req, bearerToken)
}

func (a *app) registerAgent(ctx context.Context, req servernodes.AgentRegisterRequest) (servernodes.AgentRegisterResponse, error) {
	return a.agentRuntime().RegisterAgent(ctx, req)
}

func (a *app) agentAuthorizedToken(nodeID, token string) bool {
	matched, err := servernodes.AgentTokenHashMatches(a.sqlDB, nodeID, hash(token))
	return err == nil && matched
}

func (a *app) ensureAgentAuthorized(nodeID, token string) error {
	if !a.agentAuthorizedToken(nodeID, token) {
		return httpapi.HTTPError{Status: 401, Code: "UNAUTHORIZED", Message: "invalid agent token"}
	}
	return nil
}

func (a *app) recordAgentHeartbeat(ctx context.Context, req servernodes.AgentHeartbeatPayload, bearerToken string) error {
	nodeID := stringValue(req["node_id"])
	if err := a.ensureAgentAuthorized(nodeID, bearerToken); err != nil {
		return err
	}
	now := contextNow(ctx)
	reportedIP := stringValue(req["reported_ip"])
	if reportedIP == "" {
		reportedIP = stringValue(req["ip"])
	}
	return servernodes.RecordAgentHeartbeat(a.sqlDB, servernodes.AgentHeartbeatReport{
		HeartbeatID:   mustID("hb"),
		NodeID:        nodeID,
		AgentVersion:  stringValue(req["agent_version"]),
		ReportedIP:    reportedIP,
		Status:        stringValue(req["status"]),
		PayloadJSON:   mustJSON(req),
		Hostname:      stringValue(req["hostname"]),
		OS:            stringValue(req["os"]),
		OSVersion:     stringValue(req["os_version"]),
		Arch:          stringValue(req["arch"]),
		NodeType:      stringValue(req["node_type"]),
		CollectedAtMs: now,
	})
}

func (a *app) recordAgentMetrics(ctx context.Context, req servernodes.AgentMetricsPayload, bearerToken string) error {
	nodeID := stringValue(req["node_id"])
	if err := a.ensureAgentAuthorized(nodeID, bearerToken); err != nil {
		return err
	}
	cpu := mapValue(req["cpu"])
	memory := mapValue(req["memory"])
	disk := mapValue(req["disk"])
	network := mapValue(req["network"])
	return servernodes.RecordAgentMetrics(a.sqlDB, servernodes.AgentMetricsReport{
		MetricID:         mustID("met"),
		NodeID:           nodeID,
		CPUUsagePercent:  numberValue(cpu["usage_percent"]),
		MemoryTotalBytes: intValue(memory["total_bytes"]),
		MemoryUsedBytes:  intValue(memory["used_bytes"]),
		DiskTotalBytes:   intValue(disk["total_bytes"]),
		DiskUsedBytes:    intValue(disk["used_bytes"]),
		NetworkRxBytes:   intValue(network["rx_bytes"]),
		NetworkTxBytes:   intValue(network["tx_bytes"]),
		CollectedAtMs:    contextNow(ctx),
	})
}

func (a *app) recordAgentAccelerators(ctx context.Context, req servernodes.AgentAcceleratorUploadRequest, bearerToken string) error {
	if err := a.ensureAgentAuthorized(req.NodeID, bearerToken); err != nil {
		return err
	}
	now := contextNow(ctx)
	accelerators := make([]servernodes.AgentAccelerator, 0, len(req.Accelerators))
	for _, acc := range req.Accelerators {
		accelerators = append(accelerators, servernodes.AgentAccelerator{
			AcceleratorID:      mustID("acc"),
			MetricID:           mustID("amet"),
			Type:               stringValue(acc["type"]),
			Vendor:             stringValue(acc["vendor"]),
			Model:              stringValue(acc["model"]),
			DeviceIndex:        intValue(acc["device_index"]),
			UUID:               stringValue(acc["uuid"]),
			MemoryTotalBytes:   intValue(acc["memory_total_bytes"]),
			PCIBusID:           stringValue(acc["pci_bus_id"]),
			NUMANode:           optionalInt64Value(acc["numa_node"]),
			VBIOSVersion:       stringValue(acc["vbios_version"]),
			ComputeMode:        stringValue(acc["compute_mode"]),
			MIGMode:            stringValue(acc["mig_mode"]),
			TopologyJSON:       mustJSON(firstNonNil(acc["topology"], map[string]any{})),
			DriverVersion:      stringValue(acc["driver_version"]),
			RuntimeVersion:     stringValue(acc["runtime_version"]),
			UtilizationPercent: numberValue(acc["utilization_percent"]),
			MemoryUsedBytes:    intValue(acc["memory_used_bytes"]),
			TemperatureCelsius: numberValue(acc["temperature_celsius"]),
			PowerWatts:         numberValue(acc["power_watts"]),
			FanSpeedPercent:    optionalFloat64Value(acc["fan_speed_percent"]),
			PowerLimitWatts:    optionalFloat64Value(acc["power_limit_watts"]),
			EnergyJoules:       optionalFloat64Value(acc["energy_joules"]),
		})
	}
	return servernodes.RecordAgentAccelerators(a.sqlDB, servernodes.AgentAcceleratorReport{
		NodeID:        req.NodeID,
		CollectedAtMs: now,
		Accelerators:  accelerators,
	})
}

func (a *app) recordAgentDiagnostics(ctx context.Context, req servernodes.AgentDiagnosticsUploadRequest, bearerToken string) error {
	if err := a.ensureAgentAuthorized(req.NodeID, bearerToken); err != nil {
		return err
	}
	now := contextNow(ctx)
	diagnostics := make([]servernodes.AgentDiagnostic, 0, len(req.Checks))
	for _, check := range req.Checks {
		diagnostics = append(diagnostics, servernodes.AgentDiagnostic{
			DiagnosticID: mustID("diag"),
			Key:          stringValue(check["key"]),
			Status:       stringValue(check["status"]),
			Severity:     stringValue(check["severity"]),
			Message:      stringValue(check["message"]),
			RawJSON:      mustJSON(check["raw"]),
		})
	}
	return servernodes.RecordAgentDiagnostics(a.sqlDB, servernodes.AgentDiagnosticReport{
		NodeID:      req.NodeID,
		CheckedAtMs: now,
		Diagnostics: diagnostics,
	})
}
