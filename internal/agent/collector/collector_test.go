package collector

import (
	"net"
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
