package platform

import "fmt"

func buildDeployOptionsResponse(base string) DeployOptionsResponse {
	return DeployOptionsResponse{
		ServerURL:          base,
		SupportedNodeTypes: []string{"gpu", "npu", "cpu"},
		Targets: []DeployTargetOption{
			{
				Kind:        "control-plane",
				Label:       "Control Plane",
				Description: "Install or preflight the console control plane on a small workstation cluster.",
				OSTypes:     []string{"linux", "windows"},
				ActionsByOS: map[string][]string{
					"linux":   {"preflight", "install", "uninstall"},
					"windows": {"preflight", "install"},
				},
			},
			{
				Kind:        "agent",
				Label:       "Agent",
				Description: "Generate onboarding, upgrade, and uninstall plans for managed nodes.",
				OSTypes:     []string{"linux", "windows"},
				ActionsByOS: map[string][]string{
					"linux":   {"preflight", "install", "upgrade", "uninstall"},
					"windows": {"preflight", "install", "upgrade", "uninstall"},
				},
			},
		},
	}
}

func buildControlPlanePlan(base, osType, action string, req DeployPlanRequest) DeployPlanResponse {
	installDir := req.InstallDir
	if installDir == "" {
		if osType == "windows" {
			installDir = `C:\ProgramData\WorkstationCFN`
		} else {
			installDir = "/opt/workstation-cfn"
		}
	}
	dataDir := req.DataDir
	if dataDir == "" {
		if osType == "windows" {
			dataDir = `C:\ProgramData\WorkstationCFN\data`
		} else {
			dataDir = "/var/lib/workstation-cfn"
		}
	}

	parameters := map[string]any{
		"install_dir":          installDir,
		"data_dir":             dataDir,
		"port":                 req.Port,
		"skip_k3s":             req.SkipK3s,
		"wait_timeout_seconds": req.WaitTimeoutSeconds,
	}
	if osType == "windows" {
		parameters["install_log_dir"] = ValueOrDefault(req.ReportDir, dataDir+`\install-evidence`)
	} else {
		parameters["install_log_dir"] = ValueOrDefault(req.ReportDir, dataDir+"/install-evidence")
	}

	var (
		title         string
		summary       string
		commands      []DeployCommand
		evidenceFiles []string
		scripts       []string
	)
	switch osType {
	case "windows":
		preflightReportDir := ValueOrDefault(req.ReportDir, `exports\p0-windows-preflight`)
		preflight := WindowsDownloadAndRunCommand(base+"/p0-windows-preflight.ps1", "p0-windows-preflight.ps1", []string{
			"-Role", PowerShellQuote("control-plane"),
			"-ControlPlaneUrl", PowerShellQuote(base),
			"-Port", fmt.Sprintf("%d", req.Port),
			"-PrecheckReportDir", PowerShellQuote(preflightReportDir),
		})
		installArgs := []string{
			"-InstallDir", PowerShellQuote(installDir),
			"-DataDir", PowerShellQuote(dataDir),
			"-Port", fmt.Sprintf("%d", req.Port),
			"-WaitTimeoutSeconds", fmt.Sprintf("%d", req.WaitTimeoutSeconds),
		}
		if req.SkipK3s {
			installArgs = append(installArgs, "-SkipK3s")
		}
		if reportDir := ValueOrDefault(req.ReportDir, dataDir+`\install-evidence`); reportDir != "" {
			installArgs = append(installArgs, "-InstallLogDir", PowerShellQuote(reportDir))
		}
		install := WindowsDownloadAndRunCommand(base+"/install-control-plane.ps1", "install-control-plane.ps1", installArgs)
		title = "Windows Control Plane Deployment Plan"
		summary = "Run a Windows workstation preflight, then install the control plane and capture install evidence."
		scripts = []string{base + "/p0-windows-preflight.ps1", base + "/install-control-plane.ps1"}
		evidenceFiles = []string{"p0-windows-preflight-report.md", "install-report.md", "healthz.json", "workstation-cfn-task.txt"}
		switch action {
		case "preflight":
			commands = []DeployCommand{{Key: "preflight", Label: "Windows preflight", Shell: "powershell", Command: preflight, Description: "Validate local Windows prerequisites and reachability before installing the control plane."}}
		case "install":
			commands = []DeployCommand{
				{Key: "preflight", Label: "Windows preflight", Shell: "powershell", Command: preflight, Description: "Recommended first run to verify prerequisites."},
				{Key: "install", Label: "Install control plane", Shell: "powershell", Command: install, Description: "Install the workstation control plane and capture evidence."},
			}
		}
	default:
		preflightReportDir := ValueOrDefault(req.ReportDir, "exports/p0-site-preflight")
		preflight := LinuxDownloadAndRunCommand(base+"/p0-site-preflight.sh", "p0-site-preflight.sh", map[string]string{
			"PREFLIGHT_ROLE":      "control-plane",
			"WORKSTATION_PORT":    fmt.Sprintf("%d", req.Port),
			"PRECHECK_REPORT_DIR": preflightReportDir,
		}, nil)
		install := LinuxDownloadAndRunCommand(base+"/install-control-plane.sh", "install-control-plane.sh", map[string]string{
			"INSTALL_DIR":          installDir,
			"DATA_DIR":             dataDir,
			"WORKSTATION_PORT":     fmt.Sprintf("%d", req.Port),
			"WAIT_TIMEOUT_SECONDS": fmt.Sprintf("%d", req.WaitTimeoutSeconds),
			"SKIP_K3S":             BoolToFlag(req.SkipK3s),
			"INSTALL_LOG_DIR":      ValueOrDefault(req.ReportDir, dataDir+"/install-evidence"),
		}, nil)
		uninstall := LinuxDownloadAndRunCommand(base+"/uninstall-control-plane.sh", "uninstall-control-plane.sh", map[string]string{
			"INSTALL_DIR":   installDir,
			"DATA_DIR":      dataDir,
			"PRESERVE_DATA": "1",
			"REMOVE_K3S":    "0",
		}, nil)
		title = "Linux Control Plane Deployment Plan"
		summary = "Run a Linux site preflight, install the control plane, and keep the generated install evidence for acceptance."
		scripts = []string{base + "/p0-site-preflight.sh", base + "/install-control-plane.sh", base + "/uninstall-control-plane.sh"}
		evidenceFiles = []string{"install-report.md", "healthz.json", "workstation-cfn.status.txt", "workstation-cfn.journal.txt", "kubectl-nodes-wide.txt"}
		switch action {
		case "preflight":
			commands = []DeployCommand{{Key: "preflight", Label: "Linux preflight", Shell: "bash", Command: preflight, Description: "Validate Linux host capacity, networking, and command prerequisites."}}
		case "install":
			commands = []DeployCommand{
				{Key: "preflight", Label: "Linux preflight", Shell: "bash", Command: preflight, Description: "Recommended first run to verify the workstation host."},
				{Key: "install", Label: "Install control plane", Shell: "bash", Command: install, Description: "Install the control plane, optional k3s, and record install evidence."},
			}
		case "uninstall":
			commands = []DeployCommand{{Key: "uninstall", Label: "Uninstall control plane", Shell: "bash", Command: uninstall, Description: "Remove the control plane service while preserving data by default."}}
		}
	}

	return DeployPlanResponse{
		TargetKind:    "control-plane",
		OSType:        osType,
		Action:        action,
		Title:         title,
		Summary:       summary,
		ServerURL:     base,
		Parameters:    parameters,
		Commands:      commands,
		Steps:         stepsForPlan(action, TargetFromKind("control-plane"), osType),
		EvidenceFiles: evidenceFiles,
		Scripts:       scripts,
	}
}

func stepsForPlan(action, targetLabel, osType string) []DeployStep {
	steps := []DeployStep{
		{Key: "review", Title: "Review inputs", Description: "Check the selected target, operating system, and writable paths before running commands."},
	}
	if action == "install" {
		steps = append(steps, DeployStep{Key: "preflight", Title: "Run preflight", Description: "Execute the recommended preflight command and confirm the prerequisite report is clean enough to continue."})
	}
	steps = append(steps, DeployStep{
		Key:         "execute",
		Title:       "Execute " + action,
		Description: "Run the generated " + osType + " " + targetLabel + " " + action + " command on the target host.",
	})
	steps = append(steps, DeployStep{
		Key:         "evidence",
		Title:       "Collect evidence",
		Description: "Keep the generated report files so deployment, support, and acceptance checks all reference the same evidence set.",
	})
	return steps
}
