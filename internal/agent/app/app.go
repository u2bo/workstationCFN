package app

import (
	"context"
	"errors"
	"io"
	"log"
	"os"
	"runtime"
	"strings"
	"time"

	agentclient "workstation-cfn/internal/agent/client"
	agentcollector "workstation-cfn/internal/agent/collector"
	agentconfig "workstation-cfn/internal/agent/config"
	agentdiagnostics "workstation-cfn/internal/agent/diagnostics"
	agentlogging "workstation-cfn/internal/agent/logging"
)

const Version = "0.1.0"

type Client struct {
	control          *agentclient.Client
	token            string
	nodeType         string
	nodeTypeExplicit bool
	configPath       string
}

func NewClient(server, token, nodeType, configPath string) *Client {
	return &Client{
		control:          agentclient.New(server, nil),
		token:            token,
		nodeType:         agentconfig.NormalizeNodeType(nodeType),
		nodeTypeExplicit: strings.TrimSpace(nodeType) != "",
		configPath:       configPath,
	}
}

func (c *Client) Run(ctx context.Context, once bool, logger *log.Logger) error {
	if logger == nil {
		logger = log.New(io.Discard, "", 0)
	}
	ops := agentlogging.NewOperationLogger(logger)
	ops.AddSecret(c.token)
	logger.Printf("agent starting node_type=%s config=%s once=%t", c.nodeType, c.configPath, once)
	config := agentconfig.Read(c.configPath)
	configChanged := false
	if c.control.Server() == "" && strings.TrimSpace(config.Server) != "" {
		c.control.SetServer(config.Server)
	}
	if strings.TrimSpace(config.NodeType) != "" {
		c.nodeType = agentconfig.NormalizeNodeType(config.NodeType)
	} else if c.nodeTypeExplicit {
		config.NodeType = c.nodeType
		configChanged = true
	}
	if config.NodeID == "" || config.AgentToken == "" {
		if c.control.Server() == "" || c.token == "" {
			return errors.New("first run requires --server and --token")
		}
		registered, err := c.register()
		if err != nil {
			return err
		}
		config = registered
		if err := agentconfig.Write(c.configPath, config); err != nil {
			return err
		}
		configChanged = false
		logger.Printf("agent registered node_id=%s server=%s", config.NodeID, config.Server)
	}
	ops.AddSecret(config.AgentToken)
	if configChanged {
		if err := agentconfig.Write(c.configPath, config); err != nil {
			return err
		}
	}
	if err := c.reportWithLog(config, ops); err != nil {
		return err
	}
	if err := c.reportHardwareTopologyWithLog(config, ops); err != nil {
		return err
	}
	logger.Printf("agent report succeeded node_id=%s", config.NodeID)
	if once {
		logger.Print("agent once run complete")
		return nil
	}
	heartbeatTicker := time.NewTicker(heartbeatInterval(config))
	metricsTicker := time.NewTicker(metricsInterval(config))
	topologyTicker := time.NewTicker(topologyInterval(config))
	defer heartbeatTicker.Stop()
	defer metricsTicker.Stop()
	defer topologyTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			logger.Print("agent stopping")
			return nil
		case <-heartbeatTicker.C:
			_ = c.reportHeartbeatWithLog(config, ops)
		case <-metricsTicker.C:
			_ = c.reportResourcesWithLog(config, ops)
		case <-topologyTicker.C:
			_ = c.reportHardwareTopologyWithLog(config, ops)
		}
	}
}

func (c *Client) register() (agentconfig.Config, error) {
	hostname, _ := os.Hostname()
	req := agentclient.RegisterRequest{
		RegistrationToken: c.token,
		Hostname:          hostname,
		IP:                agentcollector.FirstIP(),
		OS:                runtime.GOOS,
		OSVersion:         agentcollector.OSVersion(),
		Arch:              runtime.GOARCH,
		K8sNodeName:       hostname,
		AgentVersion:      Version,
		NodeType:          c.nodeType,
	}
	var res agentclient.RegisterResponse
	if err := c.control.Post("/api/agent/v1/register", req, "", &res); err != nil {
		return agentconfig.Config{}, err
	}
	return agentconfig.Config{
		Server:                   c.control.Server(),
		NodeID:                   res.NodeID,
		AgentToken:               res.AgentToken,
		NodeType:                 c.nodeType,
		HeartbeatIntervalSeconds: res.HeartbeatIntervalSeconds,
		MetricsIntervalSeconds:   res.MetricsIntervalSeconds,
		TopologyIntervalSeconds:  res.TopologyIntervalSeconds,
	}, nil
}

func (c *Client) report(config agentconfig.Config) error {
	return c.reportWithLog(config, nil)
}

func (c *Client) reportWithLog(config agentconfig.Config, ops *agentlogging.OperationLogger) error {
	if err := c.reportHeartbeatWithLog(config, ops); err != nil {
		return err
	}
	return c.reportResourcesWithLog(config, ops)
}

func (c *Client) reportHeartbeatWithLog(config agentconfig.Config, ops *agentlogging.OperationLogger) error {
	auth := "Bearer " + config.AgentToken
	hostname, _ := os.Hostname()
	reportedIP := agentcollector.FirstIP()
	nodeType := strings.TrimSpace(config.NodeType)
	if nodeType == "" && c.nodeTypeExplicit {
		nodeType = c.nodeType
	}
	heartbeat := map[string]any{
		"node_id":       config.NodeID,
		"agent_version": Version,
		"status":        "ok",
		"reported_ip":   reportedIP,
		"hostname":      hostname,
		"os":            runtime.GOOS,
		"os_version":    agentcollector.OSVersion(),
		"arch":          runtime.GOARCH,
	}
	if nodeType != "" {
		heartbeat["node_type"] = agentconfig.NormalizeNodeType(nodeType)
	}
	if err := c.control.Post("/api/agent/v1/heartbeat", heartbeat, auth, nil); err != nil {
		if ops != nil {
			ops.OperationFailed("heartbeat", config, err)
		}
		return err
	}
	if ops != nil {
		ops.HeartbeatSucceeded(config, reportedIP, hostname)
	}
	return nil
}

func (c *Client) reportResourcesWithLog(config agentconfig.Config, ops *agentlogging.OperationLogger) error {
	auth := "Bearer " + config.AgentToken
	metrics := agentcollector.Payload(config.NodeID)
	if err := c.control.Post("/api/agent/v1/metrics", metrics, auth, nil); err != nil {
		if ops != nil {
			ops.OperationFailed("metrics", config, err)
		}
		return err
	}
	acceleratorItems := agentcollector.Accelerators()
	if err := c.control.Post("/api/agent/v1/accelerators", map[string]any{
		"node_id":      config.NodeID,
		"collected_at": time.Now().Format(time.RFC3339Nano),
		"accelerators": acceleratorItems,
	}, auth, nil); err != nil {
		if ops != nil {
			ops.OperationFailed("accelerators", config, err)
		}
		return err
	}
	checks := agentdiagnostics.Collect(runtime.GOOS, agentdiagnostics.RunCommand)
	if err := c.control.Post("/api/agent/v1/diagnostics", map[string]any{
		"node_id":    config.NodeID,
		"checked_at": time.Now().Format(time.RFC3339Nano),
		"checks":     checks,
	}, auth, nil); err != nil {
		if ops != nil {
			ops.OperationFailed("diagnostics", config, err)
		}
		return err
	}
	if ops != nil {
		ops.ResourcesSucceeded(config, metrics, acceleratorItems, checks)
	}
	return nil
}

func (c *Client) reportHardwareTopologyWithLog(config agentconfig.Config, ops *agentlogging.OperationLogger) error {
	auth := "Bearer " + config.AgentToken
	snapshot := agentcollector.HardwareTopology(config.NodeID, Version)
	if err := c.control.Post("/api/agent/v1/hardware-topology", snapshot, auth, nil); err != nil {
		if ops != nil {
			ops.OperationFailed("hardware topology", config, err)
		}
		return err
	}
	if ops != nil {
		ops.TopologySucceeded(config, snapshot.Status, len(snapshot.NUMANodes), len(snapshot.PCIeDevices), len(snapshot.NetworkInterfaces), len(snapshot.DeviceLinks))
	}
	return nil
}

func heartbeatInterval(config agentconfig.Config) time.Duration {
	if config.HeartbeatIntervalSeconds <= 0 {
		return 15 * time.Second
	}
	return time.Duration(config.HeartbeatIntervalSeconds) * time.Second
}

func metricsInterval(config agentconfig.Config) time.Duration {
	if config.MetricsIntervalSeconds <= 0 {
		return 30 * time.Second
	}
	return time.Duration(config.MetricsIntervalSeconds) * time.Second
}

func topologyInterval(config agentconfig.Config) time.Duration {
	if config.TopologyIntervalSeconds <= 0 {
		return 10 * time.Minute
	}
	return time.Duration(config.TopologyIntervalSeconds) * time.Second
}
