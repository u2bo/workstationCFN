package collector

import (
	"encoding/json"
	"net"
	"runtime"
	"strings"
	"testing"
)

func TestSelectPrimaryIPSkipsVirtualTestingAndLoopbackAddresses(t *testing.T) {
	got := selectPrimaryIP([]ipCandidate{
		{name: "Loopback Pseudo-Interface 1", flags: net.FlagUp | net.FlagLoopback, ip: net.ParseIP("127.0.0.1")},
		{name: "vEthernet (Default Switch)", flags: net.FlagUp, ip: net.ParseIP("198.18.0.1")},
		{name: "VMware Network Adapter VMnet8", flags: net.FlagUp, ip: net.ParseIP("172.16.231.1")},
		{name: "以太网", flags: net.FlagUp, ip: net.ParseIP("192.168.31.28")},
	})
	if got != "192.168.31.28" {
		t.Fatalf("expected physical LAN IP to win, got %q", got)
	}
}

func TestFormatWindowsOSVersionUsesCIMFieldsWithoutLocalizedMojibake(t *testing.T) {
	got := formatWindowsOSVersion("Microsoft Windows 11 Pro\r\n10.0.22000.2538\r\n")
	if got != "Microsoft Windows 11 Pro 10.0.22000.2538" {
		t.Fatalf("unexpected Windows version: %q", got)
	}
	if strings.Contains(got, "�") || strings.Contains(got, "[") {
		t.Fatalf("Windows version should not include localized cmd.exe mojibake, got %q", got)
	}
}

func TestParseWindowsResourceMetrics(t *testing.T) {
	cpu, ok := parseWindowsCPU("37\r\n")
	if !ok || cpu != 37 {
		t.Fatalf("unexpected CPU parse result cpu=%v ok=%v", cpu, ok)
	}
	total, used, ok := parseWindowsMemory(`{"TotalVisibleMemorySize":16777216,"FreePhysicalMemory":4194304}`)
	if !ok || total != 16777216*1024 || used != (16777216-4194304)*1024 {
		t.Fatalf("unexpected memory parse total=%v used=%v ok=%v", total, used, ok)
	}
	diskTotal, diskUsed, ok := parseWindowsDisk(`{"Size":512000,"FreeSpace":128000}`)
	if !ok || diskTotal != 512000 || diskUsed != 384000 {
		t.Fatalf("unexpected disk parse total=%v used=%v ok=%v", diskTotal, diskUsed, ok)
	}
}

func TestPayloadIncludesNetworkCounters(t *testing.T) {
	payload := Payload("node_1")
	if _, ok := payload["network"]; !ok {
		t.Fatalf("expected network metrics in payload: %+v", payload)
	}
}

func TestSummarizeNetworkCountersSkipsLoopback(t *testing.T) {
	got := SummarizeNetworkCounters([]NetworkInterfaceSample{
		{Name: "lo", Status: "up", RxBytes: 100, TxBytes: 200},
		{Name: "ens3", Status: "up", RxBytes: 1000, TxBytes: 2000},
	})
	if got.RxBytes != 1000 || got.TxBytes != 2000 || got.PrimaryInterface != "ens3" {
		t.Fatalf("unexpected network summary: %+v", got)
	}
}

func TestParseNvidiaSmiIncludesTopologyAndEnergyFields(t *testing.T) {
	raw := "0, GPU-1, NVIDIA RTX 4090, 00000000:65:00.0, 24576, 4096, 68, 72, 260, 450, 42, 555.42, 95.02, Default"
	items := parseNvidiaSmiCSV(raw)
	if len(items) != 1 {
		t.Fatalf("expected one NVIDIA GPU, got %+v", items)
	}
	item := items[0]
	if item["pci_bus_id"] != "00000000:65:00.0" || item["fan_speed_percent"].(float64) != 42 || item["power_limit_watts"].(float64) != 450 {
		t.Fatalf("extended topology/energy fields missing: %+v", item)
	}
	if item["driver_version"] != "555.42" || item["vbios_version"] != "95.02" || item["compute_mode"] != "Default" {
		t.Fatalf("unexpected NVIDIA metadata: %+v", item)
	}
}

func TestParseNvidiaSmiOmitsUnsupportedOptionalEnergyFields(t *testing.T) {
	raw := "0, GPU-1, NVIDIA RTX 4090, 00000000:65:00.0, 24576, 4096, 68, 72, 260, N/A, N/A, 555.42, 95.02, Default"
	items := parseNvidiaSmiCSV(raw)
	if len(items) != 1 {
		t.Fatalf("expected one NVIDIA GPU, got %+v", items)
	}
	if _, ok := items[0]["power_limit_watts"]; ok {
		t.Fatalf("unsupported power_limit_watts should be omitted: %+v", items[0])
	}
	if _, ok := items[0]["fan_speed_percent"]; ok {
		t.Fatalf("unsupported fan_speed_percent should be omitted: %+v", items[0])
	}
}

func TestParseLscpuJSONBuildsNUMANodes(t *testing.T) {
	raw := `{"lscpu":[{"field":"NUMA node(s):","data":"2"},{"field":"NUMA node0 CPU(s):","data":"0-15"},{"field":"NUMA node1 CPU(s):","data":"16-31"}]}`
	got := parseLscpuJSON(raw)
	if len(got) != 2 {
		t.Fatalf("expected two NUMA nodes, got %+v", got)
	}
	if got[0].ID != 0 || got[0].CPUs != "0-15" || got[1].ID != 1 || got[1].CPUs != "16-31" {
		t.Fatalf("unexpected NUMA nodes: %+v", got)
	}
}

func TestParseLspciDeviceIncludesPCIBusAndNUMA(t *testing.T) {
	raw := "Slot:\t00000000:65:00.0\nClass:\tVGA compatible controller\nVendor:\tNVIDIA Corporation\nDevice:\tAD102\nNUMANode:\t1\n\nSlot:\t00000000:b1:00.0\nClass:\tEthernet controller\nVendor:\tMellanox Technologies\nDevice:\tConnectX-6\nNUMANode:\t0\n"
	got := parseLspciMachineReadable(raw)
	if len(got) != 2 {
		t.Fatalf("expected two PCIe devices, got %+v", got)
	}
	if got[0].PCIBusID != "00000000:65:00.0" || got[0].NUMANode == nil || *got[0].NUMANode != 1 || got[1].Class != "Ethernet controller" {
		t.Fatalf("unexpected PCIe devices: %+v", got)
	}
}

func TestHardwareTopologyUnsupportedOnNonLinuxHasExplicitStatus(t *testing.T) {
	if runtime.GOOS == "linux" {
		t.Skip("non-Linux fallback is verified on Windows builds")
	}
	got := HardwareTopology("node_1", "test-version")
	if got.NodeID != "node_1" || got.Status != "unsupported" || got.Capabilities["hardware_topology"] != "unsupported" {
		t.Fatalf("unexpected unsupported topology snapshot: %+v", got)
	}
}

func TestNetworkInterfaceSampleUsesSnakeCaseJSONFields(t *testing.T) {
	raw, err := json.Marshal(NetworkInterfaceSample{Name: "eth0", PCIBusID: "00000000:b1:00.0", RxBytes: 1, TxBytes: 2})
	if err != nil {
		t.Fatalf("marshal network interface sample: %v", err)
	}
	text := string(raw)
	if !strings.Contains(text, `"pci_bus_id"`) || !strings.Contains(text, `"rx_bytes"`) || strings.Contains(text, `"PCIBusID"`) {
		t.Fatalf("network interface JSON should use snake_case fields: %s", text)
	}
}

func TestParseAscendNPUInfo(t *testing.T) {
	raw := `
| NPU     Name        Health   Power(W) Temp(C) HBM-Usage(MB) AICore(%) |
| 0       910B        OK       80       45      1024/32768    12         |
`
	items := parseAscendNPUInfo(raw)
	if len(items) != 1 {
		t.Fatalf("expected one Ascend NPU, got %+v", items)
	}
	item := items[0]
	if item["type"] != "npu" || item["vendor"] != "Huawei" || item["model"] != "Ascend 910B" {
		t.Fatalf("unexpected NPU identity: %+v", item)
	}
	if item["memory_total_bytes"].(float64) != 32768*1024*1024 || item["memory_used_bytes"].(float64) != 1024*1024*1024 {
		t.Fatalf("unexpected NPU memory values: %+v", item)
	}
	if item["utilization_percent"].(float64) != 12 || item["temperature_celsius"].(float64) != 45 || item["power_watts"].(float64) != 80 {
		t.Fatalf("unexpected NPU metrics: %+v", item)
	}
}
