const assert = require("node:assert/strict");
const fs = require("node:fs");
const test = require("node:test");

test("L1 Docker task scheduling acceptance runner documents simulated validation boundaries", () => {
  const source = fs.readFileSync("scripts/l1-docker-task-scheduling-check.sh", "utf8");
  const windowsSource = fs.readFileSync("scripts/l1-docker-task-scheduling-check.ps1", "utf8");
  const packageJson = JSON.parse(fs.readFileSync("package.json", "utf8"));
  const guide = fs.readFileSync("docs/operations/l1-docker-task-scheduling-acceptance.md", "utf8");

  assert.equal(packageJson.scripts["l1:task-scheduling"], "powershell -ExecutionPolicy Bypass -File scripts/l1-docker-task-scheduling-check.ps1");
  assert.match(source, /L1_DRY_RUN/);
  assert.match(source, /L1_RUN_DIR/);
  assert.match(source, /CONTROL_PLANE_URL/);
  assert.match(source, /WORKSTATION_TOKEN/);
  assert.match(source, /command -v docker/);
  assert.match(source, /command -v k3d/);
  assert.match(source, /command -v kubectl/);
  assert.match(source, /command -v curl/);
  assert.match(source, /\/healthz/);
  assert.match(source, /k3d cluster list/);
  assert.match(source, /kubectl get nodes -o wide/);
  assert.match(source, /\/api\/v1\/compute-tasks\/overview/);
  assert.match(source, /\/api\/v1\/compute-task-templates/);
  assert.match(source, /\/api\/v1\/compute-tasks\/validate/);
  assert.match(source, /\/api\/v1\/compute-tasks/);
  assert.match(source, /\/api\/v1\/compute-reservations/);
  assert.match(source, /\/api\/v1\/compute-tasks\/.*\/logs/);
  assert.match(source, /l1-task-scheduling-report\.md/);
  assert.match(source, /L1 模拟验收/);
  assert.match(source, /不替代真实 Linux worker/);
  assert.match(source, /不验证真实 GPU\/NPU/);

  assert.match(windowsSource, /#Requires -Version 5\.1/);
  assert.match(windowsSource, /L1_DRY_RUN/);
  assert.match(windowsSource, /L1_RUN_DIR/);
  assert.match(windowsSource, /CONTROL_PLANE_URL/);
  assert.match(windowsSource, /WORKSTATION_TOKEN/);
  assert.match(windowsSource, /Get-Command docker/);
  assert.match(windowsSource, /Get-Command k3d/);
  assert.match(windowsSource, /Get-Command kubectl/);
  assert.match(windowsSource, /Invoke-WebRequest/);
  assert.match(windowsSource, /\/healthz/);
  assert.match(windowsSource, /k3d cluster list/);
  assert.match(windowsSource, /kubectl get nodes -o wide/);
  assert.match(windowsSource, /\/api\/v1\/compute-tasks\/overview/);
  assert.match(windowsSource, /\/api\/v1\/compute-task-templates/);
  assert.match(windowsSource, /\/api\/v1\/compute-tasks\/validate/);
  assert.match(windowsSource, /\/api\/v1\/compute-tasks/);
  assert.match(windowsSource, /\/api\/v1\/compute-reservations/);
  assert.match(windowsSource, /\/api\/v1\/compute-tasks\/.*\/logs/);
  assert.match(windowsSource, /l1-task-scheduling-report\.md/);

  assert.match(guide, /L1：本机 Docker\/k3d 模拟验收/);
  assert.match(guide, /L2：真实 Linux worker 验收/);
  assert.match(guide, /L3：真实 GPU\/NPU 验收/);
  assert.match(guide, /npm run l1:task-scheduling/);
  assert.match(guide, /WORKSTATION_TOKEN/);
  assert.match(guide, /L1_DRY_RUN=1/);
  assert.match(guide, /不替代真实硬件验收/);
});

test("P0现场验收脚本覆盖主控、k3s、节点、GPU和服务访问检查", () => {
  const source = fs.readFileSync("scripts/p0-acceptance-check.sh", "utf8");
  assert.match(source, /CONTROL_PLANE_URL/);
  assert.match(source, /kubectl get nodes/);
  assert.match(source, /nvidia\.com\/gpu/);
  assert.match(source, /OLLAMA_URL/);
  assert.match(source, /OLLAMA_MODEL/);
  assert.match(source, /\/api\/generate/);
  assert.match(source, /OPENWEBUI_URL/);
  assert.match(source, /EMBEDDING_URL|RERANK_URL/);
  assert.match(source, /\/v1\/embeddings/);
  assert.match(source, /\/v1\/rerank/);
});

test("BGE-M3 Embedding and Rerank service images have buildable sources", () => {
  const embeddingDockerfile = fs.readFileSync("services/bge-embedding/Dockerfile", "utf8");
  const rerankDockerfile = fs.readFileSync("services/bge-rerank/Dockerfile", "utf8");
  const buildScript = fs.readFileSync("scripts/build-bge-images.sh", "utf8");
  const embeddingApp = fs.readFileSync("services/bge-embedding/app.py", "utf8");
  const rerankApp = fs.readFileSync("services/bge-rerank/app.py", "utf8");
  const templates = fs.readFileSync("internal/server/services/builtin_templates.go", "utf8");

  assert.match(embeddingDockerfile, /Xorbits\/bge-m3/);
  assert.match(rerankDockerfile, /AI-ModelScope\/bge-reranker-v2-m3/);
  assert.match(embeddingDockerfile, /modelscope/);
  assert.match(rerankDockerfile, /modelscope/);
  assert.match(embeddingDockerfile, /m\.daocloud\.io\/docker\.io\/python:3\.11-slim/);
  assert.match(rerankDockerfile, /m\.daocloud\.io\/docker\.io\/python:3\.11-slim/);
  assert.match(embeddingApp, /snapshot_download/);
  assert.match(rerankApp, /snapshot_download/);
  assert.match(embeddingApp, /\/v1\/embeddings/);
  assert.match(rerankApp, /\/v1\/rerank/);
  assert.match(templates, /Xorbits\/bge-m3/);
  assert.match(templates, /AI-ModelScope\/bge-reranker-v2-m3/);
  assert.match(templates, /model_source"\s*:\s*"modelscope"|model_source/);
  assert.match(templates, /m\.daocloud\.io\/docker\.io\/python:3\.11-slim/);
  assert.doesNotMatch(templates, /DefaultImage:\s+"workstation\/bge/);
  assert.match(buildScript, /workstation\/bge-m3-embedding:latest/);
  assert.match(buildScript, /workstation\/bge-reranker-v2-m3:latest/);
});

test("resource collection phase 2 docs describe hardware topology and energy fields", () => {
  const apiSpec = fs.readFileSync("docs/api/mvp-data-model-and-api-spec.md", "utf8");
  const lenovoPlan = fs.readFileSync("docs/product/lenovo-requirement-gap-and-delivery-plan.md", "utf8");
  const designSpec = fs.readFileSync("docs/superpowers/specs/2026-06-08-resource-collection-phase-2-hardware-topology-energy-design.md", "utf8");

  for (const source of [apiSpec, lenovoPlan, designSpec]) {
    assert.match(source, /hardware topology/);
    assert.match(source, /network_rx_bytes/);
    assert.match(source, /fan_speed_percent/);
    assert.match(source, /pci_bus_id/);
    assert.match(source, /node_hardware_topology_snapshots/);
  }
  assert.match(apiSpec, /\/api\/agent\/v1\/hardware-topology/);
  assert.match(lenovoPlan, /资源采集 Phase 2/);
  assert.match(designSpec, /状态：已实现/);
});

test("operation audit docs describe schema api permissions and client header", () => {
  const apiSpec = fs.readFileSync("docs/api/mvp-data-model-and-api-spec.md", "utf8");
  const lenovoPlan = fs.readFileSync("docs/product/lenovo-requirement-gap-and-delivery-plan.md", "utf8");
  const pageDefinition = fs.readFileSync("docs/product/mvp-page-definition.md", "utf8");
  const architecture = fs.readFileSync("docs/architecture/project-architecture-guidelines.md", "utf8");

  for (const source of [apiSpec, lenovoPlan, pageDefinition, architecture]) {
    assert.match(source, /audit_events/);
  }
  assert.match(apiSpec, /GET \/api\/v1\/audit-events/);
  assert.match(apiSpec, /GET \/api\/v1\/audit-events\/export\.csv/);
  assert.match(apiSpec, /audit:view/);
  assert.match(apiSpec, /audit:export/);
  assert.match(apiSpec, /X-Workstation-Client/);
  assert.match(pageDefinition, /audit:view/);
  assert.match(pageDefinition, /audit:export/);
  assert.match(lenovoPlan, /operation audit|操作审计|audit_events/);
});

test("control plane and agent include upgrade and uninstall scripts", () => {
  const controlUninstall = fs.readFileSync("scripts/uninstall-control-plane.sh", "utf8");
  const agentUninstall = fs.readFileSync("scripts/uninstall-agent.sh", "utf8");
  const controlInstall = fs.readFileSync("scripts/install-control-plane.sh", "utf8");
  const agentInstall = fs.readFileSync("scripts/install-agent.sh", "utf8");

  assert.match(controlUninstall, /systemctl disable --now workstation-cfn\.service/);
  assert.match(controlUninstall, /PRESERVE_DATA/);
  assert.match(agentUninstall, /systemctl disable --now workstation-cfn-agent\.service/);
  assert.match(agentUninstall, /PRESERVE_CONFIG/);
  assert.match(controlInstall, /UPGRADE_ONLY/);
  assert.match(agentInstall, /--upgrade/);
});

test("agent lifecycle script matrix defines Linux and Windows canonical entrypoints", () => {
  const lifecycleScripts = [
    { path: "scripts/preflight-agent.sh" },
    { path: "scripts/install-agent.sh" },
    { path: "scripts/upgrade-agent.sh", requiredPattern: /\/opt\/workstation-cfn\/upgrade-agent\.sh/ },
    { path: "scripts/uninstall-agent.sh", requiredPattern: /\/opt\/workstation-cfn\/uninstall-agent\.sh/ },
    { path: "scripts/preflight-agent.ps1" },
    { path: "scripts/install-agent.ps1" },
    { path: "scripts/upgrade-agent.ps1", requiredPattern: /C:\\ProgramData\\WorkstationCFN\\upgrade-agent\.ps1/ },
    { path: "scripts/uninstall-agent.ps1", requiredPattern: /C:\\ProgramData\\WorkstationCFN\\uninstall-agent\.ps1/ },
  ];

  for (const { path, requiredPattern } of lifecycleScripts) {
    const source = fs.readFileSync(path, "utf8");
    if (requiredPattern) {
      assert.match(source, requiredPattern, `${path} should reference its canonical lifecycle path`);
    }
    assert.doesNotMatch(source, /update-agent\.(?:sh|ps1)/, `${path} should not use the deprecated update-agent name`);
  }
});

test("Linux agent lifecycle scripts tolerate stdin execution without direct BASH_SOURCE expansion", () => {
  const lifecycleScripts = [
    "scripts/install-agent.sh",
    "scripts/preflight-agent.sh",
    "scripts/upgrade-agent.sh",
    "scripts/uninstall-agent.sh",
  ];

  for (const path of lifecycleScripts) {
    const source = fs.readFileSync(path, "utf8");
    assert.match(source, /\$\{BASH_SOURCE\[0\]:-\}/, `${path} should guard BASH_SOURCE for stdin execution`);
    assert.doesNotMatch(source, /\$\{BASH_SOURCE\[0\]\}/, `${path} should not directly expand BASH_SOURCE with set -u`);
  }
});

test("LINUX LIFECYCLE SLICE static contract: install preflight and upgrade scripts produce formal reports", () => {
  const installSource = fs.readFileSync("scripts/install-agent.sh", "utf8");
  const preflightSource = fs.readFileSync("scripts/preflight-agent.sh", "utf8");
  const upgradeSource = fs.readFileSync("scripts/upgrade-agent.sh", "utf8");
  const commonSource = fs.readFileSync("scripts/lib/agent-script-common.sh", "utf8");

  assert.match(installSource, /preflight-agent\.sh/);
  assert.match(installSource, /\/opt\/workstation-cfn\/upgrade-agent\.sh/);
  assert.match(installSource, /\/opt\/workstation-cfn\/uninstall-agent\.sh/);
  assert.match(installSource, /\/var\/lib\/workstation-cfn\/agent-install-evidence/);
  assert.match(installSource, /agent-install-report\.md/);
  assert.match(installSource, /agent-install-report\.json/);
  assert.match(installSource, /--once/);
  assert.match(installSource, /systemctl enable --now workstation-cfn-agent\.service/);

  assert.match(preflightSource, /gpu\|npu\|cpu/);
  assert.match(preflightSource, /id -u/);
  assert.match(preflightSource, /systemctl/);
  assert.match(preflightSource, /curl/);
  assert.match(preflightSource, /check_writable_dir/);
  assert.match(preflightSource, /prepare_report_dir/);
  assert.match(preflightSource, /mktemp -d/);
  assert.match(preflightSource, /Requested report_dir/);
  assert.match(preflightSource, /\/healthz/);
  assert.match(preflightSource, /agent-preflight-report\.md/);
  assert.match(preflightSource, /agent-preflight-report\.json/);
  assert.match(preflightSource, /ensure_agent_script_common_loaded/);

  assert.match(upgradeSource, /agent\.json/);
  assert.match(installSource, /ensure_agent_script_common_loaded/);
  assert.match(upgradeSource, /ensure_agent_script_common_loaded/);
  assert.match(commonSource, /json_quote/);
  assert.match(commonSource, /extract_server_from_config/);
  assert.match(upgradeSource, /\/opt\/workstation-cfn\/upgrade-agent\.sh/);
  assert.match(upgradeSource, /\/opt\/workstation-cfn\/uninstall-agent\.sh/);
  assert.match(upgradeSource, /systemctl stop workstation-cfn-agent\.service/);
  assert.match(upgradeSource, /systemctl start workstation-cfn-agent\.service/);
  assert.match(upgradeSource, /agent-upgrade-report\.md/);
  assert.match(upgradeSource, /agent-upgrade-report\.json/);
});

test("Linux agent install fetches k3s join config through the platform instead of requiring command-line k3s secrets", () => {
  const installSource = fs.readFileSync("scripts/install-agent.sh", "utf8");

  assert.match(installSource, /fetch_k3s_join_config/);
  assert.match(installSource, /\/api\/agent\/v1\/k3s-join-config/);
  assert.match(installSource, /registration_token/);
  assert.match(installSource, /\\"server\\":\$\(json_quote "\$SERVER"\)/);
  assert.match(installSource, /K3S_JOIN_STATUS="not_configured"/);
  assert.doesNotMatch(installSource, /--k3s-server\)\s*\n\s*K3S_SERVER="\$2"/);
  assert.doesNotMatch(installSource, /--k3s-token\)\s*\n\s*K3S_TOKEN="\$2"/);
});

test("Linux uninstall lifecycle script preserves config by default and emits formal reports", () => {
  const source = fs.readFileSync("scripts/uninstall-agent.sh", "utf8");

  assert.match(source, /\/opt\/workstation-cfn\/uninstall-agent\.sh/);
  assert.match(source, /systemctl disable --now workstation-cfn-agent\.service/);
  assert.match(source, /PRESERVE_CONFIG/);
  assert.match(source, /REMOVE_K3S_AGENT/);
  assert.match(source, /agent-uninstall-report\.md/);
  assert.match(source, /agent-uninstall-report\.json/);
  assert.match(source, /upgrade-agent\.sh/);
  assert.match(source, /uninstall-agent\.sh/);
});

test("Windows lifecycle scripts formalize preflight install upgrade and uninstall entrypoints", () => {
  const preflightSource = fs.readFileSync("scripts/preflight-agent.ps1", "utf8");
  const installSource = fs.readFileSync("scripts/install-agent.ps1", "utf8");
  const upgradeSource = fs.readFileSync("scripts/upgrade-agent.ps1", "utf8");
  const uninstallSource = fs.readFileSync("scripts/uninstall-agent.ps1", "utf8");

  assert.match(preflightSource, /#Requires -Version 5\.1/);
  assert.match(preflightSource, /ProgramData\\WorkstationCFN/);
  assert.match(preflightSource, /agent-preflight-report\.md/);
  assert.match(preflightSource, /agent-preflight-report\.json/);
  assert.match(preflightSource, /Invoke-WebRequest/);
  assert.match(preflightSource, /Get-Service|sc\.exe/);

  assert.match(installSource, /workstation-agent-windows-amd64\.exe/);
  assert.match(installSource, /install-agent\.ps1/);
  assert.match(installSource, /upgrade-agent\.ps1/);
  assert.match(installSource, /uninstall-agent\.ps1/);
  assert.match(installSource, /--once/);
  assert.match(installSource, /New-Service|sc\.exe create/);
  assert.match(installSource, /Start-Service/);
  assert.match(installSource, /agent-install-report\.md/);
  assert.match(installSource, /agent-install-report\.json/);

  assert.match(upgradeSource, /agent\.json/);
  assert.match(upgradeSource, /upgrade-agent\.ps1/);
  assert.match(upgradeSource, /uninstall-agent\.ps1/);
  assert.match(upgradeSource, /Stop-Service -Name \$serviceName -Force/);
  assert.match(upgradeSource, /Start-Service -Name \$serviceName/);
  assert.match(upgradeSource, /agent-upgrade-report\.md/);
  assert.match(upgradeSource, /agent-upgrade-report\.json/);

  assert.match(uninstallSource, /C:\\ProgramData\\WorkstationCFN\\uninstall-agent\.ps1/);
  assert.match(uninstallSource, /WorkstationCFNAgent/);
  assert.match(uninstallSource, /PRESERVE_CONFIG|PreserveConfig/);
  assert.match(uninstallSource, /agent-uninstall-report\.md/);
  assert.match(uninstallSource, /agent-uninstall-report\.json/);
});

test("agent upgrade scripts replace running binaries through a temporary file", () => {
  const linuxUpgrade = fs.readFileSync("scripts/upgrade-agent.sh", "utf8");
  const windowsUpgrade = fs.readFileSync("scripts/upgrade-agent.ps1", "utf8");

  assert.match(linuxUpgrade, /mktemp/);
  assert.match(linuxUpgrade, /curl -fsSL "\$SERVER\/agent\/workstation-agent-linux-amd64" -o "\$tmp_agent"/);
  assert.match(linuxUpgrade, /systemctl stop workstation-cfn-agent\.service/);
  assert.match(linuxUpgrade, /mv -f "\$tmp_agent" "\$INSTALL_DIR\/workstation-agent"/);
  assert.doesNotMatch(linuxUpgrade, /download_to_path "\$SERVER\/agent\/workstation-agent-linux-amd64" "\$INSTALL_DIR\/workstation-agent"/);

  assert.match(windowsUpgrade, /\$tempAgentPath/);
  assert.match(windowsUpgrade, /Invoke-WebRequest -UseBasicParsing -Uri \$Uri -OutFile \$Destination/);
  assert.match(windowsUpgrade, /Stop-Service -Name \$serviceName -Force/);
  assert.match(windowsUpgrade, /Move-Item -LiteralPath \$tempAgentPath -Destination \$agentPath -Force/);
  assert.doesNotMatch(windowsUpgrade, /workstation-agent-windows-amd64\.exe"\) -Destination \$agentPath/);
});

test("release packaging script includes server agents frontend scripts services and docs", () => {
  const source = fs.readFileSync("scripts/package-release.ps1", "utf8");
  const packageJson = JSON.parse(fs.readFileSync("package.json", "utf8"));
  const readme = fs.readFileSync("README.md", "utf8");
  assert.match(source, /workstation-server-linux-amd64/);
  assert.match(source, /workstation-agent-linux-amd64/);
  assert.match(source, /workstation-agent-windows-amd64\.exe/);
  assert.match(source, /frontend/);
  assert.match(source, /scripts/);
  assert.match(source, /services/);
  assert.match(source, /docs/);
  assert.match(source, /GOCACHE/);
  assert.match(source, /LASTEXITCODE/);
  assert.match(source, /field_runner\s*=\s*"scripts\/p0-field-runner\.sh"/);
  assert.match(source, /preflight\s*=\s*"scripts\/p0-site-preflight\.sh"/);
  assert.match(source, /evidence_collector\s*=\s*"scripts\/collect-p0-evidence\.sh"/);
  assert.match(source, /failure_drill\s*=\s*"scripts\/p0-failure-drill\.sh"/);
  assert.match(source, /troubleshooting_bundle\s*=\s*"scripts\/collect-troubleshooting-bundle\.sh"/);
  assert.match(source, /evidence_verifier\s*=\s*"scripts\/verify-p0-evidence\.cjs"/);
  assert.match(source, /gpu_runtime_preflight\s*=\s*"scripts\/gpu-runtime-preflight\.sh"/);
  assert.match(source, /npu_runtime_preflight\s*=\s*"scripts\/npu-runtime-preflight\.sh"/);
  assert.match(source, /windows_preflight\s*=\s*"scripts\/p0-windows-preflight\.ps1"/);
  assert.equal(packageJson.scripts["p0:verify"], "node scripts/verify-p0-evidence.cjs");
  assert.match(readme, /p0-field-runner\.sh/);
  assert.match(readme, /release\.json/);
});

test("k3s installs are pinned to bundled offline v1.35.5 assets", () => {
  const controlInstall = fs.readFileSync("scripts/install-control-plane.sh", "utf8");
  const agentInstall = fs.readFileSync("scripts/install-agent.sh", "utf8");
  const packageScript = fs.readFileSync("scripts/package-release.ps1", "utf8");
  const staticRoutes = fs.readFileSync("internal/server/app/static_routes.go", "utf8");

  for (const source of [controlInstall, agentInstall]) {
    assert.match(source, /v1\.35\.5\+k3s1/);
    assert.match(source, /assets\/k3s/);
    assert.doesNotMatch(source, /get\.k3s\.io/);
    assert.doesNotMatch(source, /curl -sfL "\$K3S_INSTALL_URL" \|/);
  }

  assert.match(controlInstall, /install_offline_k3s_server/);
  assert.match(agentInstall, /install_offline_k3s_agent/);
  assert.match(packageScript, /assets/);
  assert.match(packageScript, /k3s_version\s*=\s*"v1\.35\.5\+k3s1"/);
  assert.match(staticRoutes, /\/assets\/k3s\//);
});

test("Linux agent installer skips missing optional k3s airgap assets without raw curl errors", () => {
  const source = fs.readFileSync("scripts/install-agent.sh", "utf8");

  assert.match(source, /download_optional_to_path/);
  assert.match(source, /tmp_error="\$\(mktemp\)"/);
  assert.match(source, /curl -fsSL "\$url" -o "\$tmp_file" 2>"\$tmp_error"/);
  assert.match(source, /Optional asset skipped/);
  assert.match(source, /continuing without it/);
  assert.match(source, /rm -f "\$tmp_file" "\$tmp_error"/);
  assert.doesNotMatch(source, /if curl -fsSL "\$url" -o "\$tmp_file"; then/);
});

test("Windows dev launcher can restart platform with WSL k3s join metadata safely", () => {
  const source = fs.readFileSync("scripts/start-go-with-wsl-k3s.ps1", "utf8");

  assert.match(source, /wsl\.exe/);
  assert.match(source, /node-token/);
  assert.match(source, /src/);
  assert.match(source, /sed -n/);
  assert.match(source, /WORKSTATION_K3S_SERVER/);
  assert.match(source, /WORKSTATION_K3S_TOKEN/);
  assert.match(source, /WORKSTATION_K3S_NODE_NAME/);
  assert.match(source, /npm\.cmd/);
  assert.match(source, /run\s+"dev:background"/);
  assert.match(source, /\/healthz/);
  assert.match(source, /has_join_token/);
  assert.doesNotMatch(source, /\$LASTEXITCODE:/);
  assert.doesNotMatch(source, /Write-(?:Host|Output)\s+\$.*Token/i);
  assert.doesNotMatch(source, /Write-(?:Host|Output).*WORKSTATION_K3S_TOKEN/i);
});

test("Linux control-plane installer can install from release package layout", () => {
  const source = fs.readFileSync("scripts/install-control-plane.sh", "utf8");
  assert.match(source, /bin\/workstation-server-linux-amd64/);
  assert.match(source, /agents\/workstation-agent-linux-amd64/);
  assert.match(source, /agents\/workstation-agent-windows-amd64\.exe/);
});

test("P0 evidence collector writes a reproducible现场验收 report bundle", () => {
  const source = fs.readFileSync("scripts/collect-p0-evidence.sh", "utf8");
  assert.match(source, /EVIDENCE_DIR/);
  assert.match(source, /p0-acceptance-report\.md/);
  assert.match(source, /healthz\.json/);
  assert.match(source, /kubectl get nodes -o wide/);
  assert.match(source, /kubectl get pods -n workstation-system -o wide/);
  assert.match(source, /kubectl describe nodes/);
  assert.match(source, /nvidia-smi/);
  assert.match(source, /EXPECTED_NPU_NODES/);
  assert.match(source, /npu-smi\.txt/);
  assert.match(source, /OPENWEBUI_DEPLOYMENT/);
  assert.match(source, /OPENWEBUI_MODEL_CALL_FILE/);
  assert.match(source, /P0_ACCEPTANCE_REPORT_FILE/);
  assert.match(source, /openwebui-model-call\.txt/);
  assert.match(source, /openwebui-ollama-env\.txt/);
  assert.match(source, /printenv/);
  assert.match(source, /ollama-generate\.json/);
  assert.match(source, /embedding-response\.json/);
  assert.match(source, /rerank-response\.json/);
  assert.match(source, /p0-acceptance-check\.sh/);
  assert.match(source, /-f "scripts\/p0-acceptance-check\.sh"/);
  assert.match(source, /npm run p0:verify/);
  assert.match(source, /--preflight-dir/);
});

test("GPU runtime preflight script checks NVIDIA driver k3s capacity and device plugin", () => {
  const source = fs.readFileSync("scripts/gpu-runtime-preflight.sh", "utf8");
  assert.match(source, /nvidia-smi/);
  assert.match(source, /kubectl describe nodes/);
  assert.match(source, /nvidia\.com\/gpu/);
  assert.match(source, /nvidia-device-plugin|device-plugin/);
  assert.match(source, /containerd/);
  assert.match(source, /RuntimeClass|runtimeclass/);
});

test("NPU runtime preflight script checks Huawei Ascend tooling and k3s NPU scheduling evidence", () => {
  const source = fs.readFileSync("scripts/npu-runtime-preflight.sh", "utf8");
  assert.match(source, /EXPECTED_NPU_NODES/);
  assert.match(source, /npu-smi info/);
  assert.match(source, /Ascend|Huawei/);
  assert.match(source, /kubectl describe nodes/);
  assert.match(source, /huawei\.com\/Ascend910|huawei\.com\/ascend|npu/);
  assert.match(source, /device-plugin|ascend-device-plugin/);
  assert.match(source, /kubectl get pods -A/);
});

test("Linux agent installer supports safe real-site install and upgrade paths", () => {
  const source = fs.readFileSync("scripts/install-agent.sh", "utf8");
  assert.match(source, /id -u/);
  assert.match(source, /CONFIG_PATH/);
  assert.match(source, /LOG_PATH/);
  assert.match(source, /\/var\/log\/workstation-cfn\/agent\.log/);
  assert.match(source, /extract_server_from_config/);
  assert.match(source, /K3S_VERSION/);
  assert.match(source, /K3S_ASSET_URL/);
  assert.match(source, /gpu\|npu\|cpu/);
  assert.match(source, /first install requires --server and --token/);
  assert.match(source, /upgrade requires --server or an existing agent config/);
  assert.match(source, /systemctl enable --now workstation-cfn-agent\.service/);
  assert.match(source, /--log-file "\$LOG_PATH"/);
});

test("Linux control-plane installer waits for health and writes install evidence", () => {
  const source = fs.readFileSync("scripts/install-control-plane.sh", "utf8");
  assert.match(source, /WAIT_TIMEOUT_SECONDS/);
  assert.match(source, /INSTALL_LOG_DIR/);
  assert.match(source, /wait_for_healthz/);
  assert.match(source, /curl -fsS "http:\/\/127\.0\.0\.1:\$PORT\/healthz"/);
  assert.match(source, /systemctl status workstation-cfn\.service/);
  assert.match(source, /journalctl -u workstation-cfn\.service/);
  assert.match(source, /kubectl get nodes -o wide/);
  assert.match(source, /install-report\.md/);
  assert.match(source, /WorkstationCFN Control Plane Install Report/);
});

test("Windows control-plane installer waits for health and writes install evidence", () => {
  const source = fs.readFileSync("scripts/install-control-plane.ps1", "utf8");
  assert.match(source, /WaitTimeoutSeconds/);
  assert.match(source, /InstallLogDir/);
  assert.match(source, /Wait-ForHealthz/);
  assert.match(source, /http:\/\/127\.0\.0\.1:\$Port\/healthz/);
  assert.match(source, /Invoke-WebRequest/);
  assert.match(source, /Get-ScheduledTask/);
  assert.match(source, /Get-ScheduledTaskInfo/);
  assert.match(source, /healthz\.json/);
  assert.match(source, /workstation-cfn-task\.txt/);
  assert.match(source, /kubectl-nodes-wide\.txt/);
  assert.match(source, /install-report\.md/);
  assert.match(source, /WorkstationCFN Control Plane Install Report/);
});

test("Windows P0 preflight checks control-plane and agent prerequisites", () => {
  const source = fs.readFileSync("scripts/p0-windows-preflight.ps1", "utf8");
  const pilotGuide = fs.readFileSync("docs/operations/pilot-deployment-guide.md", "utf8");
  const checklist = fs.readFileSync("docs/product/mvp-acceptance-checklist-and-gap-plan.md", "utf8");

  assert.match(source, /ValidateSet\("control-plane", "agent"\)/);
  assert.match(source, /PrecheckReportDir/);
  assert.match(source, /p0-windows-preflight-report\.md/);
  assert.match(source, /Get-ComputerInfo/);
  assert.match(source, /Get-CimInstance Win32_OperatingSystem/);
  assert.match(source, /Get-PSDrive/);
  assert.match(source, /Test-NetConnection/);
  assert.match(source, /Invoke-WebRequest/);
  assert.match(source, /Get-ScheduledTask/);
  assert.match(source, /WorkstationCFN Control Plane/);
  assert.match(source, /Get-Service/);
  assert.match(source, /Win32_Service/);
  assert.match(source, /WorkstationCFNAgent/);
  assert.match(source, /agent\.log/);
  assert.match(source, /docker version/);
  assert.match(source, /kubectl get nodes -o wide/);
  assert.match(source, /失败项/);
  assert.match(pilotGuide, /p0-windows-preflight\.ps1/);
  assert.match(checklist, /P0-18/);
  assert.match(checklist, /Windows 预检/);
});

test("P0 site preflight checks control-plane worker and GPU prerequisites without destructive changes", () => {
  const source = fs.readFileSync("scripts/p0-site-preflight.sh", "utf8");
  assert.match(source, /PREFLIGHT_ROLE/);
  assert.match(source, /control-plane\|worker\|gpu\|npu/);
  assert.match(source, /PRECHECK_REPORT_DIR/);
  assert.match(source, /\/etc\/os-release/);
  assert.match(source, /Ubuntu/);
  assert.match(source, /63382/);
  assert.match(source, /6443/);
  assert.match(source, /MASTER_URL/);
  assert.match(source, /K3S_INSTALL_URL/);
  assert.match(source, /curl -fsS/);
  assert.match(source, /hostname -I/);
  assert.match(source, /MemTotal/);
  assert.match(source, /df -Pk/);
  assert.match(source, /nvidia-smi/);
  assert.match(source, /npu-smi info/);
  assert.match(source, /check_npu/);
  assert.match(source, /kubectl get nodes/);
  assert.doesNotMatch(source, /systemctl enable|systemctl disable|kubectl apply|kubectl delete|curl -sfL "\$K3S_INSTALL_URL" \|/);
});

test("P0 failure drill script captures node offline deployment failure and service health failure evidence", () => {
  const source = fs.readFileSync("scripts/p0-failure-drill.sh", "utf8");
  assert.match(source, /FAILURE_DRILL_DIR/);
  assert.match(source, /CONFIRM_FAILURE_DRILL/);
  assert.match(source, /NODE_NAME/);
  assert.match(source, /SERVICE_NAME/);
  assert.match(source, /systemctl stop workstation-cfn-agent/);
  assert.match(source, /kubectl scale deployment/);
  assert.match(source, /kubectl rollout status/);
  assert.match(source, /kubectl get events/);
  assert.match(source, /\/api\/v1\/dashboard\/overview/);
  assert.match(source, /\/api\/v1\/services/);
  assert.match(source, /failure-drill-report\.md/);
  assert.match(source, /node-offline-evidence\.txt/);
  assert.match(source, /restore/);
});

test("P0 failure drill can create and clean up an automatic deployment failure", () => {
  const source = fs.readFileSync("scripts/p0-failure-drill.sh", "utf8");
  const pilotGuide = fs.readFileSync("docs/operations/pilot-deployment-guide.md", "utf8");
  const checklist = fs.readFileSync("docs/product/mvp-acceptance-checklist-and-gap-plan.md", "utf8");

  assert.match(source, /ENABLE_DEPLOYMENT_FAILURE_DRILL/);
  assert.match(source, /FAILURE_DEPLOYMENT_NAME/);
  assert.match(source, /workstation-cfn\/p0-intentional-image-pull-failure/);
  assert.match(source, /kubectl create deployment/);
  assert.match(source, /kubectl rollout status deployment "\$FAILURE_DEPLOYMENT_NAME"/);
  assert.match(source, /kubectl describe deployment "\$FAILURE_DEPLOYMENT_NAME"/);
  assert.match(source, /kubectl get pods -n "\$NAMESPACE"/);
  assert.match(source, /kubectl delete deployment "\$FAILURE_DEPLOYMENT_NAME"/);
  assert.match(source, /deployment-failure-rollout\.txt/);
  assert.match(source, /deployment-failure-events\.txt/);
  assert.match(source, /cleanup-deployment-failure\.txt/);
  assert.match(pilotGuide, /ENABLE_DEPLOYMENT_FAILURE_DRILL=1/);
  assert.match(checklist, /自动部署失败演练/);
});

test("troubleshooting bundle script collects support evidence without leaking tokens", () => {
  const source = fs.readFileSync("scripts/collect-troubleshooting-bundle.sh", "utf8");
  assert.match(source, /TROUBLESHOOTING_DIR/);
  assert.match(source, /WORKSTATION_TOKEN/);
  assert.match(source, /redact_file/);
  assert.match(source, /Authorization: Bearer REDACTED/);
  assert.match(source, /healthz\.json/);
  assert.match(source, /systemctl status workstation-cfn\.service/);
  assert.match(source, /journalctl -u workstation-cfn\.service/);
  assert.match(source, /systemctl status workstation-cfn-agent\.service/);
  assert.match(source, /journalctl -u workstation-cfn-agent\.service/);
  assert.match(source, /kubectl get nodes -o wide/);
  assert.match(source, /kubectl get pods -A -o wide/);
  assert.match(source, /kubectl describe nodes/);
  assert.match(source, /kubectl get events -A/);
  assert.match(source, /nvidia-smi/);
  assert.match(source, /npu-smi info/);
  assert.match(source, /\/api\/v1\/dashboard\/overview/);
  assert.match(source, /\/api\/v1\/nodes/);
  assert.match(source, /\/api\/v1\/services/);
  assert.match(source, /troubleshooting-report\.md/);
});

test("P0 field runner orchestrates preflight evidence drill troubleshooting and verification", () => {
  const source = fs.readFileSync("scripts/p0-field-runner.sh", "utf8");
  const pilotGuide = fs.readFileSync("docs/operations/pilot-deployment-guide.md", "utf8");
  const checklist = fs.readFileSync("docs/product/mvp-acceptance-checklist-and-gap-plan.md", "utf8");

  assert.match(source, /P0_RUN_DIR/);
  assert.match(source, /P0_PHASES/);
  assert.match(source, /preflight,evidence,acceptance,drill,troubleshooting,verify/);
  assert.match(source, /PREFLIGHT_ROLES/);
  assert.match(source, /control-plane,gpu/);
  assert.match(source, /append_npu_preflight_role/);
  assert.match(source, /EXPECTED_NPU_NODES[\s\S]*(?:-gt 0|-le 0)/);
  assert.match(source, /PREFLIGHT_ROLES="\$PREFLIGHT_ROLES,npu"/);
  assert.match(source, /PREFLIGHT_ROLE/);
  assert.match(source, /preflight_dirs/);
  assert.match(source, /scripts\/p0-site-preflight\.sh/);
  assert.match(source, /scripts\/collect-p0-evidence\.sh/);
  assert.match(source, /scripts\/p0-acceptance-check\.sh/);
  assert.match(source, /scripts\/p0-failure-drill\.sh/);
  assert.match(source, /scripts\/collect-troubleshooting-bundle\.sh/);
  assert.match(source, /npm run p0:verify/);
  assert.match(source, /--failure-drill-dir/);
  assert.match(source, /--troubleshooting-dir/);
  assert.match(source, /WINDOWS_PREFLIGHT_DIR/);
  assert.match(source, /--windows-preflight-dir/);
  assert.match(source, /INSTALL_EVIDENCE_DIR/);
  assert.match(source, /--install-evidence-dir/);
  assert.match(source, /STRICT_SITE/);
  assert.match(source, /--strict-site/);
  assert.match(source, /GAP_REPORT/);
  assert.match(source, /--gap-report/);
  assert.match(source, /P0_ACCEPTANCE_REPORT_FILE/);
  assert.match(source, /--acceptance-report-file/);
  assert.match(source, /UI_SCREENSHOT_DIR/);
  assert.match(source, /ui-dashboard-overview\.png/);
  assert.match(source, /copy_ui_screenshots/);
  assert.match(source, /--preflight-dir/);
  assert.match(source, /for role in/);
  assert.match(source, /p0-field-run-report\.md/);
  assert.match(source, /RUN_VERIFY/);
  assert.match(source, /P0_RUN_DRY_RUN/);
  assert.match(source, /validate_required_inputs/);
  assert.match(source, /WORKSTATION_TOKEN is required/);
  assert.match(source, /INSTALL_EVIDENCE_DIR is required/);
  assert.match(source, /AGENT_INSTALL_EVIDENCE_DIRS is required/);
  assert.match(source, /P0_ACCEPTANCE_REPORT_FILE is required/);
  assert.match(source, /EXPECTED_NODES must be a positive integer/);
  assert.match(source, /EXPECTED_GPU_NODES must be a non-negative integer/);
  assert.match(source, /EXPECTED_NPU_NODES must be a non-negative integer/);
  assert.match(source, /EXPECTED_NODES/);
  assert.match(source, /api-nodes\.json/);
  assert.match(source, /has_phase evidence/);
  assert.match(source, /env\s+\\?\s*PRECHECK_REPORT_DIR/);
  assert.match(source, /env\s+\\?\s*[\s\S]*CONTROL_PLANE_URL/);
  assert.match(source, /PREFLIGHT_DIRS="\$\(join_by_path_delimiter/);
  assert.match(source, /OLLAMA_MODEL/);
  assert.match(source, /OPENWEBUI_URL/);
  assert.match(source, /OPENWEBUI_MODEL_CALL_FILE/);
  assert.match(source, /P0_ACCEPTANCE_REPORT_FILE/);
  assert.match(source, /EMBEDDING_URL/);
  assert.match(source, /RERANK_URL/);
  assert.match(pilotGuide, /p0-field-runner\.sh/);
  assert.match(pilotGuide, /PREFLIGHT_ROLES=control-plane,gpu/);
  assert.match(pilotGuide, /PREFLIGHT_ROLES=control-plane,gpu,npu/);
  assert.match(pilotGuide, /preflight-npu/);
  assert.match(pilotGuide, /STRICT_SITE=1/);
  assert.match(pilotGuide, /--strict-site/);
  assert.match(checklist, /P0-16/);
  assert.match(checklist, /现场执行器/);
});
