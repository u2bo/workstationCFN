package collector

import (
	"encoding/json"
	"strconv"
	"strings"
)

type lscpuJSONDocument struct {
	Rows []lscpuJSONRow `json:"lscpu"`
}

type lscpuJSONRow struct {
	Field string `json:"field"`
	Data  string `json:"data"`
}

func parseLscpuJSON(raw string) []NUMANodeInfo {
	var doc lscpuJSONDocument
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return []NUMANodeInfo{}
	}
	nodes := map[int]NUMANodeInfo{}
	nodeCount := 0
	for _, row := range doc.Rows {
		field := strings.TrimSpace(row.Field)
		data := strings.TrimSpace(row.Data)
		if strings.EqualFold(field, "NUMA node(s):") {
			nodeCount, _ = strconv.Atoi(data)
			continue
		}
		id, ok := parseNUMANodeIDFromLscpuField(field)
		if !ok {
			continue
		}
		item := nodes[id]
		item.ID = id
		item.CPUs = data
		nodes[id] = item
	}
	for index := 0; index < nodeCount; index++ {
		if _, ok := nodes[index]; !ok {
			nodes[index] = NUMANodeInfo{ID: index}
		}
	}
	result := make([]NUMANodeInfo, 0, len(nodes))
	for index := 0; index < len(nodes); index++ {
		if item, ok := nodes[index]; ok {
			result = append(result, item)
		}
	}
	return result
}

func parseNUMANodeIDFromLscpuField(field string) (int, bool) {
	field = strings.ToLower(strings.TrimSpace(field))
	if !strings.HasPrefix(field, "numa node") || !strings.Contains(field, "cpu") {
		return 0, false
	}
	remainder := strings.TrimPrefix(field, "numa node")
	end := strings.IndexFunc(remainder, func(r rune) bool { return r < '0' || r > '9' })
	if end <= 0 {
		return 0, false
	}
	id, err := strconv.Atoi(remainder[:end])
	return id, err == nil
}
