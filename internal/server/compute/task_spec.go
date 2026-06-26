package compute

import (
	"fmt"
	"path"
	"strconv"
	"strings"
)

const DefaultGPURuntimeResourceName = "nvidia.com/gpu"

func TaskCPU(resource map[string]any) string {
	cores := intValue(firstNonNil(resource["cpu"], resource["cpu_cores"], resource["cpu_core"]))
	if cores <= 0 {
		cores = 1
	}
	return strconv.FormatInt(cores, 10)
}

func TaskMemory(resource map[string]any) string {
	if raw := stringValue(firstNonNil(resource["memory"], resource["memory_limit"])); raw != "" {
		return raw
	}
	gb := intValue(firstNonNil(resource["memory_gb"], resource["memoryGi"]))
	if gb <= 0 {
		gb = 4
	}
	return fmt.Sprintf("%dGi", gb)
}

func TaskGPUCount(resource map[string]any) int64 {
	deviceType := strings.ToLower(stringValue(resource["device_type"]))
	if deviceType != "gpu" {
		return 0
	}
	return intValue(firstNonNil(resource["gpu_count"], resource["accelerator_count"], 1))
}

func TaskGPUResourceName(resource map[string]any) string {
	if TaskGPUCount(resource) <= 0 {
		return ""
	}
	name := strings.TrimSpace(stringValue(firstNonNil(
		resource["gpu_runtime_resource_name"],
		resource["runtime_resource_name"],
		resource["resource_name"],
	)))
	if name == "" {
		return DefaultGPURuntimeResourceName
	}
	return name
}

func TaskVolumes(params map[string]any) []map[string]any {
	inputPath := stringValue(params["input_source"])
	outputPath := stringValue(params["output_dir"])
	volumes := []map[string]any{}
	if inputPath != "" && strings.HasPrefix(inputPath, "/") {
		volumes = append(volumes, map[string]any{"name": "task-input", "host_path": path.Clean(inputPath), "mount_path": path.Clean(inputPath)})
	}
	if outputPath != "" && strings.HasPrefix(outputPath, "/") {
		volumes = append(volumes, map[string]any{"name": "task-output", "host_path": path.Clean(outputPath), "mount_path": path.Clean(outputPath)})
	}
	return volumes
}

func CompactLines(lines []string) []string {
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			result = append(result, line)
		}
	}
	return result
}

type NodeSelectorInput struct {
	NodeID            string
	SchedulerNodeName string
	K3sNodeName       string
	Hostname          string
	Name              string
}

type NodeSelectorRecord struct {
	NodeID          string
	SchedulerStatus map[string]any
	K3sNodeName     string
	Hostname        string
	Name            string
}

func TaskNodeSelector(input NodeSelectorInput) string {
	for _, candidate := range []string{
		input.SchedulerNodeName,
		input.K3sNodeName,
		input.Hostname,
		input.Name,
		input.NodeID,
	} {
		if value := strings.TrimSpace(candidate); value != "" {
			return value
		}
	}
	return ""
}

func TaskNodeSelectorForNode(record NodeSelectorRecord) string {
	return TaskNodeSelector(NodeSelectorInput{
		NodeID:            record.NodeID,
		SchedulerNodeName: stringValue(record.SchedulerStatus["node_name"]),
		K3sNodeName:       record.K3sNodeName,
		Hostname:          record.Hostname,
		Name:              record.Name,
	})
}
