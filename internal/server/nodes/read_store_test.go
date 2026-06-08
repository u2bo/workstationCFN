package nodes

import "testing"

func TestLatestNodeMetricReturnsMostRecentResourceSnapshot(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	seedAgentReportNode(t, sqlDB)
	stmts := []string{
		`INSERT INTO node_metrics (id, node_id, cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, network_rx_bytes, network_tx_bytes, collected_at, created_at) VALUES ('metric_old', 'node_1', 10, 1000, 100, 2000, 200, 111, 222, 1000, 1000)`,
		`INSERT INTO node_metrics (id, node_id, cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, network_rx_bytes, network_tx_bytes, collected_at, created_at) VALUES ('metric_new', 'node_1', 42.5, 8000, 4000, 16000, 12000, 1234, 5678, 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed metric: %v", err)
		}
	}

	got, ok, err := LatestNodeMetric(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("latest node metric: %v", err)
	}
	if !ok {
		t.Fatal("expected latest node metric")
	}

	if got.CPUUsagePercent == nil || *got.CPUUsagePercent != 42.5 || got.MemoryTotalBytes == nil || *got.MemoryTotalBytes != 8000 || got.MemoryUsedBytes == nil || *got.MemoryUsedBytes != 4000 {
		t.Fatalf("unexpected memory/cpu metric: %+v", got)
	}
	if got.DiskTotalBytes == nil || *got.DiskTotalBytes != 16000 || got.DiskUsedBytes == nil || *got.DiskUsedBytes != 12000 {
		t.Fatalf("unexpected disk metric: %+v", got)
	}
	if got.NetworkRxBytes == nil || *got.NetworkRxBytes != 1234 || got.NetworkTxBytes == nil || *got.NetworkTxBytes != 5678 {
		t.Fatalf("unexpected network metric: %+v", got)
	}
}

func TestNodeSummaryByIDReturnsServiceNodeFields(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	seedAgentReportNode(t, sqlDB)

	got, ok, err := NodeSummaryByID(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("node summary by id: %v", err)
	}
	if !ok {
		t.Fatal("expected node summary")
	}

	if got.ID != "node_1" || got.Name != "old" || got.Status != "offline" || got.IP != "10.1.1.10" {
		t.Fatalf("unexpected node summary: %+v", got)
	}
}

func TestListNodesReturnsNodeReadModelsByCreatedAt(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	stmts := []string{
		`INSERT INTO nodes (id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json, k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash, last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at, isolated_by, created_at, updated_at) VALUES ('node_old', 'old-node', 'old-host', '10.0.0.1', 'linux', 'ubuntu', 'amd64', 'gpu', 'worker', 'online', '{"rack":"a"}', 'k-old', 1, '1.0', 1, 'hash', 1000, 900, 'schedulable', NULL, NULL, NULL, 1000, 1000)`,
		`INSERT INTO nodes (id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json, k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash, last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at, isolated_by, created_at, updated_at) VALUES ('node_new', 'new-node', 'new-host', '10.0.0.2', 'linux', 'ubuntu', 'amd64', 'cpu', 'control-plane', 'online', '{}', 'k-new', 1, '1.1', 1, 'hash2', 2000, 1900, 'schedulable', NULL, NULL, NULL, 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed node: %v", err)
		}
	}

	got, err := ListNodes(sqlDB)
	if err != nil {
		t.Fatalf("list nodes: %v", err)
	}
	if len(got) != 2 || got[0].ID != "node_new" || got[1].ID != "node_old" {
		t.Fatalf("unexpected node order: %+v", got)
	}
	if got[1].Hostname != "old-host" || got[1].IP != "10.0.0.1" || got[1].LastHeartbeatAt == nil || *got[1].LastHeartbeatAt != 1000 {
		t.Fatalf("unexpected node fields: %+v", got[1])
	}
}

func TestNodeRoleByIDReturnsRoleAndNotFound(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	seedAgentReportNode(t, sqlDB)

	role, ok, err := NodeRoleByID(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("node role by id: %v", err)
	}
	if !ok || role != "worker" {
		t.Fatalf("unexpected node role role=%q ok=%v", role, ok)
	}
	_, ok, err = NodeRoleByID(sqlDB, "missing")
	if err != nil {
		t.Fatalf("missing node role: %v", err)
	}
	if ok {
		t.Fatalf("expected missing node to return ok=false")
	}
}

func TestLatestNodeResourceAveragesUsesLatestMetricPerNode(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	stmts := []string{
		`INSERT INTO node_metrics (id, node_id, cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, collected_at, created_at) VALUES ('node_1_old', 'node_1', 10, 1000, 100, 1000, 100, 1000, 1000)`,
		`INSERT INTO node_metrics (id, node_id, cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, collected_at, created_at) VALUES ('node_1_new', 'node_1', 40, 1000, 500, 2000, 1500, 2000, 2000)`,
		`INSERT INTO node_metrics (id, node_id, cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, collected_at, created_at) VALUES ('node_2_new', 'node_2', 80, 2000, 500, 1000, 500, 3000, 3000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed metric: %v", err)
		}
	}

	got, err := LatestNodeResourceAverages(sqlDB)
	if err != nil {
		t.Fatalf("latest node resource averages: %v", err)
	}
	if got.AvgCPUUsage == nil || *got.AvgCPUUsage != 60 {
		t.Fatalf("unexpected cpu average: %+v", got)
	}
	if got.AvgMemoryUsage == nil || *got.AvgMemoryUsage != 37.5 {
		t.Fatalf("unexpected memory average: %+v", got)
	}
	if got.AvgDiskUsage == nil || *got.AvgDiskUsage != 62.5 {
		t.Fatalf("unexpected disk average: %+v", got)
	}
}

func TestListNodeAcceleratorsIncludesLatestMetrics(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	seedAgentReportNode(t, sqlDB)
	stmts := []string{
		`INSERT INTO accelerators (id, node_id, type, vendor, model, device_index, uuid, memory_total_bytes, pci_bus_id, numa_node, vbios_version, compute_mode, mig_mode, topology_json, driver_version, runtime_version, created_at, updated_at) VALUES ('acc_1', 'node_1', 'nvidia_gpu', 'NVIDIA', 'RTX 4090', 0, 'GPU-1', 24576, '00000000:65:00.0', 1, '95.02', 'Default', 'disabled', '{"link":"pcie-x16"}', '555.42', 'cuda-12.4', 1000, 1000)`,
		`INSERT INTO accelerator_metrics (id, accelerator_id, node_id, utilization_percent, memory_used_bytes, temperature_celsius, power_watts, fan_speed_percent, power_limit_watts, energy_joules, collected_at, created_at) VALUES ('am_old', 'acc_1', 'node_1', 30, 1024, 50, 120, 30, 450, 100, 1000, 1000)`,
		`INSERT INTO accelerator_metrics (id, accelerator_id, node_id, utilization_percent, memory_used_bytes, temperature_celsius, power_watts, fan_speed_percent, power_limit_watts, energy_joules, collected_at, created_at) VALUES ('am_new', 'acc_1', 'node_1', 66.5, 4096, 72.5, 260, 42, 450, 12345, 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed accelerator: %v", err)
		}
	}

	got, err := ListNodeAccelerators(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("list node accelerators: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected one accelerator, got %+v", got)
	}
	acc := got[0]
	if acc.ID != "acc_1" || acc.Type != "nvidia_gpu" || acc.Vendor != "NVIDIA" || acc.Model != "RTX 4090" || acc.DeviceIndex == nil || *acc.DeviceIndex != 0 {
		t.Fatalf("unexpected accelerator identity: %+v", acc)
	}
	if acc.MemoryTotalBytes == nil || *acc.MemoryTotalBytes != 24576 || acc.MemoryUsedBytes == nil || *acc.MemoryUsedBytes != 4096 {
		t.Fatalf("unexpected accelerator memory: %+v", acc)
	}
	if acc.PCIBusID != "00000000:65:00.0" || acc.NUMANode == nil || *acc.NUMANode != 1 || acc.VBIOSVersion != "95.02" || acc.ComputeMode != "Default" || acc.MIGMode != "disabled" || acc.Topology["link"] != "pcie-x16" {
		t.Fatalf("unexpected accelerator topology metadata: %+v", acc)
	}
	if acc.UtilizationPercent == nil || *acc.UtilizationPercent != 66.5 || acc.TemperatureCelsius == nil || *acc.TemperatureCelsius != 72.5 || acc.PowerWatts == nil || *acc.PowerWatts != 260 || acc.FanSpeedPercent == nil || *acc.FanSpeedPercent != 42 || acc.PowerLimitWatts == nil || *acc.PowerLimitWatts != 450 || acc.EnergyJoules == nil || *acc.EnergyJoules != 12345 {
		t.Fatalf("unexpected accelerator metrics: %+v", acc)
	}
}

func TestListNodeDiagnosticsReturnsRecentChecksWithRawJSON(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	seedAgentReportNode(t, sqlDB)
	stmts := []string{
		`INSERT INTO node_diagnostics (id, node_id, check_key, status, severity, message, raw_json, checked_at, created_at) VALUES ('diag_old', 'node_1', 'docker', 'passing', 'info', 'ok', '{"version":"25"}', 1000, 1000)`,
		`INSERT INTO node_diagnostics (id, node_id, check_key, status, severity, message, raw_json, checked_at, created_at) VALUES ('diag_new', 'node_1', 'runtime', 'failing', 'error', 'runtime down', '{"reason":"socket missing"}', 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed diagnostic: %v", err)
		}
	}

	got, err := ListNodeDiagnostics(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("list node diagnostics: %v", err)
	}

	if len(got) != 2 || got[0].Key != "runtime" || got[1].Key != "docker" {
		t.Fatalf("unexpected diagnostics order: %+v", got)
	}
	if got[0].Status != "failing" || got[0].Severity != "error" || got[0].Message != "runtime down" || got[0].CheckedAt != 2000 {
		t.Fatalf("unexpected diagnostic fields: %+v", got[0])
	}
	if got[0].Raw["reason"] != "socket missing" {
		t.Fatalf("unexpected diagnostic raw json: %+v", got[0].Raw)
	}
}

func TestLatestHardwareTopologySummaryReturnsSnapshot(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	seedAgentReportNode(t, sqlDB)
	stmts := []string{
		`INSERT INTO node_hardware_topology_snapshots (id, node_id, status, summary_json, raw_json, collector_version, collected_at, created_at) VALUES ('topo_old', 'node_1', 'partial', '{"numa_node_count":1}', '{}', '0.1.0', 1000, 1000)`,
		`INSERT INTO node_hardware_topology_snapshots (id, node_id, status, summary_json, raw_json, collector_version, collected_at, created_at) VALUES ('topo_new', 'node_1', 'ok', '{"numa_node_count":2,"network_interface_count":1}', '{}', '0.1.1', 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed topology snapshot: %v", err)
		}
	}

	got, ok, err := LatestHardwareTopologySummary(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("latest hardware topology summary: %v", err)
	}
	if !ok {
		t.Fatal("expected latest hardware topology summary")
	}
	if got["status"] != "ok" || got["collector_version"] != "0.1.1" || got["numa_node_count"] != float64(2) || got["network_interface_count"] != float64(1) {
		t.Fatalf("unexpected hardware topology summary: %+v", got)
	}
	if got["last_collected_at"] == "" {
		t.Fatalf("expected last_collected_at in topology summary: %+v", got)
	}
}

func TestListNodeNetworkInterfacesReturnsLatestInventory(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	seedAgentReportNode(t, sqlDB)
	if _, err := sqlDB.Exec(`INSERT INTO node_network_interfaces (id, node_id, name, mac_address, ips_json, status, speed_mbps, duplex, mtu, driver, pci_bus_id, numa_node, rx_bytes, tx_bytes, rdma_capable, capabilities_json, collected_at, updated_at) VALUES ('nif_1', 'node_1', 'eth0', 'aa:bb:cc:dd:ee:ff', '["10.0.0.10"]', 'up', 25000, 'full', 1500, 'mlx5_core', '00000000:b1:00.0', 0, 1234, 5678, 1, '{"rdma":"ok"}', 2000, 2000)`); err != nil {
		t.Fatalf("seed network interface: %v", err)
	}

	got, err := ListNodeNetworkInterfaces(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("list node network interfaces: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected one network interface, got %+v", got)
	}
	item := got[0]
	ips, _ := item["ips"].([]string)
	if item["name"] != "eth0" || item["speed_mbps"] != int64(25000) || item["pci_bus_id"] != "00000000:b1:00.0" || item["rdma_capable"] != true || len(ips) != 1 || ips[0] != "10.0.0.10" {
		t.Fatalf("unexpected network interface: %+v", item)
	}
}

func TestListNodeDeviceLinksReturnsRelations(t *testing.T) {
	sqlDB := newAgentReportStoreTestDB(t)
	seedAgentReportNode(t, sqlDB)
	if _, err := sqlDB.Exec(`INSERT INTO node_device_links (id, node_id, source_type, source_id, target_type, target_id, relation_type, distance_score, status, evidence_json, collected_at, updated_at) VALUES ('link_1', 'node_1', 'accelerator', 'GPU-1', 'network_interface', 'eth0', 'same_numa_node', 10, 'ok', '{"numa_node":0}', 2000, 2000)`); err != nil {
		t.Fatalf("seed device link: %v", err)
	}

	got, err := ListNodeDeviceLinks(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("list node device links: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected one device link, got %+v", got)
	}
	item := got[0]
	evidence, _ := item["evidence"].(map[string]any)
	if item["source_id"] != "GPU-1" || item["relation_type"] != "same_numa_node" || item["distance_score"] != int64(10) || evidence["numa_node"] != float64(0) {
		t.Fatalf("unexpected device link: %+v", item)
	}
}
