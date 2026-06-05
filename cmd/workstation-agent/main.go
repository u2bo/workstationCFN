package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	agentapp "workstation-cfn/internal/agent/app"
	agentconfig "workstation-cfn/internal/agent/config"
	agentlogging "workstation-cfn/internal/agent/logging"
	agentservice "workstation-cfn/internal/agent/service"
)

func main() {
	server := flag.String("server", getenv("WORKSTATION_SERVER", ""), "control plane server URL")
	token := flag.String("token", getenv("WORKSTATION_JOIN_TOKEN", ""), "join token")
	nodeType := flag.String("node-type", getenv("WORKSTATION_NODE_TYPE", ""), "node type: gpu, npu, cpu")
	configPath := flag.String("config", getenv("WORKSTATION_AGENT_CONFIG", agentconfig.DefaultConfigPath()), "agent config path")
	logPath := flag.String("log-file", getenv("WORKSTATION_AGENT_LOG", agentconfig.DefaultLogPath()), "agent log file path")
	once := flag.Bool("once", getenv("WORKSTATION_AGENT_ONCE", "") != "", "report once then exit")
	flag.Parse()

	logger, closeLog, err := agentlogging.Open(*logPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "[workstation-agent] log file unavailable: "+err.Error())
		logger = log.New(os.Stderr, "[workstation-agent] ", log.LstdFlags|log.Lmicroseconds)
		closeLog = func() error { return nil }
	}
	defer closeLog()

	client := agentapp.NewClient(*server, *token, *nodeType, *configPath)
	if handled, err := agentservice.RunIfNeeded(client, logger); handled {
		if err != nil {
			logger.Print(err)
			os.Exit(1)
		}
		return
	}
	if err := client.Run(context.Background(), *once, logger); err != nil {
		logger.Print(err)
		os.Exit(1)
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
