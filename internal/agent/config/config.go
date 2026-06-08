package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Config struct {
	Server                   string `json:"server"`
	NodeID                   string `json:"node_id"`
	AgentToken               string `json:"agent_token"`
	NodeType                 string `json:"node_type"`
	HeartbeatIntervalSeconds int64  `json:"heartbeat_interval_seconds"`
	MetricsIntervalSeconds   int64  `json:"metrics_interval_seconds"`
	TopologyIntervalSeconds  int64  `json:"topology_interval_seconds"`
}

func Read(path string) Config {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}
	}
	var config Config
	_ = json.Unmarshal(raw, &config)
	return config
}

func Write(path string, config Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func DefaultConfigPath() string {
	if runtime.GOOS == "windows" {
		if programData := os.Getenv("ProgramData"); programData != "" {
			return filepath.Join(programData, "WorkstationCFN", "agent.json")
		}
	}
	return "/etc/workstation-cfn/agent.json"
}

func DefaultLogPath() string {
	if runtime.GOOS == "windows" {
		if programData := os.Getenv("ProgramData"); programData != "" {
			return filepath.Join(programData, "WorkstationCFN", "logs", "agent.log")
		}
	}
	return "/var/log/workstation-cfn/agent.log"
}

func NormalizeNodeType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "gpu", "npu", "cpu":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "gpu"
	}
}
