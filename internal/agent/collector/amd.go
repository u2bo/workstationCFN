package collector

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

const amdRuntimeResourceName = "amd.com/gpu"

func amdGPU() []map[string]any {
	for _, args := range [][]string{
		{"metric", "--json"},
		{"static", "--json"},
		{"list", "--json"},
	} {
		output, err := exec.Command("amd-smi", args...).Output()
		if err != nil {
			continue
		}
		if items := parseAmdSmiJSON(string(output)); len(items) > 0 {
			return items
		}
	}
	output, err := exec.Command("rocm-smi", "--showproductname", "--showbus", "--showmeminfo", "vram", "--showuse", "--showtemp", "--showpower", "--showuniqueid").Output()
	if err != nil {
		return []map[string]any{}
	}
	return parseRocmSmiText(string(output))
}

func parseAmdSmiJSON(raw string) []map[string]any {
	var payload any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return []map[string]any{}
	}
	records := amdGPURecords(payload)
	items := make([]map[string]any, 0, len(records))
	for _, record := range records {
		item, ok := amdGPUItemFromRecord(record)
		if ok {
			items = append(items, item)
		}
	}
	return items
}

func amdGPURecords(value any) []map[string]any {
	switch typed := value.(type) {
	case []any:
		return amdMapRecords(typed)
	case map[string]any:
		for _, key := range []string{"gpu_data", "gpus", "GPUs", "cards", "card_data", "data"} {
			if records := amdGPURecords(typed[key]); len(records) > 0 {
				return records
			}
		}
		if _, ok := typed["gpu"]; ok {
			return []map[string]any{typed}
		}
		if _, ok := typed["asic"]; ok {
			return []map[string]any{typed}
		}
		if _, ok := typed["vram"]; ok {
			return []map[string]any{typed}
		}
	}
	return nil
}

func amdMapRecords(values []any) []map[string]any {
	records := []map[string]any{}
	for _, value := range values {
		if record, ok := value.(map[string]any); ok {
			records = append(records, record)
		}
	}
	return records
}

func amdGPUItemFromRecord(record map[string]any) (map[string]any, bool) {
	model := firstAmdString(record,
		[]string{"model"},
		[]string{"market_name"},
		[]string{"product_name"},
		[]string{"card_series"},
		[]string{"asic", "market_name"},
		[]string{"asic", "product_name"},
		[]string{"static", "asic", "market_name"},
	)
	index := firstAmdNumber(record,
		[]string{"gpu"},
		[]string{"gpu_index"},
		[]string{"device_index"},
		[]string{"index"},
	)
	if model == "" && index == 0 && firstAmdString(record, []string{"uuid"}, []string{"unique_id"}) == "" {
		return nil, false
	}
	item := amdBaseItem(index)
	setStringField(item, "model", model)
	setStringField(item, "uuid", firstAmdString(record, []string{"uuid"}, []string{"unique_id"}, []string{"uniqueId"}))
	setStringField(item, "pci_bus_id", firstAmdString(record, []string{"pci_bus_id"}, []string{"bdf"}, []string{"bus", "bdf"}, []string{"pci", "bus_id"}))
	setNumberField(item, "memory_total_bytes", firstAmdBytes(record, []string{"memory_total_bytes"}, []string{"vram", "size"}, []string{"vram", "total"}, []string{"memory", "total"}))
	setNumberField(item, "memory_used_bytes", firstAmdBytes(record, []string{"memory_used_bytes"}, []string{"vram", "used"}, []string{"memory", "used"}))
	setNumberField(item, "utilization_percent", firstAmdNumber(record, []string{"utilization_percent"}, []string{"metric", "gfx_activity"}, []string{"usage", "gpu"}, []string{"gpu_utilization"}))
	setNumberField(item, "temperature_celsius", firstAmdNumber(record, []string{"temperature_celsius"}, []string{"metric", "temperature_edge"}, []string{"temperature", "edge"}, []string{"temp"}))
	setNumberField(item, "power_watts", firstAmdNumber(record, []string{"power_watts"}, []string{"metric", "average_socket_power"}, []string{"power", "average_socket"}, []string{"power"}))
	setNumberField(item, "power_limit_watts", firstAmdNumber(record,
		[]string{"power_limit_watts"},
		[]string{"power_limit"},
		[]string{"power_cap"},
		[]string{"metric", "power_limit"},
		[]string{"metric", "power_cap"},
		[]string{"metric", "socket_power_limit"},
		[]string{"power", "limit"},
		[]string{"power", "cap"},
	))
	setNumberField(item, "fan_speed_percent", firstAmdNumber(record,
		[]string{"fan_speed_percent"},
		[]string{"fan_speed"},
		[]string{"fan"},
		[]string{"metric", "fan_speed_percent"},
		[]string{"metric", "fan_speed"},
		[]string{"metric", "fan"},
	))
	setStringField(item, "driver_version", amdDriverVersion(record))
	setStringField(item, "runtime_version", amdRuntimeVersion(record))
	return item, true
}

func parseRocmSmiText(raw string) []map[string]any {
	byIndex := map[int]map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		index, key, value, ok := parseRocmSmiLine(line)
		if !ok {
			continue
		}
		if byIndex[index] == nil {
			byIndex[index] = map[string]string{}
		}
		byIndex[index][strings.ToLower(key)] = value
	}
	items := []map[string]any{}
	for index, fields := range byIndex {
		item := amdBaseItem(float64(index))
		setStringField(item, "model", firstRocmField(fields, "card series", "card model", "product name"))
		setStringField(item, "uuid", firstRocmField(fields, "unique id", "gpu unique id"))
		setStringField(item, "pci_bus_id", firstRocmField(fields, "pci bus", "pci bus id", "bus"))
		setNumberField(item, "memory_total_bytes", parseAmdSize(firstRocmField(fields, "vram total memory (b)", "vram total memory", "total memory")))
		setNumberField(item, "memory_used_bytes", parseAmdSize(firstRocmField(fields, "vram total used memory (b)", "vram total used memory", "used memory")))
		setNumberField(item, "utilization_percent", parseAmdNumber(firstRocmField(fields, "gpu use (%)", "gpu use")))
		setNumberField(item, "temperature_celsius", parseAmdNumber(firstRocmField(fields, "temperature (sensor edge) (c)", "temperature (edge) (c)", "temperature")))
		setNumberField(item, "power_watts", parseAmdNumber(firstRocmField(fields, "average graphics package power (w)", "average socket power (w)", "power")))
		setNumberField(item, "power_limit_watts", parseAmdNumber(firstRocmField(fields, "power cap (w)", "power cap", "power limit (w)", "power limit")))
		setNumberField(item, "fan_speed_percent", parseAmdNumber(firstRocmField(fields, "fan speed (%)", "fan speed", "fan")))
		items = append(items, item)
	}
	return items
}

func parseRocmSmiLine(line string) (int, string, string, bool) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "GPU[") {
		return 0, "", "", false
	}
	closeIndex := strings.Index(line, "]")
	if closeIndex < 5 {
		return 0, "", "", false
	}
	index := int(parseNumber(line[4:closeIndex]))
	rest := strings.TrimSpace(line[closeIndex+1:])
	rest = strings.TrimPrefix(rest, ":")
	rest = strings.TrimSpace(rest)
	key, value, ok := strings.Cut(rest, ":")
	if !ok {
		return 0, "", "", false
	}
	return index, strings.TrimSpace(key), strings.TrimSpace(value), true
}

func amdBaseItem(index float64) map[string]any {
	return map[string]any{
		"type":                  "gpu",
		"vendor":                "AMD",
		"device_index":          index,
		"runtime_resource_name": amdRuntimeResourceName,
	}
}

func firstAmdString(record map[string]any, paths ...[]string) string {
	for _, path := range paths {
		if value, ok := amdValueAt(record, path); ok {
			text := strings.TrimSpace(fmt.Sprint(value))
			if text != "" && !strings.EqualFold(text, "N/A") {
				return text
			}
		}
	}
	return ""
}

func firstAmdNumber(record map[string]any, paths ...[]string) float64 {
	for _, path := range paths {
		if value, ok := amdValueAt(record, path); ok {
			if number := parseAmdNumber(fmt.Sprint(value)); number > 0 {
				return number
			}
		}
	}
	return 0
}

func firstAmdBytes(record map[string]any, paths ...[]string) float64 {
	for _, path := range paths {
		if value, ok := amdValueAt(record, path); ok {
			if bytes := parseAmdSize(fmt.Sprint(value)); bytes > 0 {
				return bytes
			}
		}
	}
	return 0
}

func amdValueAt(record map[string]any, path []string) (any, bool) {
	var current any = record
	for _, key := range path {
		m, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = m[key]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func parseAmdSize(value string) float64 {
	text := strings.ToLower(strings.TrimSpace(value))
	if text == "" || text == "n/a" {
		return 0
	}
	text = strings.ReplaceAll(text, ",", "")
	number := parseAmdNumber(text)
	switch {
	case strings.Contains(text, "tib"), strings.Contains(text, "tb"):
		return number * 1024 * 1024 * 1024 * 1024
	case strings.Contains(text, "gib"), strings.Contains(text, "gb"):
		return number * 1024 * 1024 * 1024
	case strings.Contains(text, "mib"), strings.Contains(text, "mb"):
		return number * 1024 * 1024
	default:
		return number
	}
}

func parseAmdNumber(value string) float64 {
	text := strings.TrimSpace(value)
	if text == "" {
		return 0
	}
	var builder strings.Builder
	seenDigit := false
	for _, r := range text {
		if (r >= '0' && r <= '9') || r == '.' || r == '-' {
			builder.WriteRune(r)
			if r >= '0' && r <= '9' {
				seenDigit = true
			}
			continue
		}
		if seenDigit {
			break
		}
	}
	if !seenDigit {
		return 0
	}
	return parseNumber(builder.String())
}

func amdDriverVersion(record map[string]any) string {
	name := firstAmdString(record, []string{"driver", "name"})
	version := firstAmdString(record, []string{"driver_version"}, []string{"driver", "version"})
	switch {
	case name != "" && version != "":
		return name + " " + version
	case version != "":
		return version
	default:
		return name
	}
}

func amdRuntimeVersion(record map[string]any) string {
	version := firstAmdString(record, []string{"runtime_version"}, []string{"rocm_version"}, []string{"rocm", "version"})
	if version == "" {
		return ""
	}
	if strings.Contains(strings.ToLower(version), "rocm") {
		return version
	}
	return "ROCm " + version
}

func setStringField(item map[string]any, key, value string) {
	if strings.TrimSpace(value) != "" {
		item[key] = value
	}
}

func setNumberField(item map[string]any, key string, value float64) {
	if value > 0 {
		item[key] = value
	}
}

func firstRocmField(fields map[string]string, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(fields[strings.ToLower(key)]); value != "" {
			return value
		}
	}
	return ""
}
