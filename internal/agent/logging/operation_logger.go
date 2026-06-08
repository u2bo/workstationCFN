package logging

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	agentconfig "workstation-cfn/internal/agent/config"
)

type OperationLogger struct {
	logger           *log.Logger
	successEvery     time.Duration
	now              func() time.Time
	lastSuccess      map[string]time.Time
	diagnosticStatus map[string]string
	secrets          []string
}

func NewOperationLogger(logger *log.Logger) *OperationLogger {
	if logger == nil {
		logger = log.New(io.Discard, "", 0)
	}
	return &OperationLogger{
		logger:           logger,
		successEvery:     successLogInterval(),
		now:              time.Now,
		lastSuccess:      map[string]time.Time{},
		diagnosticStatus: map[string]string{},
	}
}

func successLogInterval() time.Duration {
	seconds, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("WORKSTATION_AGENT_LOG_SUCCESS_INTERVAL_SECONDS")), 10, 64)
	if err != nil || seconds < 0 {
		seconds = 300
	}
	return time.Duration(seconds) * time.Second
}

func (l *OperationLogger) AddSecret(secret string) {
	secret = strings.TrimSpace(secret)
	if len(secret) < 6 {
		return
	}
	for _, existing := range l.secrets {
		if existing == secret {
			return
		}
	}
	l.secrets = append(l.secrets, secret)
}

func (l *OperationLogger) HeartbeatSucceeded(config agentconfig.Config, ip, hostname string) {
	if l == nil || !l.shouldLogSuccess("heartbeat") {
		return
	}
	l.print("heartbeat report succeeded node_id=%s ip=%s hostname=%s", config.NodeID, ip, hostname)
}

func (l *OperationLogger) ResourcesSucceeded(config agentconfig.Config, metrics map[string]any, accelerators []map[string]any, checks []map[string]any) {
	if l == nil {
		return
	}
	if l.shouldLogSuccess("resource") {
		l.print("resource report succeeded node_id=%s cpu=%s memory=%s disk=%s network_rx=%s network_tx=%s network_primary=%s accelerators=%d accelerator_types=%s",
			config.NodeID,
			formatMetricValue(nestedValue(metrics, "cpu", "usage_percent")),
			formatUsagePercent(nestedValue(metrics, "memory", "used_bytes"), nestedValue(metrics, "memory", "total_bytes")),
			formatUsagePercent(nestedValue(metrics, "disk", "used_bytes"), nestedValue(metrics, "disk", "total_bytes")),
			formatIntegerMetricValue(nestedValue(metrics, "network", "rx_bytes")),
			formatIntegerMetricValue(nestedValue(metrics, "network", "tx_bytes")),
			formatStringMetricValue(nestedValue(metrics, "network", "primary_interface")),
			len(accelerators),
			acceleratorTypes(accelerators),
		)
	}
	for _, check := range checks {
		key := stringFromAny(check["key"])
		status := stringFromAny(check["status"])
		if key == "" || status == "" {
			continue
		}
		if l.diagnosticStatus[key] == status {
			continue
		}
		l.diagnosticStatus[key] = status
		l.print("diagnostic status changed node_id=%s key=%s status=%s", config.NodeID, key, status)
	}
}

func (l *OperationLogger) TopologySucceeded(config agentconfig.Config, status string, numaNodes, pcieDevices, nics, links int) {
	if l == nil || !l.shouldLogSuccess("topology") {
		return
	}
	l.print("hardware topology report succeeded node_id=%s status=%s numa_nodes=%d pcie_devices=%d nics=%d links=%d",
		config.NodeID,
		formatStringMetricValue(status),
		numaNodes,
		pcieDevices,
		nics,
		links,
	)
}

func (l *OperationLogger) OperationFailed(operation string, config agentconfig.Config, err error) {
	if l == nil || err == nil {
		return
	}
	l.AddSecret(config.AgentToken)
	l.print("%s report failed node_id=%s error=%s", operation, config.NodeID, err.Error())
	delete(l.lastSuccess, operation)
	if operation == "metrics" || operation == "accelerators" || operation == "diagnostics" {
		delete(l.lastSuccess, "resource")
	}
}

func (l *OperationLogger) shouldLogSuccess(key string) bool {
	if l.successEvery <= 0 {
		l.lastSuccess[key] = l.now()
		return true
	}
	last, ok := l.lastSuccess[key]
	current := l.now()
	if !ok || current.Sub(last) >= l.successEvery {
		l.lastSuccess[key] = current
		return true
	}
	return false
}

func (l *OperationLogger) print(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	l.logger.Print(RedactSecrets(message, l.secrets...))
}

func RedactSecrets(text string, secrets ...string) string {
	for _, secret := range secrets {
		secret = strings.TrimSpace(secret)
		if len(secret) >= 6 {
			text = strings.ReplaceAll(text, secret, "<redacted>")
		}
	}
	return text
}

func nestedValue(values map[string]any, key, nested string) any {
	item, ok := values[key].(map[string]any)
	if !ok {
		return nil
	}
	return item[nested]
}

func formatMetricValue(value any) string {
	number, ok := floatFromAny(value)
	if !ok {
		return "unknown"
	}
	return fmt.Sprintf("%.1f", number)
}

func formatIntegerMetricValue(value any) string {
	number, ok := floatFromAny(value)
	if !ok {
		return "unknown"
	}
	return fmt.Sprintf("%.0f", number)
}

func formatStringMetricValue(value any) string {
	text := stringFromAny(value)
	if text == "" {
		return "unknown"
	}
	return text
}

func formatUsagePercent(used, total any) string {
	usedNumber, usedOK := floatFromAny(used)
	totalNumber, totalOK := floatFromAny(total)
	if !usedOK || !totalOK || totalNumber <= 0 {
		return "unknown"
	}
	return fmt.Sprintf("%.1f", (usedNumber/totalNumber)*100)
}

func floatFromAny(value any) (float64, bool) {
	switch typed := value.(type) {
	case nil:
		return 0, false
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case json.Number:
		number, err := typed.Float64()
		return number, err == nil
	default:
		number, err := strconv.ParseFloat(fmt.Sprint(value), 64)
		return number, err == nil
	}
}

func acceleratorTypes(accelerators []map[string]any) string {
	if len(accelerators) == 0 {
		return "none"
	}
	seen := map[string]bool{}
	for _, accelerator := range accelerators {
		acceleratorType := stringFromAny(accelerator["type"])
		if acceleratorType == "" {
			acceleratorType = "unknown"
		}
		seen[acceleratorType] = true
	}
	types := make([]string, 0, len(seen))
	for acceleratorType := range seen {
		types = append(types, acceleratorType)
	}
	sort.Strings(types)
	return strings.Join(types, ",")
}

func stringFromAny(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text)
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
