package nodes

import (
	"database/sql"
	"encoding/json"
	"strings"
)

type NodeAcceleratorRecord struct {
	ID                 string
	Type               string
	Vendor             string
	Model              string
	DeviceIndex        *int64
	UUID               string
	MemoryTotalBytes   *int64
	MemoryUsedBytes    *int64
	UtilizationPercent *float64
	TemperatureCelsius *float64
	PowerWatts         *float64
	PCIBusID           string
	NUMANode           *int64
	VBIOSVersion       string
	ComputeMode        string
	MIGMode            string
	Topology           map[string]any
	FanSpeedPercent    *float64
	PowerLimitWatts    *float64
	EnergyJoules       *float64
	DriverVersion      string
	RuntimeVersion     string
}

type NodeDiagnosticRecord struct {
	Key       string
	Status    string
	Severity  string
	Message   string
	Raw       map[string]any
	CheckedAt int64
}

type NodeMetricRecord struct {
	CPUUsagePercent  *float64
	MemoryTotalBytes *int64
	MemoryUsedBytes  *int64
	DiskTotalBytes   *int64
	DiskUsedBytes    *int64
	NetworkRxBytes   *int64
	NetworkTxBytes   *int64
	CollectedAt      int64
}

type NodeSummaryRecord struct {
	ID     string
	Name   string
	Status string
	IP     string
}

type NodeRecord struct {
	ID              string
	Name            string
	Hostname        string
	IP              string
	OS              string
	OSVersion       string
	Arch            string
	NodeType        string
	NodeRole        string
	Status          string
	LabelsJSON      string
	K8sNodeName     string
	K8sReady        int64
	AgentVersion    string
	AgentOnline     int64
	AgentTokenHash  string
	LastHeartbeatAt *int64
	JoinedAt        *int64
	SchedulingState string
	IsolationReason string
	IsolatedAt      *int64
	IsolatedBy      string
	CreatedAt       int64
	UpdatedAt       int64
}

type NodeResourceAverages struct {
	AvgCPUUsage    *float64
	AvgMemoryUsage *float64
	AvgDiskUsage   *float64
}

func ListNodes(sqlDB *sql.DB) ([]NodeRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json,
       k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
       last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at,
       isolated_by, created_at, updated_at
FROM nodes
ORDER BY created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []NodeRecord{}
	for rows.Next() {
		item, err := scanNodeRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func GetNode(sqlDB *sql.DB, nodeID string) (NodeRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json,
       k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
       last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at,
       isolated_by, created_at, updated_at
FROM nodes
WHERE id = ?
`, nodeID)
	return scanNodeRecord(row)
}

func UpdateNodeLabels(sqlDB *sql.DB, nodeID string, labelsJSON string, updatedAt int64) error {
	result, err := sqlDB.Exec(`UPDATE nodes SET labels_json = ?, updated_at = ? WHERE id = ?`, labelsJSON, updatedAt, nodeID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func LatestNodeMetric(sqlDB *sql.DB, nodeID string) (NodeMetricRecord, bool, error) {
	var item NodeMetricRecord
	var cpu sql.NullFloat64
	var memoryTotal, memoryUsed, diskTotal, diskUsed, networkRx, networkTx, collectedAt sql.NullInt64
	err := sqlDB.QueryRow(`SELECT cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes, network_rx_bytes, network_tx_bytes, collected_at FROM node_metrics WHERE node_id=? ORDER BY collected_at DESC LIMIT 1`, nodeID).Scan(&cpu, &memoryTotal, &memoryUsed, &diskTotal, &diskUsed, &networkRx, &networkTx, &collectedAt)
	if err == sql.ErrNoRows {
		return NodeMetricRecord{}, false, nil
	}
	if err != nil {
		return NodeMetricRecord{}, false, err
	}
	item.CPUUsagePercent = nullableFloat64Ptr(cpu)
	item.MemoryTotalBytes = nullableInt64Ptr(memoryTotal)
	item.MemoryUsedBytes = nullableInt64Ptr(memoryUsed)
	item.DiskTotalBytes = nullableInt64Ptr(diskTotal)
	item.DiskUsedBytes = nullableInt64Ptr(diskUsed)
	item.NetworkRxBytes = nullableInt64Ptr(networkRx)
	item.NetworkTxBytes = nullableInt64Ptr(networkTx)
	item.CollectedAt = nullInt(collectedAt)
	return item, true, nil
}

func LatestHardwareTopologySummary(sqlDB *sql.DB, nodeID string) (map[string]any, bool, error) {
	var status string
	var summaryJSON, collectorVersion sql.NullString
	var collectedAt sql.NullInt64
	err := sqlDB.QueryRow(`SELECT status, summary_json, collector_version, collected_at FROM node_hardware_topology_snapshots WHERE node_id=? ORDER BY collected_at DESC LIMIT 1`, nodeID).Scan(&status, &summaryJSON, &collectorVersion, &collectedAt)
	if err == sql.ErrNoRows {
		return map[string]any{}, false, nil
	}
	if err != nil {
		return map[string]any{}, false, err
	}
	summary := map[string]any{}
	if summaryJSON.Valid && strings.TrimSpace(summaryJSON.String) != "" {
		if err := json.Unmarshal([]byte(summaryJSON.String), &summary); err != nil {
			return map[string]any{}, false, err
		}
	}
	summary["status"] = status
	summary["collector_version"] = nullString(collectorVersion)
	if collectedAt.Valid {
		summary["collected_at"] = collectedAt.Int64
		summary["last_collected_at"] = isoMillis(collectedAt.Int64)
	}
	return summary, true, nil
}

func ListNodeNetworkInterfaces(sqlDB *sql.DB, nodeID string) ([]map[string]any, error) {
	rows, err := sqlDB.Query(`SELECT id, name, mac_address, ips_json, status, speed_mbps, duplex, mtu, driver, pci_bus_id, numa_node, rx_bytes, tx_bytes, rdma_capable, capabilities_json, collected_at, updated_at FROM node_network_interfaces WHERE node_id=? ORDER BY name`, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, name, status string
		var macAddress, ipsJSON, duplex, driver, pciBusID, capabilitiesJSON sql.NullString
		var speedMbps, mtu, numaNode, rxBytes, txBytes, rdmaCapable, collectedAt, updatedAt sql.NullInt64
		if err := rows.Scan(&id, &name, &macAddress, &ipsJSON, &status, &speedMbps, &duplex, &mtu, &driver, &pciBusID, &numaNode, &rxBytes, &txBytes, &rdmaCapable, &capabilitiesJSON, &collectedAt, &updatedAt); err != nil {
			return nil, err
		}
		ips, err := stringSliceFromJSON(ipsJSON)
		if err != nil {
			return nil, err
		}
		capabilities, err := mapFromJSON(capabilitiesJSON)
		if err != nil {
			return nil, err
		}
		items = append(items, map[string]any{
			"id":           id,
			"name":         name,
			"mac_address":  nullString(macAddress),
			"ips":          ips,
			"status":       status,
			"speed_mbps":   int64PtrValue(nullableInt64Ptr(speedMbps)),
			"duplex":       nullString(duplex),
			"mtu":          int64PtrValue(nullableInt64Ptr(mtu)),
			"driver":       nullString(driver),
			"pci_bus_id":   nullString(pciBusID),
			"numa_node":    int64PtrValue(nullableInt64Ptr(numaNode)),
			"rx_bytes":     int64PtrValue(nullableInt64Ptr(rxBytes)),
			"tx_bytes":     int64PtrValue(nullableInt64Ptr(txBytes)),
			"rdma_capable": rdmaCapable.Valid && rdmaCapable.Int64 == 1,
			"capabilities": capabilities,
			"collected_at": nullInt(collectedAt),
			"updated_at":   nullInt(updatedAt),
		})
	}
	return items, rows.Err()
}

func ListNodeDeviceLinks(sqlDB *sql.DB, nodeID string) ([]map[string]any, error) {
	rows, err := sqlDB.Query(`SELECT id, source_type, source_id, target_type, target_id, relation_type, distance_score, status, evidence_json, collected_at, updated_at FROM node_device_links WHERE node_id=? ORDER BY source_type, source_id, target_type, target_id, relation_type`, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, sourceType, sourceID, targetType, targetID, relationType, status string
		var distanceScore, collectedAt, updatedAt sql.NullInt64
		var evidenceJSON sql.NullString
		if err := rows.Scan(&id, &sourceType, &sourceID, &targetType, &targetID, &relationType, &distanceScore, &status, &evidenceJSON, &collectedAt, &updatedAt); err != nil {
			return nil, err
		}
		evidence, err := mapFromJSON(evidenceJSON)
		if err != nil {
			return nil, err
		}
		items = append(items, map[string]any{
			"id":             id,
			"source_type":    sourceType,
			"source_id":      sourceID,
			"target_type":    targetType,
			"target_id":      targetID,
			"relation_type":  relationType,
			"distance_score": int64PtrValue(nullableInt64Ptr(distanceScore)),
			"status":         status,
			"evidence":       evidence,
			"collected_at":   nullInt(collectedAt),
			"updated_at":     nullInt(updatedAt),
		})
	}
	return items, rows.Err()
}

func LatestNodeResourceAverages(sqlDB *sql.DB) (NodeResourceAverages, error) {
	rows, err := sqlDB.Query(`
SELECT cpu_usage_percent, memory_total_bytes, memory_used_bytes, disk_total_bytes, disk_used_bytes
FROM node_metrics metric
WHERE metric.id = (
  SELECT id FROM node_metrics
  WHERE node_id = metric.node_id
  ORDER BY collected_at DESC
  LIMIT 1
)`)
	if err != nil {
		return NodeResourceAverages{}, err
	}
	defer rows.Close()

	cpuTotal, cpuCount := 0.0, 0
	memoryTotal, memoryCount := 0.0, 0
	diskTotal, diskCount := 0.0, 0
	for rows.Next() {
		var cpu, memTotal, memUsed, diskTotalBytes, diskUsed sql.NullFloat64
		if err := rows.Scan(&cpu, &memTotal, &memUsed, &diskTotalBytes, &diskUsed); err != nil {
			continue
		}
		if cpu.Valid {
			cpuTotal += cpu.Float64
			cpuCount++
		}
		if memTotal.Valid && memUsed.Valid && memTotal.Float64 > 0 {
			memoryTotal += (memUsed.Float64 / memTotal.Float64) * 100
			memoryCount++
		}
		if diskTotalBytes.Valid && diskUsed.Valid && diskTotalBytes.Float64 > 0 {
			diskTotal += (diskUsed.Float64 / diskTotalBytes.Float64) * 100
			diskCount++
		}
	}
	if err := rows.Err(); err != nil {
		return NodeResourceAverages{}, err
	}
	return NodeResourceAverages{
		AvgCPUUsage:    roundedAveragePtr(cpuTotal, cpuCount),
		AvgMemoryUsage: roundedAveragePtr(memoryTotal, memoryCount),
		AvgDiskUsage:   roundedAveragePtr(diskTotal, diskCount),
	}, nil
}

func stringSliceFromJSON(value sql.NullString) ([]string, error) {
	if !value.Valid || strings.TrimSpace(value.String) == "" {
		return []string{}, nil
	}
	result := []string{}
	if err := json.Unmarshal([]byte(value.String), &result); err != nil {
		return nil, err
	}
	return result, nil
}

func mapFromJSON(value sql.NullString) (map[string]any, error) {
	if !value.Valid || strings.TrimSpace(value.String) == "" {
		return map[string]any{}, nil
	}
	result := map[string]any{}
	if err := json.Unmarshal([]byte(value.String), &result); err != nil {
		return nil, err
	}
	return result, nil
}

func NodeSummaryByID(sqlDB *sql.DB, nodeID string) (NodeSummaryRecord, bool, error) {
	var item NodeSummaryRecord
	var ip sql.NullString
	err := sqlDB.QueryRow(`SELECT id, name, status, ip FROM nodes WHERE id = ?`, nodeID).Scan(&item.ID, &item.Name, &item.Status, &ip)
	if err == sql.ErrNoRows {
		return NodeSummaryRecord{}, false, nil
	}
	if err != nil {
		return NodeSummaryRecord{}, false, err
	}
	item.IP = nullString(ip)
	return item, true, nil
}

func NodeRoleByID(sqlDB *sql.DB, nodeID string) (string, bool, error) {
	var role string
	err := sqlDB.QueryRow(`SELECT node_role FROM nodes WHERE id = ?`, nodeID).Scan(&role)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return role, true, nil
}

func ListNodeAccelerators(sqlDB *sql.DB, nodeID string) ([]NodeAcceleratorRecord, error) {
	rows, err := sqlDB.Query(`SELECT a.id, a.type, a.vendor, a.model, a.device_index, a.uuid, a.memory_total_bytes, a.pci_bus_id, a.numa_node, a.vbios_version, a.compute_mode, a.mig_mode, a.topology_json, a.driver_version, a.runtime_version, am.utilization_percent, am.memory_used_bytes, am.temperature_celsius, am.power_watts, am.fan_speed_percent, am.power_limit_watts, am.energy_joules FROM accelerators a LEFT JOIN accelerator_metrics am ON am.id = (SELECT id FROM accelerator_metrics WHERE accelerator_id=a.id ORDER BY collected_at DESC LIMIT 1) WHERE a.node_id=? ORDER BY a.device_index`, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []NodeAcceleratorRecord{}
	for rows.Next() {
		var item NodeAcceleratorRecord
		var vendor, model, uuid, pciBusID, vbiosVersion, computeMode, migMode, topologyJSON, driver, runtime sql.NullString
		var deviceIndex, memoryTotal, numaNode, memoryUsed sql.NullInt64
		var utilization, temperature, power, fanSpeed, powerLimit, energy sql.NullFloat64
		if err := rows.Scan(
			&item.ID,
			&item.Type,
			&vendor,
			&model,
			&deviceIndex,
			&uuid,
			&memoryTotal,
			&pciBusID,
			&numaNode,
			&vbiosVersion,
			&computeMode,
			&migMode,
			&topologyJSON,
			&driver,
			&runtime,
			&utilization,
			&memoryUsed,
			&temperature,
			&power,
			&fanSpeed,
			&powerLimit,
			&energy,
		); err != nil {
			return nil, err
		}
		item.Vendor = nullString(vendor)
		item.Model = nullString(model)
		item.DeviceIndex = nullableInt64Ptr(deviceIndex)
		item.UUID = nullString(uuid)
		item.MemoryTotalBytes = nullableInt64Ptr(memoryTotal)
		item.PCIBusID = nullString(pciBusID)
		item.NUMANode = nullableInt64Ptr(numaNode)
		item.VBIOSVersion = nullString(vbiosVersion)
		item.ComputeMode = nullString(computeMode)
		item.MIGMode = nullString(migMode)
		item.Topology = map[string]any{}
		if topologyJSON.Valid && strings.TrimSpace(topologyJSON.String) != "" {
			if err := json.Unmarshal([]byte(topologyJSON.String), &item.Topology); err != nil {
				return nil, err
			}
		}
		item.MemoryUsedBytes = nullableInt64Ptr(memoryUsed)
		item.UtilizationPercent = nullableFloat64Ptr(utilization)
		item.TemperatureCelsius = nullableFloat64Ptr(temperature)
		item.PowerWatts = nullableFloat64Ptr(power)
		item.FanSpeedPercent = nullableFloat64Ptr(fanSpeed)
		item.PowerLimitWatts = nullableFloat64Ptr(powerLimit)
		item.EnergyJoules = nullableFloat64Ptr(energy)
		item.DriverVersion = nullString(driver)
		item.RuntimeVersion = nullString(runtime)
		items = append(items, item)
	}
	return items, rows.Err()
}

func ListNodeDiagnostics(sqlDB *sql.DB, nodeID string) ([]NodeDiagnosticRecord, error) {
	rows, err := sqlDB.Query(`SELECT check_key, status, severity, message, raw_json, checked_at FROM node_diagnostics WHERE node_id=? ORDER BY checked_at DESC`, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []NodeDiagnosticRecord{}
	for rows.Next() {
		var item NodeDiagnosticRecord
		var rawJSON sql.NullString
		if err := rows.Scan(&item.Key, &item.Status, &item.Severity, &item.Message, &rawJSON, &item.CheckedAt); err != nil {
			return nil, err
		}
		item.Raw = map[string]any{}
		if rawJSON.Valid && strings.TrimSpace(rawJSON.String) != "" {
			_ = json.Unmarshal([]byte(rawJSON.String), &item.Raw)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanNodeRecord(scanner interface{ Scan(dest ...any) error }) (NodeRecord, error) {
	var item NodeRecord
	var hostname, ip, osValue, osVersion, arch, k3sNodeName, agentVersion, agentTokenHash sql.NullString
	var lastHeartbeatAt, joinedAt, isolatedAt sql.NullInt64
	var isolationReason, isolatedBy sql.NullString
	if err := scanner.Scan(
		&item.ID,
		&item.Name,
		&hostname,
		&ip,
		&osValue,
		&osVersion,
		&arch,
		&item.NodeType,
		&item.NodeRole,
		&item.Status,
		&item.LabelsJSON,
		&k3sNodeName,
		&item.K8sReady,
		&agentVersion,
		&item.AgentOnline,
		&agentTokenHash,
		&lastHeartbeatAt,
		&joinedAt,
		&item.SchedulingState,
		&isolationReason,
		&isolatedAt,
		&isolatedBy,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return NodeRecord{}, err
	}
	item.Hostname = nullString(hostname)
	item.IP = nullString(ip)
	item.OS = nullString(osValue)
	item.OSVersion = nullString(osVersion)
	item.Arch = nullString(arch)
	item.K8sNodeName = nullString(k3sNodeName)
	item.AgentVersion = nullString(agentVersion)
	item.AgentTokenHash = nullString(agentTokenHash)
	item.LastHeartbeatAt = nullableInt64Ptr(lastHeartbeatAt)
	item.JoinedAt = nullableInt64Ptr(joinedAt)
	item.IsolationReason = nullString(isolationReason)
	item.IsolatedAt = nullableInt64Ptr(isolatedAt)
	item.IsolatedBy = nullString(isolatedBy)
	return item, nil
}

func nullableInt64Ptr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}

func nullableFloat64Ptr(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	result := value.Float64
	return &result
}

func roundedAveragePtr(total float64, count int) *float64 {
	if count == 0 {
		return nil
	}
	value := float64(int((total/float64(count))*10)) / 10
	return &value
}
