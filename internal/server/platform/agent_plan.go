package platform

import (
	"context"
	"errors"
	"strings"
)

func (h Handlers) buildAgentPlan(ctx context.Context, actorID, base, osType, action string, req DeployPlanRequest) (DeployPlanResponse, error) {
	nodeType := normalizeNodeType(req.NodeType)
	installDir, configPath, logPath, reportDir := defaultAgentPaths(osType, req)

	parameters := map[string]any{
		"server_url":  base,
		"node_type":   nodeType,
		"install_dir": installDir,
		"config_path": configPath,
		"log_path":    logPath,
		"report_dir":  reportDir,
	}

	title := displayOSType(osType) + " Agent Deployment Plan"
	summary := "Prepare node prerequisites, then install, upgrade, or remove the workstation agent through managed scripts."
	var (
		commands []DeployCommand
		scripts  []string
		joinTok  string
	)

	if osType == "windows" {
		preflight := WindowsDownloadAndRunCommand(base+"/preflight-agent.ps1", "preflight-agent.ps1", []string{
			"-Server", PowerShellQuote(base),
			"-NodeType", PowerShellQuote(nodeType),
			"-ConfigPath", PowerShellQuote(configPath),
			"-LogPath", PowerShellQuote(logPath),
			"-InstallDir", PowerShellQuote(installDir),
			"-ReportDir", PowerShellQuote(reportDir),
		})
		upgrade := WindowsDownloadAndRunCommand(base+"/upgrade-agent.ps1", "upgrade-agent.ps1", []string{
			"-Server", PowerShellQuote(base),
			"-InstallDir", PowerShellQuote(installDir),
			"-ConfigPath", PowerShellQuote(configPath),
			"-LogPath", PowerShellQuote(logPath),
			"-ReportDir", PowerShellQuote(reportDir),
		})
		uninstall := WindowsDownloadAndRunCommand(base+"/uninstall-agent.ps1", "uninstall-agent.ps1", []string{
			"-InstallDir", PowerShellQuote(installDir),
			"-ConfigPath", PowerShellQuote(configPath),
			"-LogPath", PowerShellQuote(logPath),
			"-ReportDir", PowerShellQuote(reportDir),
		})
		scripts = []string{base + "/preflight-agent.ps1", base + "/install-agent.ps1", base + "/upgrade-agent.ps1", base + "/uninstall-agent.ps1"}
		switch action {
		case "preflight":
			commands = []DeployCommand{{Key: "preflight", Label: "Windows agent preflight", Shell: "powershell", Command: preflight, Description: "Validate ProgramData paths, service manager access, and control-plane reachability."}}
		case "install":
			issued, err := h.issueJoinToken(ctx, JoinTokenIssueRequest{
				BaseURL:          base,
				OSType:           osType,
				NodeType:         nodeType,
				ExpiresInMinutes: req.ExpiresInMinutes,
				MaxUses:          req.MaxUses,
				CreatedBy:        actorID,
			})
			if err != nil {
				return DeployPlanResponse{}, err
			}
			joinTok = issued.Token
			parameters["expires_in_minutes"] = req.ExpiresInMinutes
			parameters["max_uses"] = req.MaxUses
			commands = []DeployCommand{
				{Key: "preflight", Label: "Windows agent preflight", Shell: "powershell", Command: preflight, Description: "Recommended first run before onboarding the node."},
				{Key: "install", Label: "Install Windows agent", Shell: "powershell", Command: issued.Command, Description: "Downloads install-agent.ps1, registers the node, and provisions the Windows service."},
			}
		case "upgrade":
			commands = []DeployCommand{{Key: "upgrade", Label: "Upgrade Windows agent", Shell: "powershell", Command: upgrade, Description: "Refresh scripts and binary, then restart the Windows service."}}
		case "uninstall":
			commands = []DeployCommand{{Key: "uninstall", Label: "Uninstall Windows agent", Shell: "powershell", Command: uninstall, Description: "Remove the Windows service and agent artifacts."}}
		}
	} else {
		preflight := LinuxDownloadAndRunCommand(base+"/preflight-agent.sh", "preflight-agent.sh", nil, []string{
			"--server", base,
			"--node-type", nodeType,
			"--config", configPath,
			"--log-file", logPath,
			"--install-dir", installDir,
			"--report-dir", reportDir,
		})
		upgrade := LinuxDownloadAndRunCommand(base+"/upgrade-agent.sh", "upgrade-agent.sh", nil, []string{
			"--server", base,
			"--config", configPath,
			"--log-file", logPath,
			"--install-dir", installDir,
			"--report-dir", reportDir,
		})
		uninstall := LinuxDownloadAndRunCommand(base+"/uninstall-agent.sh", "uninstall-agent.sh", nil, []string{
			"--config", configPath,
			"--log-file", logPath,
			"--report-dir", reportDir,
		})
		scripts = []string{base + "/preflight-agent.sh", base + "/install-agent.sh", base + "/upgrade-agent.sh", base + "/uninstall-agent.sh"}
		switch action {
		case "preflight":
			commands = []DeployCommand{{Key: "preflight", Label: "Linux agent preflight", Shell: "bash", Command: preflight, Description: "Validate Linux node prerequisites, writable paths, and control-plane reachability."}}
		case "install":
			issued, err := h.issueJoinToken(ctx, JoinTokenIssueRequest{
				BaseURL:          base,
				OSType:           osType,
				NodeType:         nodeType,
				ExpiresInMinutes: req.ExpiresInMinutes,
				MaxUses:          req.MaxUses,
				CreatedBy:        actorID,
			})
			if err != nil {
				return DeployPlanResponse{}, err
			}
			joinTok = issued.Token
			parameters["expires_in_minutes"] = req.ExpiresInMinutes
			parameters["max_uses"] = req.MaxUses
			commands = []DeployCommand{
				{Key: "preflight", Label: "Linux agent preflight", Shell: "bash", Command: preflight, Description: "Recommended first run before onboarding the node."},
				{Key: "install", Label: "Install Linux agent", Shell: "bash", Command: issued.Command, Description: "Downloads install-agent.sh, registers the node, and provisions the systemd service."},
			}
		case "upgrade":
			commands = []DeployCommand{{Key: "upgrade", Label: "Upgrade Linux agent", Shell: "bash", Command: upgrade, Description: "Refresh scripts and binary, then restart the agent service."}}
		case "uninstall":
			commands = []DeployCommand{{Key: "uninstall", Label: "Uninstall Linux agent", Shell: "bash", Command: uninstall, Description: "Remove the Linux agent service and local artifacts."}}
		}
	}

	return DeployPlanResponse{
		TargetKind:    "agent",
		OSType:        osType,
		Action:        action,
		Title:         title,
		Summary:       summary,
		ServerURL:     base,
		Parameters:    parameters,
		Commands:      commands,
		Steps:         stepsForPlan(action, TargetFromKind("agent"), osType),
		EvidenceFiles: EvidenceFilesForAgentAction(action),
		Scripts:       scripts,
		JoinToken:     joinTok,
	}, nil
}

func (h Handlers) issueJoinToken(ctx context.Context, req JoinTokenIssueRequest) (JoinTokenIssueResult, error) {
	if h.IssueJoinToken == nil {
		return JoinTokenIssueResult{}, errors.New("join token issuer is not configured")
	}
	return h.IssueJoinToken(ctx, req)
}

func defaultAgentPaths(osType string, req DeployPlanRequest) (string, string, string, string) {
	installDir := req.InstallDir
	configPath := req.ConfigPath
	logPath := req.LogPath
	reportDir := req.ReportDir
	if osType == "windows" {
		if installDir == "" {
			installDir = `C:\ProgramData\WorkstationCFN`
		}
		if configPath == "" {
			configPath = `C:\ProgramData\WorkstationCFN\agent.json`
		}
		if logPath == "" {
			logPath = `C:\ProgramData\WorkstationCFN\logs\agent.log`
		}
		if reportDir == "" {
			reportDir = `C:\ProgramData\WorkstationCFN\install-evidence`
		}
		return installDir, configPath, logPath, reportDir
	}
	if installDir == "" {
		installDir = "/opt/workstation-cfn"
	}
	if configPath == "" {
		configPath = "/etc/workstation-cfn/agent.json"
	}
	if logPath == "" {
		logPath = "/var/log/workstation-cfn/agent.log"
	}
	if reportDir == "" {
		reportDir = "/var/lib/workstation-cfn/agent-install-evidence"
	}
	return installDir, configPath, logPath, reportDir
}

func normalizeNodeType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "gpu":
		return "gpu"
	case "npu":
		return "npu"
	default:
		return "cpu"
	}
}

func displayOSType(value string) string {
	if value == "" {
		return ""
	}
	return strings.ToUpper(value[:1]) + value[1:]
}
