package nodes

import (
	"database/sql"
	"fmt"
	"strings"
)

type AgentHeartbeatReport struct {
	HeartbeatID   string
	NodeID        string
	AgentVersion  string
	ReportedIP    string
	Status        string
	PayloadJSON   string
	Hostname      string
	OS            string
	OSVersion     string
	Arch          string
	NodeType      string
	CollectedAtMs int64
}

type AgentMetricsReport struct {
	MetricID         string
	NodeID           string
	CPUUsagePercent  float64
	MemoryTotalBytes int64
	MemoryUsedBytes  int64
	DiskTotalBytes   int64
	DiskUsedBytes    int64
	NetworkRxBytes   int64
	NetworkTxBytes   int64
	CollectedAtMs    int64
}

type AgentAcceleratorReport struct {
	NodeID        string
	CollectedAtMs int64
	Accelerators  []AgentAccelerator
}

type AgentAccelerator struct {
	AcceleratorID      string
	MetricID           string
	Type               string
	Vendor             string
	Model              string
	DeviceIndex        int64
	UUID               string
	MemoryTotalBytes   int64
	PCIBusID           string
	NUMANode           *int64
	VBIOSVersion       string
	ComputeMode        string
	MIGMode            string
	TopologyJSON       string
	DriverVersion      string
	RuntimeVersion     string
	UtilizationPercent float64
	MemoryUsedBytes    int64
	TemperatureCelsius float64
	PowerWatts         float64
	FanSpeedPercent    *float64
	PowerLimitWatts    *float64
	EnergyJoules       *float64
}

type AgentDiagnosticReport struct {
	NodeID      string
	CheckedAtMs int64
	Diagnostics []AgentDiagnostic
}

type AgentDiagnostic struct {
	DiagnosticID string
	Key          string
	Status       string
	Severity     string
	Message      string
	RawJSON      string
}

type AgentHardwareTopologyReport struct {
	SnapshotID        string
	NodeID            string
	Status            string
	SummaryJSON       string
	RawJSON           string
	CollectorVersion  string
	CollectedAtMs     int64
	NetworkInterfaces []AgentNetworkInterface
	DeviceLinks       []AgentDeviceLink
}

type AgentNetworkInterface struct {
	InterfaceID      string
	Name             string
	MACAddress       string
	IPsJSON          string
	Status           string
	SpeedMbps        *int64
	Duplex           string
	MTU              *int64
	Driver           string
	PCIBusID         string
	NUMANode         *int64
	RxBytes          *int64
	TxBytes          *int64
	RDMACapable      bool
	CapabilitiesJSON string
}

type AgentDeviceLink struct {
	LinkID        string
	SourceType    string
	SourceID      string
	TargetType    string
	TargetID      string
	RelationType  string
	DistanceScore *int64
	Status        string
	EvidenceJSON  string
}

func RecordAgentHeartbeat(sqlDB *sql.DB, req AgentHeartbeatReport) error {
	if strings.TrimSpace(req.HeartbeatID) == "" {
		return fmt.Errorf("heartbeat id is required")
	}
	if strings.TrimSpace(req.NodeID) == "" {
		return fmt.Errorf("node id is required")
	}
	if req.CollectedAtMs <= 0 {
		return fmt.Errorf("collected at millis is required")
	}
	tx, err := sqlDB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	status := firstNonEmpty(strings.TrimSpace(req.Status), "ok")
	if _, err = tx.Exec(`INSERT INTO node_heartbeats (id, node_id, agent_version, reported_ip, status, payload_json, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		req.HeartbeatID,
		req.NodeID,
		req.AgentVersion,
		req.ReportedIP,
		status,
		req.PayloadJSON,
		req.CollectedAtMs,
	); err != nil {
		return err
	}
	nodeType := ""
	if strings.TrimSpace(req.NodeType) != "" {
		nodeType = NormalizeNodeType(req.NodeType)
	}
	if _, err = tx.Exec(`UPDATE nodes SET agent_online = 1, status = 'online', agent_version = ?, ip = COALESCE(NULLIF(?, ''), ip), hostname = COALESCE(NULLIF(?, ''), hostname), os = COALESCE(NULLIF(?, ''), os), os_version = COALESCE(NULLIF(?, ''), os_version), arch = COALESCE(NULLIF(?, ''), arch), node_type = COALESCE(NULLIF(?, ''), node_type), last_heartbeat_at = ?, updated_at = ? WHERE id = ?`,
		req.AgentVersion,
		req.ReportedIP,
		req.Hostname,
		req.OS,
		req.OSVersion,
		req.Arch,
		nodeType,
		req.CollectedAtMs,
		req.CollectedAtMs,
		req.NodeID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func RecordAgentMetrics(sqlDB *sql.DB, req AgentMetricsReport) error {
	if strings.TrimSpace(req.MetricID) == "" {
		return fmt.Errorf("metric id is required")
	}
	if strings.TrimSpace(req.NodeID) == "" {
		return fmt.Errorf("node id is required")
	}
	if req.CollectedAtMs <= 0 {
		return fmt.Errorf("collected at millis is required")
	}
	_, err := sqlDB.Exec(`INSERT INTO node_metrics (id, node_id, cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, network_rx_bytes, network_tx_bytes, collected_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.MetricID,
		req.NodeID,
		req.CPUUsagePercent,
		req.MemoryTotalBytes,
		req.MemoryUsedBytes,
		req.DiskTotalBytes,
		req.DiskUsedBytes,
		req.NetworkRxBytes,
		req.NetworkTxBytes,
		req.CollectedAtMs,
		req.CollectedAtMs,
	)
	return err
}

func RecordAgentAccelerators(sqlDB *sql.DB, req AgentAcceleratorReport) error {
	if strings.TrimSpace(req.NodeID) == "" {
		return fmt.Errorf("node id is required")
	}
	if req.CollectedAtMs <= 0 {
		return fmt.Errorf("collected at millis is required")
	}
	for _, accelerator := range req.Accelerators {
		if strings.TrimSpace(accelerator.AcceleratorID) == "" {
			return fmt.Errorf("accelerator id is required")
		}
		if strings.TrimSpace(accelerator.MetricID) == "" {
			return fmt.Errorf("accelerator metric id is required")
		}
		uuid := strings.TrimSpace(accelerator.UUID)
		if uuid == "" {
			uuid = fmt.Sprintf("%s-%v", req.NodeID, accelerator.DeviceIndex)
		}
		topologyJSON := firstNonEmpty(strings.TrimSpace(accelerator.TopologyJSON), "{}")
		if _, err := sqlDB.Exec(`INSERT INTO accelerators (id, node_id, type, vendor, model, device_index, uuid, memory_total_bytes, pci_bus_id, numa_node, vbios_version, compute_mode, mig_mode, topology_json, driver_version, runtime_version, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(node_id, uuid) DO UPDATE SET type=excluded.type, vendor=excluded.vendor, model=excluded.model, device_index=excluded.device_index, memory_total_bytes=excluded.memory_total_bytes, pci_bus_id=excluded.pci_bus_id, numa_node=excluded.numa_node, vbios_version=excluded.vbios_version, compute_mode=excluded.compute_mode, mig_mode=excluded.mig_mode, topology_json=excluded.topology_json, driver_version=excluded.driver_version, runtime_version=excluded.runtime_version, updated_at=excluded.updated_at`,
			accelerator.AcceleratorID,
			req.NodeID,
			accelerator.Type,
			accelerator.Vendor,
			accelerator.Model,
			accelerator.DeviceIndex,
			uuid,
			accelerator.MemoryTotalBytes,
			accelerator.PCIBusID,
			int64PtrValue(accelerator.NUMANode),
			accelerator.VBIOSVersion,
			accelerator.ComputeMode,
			accelerator.MIGMode,
			topologyJSON,
			accelerator.DriverVersion,
			accelerator.RuntimeVersion,
			req.CollectedAtMs,
			req.CollectedAtMs,
		); err != nil {
			return err
		}
		var storedID string
		if err := sqlDB.QueryRow(`SELECT id FROM accelerators WHERE node_id = ? AND uuid = ?`, req.NodeID, uuid).Scan(&storedID); err != nil {
			return err
		}
		if _, err := sqlDB.Exec(`INSERT INTO accelerator_metrics (id, accelerator_id, node_id, utilization_percent, memory_used_bytes, temperature_celsius, power_watts, fan_speed_percent, power_limit_watts, energy_joules, collected_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			accelerator.MetricID,
			storedID,
			req.NodeID,
			accelerator.UtilizationPercent,
			accelerator.MemoryUsedBytes,
			accelerator.TemperatureCelsius,
			accelerator.PowerWatts,
			float64PtrValue(accelerator.FanSpeedPercent),
			float64PtrValue(accelerator.PowerLimitWatts),
			float64PtrValue(accelerator.EnergyJoules),
			req.CollectedAtMs,
			req.CollectedAtMs,
		); err != nil {
			return err
		}
	}
	_, err := sqlDB.Exec(`UPDATE nodes SET updated_at = ? WHERE id = ?`, req.CollectedAtMs, req.NodeID)
	return err
}

func RecordAgentDiagnostics(sqlDB *sql.DB, req AgentDiagnosticReport) error {
	if strings.TrimSpace(req.NodeID) == "" {
		return fmt.Errorf("node id is required")
	}
	if req.CheckedAtMs <= 0 {
		return fmt.Errorf("checked at millis is required")
	}
	for _, diagnostic := range req.Diagnostics {
		if strings.TrimSpace(diagnostic.DiagnosticID) == "" {
			return fmt.Errorf("diagnostic id is required")
		}
		_, err := sqlDB.Exec(`INSERT INTO node_diagnostics (id, node_id, check_key, status, severity, message, raw_json, checked_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(node_id, check_key) DO UPDATE SET status=excluded.status, severity=excluded.severity, message=excluded.message, raw_json=excluded.raw_json, checked_at=excluded.checked_at, created_at=excluded.created_at`,
			diagnostic.DiagnosticID,
			req.NodeID,
			diagnostic.Key,
			diagnostic.Status,
			firstNonEmpty(strings.TrimSpace(diagnostic.Severity), "info"),
			diagnostic.Message,
			diagnostic.RawJSON,
			req.CheckedAtMs,
			req.CheckedAtMs,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func RecordAgentHardwareTopology(sqlDB *sql.DB, req AgentHardwareTopologyReport) error {
	if strings.TrimSpace(req.SnapshotID) == "" {
		return fmt.Errorf("topology snapshot id is required")
	}
	if strings.TrimSpace(req.NodeID) == "" {
		return fmt.Errorf("node id is required")
	}
	if req.CollectedAtMs <= 0 {
		return fmt.Errorf("collected at millis is required")
	}
	tx, err := sqlDB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	status := firstNonEmpty(strings.TrimSpace(req.Status), "unknown")
	summaryJSON := firstNonEmpty(strings.TrimSpace(req.SummaryJSON), "{}")
	rawJSON := firstNonEmpty(strings.TrimSpace(req.RawJSON), "{}")
	if _, err = tx.Exec(`INSERT INTO node_hardware_topology_snapshots (id, node_id, status, summary_json, raw_json, collector_version, collected_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		req.SnapshotID,
		req.NodeID,
		status,
		summaryJSON,
		rawJSON,
		req.CollectorVersion,
		req.CollectedAtMs,
		req.CollectedAtMs,
	); err != nil {
		return err
	}
	for _, nic := range req.NetworkInterfaces {
		if strings.TrimSpace(nic.InterfaceID) == "" {
			return fmt.Errorf("network interface id is required")
		}
		if strings.TrimSpace(nic.Name) == "" {
			return fmt.Errorf("network interface name is required")
		}
		if _, err = tx.Exec(`INSERT INTO node_network_interfaces (id, node_id, name, mac_address, ips_json, status, speed_mbps, duplex, mtu, driver, pci_bus_id, numa_node, rx_bytes, tx_bytes, rdma_capable, capabilities_json, collected_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(node_id, name) DO UPDATE SET mac_address=excluded.mac_address, ips_json=excluded.ips_json, status=excluded.status, speed_mbps=excluded.speed_mbps, duplex=excluded.duplex, mtu=excluded.mtu, driver=excluded.driver, pci_bus_id=excluded.pci_bus_id, numa_node=excluded.numa_node, rx_bytes=excluded.rx_bytes, tx_bytes=excluded.tx_bytes, rdma_capable=excluded.rdma_capable, capabilities_json=excluded.capabilities_json, collected_at=excluded.collected_at, updated_at=excluded.updated_at`,
			nic.InterfaceID,
			req.NodeID,
			nic.Name,
			nic.MACAddress,
			firstNonEmpty(strings.TrimSpace(nic.IPsJSON), "[]"),
			firstNonEmpty(strings.TrimSpace(nic.Status), "unknown"),
			int64PtrValue(nic.SpeedMbps),
			nic.Duplex,
			int64PtrValue(nic.MTU),
			nic.Driver,
			nic.PCIBusID,
			int64PtrValue(nic.NUMANode),
			int64PtrValue(nic.RxBytes),
			int64PtrValue(nic.TxBytes),
			boolInt(nic.RDMACapable),
			firstNonEmpty(strings.TrimSpace(nic.CapabilitiesJSON), "{}"),
			req.CollectedAtMs,
			req.CollectedAtMs,
		); err != nil {
			return err
		}
	}
	for _, link := range req.DeviceLinks {
		if strings.TrimSpace(link.LinkID) == "" {
			return fmt.Errorf("device link id is required")
		}
		if _, err = tx.Exec(`INSERT INTO node_device_links (id, node_id, source_type, source_id, target_type, target_id, relation_type, distance_score, status, evidence_json, collected_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(node_id, source_type, source_id, target_type, target_id, relation_type) DO UPDATE SET distance_score=excluded.distance_score, status=excluded.status, evidence_json=excluded.evidence_json, collected_at=excluded.collected_at, updated_at=excluded.updated_at`,
			link.LinkID,
			req.NodeID,
			link.SourceType,
			link.SourceID,
			link.TargetType,
			link.TargetID,
			link.RelationType,
			int64PtrValue(link.DistanceScore),
			firstNonEmpty(strings.TrimSpace(link.Status), "unknown"),
			firstNonEmpty(strings.TrimSpace(link.EvidenceJSON), "{}"),
			req.CollectedAtMs,
			req.CollectedAtMs,
		); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`UPDATE nodes SET updated_at = ? WHERE id = ?`, req.CollectedAtMs, req.NodeID); err != nil {
		return err
	}
	return tx.Commit()
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
