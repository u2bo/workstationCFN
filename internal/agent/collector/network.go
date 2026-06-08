package collector

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type NetworkInterfaceSample struct {
	Name             string         `json:"name"`
	MACAddress       string         `json:"mac_address,omitempty"`
	IPs              []string       `json:"ips,omitempty"`
	Status           string         `json:"status"`
	SpeedMbps        int64          `json:"speed_mbps,omitempty"`
	Duplex           string         `json:"duplex,omitempty"`
	MTU              int64          `json:"mtu,omitempty"`
	Driver           string         `json:"driver,omitempty"`
	PCIBusID         string         `json:"pci_bus_id,omitempty"`
	NUMANode         *int64         `json:"numa_node,omitempty"`
	RxBytes          int64          `json:"rx_bytes,omitempty"`
	TxBytes          int64          `json:"tx_bytes,omitempty"`
	RDMACapable      bool           `json:"rdma_capable,omitempty"`
	Capabilities     map[string]any `json:"capabilities,omitempty"`
	CollectionStatus string         `json:"collection_status,omitempty"`
}

type NetworkCounterSummary struct {
	RxBytes          int64
	TxBytes          int64
	PrimaryInterface string
}

func NetworkInterfaces() []NetworkInterfaceSample {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	items := make([]NetworkInterfaceSample, 0, len(ifaces))
	for _, iface := range ifaces {
		item := NetworkInterfaceSample{
			Name:             iface.Name,
			MACAddress:       iface.HardwareAddr.String(),
			Status:           interfaceStatus(iface.Flags),
			MTU:              int64(iface.MTU),
			Capabilities:     map[string]any{},
			CollectionStatus: "ok",
		}
		for _, addr := range interfaceAddresses(iface) {
			item.IPs = append(item.IPs, addr)
		}
		enrichNetworkInterface(&item)
		items = append(items, item)
	}
	return items
}

func NetworkCounters() map[string]any {
	summary := SummarizeNetworkCounters(NetworkInterfaces())
	return map[string]any{
		"rx_bytes":          summary.RxBytes,
		"tx_bytes":          summary.TxBytes,
		"primary_interface": summary.PrimaryInterface,
	}
}

func SummarizeNetworkCounters(items []NetworkInterfaceSample) NetworkCounterSummary {
	var summary NetworkCounterSummary
	for _, item := range items {
		if shouldSkipNetworkSummaryInterface(item) {
			continue
		}
		summary.RxBytes += item.RxBytes
		summary.TxBytes += item.TxBytes
		if summary.PrimaryInterface == "" {
			summary.PrimaryInterface = item.Name
		}
	}
	return summary
}

func shouldSkipNetworkSummaryInterface(item NetworkInterfaceSample) bool {
	name := strings.ToLower(strings.TrimSpace(item.Name))
	if name == "" || name == "lo" || strings.Contains(name, "loopback") {
		return true
	}
	if isLikelyVirtualInterface(name) {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(item.Status), "down")
}

func interfaceStatus(flags net.Flags) string {
	if flags&net.FlagUp == 0 {
		return "down"
	}
	return "up"
}

func interfaceAddresses(iface net.Interface) []string {
	addrs, err := iface.Addrs()
	if err != nil {
		return nil
	}
	values := []string{}
	for _, addr := range addrs {
		switch typed := addr.(type) {
		case *net.IPNet:
			values = append(values, typed.IP.String())
		case *net.IPAddr:
			values = append(values, typed.IP.String())
		}
	}
	return values
}

func enrichNetworkInterface(item *NetworkInterfaceSample) {
	if item == nil {
		return
	}
	if runtime.GOOS != "linux" {
		return
	}
	base := filepath.Join("/sys/class/net", item.Name)
	item.RxBytes = readInt64File(filepath.Join(base, "statistics", "rx_bytes"))
	item.TxBytes = readInt64File(filepath.Join(base, "statistics", "tx_bytes"))
	if speed := readInt64File(filepath.Join(base, "speed")); speed > 0 {
		item.SpeedMbps = speed
	}
	if duplex := readStringFile(filepath.Join(base, "duplex")); duplex != "" {
		item.Duplex = duplex
	}
	if busID, numaNode := linuxNetworkDeviceIdentity(base); busID != "" {
		item.PCIBusID = busID
		item.NUMANode = numaNode
	}
}

func linuxNetworkDeviceIdentity(base string) (string, *int64) {
	device, err := filepath.EvalSymlinks(filepath.Join(base, "device"))
	if err != nil {
		return "", nil
	}
	busID := filepath.Base(device)
	var numaNode *int64
	if value := readInt64File(filepath.Join(device, "numa_node")); value >= 0 {
		copyValue := value
		numaNode = &copyValue
	}
	return busID, numaNode
}

func readInt64File(path string) int64 {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	value, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		return 0
	}
	return value
}

func readStringFile(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}
