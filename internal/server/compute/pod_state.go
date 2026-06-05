package compute

import (
	"encoding/json"
	"strconv"
	"strings"
)

type PodSnapshot struct {
	PodName                 string
	Phase                   string
	Reason                  string
	Message                 string
	Ready                   bool
	RestartCount            int64
	CPUUsagePercent         float64
	MemoryUsedBytes         int64
	AcceleratorUsagePercent float64
}

func ParsePodJSON(raw []byte) (PodSnapshot, bool) {
	var payload struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Status struct {
				Conditions []struct {
					Type    string `json:"type"`
					Status  string `json:"status"`
					Reason  string `json:"reason"`
					Message string `json:"message"`
				} `json:"conditions"`
				Phase             string `json:"phase"`
				ContainerStatuses []struct {
					Ready        bool  `json:"ready"`
					RestartCount int64 `json:"restartCount"`
					State        struct {
						Waiting *struct {
							Reason  string `json:"reason"`
							Message string `json:"message"`
						} `json:"waiting"`
					} `json:"state"`
				} `json:"containerStatuses"`
			} `json:"status"`
		} `json:"items"`
	}
	if json.Unmarshal(raw, &payload) != nil || len(payload.Items) == 0 {
		return PodSnapshot{}, false
	}
	pod := payload.Items[0]
	snapshot := PodSnapshot{PodName: pod.Metadata.Name, Phase: pod.Status.Phase}
	for _, condition := range pod.Status.Conditions {
		if condition.Type == "PodScheduled" && strings.EqualFold(condition.Status, "False") {
			snapshot.Reason = condition.Reason
			snapshot.Message = condition.Message
			break
		}
	}
	if len(pod.Status.ContainerStatuses) == 0 {
		return snapshot, true
	}
	snapshot.Ready = true
	for _, status := range pod.Status.ContainerStatuses {
		snapshot.Ready = snapshot.Ready && status.Ready
		snapshot.RestartCount += status.RestartCount
		if status.State.Waiting != nil && snapshot.Reason == "" {
			snapshot.Reason = status.State.Waiting.Reason
			snapshot.Message = status.State.Waiting.Message
		}
	}
	if !snapshot.Ready && snapshot.Reason == "" {
		for _, condition := range pod.Status.Conditions {
			if condition.Type == "Ready" && strings.EqualFold(condition.Status, "False") {
				snapshot.Reason = condition.Reason
				snapshot.Message = condition.Message
				break
			}
		}
	}
	return snapshot, true
}

func MergeTopMetrics(snapshot *PodSnapshot, raw string) {
	fields := strings.Fields(strings.TrimSpace(raw))
	if len(fields) < 3 {
		return
	}
	snapshot.CPUUsagePercent = parseKubernetesCPU(fields[1])
	snapshot.MemoryUsedBytes = parseKubernetesMemory(fields[2])
}

func parseKubernetesCPU(value string) float64 {
	value = strings.TrimSpace(value)
	if strings.HasSuffix(value, "m") {
		number := floatValue(strings.TrimSuffix(value, "m"))
		return number / 10
	}
	return floatValue(value) * 100
}

func parseKubernetesMemory(value string) int64 {
	value = strings.TrimSpace(value)
	units := []struct {
		suffix string
		scale  int64
	}{
		{"Ki", 1024},
		{"Mi", 1024 * 1024},
		{"Gi", 1024 * 1024 * 1024},
		{"K", 1000},
		{"M", 1000 * 1000},
		{"G", 1000 * 1000 * 1000},
	}
	for _, unit := range units {
		if strings.HasSuffix(value, unit.suffix) {
			return int64(floatValue(strings.TrimSuffix(value, unit.suffix))) * unit.scale
		}
	}
	return int64(floatValue(value))
}

func floatValue(value string) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0
	}
	return parsed
}
