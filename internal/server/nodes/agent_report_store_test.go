package nodes

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRecordAgentHeartbeatCreatesHeartbeatAndRefreshesNode(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	seedAgentReportNode(t, sqlDB)

	err := RecordAgentHeartbeat(sqlDB, AgentHeartbeatReport{
		HeartbeatID:   "hb_1",
		NodeID:        "node_1",
		AgentVersion:  "0.2.0",
		ReportedIP:    "10.1.1.30",
		Status:        "",
		PayloadJSON:   `{"node_id":"node_1"}`,
		Hostname:      "worker-1",
		OS:            "linux",
		OSVersion:     "Ubuntu 24.04",
		Arch:          "amd64",
		NodeType:      "bad",
		CollectedAtMs: 3000,
	})
	if err != nil {
		t.Fatalf("record heartbeat: %v", err)
	}

	var heartbeat struct {
		AgentVersion string
		ReportedIP   string
		Status       string
		PayloadJSON  string
		CreatedAt    int64
	}
	if err := sqlDB.QueryRow(`SELECT agent_version, reported_ip, status, payload_json, created_at FROM node_heartbeats WHERE id='hb_1'`).Scan(
		&heartbeat.AgentVersion,
		&heartbeat.ReportedIP,
		&heartbeat.Status,
		&heartbeat.PayloadJSON,
		&heartbeat.CreatedAt,
	); err != nil {
		t.Fatalf("query heartbeat: %v", err)
	}
	if heartbeat.AgentVersion != "0.2.0" || heartbeat.ReportedIP != "10.1.1.30" || heartbeat.Status != "ok" || heartbeat.PayloadJSON != `{"node_id":"node_1"}` || heartbeat.CreatedAt != 3000 {
		t.Fatalf("unexpected heartbeat: %+v", heartbeat)
	}

	var node struct {
		Status          string
		AgentVersion    string
		AgentOnline     int
		IP              string
		Hostname        string
		OS              string
		OSVersion       string
		Arch            string
		NodeType        string
		LastHeartbeatAt int64
		UpdatedAt       int64
	}
	if err := sqlDB.QueryRow(`
SELECT status, agent_version, agent_online, ip, hostname, os, os_version, arch, node_type, last_heartbeat_at, updated_at
FROM nodes WHERE id='node_1'`).Scan(
		&node.Status,
		&node.AgentVersion,
		&node.AgentOnline,
		&node.IP,
		&node.Hostname,
		&node.OS,
		&node.OSVersion,
		&node.Arch,
		&node.NodeType,
		&node.LastHeartbeatAt,
		&node.UpdatedAt,
	); err != nil {
		t.Fatalf("query node: %v", err)
	}
	if node.Status != "online" || node.AgentVersion != "0.2.0" || node.AgentOnline != 1 || node.IP != "10.1.1.30" || node.Hostname != "worker-1" {
		t.Fatalf("unexpected node identity: %+v", node)
	}
	if node.OS != "linux" || node.OSVersion != "Ubuntu 24.04" || node.Arch != "amd64" || node.NodeType != "gpu" || node.LastHeartbeatAt != 3000 || node.UpdatedAt != 3000 {
		t.Fatalf("unexpected node report fields: %+v", node)
	}
}

func TestRecordAgentMetricsCreatesNodeMetric(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)

	err := RecordAgentMetrics(sqlDB, AgentMetricsReport{
		MetricID:         "met_1",
		NodeID:           "node_1",
		CPUUsagePercent:  12.5,
		MemoryTotalBytes: 16000,
		MemoryUsedBytes:  8000,
		DiskTotalBytes:   512000,
		DiskUsedBytes:    128000,
		NetworkRxBytes:   1234,
		NetworkTxBytes:   5678,
		CollectedAtMs:    4000,
	})
	if err != nil {
		t.Fatalf("record metrics: %v", err)
	}

	var row struct {
		NodeID           string
		CPUUsagePercent  float64
		MemoryTotalBytes int64
		MemoryUsedBytes  int64
		DiskTotalBytes   int64
		DiskUsedBytes    int64
		NetworkRxBytes   int64
		NetworkTxBytes   int64
		CollectedAt      int64
		CreatedAt        int64
	}
	if err := sqlDB.QueryRow(`
SELECT node_id, cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, network_rx_bytes, network_tx_bytes, collected_at, created_at
FROM node_metrics WHERE id='met_1'`).Scan(
		&row.NodeID,
		&row.CPUUsagePercent,
		&row.MemoryTotalBytes,
		&row.MemoryUsedBytes,
		&row.DiskTotalBytes,
		&row.DiskUsedBytes,
		&row.NetworkRxBytes,
		&row.NetworkTxBytes,
		&row.CollectedAt,
		&row.CreatedAt,
	); err != nil {
		t.Fatalf("query metric: %v", err)
	}
	if row.NodeID != "node_1" || row.CPUUsagePercent != 12.5 || row.MemoryTotalBytes != 16000 || row.MemoryUsedBytes != 8000 || row.DiskTotalBytes != 512000 || row.DiskUsedBytes != 128000 || row.NetworkRxBytes != 1234 || row.NetworkTxBytes != 5678 || row.CollectedAt != 4000 || row.CreatedAt != 4000 {
		t.Fatalf("unexpected metric: %+v", row)
	}
}

func TestRecordAgentAcceleratorsUpsertsDevicesAndRecordsMetrics(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)

	err := RecordAgentAccelerators(sqlDB, AgentAcceleratorReport{
		NodeID:        "node_1",
		CollectedAtMs: 5000,
		Accelerators: []AgentAccelerator{
			{
				AcceleratorID:      "acc_1",
				MetricID:           "amet_1",
				Type:               "gpu",
				Vendor:             "NVIDIA",
				Model:              "RTX 4090",
				DeviceIndex:        0,
				MemoryTotalBytes:   24000,
				PCIBusID:           "00000000:65:00.0",
				NUMANode:           int64PtrAgentReport(1),
				VBIOSVersion:       "95.02",
				ComputeMode:        "Default",
				MIGMode:            "disabled",
				TopologyJSON:       `{"link":"pcie-x16"}`,
				DriverVersion:      "555.42",
				RuntimeVersion:     "cuda-12.4",
				UtilizationPercent: 61.5,
				MemoryUsedBytes:    12000,
				TemperatureCelsius: 66.5,
				PowerWatts:         320,
				FanSpeedPercent:    float64PtrAgentReport(42),
				PowerLimitWatts:    float64PtrAgentReport(450),
				EnergyJoules:       float64PtrAgentReport(12345),
			},
		},
	})
	if err != nil {
		t.Fatalf("record accelerators: %v", err)
	}

	var accelerator struct {
		ID               string
		UUID             string
		Model            string
		MemoryTotalBytes int64
		PCIBusID         string
		NUMANode         int64
		VBIOSVersion     string
		ComputeMode      string
		MIGMode          string
		TopologyJSON     string
		UpdatedAt        int64
	}
	if err := sqlDB.QueryRow(`SELECT id, uuid, model, memory_total_bytes, pci_bus_id, numa_node, vbios_version, compute_mode, mig_mode, topology_json, updated_at FROM accelerators WHERE node_id='node_1'`).Scan(
		&accelerator.ID,
		&accelerator.UUID,
		&accelerator.Model,
		&accelerator.MemoryTotalBytes,
		&accelerator.PCIBusID,
		&accelerator.NUMANode,
		&accelerator.VBIOSVersion,
		&accelerator.ComputeMode,
		&accelerator.MIGMode,
		&accelerator.TopologyJSON,
		&accelerator.UpdatedAt,
	); err != nil {
		t.Fatalf("query accelerator: %v", err)
	}
	if accelerator.ID != "acc_1" || accelerator.UUID != "node_1-0" || accelerator.Model != "RTX 4090" || accelerator.MemoryTotalBytes != 24000 || accelerator.PCIBusID != "00000000:65:00.0" || accelerator.NUMANode != 1 || accelerator.VBIOSVersion != "95.02" || accelerator.ComputeMode != "Default" || accelerator.MIGMode != "disabled" || accelerator.TopologyJSON != `{"link":"pcie-x16"}` || accelerator.UpdatedAt != 5000 {
		t.Fatalf("unexpected accelerator: %+v", accelerator)
	}

	var metric struct {
		AcceleratorID      string
		UtilizationPercent float64
		MemoryUsedBytes    int64
		TemperatureCelsius float64
		PowerWatts         float64
		FanSpeedPercent    float64
		PowerLimitWatts    float64
		EnergyJoules       float64
		CollectedAt        int64
	}
	if err := sqlDB.QueryRow(`
SELECT accelerator_id, utilization_percent, memory_used_bytes, temperature_celsius, power_watts, fan_speed_percent, power_limit_watts, energy_joules, collected_at
FROM accelerator_metrics WHERE id='amet_1'`).Scan(
		&metric.AcceleratorID,
		&metric.UtilizationPercent,
		&metric.MemoryUsedBytes,
		&metric.TemperatureCelsius,
		&metric.PowerWatts,
		&metric.FanSpeedPercent,
		&metric.PowerLimitWatts,
		&metric.EnergyJoules,
		&metric.CollectedAt,
	); err != nil {
		t.Fatalf("query accelerator metric: %v", err)
	}
	if metric.AcceleratorID != "acc_1" || metric.UtilizationPercent != 61.5 || metric.MemoryUsedBytes != 12000 || metric.TemperatureCelsius != 66.5 || metric.PowerWatts != 320 || metric.FanSpeedPercent != 42 || metric.PowerLimitWatts != 450 || metric.EnergyJoules != 12345 || metric.CollectedAt != 5000 {
		t.Fatalf("unexpected accelerator metric: %+v", metric)
	}
}

func TestRecordAgentDiagnosticsUpsertsChecks(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)

	err := RecordAgentDiagnostics(sqlDB, AgentDiagnosticReport{
		NodeID:      "node_1",
		CheckedAtMs: 6000,
		Diagnostics: []AgentDiagnostic{{DiagnosticID: "diag_1", Key: "docker.runtime", Status: "failing", Severity: "", Message: "missing", RawJSON: `{"error":"missing"}`}},
	})
	if err != nil {
		t.Fatalf("record diagnostics: %v", err)
	}
	err = RecordAgentDiagnostics(sqlDB, AgentDiagnosticReport{
		NodeID:      "node_1",
		CheckedAtMs: 7000,
		Diagnostics: []AgentDiagnostic{{DiagnosticID: "diag_2", Key: "docker.runtime", Status: "passing", Severity: "info", Message: "ok", RawJSON: `{}`}},
	})
	if err != nil {
		t.Fatalf("record diagnostic update: %v", err)
	}

	var row struct {
		Count     int
		Status    string
		Severity  string
		Message   string
		RawJSON   string
		CheckedAt int64
		CreatedAt int64
	}
	if err := sqlDB.QueryRow(`
SELECT COUNT(*), MAX(status), MAX(severity), MAX(message), MAX(raw_json), MAX(checked_at), MAX(created_at)
FROM node_diagnostics WHERE node_id='node_1' AND check_key='docker.runtime'`).Scan(
		&row.Count,
		&row.Status,
		&row.Severity,
		&row.Message,
		&row.RawJSON,
		&row.CheckedAt,
		&row.CreatedAt,
	); err != nil {
		t.Fatalf("query diagnostic: %v", err)
	}
	if row.Count != 1 || row.Status != "passing" || row.Severity != "info" || row.Message != "ok" || row.RawJSON != `{}` || row.CheckedAt != 7000 || row.CreatedAt != 7000 {
		t.Fatalf("unexpected diagnostic upsert: %+v", row)
	}
}

func TestRecordAgentHardwareTopologyStoresSnapshotInterfacesAndLinks(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	seedAgentReportNode(t, sqlDB)

	err := RecordAgentHardwareTopology(sqlDB, AgentHardwareTopologyReport{
		SnapshotID:       "topo_1",
		NodeID:           "node_1",
		Status:           "partial",
		SummaryJSON:      `{"numa_node_count":2,"network_interface_count":1}`,
		RawJSON:          `{"capabilities":{"numa":"ok"}}`,
		CollectorVersion: "0.1.0",
		CollectedAtMs:    7000,
		NetworkInterfaces: []AgentNetworkInterface{{
			InterfaceID:      "nif_1",
			Name:             "eth0",
			MACAddress:       "aa:bb:cc:dd:ee:ff",
			IPsJSON:          `["10.0.0.10"]`,
			Status:           "up",
			SpeedMbps:        int64PtrAgentReport(25000),
			Duplex:           "full",
			MTU:              int64PtrAgentReport(1500),
			Driver:           "mlx5_core",
			PCIBusID:         "00000000:b1:00.0",
			NUMANode:         int64PtrAgentReport(0),
			RxBytes:          int64PtrAgentReport(1234),
			TxBytes:          int64PtrAgentReport(5678),
			RDMACapable:      true,
			CapabilitiesJSON: `{"rdma":"ok"}`,
		}},
		DeviceLinks: []AgentDeviceLink{{
			LinkID:        "link_1",
			SourceType:    "accelerator",
			SourceID:      "GPU-1",
			TargetType:    "network_interface",
			TargetID:      "eth0",
			RelationType:  "same_numa_node",
			DistanceScore: int64PtrAgentReport(10),
			Status:        "ok",
			EvidenceJSON:  `{"numa_node":0}`,
		}},
	})
	if err != nil {
		t.Fatalf("record topology: %v", err)
	}

	var snapshot struct {
		Status           string
		SummaryJSON      string
		RawJSON          string
		CollectorVersion string
		CollectedAt      int64
	}
	if err := sqlDB.QueryRow(`SELECT status, summary_json, raw_json, collector_version, collected_at FROM node_hardware_topology_snapshots WHERE id='topo_1'`).Scan(&snapshot.Status, &snapshot.SummaryJSON, &snapshot.RawJSON, &snapshot.CollectorVersion, &snapshot.CollectedAt); err != nil {
		t.Fatalf("query topology snapshot: %v", err)
	}
	if snapshot.Status != "partial" || snapshot.SummaryJSON == "" || snapshot.RawJSON == "" || snapshot.CollectorVersion != "0.1.0" || snapshot.CollectedAt != 7000 {
		t.Fatalf("unexpected topology snapshot: %+v", snapshot)
	}

	var nic struct {
		Name        string
		SpeedMbps   int64
		PCIBusID    string
		RDMACapable int64
		RxBytes     int64
		TxBytes     int64
	}
	if err := sqlDB.QueryRow(`SELECT name, speed_mbps, pci_bus_id, rdma_capable, rx_bytes, tx_bytes FROM node_network_interfaces WHERE id='nif_1'`).Scan(&nic.Name, &nic.SpeedMbps, &nic.PCIBusID, &nic.RDMACapable, &nic.RxBytes, &nic.TxBytes); err != nil {
		t.Fatalf("query topology nic: %v", err)
	}
	if nic.Name != "eth0" || nic.SpeedMbps != 25000 || nic.PCIBusID != "00000000:b1:00.0" || nic.RDMACapable != 1 || nic.RxBytes != 1234 || nic.TxBytes != 5678 {
		t.Fatalf("unexpected topology nic: %+v", nic)
	}

	var link struct {
		SourceID      string
		RelationType  string
		DistanceScore int64
	}
	if err := sqlDB.QueryRow(`SELECT source_id, relation_type, distance_score FROM node_device_links WHERE id='link_1'`).Scan(&link.SourceID, &link.RelationType, &link.DistanceScore); err != nil {
		t.Fatalf("query topology link: %v", err)
	}
	if link.SourceID != "GPU-1" || link.RelationType != "same_numa_node" || link.DistanceScore != 10 {
		t.Fatalf("unexpected topology link: %+v", link)
	}
}

func newAgentReportStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE nodes (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  hostname TEXT,
  ip TEXT,
  os TEXT,
  os_version TEXT,
  arch TEXT,
  node_type TEXT NOT NULL,
  node_role TEXT NOT NULL,
  status TEXT NOT NULL,
  labels_json TEXT NOT NULL,
  k8s_node_name TEXT,
  k8s_ready INTEGER NOT NULL,
  agent_version TEXT,
  agent_online INTEGER NOT NULL,
  agent_token_hash TEXT,
  last_heartbeat_at INTEGER,
  joined_at INTEGER,
  scheduling_state TEXT NOT NULL,
  isolation_reason TEXT,
  isolated_at INTEGER,
  isolated_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`,
		`CREATE TABLE node_heartbeats (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  agent_version TEXT,
  reported_ip TEXT,
  status TEXT NOT NULL,
  payload_json TEXT,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE node_metrics (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  cpu_usage_percent REAL,
  memory_total_bytes INTEGER,
  memory_used_bytes INTEGER,
  disk_total_bytes INTEGER,
  disk_used_bytes INTEGER,
  network_rx_bytes INTEGER,
  network_tx_bytes INTEGER,
  collected_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE accelerators (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  type TEXT NOT NULL,
  vendor TEXT,
  model TEXT,
  device_index INTEGER,
  uuid TEXT,
  memory_total_bytes INTEGER,
  pci_bus_id TEXT,
  numa_node INTEGER,
  vbios_version TEXT,
  compute_mode TEXT,
  mig_mode TEXT,
  topology_json TEXT NOT NULL DEFAULT '{}',
  driver_version TEXT,
  runtime_version TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(node_id, uuid),
  UNIQUE(node_id, device_index)
)`,
		`CREATE TABLE accelerator_metrics (
  id TEXT PRIMARY KEY,
  accelerator_id TEXT NOT NULL,
  node_id TEXT NOT NULL,
  utilization_percent REAL,
  memory_used_bytes INTEGER,
  temperature_celsius REAL,
  power_watts REAL,
  fan_speed_percent REAL,
  power_limit_watts REAL,
  energy_joules REAL,
  collected_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE node_diagnostics (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  check_key TEXT NOT NULL,
  status TEXT NOT NULL,
  severity TEXT NOT NULL,
  message TEXT NOT NULL,
  raw_json TEXT,
  checked_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  UNIQUE(node_id, check_key)
)`,
		`CREATE TABLE node_hardware_topology_snapshots (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL,
  summary_json TEXT NOT NULL DEFAULT '{}',
  raw_json TEXT NOT NULL DEFAULT '{}',
  collector_version TEXT,
  collected_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE node_network_interfaces (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  name TEXT NOT NULL,
  mac_address TEXT,
  ips_json TEXT NOT NULL DEFAULT '[]',
  status TEXT NOT NULL,
  speed_mbps INTEGER,
  duplex TEXT,
  mtu INTEGER,
  driver TEXT,
  pci_bus_id TEXT,
  numa_node INTEGER,
  rx_bytes INTEGER,
  tx_bytes INTEGER,
  rdma_capable INTEGER NOT NULL DEFAULT 0,
  capabilities_json TEXT NOT NULL DEFAULT '{}',
  collected_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(node_id, name)
)`,
		`CREATE TABLE node_device_links (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  source_type TEXT NOT NULL,
  source_id TEXT NOT NULL,
  target_type TEXT NOT NULL,
  target_id TEXT NOT NULL,
  relation_type TEXT NOT NULL,
  distance_score INTEGER,
  status TEXT NOT NULL,
  evidence_json TEXT NOT NULL DEFAULT '{}',
  collected_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(node_id, source_type, source_id, target_type, target_id, relation_type)
)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create test table: %v", err)
		}
	}
	return sqlDB
}

func seedAgentReportNode(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO nodes (
  id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json,
  k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
  last_heartbeat_at, joined_at, scheduling_state, created_at, updated_at
) VALUES ('node_1', 'old', 'old', '10.1.1.10', 'linux', '', 'amd64', 'cpu', 'worker', 'offline', '{}', '', 0, '0.1.0', 0, 'hash', 1000, 1000, 'active', 1000, 1000)`); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}

func int64PtrAgentReport(value int64) *int64 {
	return &value
}

func float64PtrAgentReport(value float64) *float64 {
	return &value
}
