//go:build linux

package collector

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

func HardwareTopology(nodeID, collectorVersion string) HardwareTopologySnapshot {
	snapshot := baseHardwareTopology(nodeID, collectorVersion, "failed")
	snapshot.NetworkInterfaces = NetworkInterfaces()
	successes := 0
	failures := 0

	if raw, err := runTopologyCommand("lscpu", "-J"); err == nil {
		snapshot.NUMANodes = parseLscpuJSON(raw)
		snapshot.Raw["lscpu"] = truncateTopologyRaw(raw)
		snapshot.Capabilities["numa"] = "ok"
		successes++
	} else {
		snapshot.Capabilities["numa"] = topologyCapabilityError(err)
		failures++
	}

	if raw, err := runTopologyCommand("lspci", "-vmm"); err == nil {
		snapshot.PCIeDevices = parseLspciMachineReadable(raw)
		snapshot.Raw["lspci"] = truncateTopologyRaw(raw)
		snapshot.Capabilities["pcie"] = "ok"
		successes++
	} else {
		snapshot.Capabilities["pcie"] = topologyCapabilityError(err)
		failures++
	}

	snapshot.DeviceLinks = buildTopologyDeviceLinks(Accelerators(), snapshot.NetworkInterfaces, snapshot.PCIeDevices)
	snapshot.Capabilities["network_interfaces"] = "ok"
	snapshot.Status = topologyStatus(successes, failures)
	return snapshot
}

func runTopologyCommand(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, name, args...).Output()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", ctx.Err()
	}
	if err != nil {
		return "", err
	}
	return string(output), nil
}

func topologyCapabilityError(err error) string {
	if err == nil {
		return "ok"
	}
	var pathErr *exec.Error
	if errors.As(err, &pathErr) {
		return "command_missing"
	}
	return "failed"
}

func truncateTopologyRaw(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) <= 65536 {
		return raw
	}
	return raw[:65536]
}
