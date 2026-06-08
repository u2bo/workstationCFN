package nodes

func NodeMetricMap(record NodeMetricRecord, ok bool) map[string]any {
	if !ok {
		return map[string]any{}
	}
	return map[string]any{
		"cpu":              float64PtrValue(record.CPUUsagePercent),
		"mem_total":        int64PtrValue(record.MemoryTotalBytes),
		"mem_used":         int64PtrValue(record.MemoryUsedBytes),
		"disk_total":       int64PtrValue(record.DiskTotalBytes),
		"disk_used":        int64PtrValue(record.DiskUsedBytes),
		"network_rx_bytes": int64PtrValue(record.NetworkRxBytes),
		"network_tx_bytes": int64PtrValue(record.NetworkTxBytes),
	}
}

func NodeAcceleratorRecordMap(record NodeAcceleratorRecord) map[string]any {
	return map[string]any{
		"id":                  record.ID,
		"type":                record.Type,
		"vendor":              record.Vendor,
		"model":               record.Model,
		"device_index":        int64PtrValue(record.DeviceIndex),
		"uuid":                record.UUID,
		"memory_total_bytes":  int64PtrValue(record.MemoryTotalBytes),
		"memory_used_bytes":   int64PtrValue(record.MemoryUsedBytes),
		"pci_bus_id":          record.PCIBusID,
		"numa_node":           int64PtrValue(record.NUMANode),
		"vbios_version":       record.VBIOSVersion,
		"compute_mode":        record.ComputeMode,
		"mig_mode":            record.MIGMode,
		"topology":            record.Topology,
		"utilization_percent": float64PtrValue(record.UtilizationPercent),
		"temperature_celsius": float64PtrValue(record.TemperatureCelsius),
		"power_watts":         float64PtrValue(record.PowerWatts),
		"fan_speed_percent":   float64PtrValue(record.FanSpeedPercent),
		"power_limit_watts":   float64PtrValue(record.PowerLimitWatts),
		"energy_joules":       float64PtrValue(record.EnergyJoules),
		"driver_version":      record.DriverVersion,
		"runtime_version":     record.RuntimeVersion,
	}
}

func NodeDiagnosticRecordMap(record NodeDiagnosticRecord) map[string]any {
	item := map[string]any{
		"key":        record.Key,
		"name":       record.Key,
		"status":     record.Status,
		"severity":   record.Severity,
		"message":    record.Message,
		"checked_at": isoMillis(record.CheckedAt),
	}
	if len(record.Raw) > 0 {
		item["raw"] = record.Raw
	}
	return item
}

func int64PtrValue(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func float64PtrValue(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}
