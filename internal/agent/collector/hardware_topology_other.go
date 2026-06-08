//go:build !linux

package collector

func HardwareTopology(nodeID, collectorVersion string) HardwareTopologySnapshot {
	snapshot := baseHardwareTopology(nodeID, collectorVersion, "unsupported")
	snapshot.Capabilities["hardware_topology"] = "unsupported"
	snapshot.Capabilities["network_interfaces"] = "basic"
	snapshot.NetworkInterfaces = NetworkInterfaces()
	return snapshot
}
