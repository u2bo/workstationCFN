package logging

import (
	"bytes"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	agentconfig "workstation-cfn/internal/agent/config"
)

func TestRedactSecrets(t *testing.T) {
	got := RedactSecrets("token=abc123 server ok", "abc123")
	if got != "token=<redacted> server ok" {
		t.Fatalf("unexpected redaction: %q", got)
	}
}

func TestFileLoggerWritesOperationalLogs(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "logs", "agent.log")
	logger, closeLog, err := Open(logPath)
	if err != nil {
		t.Fatalf("open logger: %v", err)
	}
	logger.Print("agent log smoke")
	if err := closeLog(); err != nil {
		t.Fatalf("close logger: %v", err)
	}
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if !strings.Contains(string(raw), "agent log smoke") {
		t.Fatalf("expected file log entry, got %s", raw)
	}
}

func TestOperationalLoggerSummarizesReportsAndRedactsSecrets(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)
	ops := NewOperationLogger(logger)
	ops.successEvery = 5 * time.Minute
	ops.now = func() time.Time { return time.Unix(100, 0) }
	ops.AddSecret("agent_secret_123")

	config := agentconfig.Config{NodeID: "node_1", AgentToken: "agent_secret_123"}
	ops.HeartbeatSucceeded(config, "192.168.31.28", "host-a")
	ops.ResourcesSucceeded(config,
		map[string]any{
			"cpu":    map[string]any{"usage_percent": 42.5},
			"memory": map[string]any{"total_bytes": int64(1000), "used_bytes": int64(610)},
			"disk":   map[string]any{"total_bytes": int64(2000), "used_bytes": int64(880)},
			"network": map[string]any{
				"rx_bytes":          int64(1234),
				"tx_bytes":          int64(5678),
				"primary_interface": "ens3",
			},
		},
		[]map[string]any{{"type": "nvidia_gpu", "model": "RTX 4090", "utilization_percent": 68}},
		[]map[string]any{{"key": "runtime.docker", "status": "passing"}, {"key": "scheduler.k3s_agent", "status": "passing"}},
	)
	ops.TopologySucceeded(config, "partial", 2, 12, 4, 3)
	ops.OperationFailed("heartbeat", config, errors.New("agent_secret_123 refused"))

	text := buf.String()
	for _, expected := range []string{
		"heartbeat report succeeded node_id=node_1 ip=192.168.31.28 hostname=host-a",
		"resource report succeeded node_id=node_1 cpu=42.5 memory=61.0 disk=44.0 network_rx=1234 network_tx=5678 network_primary=ens3 accelerators=1 accelerator_types=nvidia_gpu",
		"hardware topology report succeeded node_id=node_1 status=partial numa_nodes=2 pcie_devices=12 nics=4 links=3",
		"diagnostic status changed node_id=node_1 key=runtime.docker status=passing",
		"diagnostic status changed node_id=node_1 key=scheduler.k3s_agent status=passing",
		"heartbeat report failed node_id=node_1 error=<redacted> refused",
	} {
		if !strings.Contains(text, expected) {
			t.Fatalf("expected log to contain %q, got:\n%s", expected, text)
		}
	}
	if strings.Contains(text, "agent_secret_123") {
		t.Fatalf("expected secret to be redacted, got:\n%s", text)
	}
}

func TestOperationalLoggerLimitsRepeatedSuccessNoise(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)
	current := time.Unix(100, 0)
	ops := NewOperationLogger(logger)
	ops.successEvery = 5 * time.Minute
	ops.now = func() time.Time { return current }
	config := agentconfig.Config{NodeID: "node_1"}

	ops.HeartbeatSucceeded(config, "192.168.31.28", "host-a")
	ops.HeartbeatSucceeded(config, "192.168.31.28", "host-a")
	current = current.Add(6 * time.Minute)
	ops.HeartbeatSucceeded(config, "192.168.31.28", "host-a")

	if count := strings.Count(buf.String(), "heartbeat report succeeded"); count != 2 {
		t.Fatalf("expected heartbeat success to be rate limited to 2 entries, got %d:\n%s", count, buf.String())
	}
}

func TestFileLoggerRotatesLogs(t *testing.T) {
	t.Setenv("WORKSTATION_AGENT_LOG_MAX_BYTES", "180")
	t.Setenv("WORKSTATION_AGENT_LOG_MAX_FILES", "2")
	logPath := filepath.Join(t.TempDir(), "logs", "agent.log")
	logger, closeLog, err := Open(logPath)
	if err != nil {
		t.Fatalf("open logger: %v", err)
	}
	for i := 0; i < 20; i++ {
		logger.Printf("rotation smoke line %02d with enough bytes to rotate", i)
	}
	if err := closeLog(); err != nil {
		t.Fatalf("close logger: %v", err)
	}
	if _, err := os.Stat(logPath + ".1"); err != nil {
		t.Fatalf("expected rotated log %s.1 to exist: %v", logPath, err)
	}
}
