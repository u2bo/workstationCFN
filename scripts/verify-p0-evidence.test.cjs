const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const test = require("node:test");

const { createEvidenceGapReport, verifyEvidenceDirectory } = require("./verify-p0-evidence.cjs");

const temporaryDirs = [];

function makeDir(name) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), `workstation-cfn-${name}-`));
  temporaryDirs.push(dir);
  return dir;
}

test.after(() => {
  for (const dir of temporaryDirs.reverse()) {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

function write(file, content) {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, content, "utf8");
}

function writeTinyPng(file) {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(
    file,
    Buffer.from(
      "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
      "base64",
    ),
  );
}

function writeControlPlaneInstallEvidence(dir, elapsedSeconds = 1200) {
  write(
    path.join(dir, "install-report.md"),
    [
      "# WorkstationCFN Control Plane Install Report",
      "",
      "Result: passed",
      `Elapsed seconds: ${elapsedSeconds}`,
      "",
      "- healthz.json",
      "- workstation-cfn.status.txt",
    ].join("\n"),
  );
  write(path.join(dir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(dir, "workstation-cfn.status.txt"), "Active: active (running)");
}

function writeAgentInstallEvidence(dir, nodeName, elapsedSeconds = 360) {
  write(
    path.join(dir, `${nodeName}-agent-install-report.md`),
    [
      "# WorkstationCFN Agent Install Report",
      "",
      "Result: passed",
      `Node name: ${nodeName}`,
      "Node type: gpu",
      "Agent registration: passed",
      "k3s worker join: passed",
      `Elapsed seconds: ${elapsedSeconds}`,
    ].join("\n"),
  );
}

function writeAgentInstallEvidenceBundle(dir) {
  writeAgentInstallEvidence(path.join(dir, "agent-install-evidence"), "gpu-01", 420);
  writeAgentInstallEvidence(path.join(dir, "agent-install-evidence"), "cpu-01", 300);
  writeAgentInstallEvidence(path.join(dir, "agent-install-evidence"), "win-01", 240);
}

function writeApiServicesEvidence(dir, services) {
  write(path.join(dir, "api-services.json"), JSON.stringify({ data: services }));
}

function writeTroubleshootingEvidence(dir) {
  write(path.join(dir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(dir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(dir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(dir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");
}

function writeNpuEvidence(dir) {
  write(path.join(dir, "npu-smi.txt"), "NPU ID Chip Huawei Ascend 910B Memory-Usage 1024/32768");
  write(
    path.join(dir, "kubectl-nodes-wide.txt"),
    [
      "NAME STATUS ROLES AGE VERSION",
      "master Ready control-plane 1h v1.29.0+k3s1",
      "gpu-01 Ready <none> 1h v1.29.0+k3s1",
      "cpu-01 Ready <none> 1h v1.29.0+k3s1",
      "win-01 Ready <none> 1h v1.29.0+k3s1",
      "npu-01 Ready <none> 1h v1.29.0+k3s1",
    ].join("\n"),
  );
  write(path.join(dir, "kubectl-describe-nodes.txt"), "Capacity:\n  nvidia.com/gpu: 1\n  huawei.com/Ascend910: 1\n");
  write(
    path.join(dir, "npu-runtime-preflight.txt"),
    [
      "[PASS] npu-smi info is available",
      "[PASS] Huawei Ascend NPU output is visible",
      "[PASS] kubectl can access k3s nodes",
      "[PASS] k3s node capacity exposes Huawei Ascend/NPU resources",
      "NPU runtime preflight completed with 0 failure(s), 0 warning(s).",
    ].join("\n"),
  );
  write(
    path.join(dir, "api-nodes.json"),
    JSON.stringify({
      data: [{
        id: "node_gpu_01",
        name: "gpu-01",
        node_type: "gpu",
        status: "online",
        accelerators: [{
          type: "nvidia_gpu",
          vendor: "NVIDIA",
          model: "RTX 4090",
          memory_total_bytes: 24000,
          memory_used_bytes: 12000,
          utilization_percent: 68,
          temperature_celsius: 72,
          driver_version: "550.54",
        }],
      }, {
        id: "node_npu_01",
        name: "npu-01",
        node_type: "npu",
        status: "online",
        accelerators: [{
          type: "huawei_ascend_npu",
          vendor: "Huawei",
          model: "Ascend 910B",
          memory_total_bytes: 32768,
          memory_used_bytes: 1024,
          utilization_percent: 35,
          temperature_celsius: 61,
        }],
      }],
    }),
  );
  writeAgentInstallEvidence(path.join(dir, "agent-install-evidence"), "npu-01", 360);
}

function writeCompleteEvidence(dir) {
  write(path.join(dir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(
    path.join(dir, "kubectl-nodes-wide.txt"),
    [
      "NAME STATUS ROLES AGE VERSION",
      "master Ready control-plane 1h v1.29.0+k3s1",
      "gpu-01 Ready <none> 1h v1.29.0+k3s1",
      "cpu-01 Ready <none> 1h v1.29.0+k3s1",
      "win-01 Ready <none> 1h v1.29.0+k3s1",
    ].join("\n"),
  );
  write(path.join(dir, "kubectl-describe-nodes.txt"), "Capacity:\n  nvidia.com/gpu: 1\n");
  write(path.join(dir, "nvidia-smi.txt"), "NVIDIA-SMI 555.42.06 Driver Version: 555.42.06");
  write(
    path.join(dir, "api-nodes.json"),
    JSON.stringify({
      data: [{
        id: "node_gpu_01",
        name: "gpu-01",
        node_type: "gpu",
        status: "online",
        accelerator_summary: { type: "nvidia_gpu", count: 1, models: ["RTX 4090"] },
        resource_summary: { accelerator_usage_percent: 68 },
        accelerators: [{
          type: "nvidia_gpu",
          vendor: "NVIDIA",
          model: "RTX 4090",
          memory_total_bytes: 24000,
          memory_used_bytes: 12000,
          utilization_percent: 68,
          temperature_celsius: 72,
          driver_version: "550.54",
        }],
      }],
    }),
  );
  write(
    path.join(dir, "api-dashboard-overview.json"),
    JSON.stringify({
      node_health: { total: 4, online: 4, offline: 0 },
      service_health: { total: 3, running: 3, abnormal: 0 },
      incidents: [],
      recent_tasks: [],
    }),
  );
  writeApiServicesEvidence(dir, [
    {
      id: "svc_ollama",
      name: "ollama",
      template_type: "llm",
      node_id: "node_gpu_01",
      status: "running",
      health_status: "passing",
      image: "ollama/ollama:latest",
      ports: [{ container: 11434, host: 11434 }],
      service_name: "ollama",
      node: { id: "node_gpu_01", name: "gpu-01" },
    },
    {
      id: "svc_openwebui",
      name: "openwebui",
      template_type: "openwebui",
      node_id: "node_gpu_01",
      status: "running",
      health_status: "passing",
      image: "ghcr.io/open-webui/open-webui:main",
      ports: [{ container: 8080, host: 30080 }],
      service_name: "openwebui",
      node: { id: "node_gpu_01", name: "gpu-01" },
    },
    {
      id: "svc_bge_embedding",
      name: "bge-embedding",
      template_type: "embedding",
      node_id: "node_gpu_01",
      status: "running",
      health_status: "passing",
      image: "workstation-cfn/bge-embedding:0.1.0",
      ports: [{ container: 8000, host: 8000 }],
      service_name: "bge-embedding",
      node: { id: "node_gpu_01", name: "gpu-01" },
    },
  ]);
  write(
    path.join(dir, "gpu-runtime-preflight.txt"),
    [
      "[PASS] nvidia-smi is available",
      "[PASS] kubectl can access k3s nodes",
      "[PASS] k3s node capacity exposes nvidia.com/gpu",
      "[PASS] NVIDIA device-plugin pod is visible",
      "GPU runtime preflight completed with 0 failure(s), 0 warning(s).",
    ].join("\n"),
  );
  write(path.join(dir, "ollama-tags.json"), '{"models":[{"name":"llama3.1:8b"}]}');
  write(path.join(dir, "ollama-generate.json"), '{"response":"pong"}');
  write(path.join(dir, "ollama-rollout.txt"), 'deployment "ollama" successfully rolled out');
  write(path.join(dir, "ollama-service.txt"), "NAME TYPE CLUSTER-IP PORT(S)\nollama ClusterIP 10.43.1.10 11434/TCP");
  write(path.join(dir, "openwebui-health.txt"), "ok");
  write(path.join(dir, "openwebui-ollama-env.txt"), "OLLAMA_BASE_URL=http://ollama.workstation-system.svc.cluster.local:11434");
  write(path.join(dir, "openwebui-model-call.txt"), "OpenWebUI model call succeeded: assistant response pong, HTTP 200");
  write(path.join(dir, "openwebui-rollout.txt"), 'deployment "openwebui" successfully rolled out');
  write(path.join(dir, "openwebui-service.txt"), "NAME TYPE CLUSTER-IP PORT(S)\nopenwebui NodePort 10.43.1.20 8080:30080/TCP");
  write(path.join(dir, "bge-embedding-rollout.txt"), 'deployment "bge-embedding" successfully rolled out');
  write(path.join(dir, "bge-embedding-service.txt"), "NAME TYPE CLUSTER-IP PORT(S)\nbge-embedding ClusterIP 10.43.1.30 8000/TCP");
  write(
    path.join(dir, "service-resource-usage.txt"),
    [
      "NAME CPU(cores) MEMORY(bytes)",
      "ollama-7f9d 620m 3Gi",
      "openwebui-5c8d 40m 512Mi",
      "bge-embedding-6d88 220m 2Gi",
      "Resources:",
      "  limits:",
      "    nvidia.com/gpu: 1",
    ].join("\n"),
  );
  write(path.join(dir, "embedding-health.txt"), "HTTP 200 ready");
  write(path.join(dir, "embedding-response.json"), '{"model":"BAAI/bge-m3","data":[{"embedding":[0.1,0.2],"index":0}]}');
  write(path.join(dir, "failure-drill-report.md"), "- [x] 节点离线\n- [x] 部署失败\n- [x] 服务健康失败\n");
  write(path.join(dir, "node-offline-evidence.txt"), "node gpu-01 offline; dashboard shows 节点离线");
  write(path.join(dir, "deployment-failure-rollout.txt"), "deployment rollout failed with ImagePullBackOff");
  write(path.join(dir, "deployment-failure-events.txt"), "Failed to pull image workstation-cfn/p0-intentional-image-pull-failure:missing");
  write(path.join(dir, "after-deployment-failure-dashboard-overview.json"), '{"incidents":[{"type":"deployment_failure"}]}');
  write(path.join(dir, "after-health-failure-dashboard-overview.json"), '{"incidents":[{"type":"health_failure"}]}');
  write(path.join(dir, "after-health-failure-services.json"), '[{"health_status":"unhealthy"}]');
  write(path.join(dir, "after-health-failure-events.txt"), "Scaled deployment to zero");
  writeTinyPng(path.join(dir, "ui-dashboard-overview.png"));
  writeTinyPng(path.join(dir, "ui-nodes-list.png"));
  writeTinyPng(path.join(dir, "ui-services-list.png"));
  writeTinyPng(path.join(dir, "ui-failure-drill.png"));
  write(path.join(dir, "preflight-control-plane", "p0-site-preflight-report.md"), "角色：control-plane\n- 失败项：0\n");
  write(path.join(dir, "preflight-gpu", "p0-site-preflight-report.md"), "角色：gpu\n- 失败项：0\n");
  writeAgentInstallEvidenceBundle(dir);
  write(
    path.join(dir, "p0-acceptance-report.md"),
    [
      "# WorkstationCFN P0 现场验收报告",
      "",
      "## Go / No-Go 手工判定",
      "",
      "- [x] Control plane install completed within 30 minutes with install-report evidence.",
      "- [x] 至少 3 台子节点完成接入",
      "- [x] Agent install evidence covers 3 child nodes.",
      "- [x] GPU runtime passed with gpu-runtime-preflight and nvidia.com/gpu evidence.",
      "- [x] api-dashboard-overview includes node_health, service_health, and incidents.",
      "- [x] api-services includes Ollama, OpenWebUI, and BGE service list API data.",
      "- [x] Ollama deployment rollout and API evidence passed.",
      "- [x] OpenWebUI model call uses OLLAMA_BASE_URL svc.cluster.local evidence.",
      "- [x] BGE Embedding response or Rerank response contains vector or score evidence.",
      "- [x] service-resource-usage includes CPU, memory, and nvidia.com/gpu allocation evidence.",
      "- [x] UI screenshots include ui-dashboard-overview, ui-nodes-list, ui-services-list, and ui-failure-drill.",
      "- [x] Failure drill covers node offline, deployment failure, and health failure.",
      "",
      "试点 MVP Go/No-Go：Go",
      "签核人：QA Lead",
      "签核日期：2026-05-23",
    ].join("\n"),
  );
}

function writeAmdCompleteEvidence(dir) {
  writeCompleteEvidence(dir);
  write(path.join(dir, "kubectl-describe-nodes.txt"), "Capacity:\n  amd.com/gpu: 1\n");
  fs.rmSync(path.join(dir, "nvidia-smi.txt"), { force: true });
  write(path.join(dir, "amd-smi.txt"), "GPU: 0\nASIC: AMD Instinct MI300X\nROCm version: 7.2.1\n");
  write(
    path.join(dir, "api-nodes.json"),
    JSON.stringify({
      data: [{
        id: "node_gpu_01",
        name: "gpu-01",
        node_type: "gpu",
        status: "online",
        accelerator_summary: { type: "gpu", count: 1, models: ["AMD Instinct MI300X"] },
        resource_summary: { accelerator_usage_percent: 68 },
        accelerators: [{
          type: "gpu",
          vendor: "AMD",
          model: "AMD Instinct MI300X",
          memory_total_bytes: 192000,
          memory_used_bytes: 48000,
          utilization_percent: 68,
          temperature_celsius: 72,
          driver_version: "amdgpu 6.14.4",
          runtime_version: "ROCm 7.2.1",
          runtime_resource_name: "amd.com/gpu",
        }],
      }],
    }),
  );
  write(
    path.join(dir, "gpu-runtime-preflight.txt"),
    [
      "[PASS] amd-smi metric --json is available",
      "[PASS] kubectl can access k3s nodes",
      "[PASS] k3s node capacity exposes amd.com/gpu",
      "[PASS] AMD device-plugin pod is visible",
      "AMD GPU runtime preflight completed with 0 failure(s), 0 warning(s).",
    ].join("\n"),
  );
  write(
    path.join(dir, "service-resource-usage.txt"),
    [
      "NAME CPU(cores) MEMORY(bytes)",
      "ollama-7f9d 620m 3Gi",
      "openwebui-5c8d 40m 512Mi",
      "bge-embedding-6d88 220m 2Gi",
      "Resources:",
      "  limits:",
      "    amd.com/gpu: 1",
    ].join("\n"),
  );
  write(
    path.join(dir, "p0-acceptance-report.md"),
    [
      "# WorkstationCFN P0 site acceptance report",
      "",
      "## Go / No-Go",
      "",
      "- [x] Control plane install completed within 30 minutes with install-report evidence.",
      "- [x] Agent install evidence covers 3 child nodes.",
      "- [x] GPU runtime passed with gpu-runtime-preflight and amd.com/gpu evidence.",
      "- [x] api-dashboard-overview includes node_health, service_health, and incidents.",
      "- [x] api-services includes Ollama, OpenWebUI, and BGE service list API data.",
      "- [x] Ollama deployment rollout and API evidence passed.",
      "- [x] OpenWebUI model call uses OLLAMA_BASE_URL svc.cluster.local evidence.",
      "- [x] BGE Embedding response or Rerank response contains vector or score evidence.",
      "- [x] service-resource-usage includes CPU, memory, and amd.com/gpu allocation evidence.",
      "- [x] UI screenshots include ui-dashboard-overview, ui-nodes-list, ui-services-list, and ui-failure-drill.",
      "- [x] Failure drill covers node offline, deployment failure, and health failure.",
      "",
      "Go/No-Go: Go",
      "Signed by: QA Lead",
      "Date: 2026-06-11",
    ].join("\n"),
  );
}

test("P0 evidence verifier accepts a complete 1 master plus 3 nodes evidence bundle", () => {
  const dir = makeDir("complete");
  writeCompleteEvidence(dir);

  const result = verifyEvidenceDirectory(dir, { expectedNodes: 4, expectedGpuNodes: 1 });

  assert.equal(result.ok, true);
  assert.equal(result.failures.length, 0);
});

test("P0 strict site verifier accepts AMD GPU evidence with ROCm runtime resource", () => {
  const evidenceDir = makeDir("complete-amd");
  const installEvidenceDir = makeDir("complete-amd-install");
  const troubleshootingDir = makeDir("complete-amd-troubleshooting");
  writeAmdCompleteEvidence(evidenceDir);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    gpuVendor: "amd",
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, true);
  assert.equal(result.failures.length, 0);
  assert.match(result.checks.join("\n"), /found AMD GPU capacity 1/);
  assert.match(result.checks.join("\n"), /GPU runtime preflight evidence has zero failures/);
});

test("P0 evidence verifier rejects missing 1 master plus 3 nodes and model-call evidence", () => {
  const dir = makeDir("missing");
  write(path.join(dir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(dir, "kubectl-nodes-wide.txt"), "NAME STATUS\nmaster Ready\n");
  write(path.join(dir, "kubectl-describe-nodes.txt"), "Capacity:\n  cpu: 8\n");

  const result = verifyEvidenceDirectory(dir, { expectedNodes: 4, expectedGpuNodes: 1 });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /expected at least 4 Ready nodes/);
  assert.match(result.failures.join("\n"), /expected at least 1 NVIDIA GPU capacity/);
  assert.match(result.failures.join("\n"), /ollama-generate\.json/);
  assert.match(result.failures.join("\n"), /openwebui-ollama-env\.txt/);
  assert.match(result.failures.join("\n"), /failure-drill-report\.md/);
  assert.match(result.failures.join("\n"), /control-plane preflight/);
  assert.match(result.failures.join("\n"), /gpu preflight/);
  assert.match(result.failures.join("\n"), /p0-acceptance-report\.md/);
});

test("P0 evidence verifier rejects Ready nodes without a control-plane master", () => {
  const dir = makeDir("missing-control-plane-node");
  writeCompleteEvidence(dir);
  write(
    path.join(dir, "kubectl-nodes-wide.txt"),
    [
      "NAME STATUS ROLES AGE VERSION",
      "worker-01 Ready <none> 1h v1.29.0+k3s1",
      "worker-02 Ready <none> 1h v1.29.0+k3s1",
      "worker-03 Ready <none> 1h v1.29.0+k3s1",
      "worker-04 Ready <none> 1h v1.29.0+k3s1",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(dir, { expectedNodes: 4, expectedGpuNodes: 1 });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /expected at least 1 Ready control-plane node/);
});

test("P0 evidence verifier rejects invalid expected node count inputs", () => {
  const dir = makeDir("invalid-expected-counts");
  writeCompleteEvidence(dir);

  const result = verifyEvidenceDirectory(dir, {
    expectedNodes: "not-a-number",
    expectedGpuNodes: "gpu",
    expectedNpuNodes: "npu",
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /EXPECTED_NODES must be a positive integer/);
  assert.match(result.failures.join("\n"), /EXPECTED_GPU_NODES must be a non-negative integer/);
  assert.match(result.failures.join("\n"), /EXPECTED_NPU_NODES must be a non-negative integer/);
});

test("P0 evidence verifier can read failure drill report from a separate directory", () => {
  const evidenceDir = makeDir("evidence");
  const drillDir = makeDir("drill");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "failure-drill-report.md"));
  write(path.join(drillDir, "failure-drill-report.md"), "- [x] 节点离线\n- [x] 部署失败\n- [x] 服务健康失败\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    failureDrillDir: drillDir,
  });

  assert.equal(result.ok, true);
});

test("P0 evidence verifier can read preflight reports from separate directories", () => {
  const evidenceDir = makeDir("evidence-preflight");
  const controlPlanePreflightDir = makeDir("preflight-control");
  const gpuPreflightDir = makeDir("preflight-gpu");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "preflight-control-plane"), { recursive: true, force: true });
  fs.rmSync(path.join(evidenceDir, "preflight-gpu"), { recursive: true, force: true });
  write(path.join(controlPlanePreflightDir, "p0-site-preflight-report.md"), "角色：control-plane\n- 失败项：0\n");
  write(path.join(gpuPreflightDir, "p0-site-preflight-report.md"), "角色：gpu\n- 失败项：0\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    preflightDirs: [controlPlanePreflightDir, gpuPreflightDir],
  });

  assert.equal(result.ok, true);
});

test("P0 evidence verifier rejects preflight reports with failures", () => {
  const evidenceDir = makeDir("bad-preflight");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "preflight-gpu", "p0-site-preflight-report.md"), "角色：gpu\n- 失败项：1\n");

  const result = verifyEvidenceDirectory(evidenceDir, { expectedNodes: 4, expectedGpuNodes: 1 });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /gpu preflight has failures/);
});

test("P0 evidence verifier requires NPU evidence when expected NPU nodes is positive", () => {
  const evidenceDir = makeDir("npu-missing");
  writeCompleteEvidence(evidenceDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    expectedNpuNodes: 1,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /npu-smi\.txt/);
});

test("P0 evidence verifier accepts Huawei Ascend NPU evidence when required", () => {
  const evidenceDir = makeDir("npu-complete");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "npu-smi.txt"), "NPU ID Chip Huawei Ascend 910B Memory-Usage 1024/32768");
  write(path.join(evidenceDir, "kubectl-describe-nodes.txt"), "Capacity:\n  nvidia.com/gpu: 1\n  huawei.com/Ascend910: 1\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    expectedNpuNodes: 1,
  });

  assert.equal(result.ok, true);
});

test("P0 strict site verifier requires dashboard API NPU accelerator metrics when NPU nodes are expected", () => {
  const evidenceDir = makeDir("strict-site-missing-api-npu-metrics");
  const installEvidenceDir = makeDir("strict-api-npu-metrics-install-evidence");
  const troubleshootingDir = makeDir("strict-api-npu-metrics-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeNpuEvidence(evidenceDir);
  write(path.join(evidenceDir, "api-nodes.json"), JSON.stringify({ data: [] }));
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    expectedNpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /api-nodes\.json.*NPU accelerator metrics/);
});

test("P0 strict site verifier requires NPU runtime preflight evidence when NPU nodes are expected", () => {
  const evidenceDir = makeDir("strict-site-missing-npu-runtime");
  const installEvidenceDir = makeDir("strict-npu-runtime-install-evidence");
  const troubleshootingDir = makeDir("strict-npu-runtime-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeNpuEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "npu-runtime-preflight.txt"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    expectedNpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires NPU runtime preflight evidence/);
});

test("P0 strict site verifier requires NPU site preflight when NPU nodes are expected", () => {
  const evidenceDir = makeDir("strict-site-missing-npu-preflight");
  const installEvidenceDir = makeDir("strict-npu-preflight-install-evidence");
  const troubleshootingDir = makeDir("strict-npu-preflight-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeNpuEvidence(evidenceDir);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    expectedNpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires npu preflight report when NPU nodes are expected/);
});

test("P0 evidence verifier rejects NPU runtime preflight evidence with failures", () => {
  const evidenceDir = makeDir("bad-npu-runtime");
  writeCompleteEvidence(evidenceDir);
  writeNpuEvidence(evidenceDir);
  write(
    path.join(evidenceDir, "npu-runtime-preflight.txt"),
    [
      "[PASS] npu-smi info is available",
      "[FAIL] k3s reports 0 NPU capacity entries; expected at least 1",
      "NPU runtime preflight completed with 1 failure(s), 0 warning(s).",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    expectedNpuNodes: 1,
    strictSite: true,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /NPU runtime preflight evidence reports failures/);
});

test("P0 evidence verifier rejects OpenWebUI evidence that does not point to platform Ollama service DNS", () => {
  const evidenceDir = makeDir("openwebui-external");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "openwebui-ollama-env.txt"), "OLLAMA_BASE_URL=http://external-ollama.example.com:11434");

  const result = verifyEvidenceDirectory(evidenceDir, { expectedNodes: 4, expectedGpuNodes: 1 });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /OpenWebUI.*OLLAMA_BASE_URL.*svc\.cluster\.local/);
});

test("P0 strict site verifier requires OpenWebUI model call evidence", () => {
  const evidenceDir = makeDir("strict-site-missing-openwebui-call");
  const installEvidenceDir = makeDir("strict-missing-openwebui-call-install-evidence");
  const troubleshootingDir = makeDir("strict-missing-openwebui-call-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "openwebui-model-call.txt"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires OpenWebUI model call evidence/);
});

test("P0 strict site verifier rejects OpenWebUI model call evidence without a response signal", () => {
  const evidenceDir = makeDir("strict-site-bad-openwebui-call");
  const installEvidenceDir = makeDir("strict-bad-openwebui-call-install-evidence");
  const troubleshootingDir = makeDir("strict-bad-openwebui-call-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "openwebui-model-call.txt"), "Opened the page, no chat request was made");
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /openwebui-model-call\.txt must include a model response signal/);
});

test("P0 strict site verifier rejects BGE response evidence without matching health evidence", () => {
  const evidenceDir = makeDir("strict-site-bge-missing-health");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "embedding-health.txt"), { force: true });

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /BGE embedding evidence requires embedding-health\.txt/);
});

test("P0 evidence verifier rejects embedding evidence without a numeric vector", () => {
  const evidenceDir = makeDir("bad-bge-embedding-vector");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "embedding-response.json"), '{"model":"BAAI/bge-m3","data":[{"embedding":["bad"]}]}');

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /embedding-response\.json must include at least one numeric embedding vector/);
});

test("P0 evidence verifier rejects rerank evidence without a numeric score", () => {
  const evidenceDir = makeDir("bad-bge-rerank-score");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "embedding-health.txt"), { force: true });
  fs.rmSync(path.join(evidenceDir, "embedding-response.json"), { force: true });
  write(path.join(evidenceDir, "rerank-health.txt"), "healthy");
  write(path.join(evidenceDir, "rerank-response.json"), '{"model":"BAAI/bge-reranker-v2-m3","results":[{"index":0,"document":"hello workstation"}]}');

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /rerank-response\.json must include at least one result with a numeric score/);
});

test("P0 evidence verifier accepts valid BGE rerank-only evidence", () => {
  const evidenceDir = makeDir("good-bge-rerank-only");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "embedding-health.txt"), { force: true });
  fs.rmSync(path.join(evidenceDir, "embedding-response.json"), { force: true });
  fs.rmSync(path.join(evidenceDir, "bge-embedding-rollout.txt"), { force: true });
  fs.rmSync(path.join(evidenceDir, "bge-embedding-service.txt"), { force: true });
  write(path.join(evidenceDir, "bge-rerank-rollout.txt"), 'deployment "bge-rerank" successfully rolled out');
  write(path.join(evidenceDir, "bge-rerank-service.txt"), "NAME TYPE CLUSTER-IP PORT(S)\nbge-rerank ClusterIP 10.43.1.31 8000/TCP");
  write(path.join(evidenceDir, "rerank-health.txt"), "HTTP 200 healthy");
  write(path.join(evidenceDir, "rerank-response.json"), '{"model":"BAAI/bge-reranker-v2-m3","results":[{"index":0,"score":0.99,"document":"hello workstation"}]}');

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
  });

  assert.equal(result.ok, true);
  assert.match(result.checks.join("\n"), /BGE rerank evidence is present/);
});

test("P0 strict site verifier requires Ollama rollout evidence", () => {
  const evidenceDir = makeDir("strict-missing-ollama-rollout");
  const installEvidenceDir = makeDir("strict-missing-ollama-rollout-install");
  const troubleshootingDir = makeDir("strict-missing-ollama-rollout-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "ollama-rollout.txt"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires Ollama rollout evidence/);
});

test("P0 strict site verifier rejects rollout and service evidence for the wrong workload name", () => {
  const evidenceDir = makeDir("strict-wrong-rollout-service-name");
  const installEvidenceDir = makeDir("strict-wrong-rollout-service-install");
  const troubleshootingDir = makeDir("strict-wrong-rollout-service-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "ollama-rollout.txt"), 'deployment "not-ollama" successfully rolled out');
  write(path.join(evidenceDir, "ollama-service.txt"), "NAME TYPE CLUSTER-IP PORT(S)\nnot-ollama ClusterIP 10.43.1.10 11434/TCP");
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /ollama-rollout\.txt must mention Ollama workload/);
  assert.match(result.failures.join("\n"), /Ollama service evidence must mention Ollama service/);
});

test("P0 strict site verifier rejects OpenWebUI service evidence without an exposed port", () => {
  const evidenceDir = makeDir("strict-bad-openwebui-service");
  const installEvidenceDir = makeDir("strict-bad-openwebui-service-install");
  const troubleshootingDir = makeDir("strict-bad-openwebui-service-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "openwebui-service.txt"), "NAME TYPE CLUSTER-IP PORT(S)\nopenwebui ClusterIP 10.43.1.20 <none>");
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /OpenWebUI service evidence must include an exposed HTTP port/);
});

test("P0 strict site verifier requires BGE rollout evidence for the valid BGE service", () => {
  const evidenceDir = makeDir("strict-missing-bge-rollout");
  const installEvidenceDir = makeDir("strict-missing-bge-rollout-install");
  const troubleshootingDir = makeDir("strict-missing-bge-rollout-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "bge-embedding-rollout.txt"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires BGE embedding rollout evidence/);
});

test("P0 strict site verifier rejects BGE rollout and service evidence for the wrong workload name", () => {
  const evidenceDir = makeDir("strict-wrong-bge-rollout-service-name");
  const installEvidenceDir = makeDir("strict-wrong-bge-rollout-service-install");
  const troubleshootingDir = makeDir("strict-wrong-bge-rollout-service-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "bge-embedding-rollout.txt"), 'deployment "not-bge" successfully rolled out');
  write(path.join(evidenceDir, "bge-embedding-service.txt"), "NAME TYPE CLUSTER-IP PORT(S)\nnot-bge ClusterIP 10.43.1.30 8000/TCP");
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /bge-embedding-rollout\.txt must mention BGE embedding workload/);
  assert.match(result.failures.join("\n"), /bge-embedding-service\.txt must mention BGE embedding service/);
});

test("P0 strict site verifier requires service resource usage evidence", () => {
  const evidenceDir = makeDir("strict-missing-service-resource-usage");
  const installEvidenceDir = makeDir("strict-missing-service-resource-install");
  const troubleshootingDir = makeDir("strict-missing-service-resource-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "service-resource-usage.txt"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires service resource usage evidence/);
});

test("P0 strict site verifier rejects service resource usage evidence without CPU and memory metrics", () => {
  const evidenceDir = makeDir("strict-bad-service-resource-usage");
  const installEvidenceDir = makeDir("strict-bad-service-resource-install");
  const troubleshootingDir = makeDir("strict-bad-service-resource-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "service-resource-usage.txt"), "ollama openwebui bge-embedding nvidia.com/gpu");
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /service-resource-usage\.txt must include CPU and memory metrics/);
});

test("P0 strict site verifier rejects service resource usage without GPU allocation signal when GPU is expected", () => {
  const evidenceDir = makeDir("strict-service-resource-no-gpu");
  const installEvidenceDir = makeDir("strict-service-resource-no-gpu-install");
  const troubleshootingDir = makeDir("strict-service-resource-no-gpu-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(
    path.join(evidenceDir, "service-resource-usage.txt"),
    [
      "NAME CPU(cores) MEMORY(bytes)",
      "ollama-7f9d 620m 3Gi",
      "openwebui-5c8d 40m 512Mi",
      "bge-embedding-6d88 220m 2Gi",
    ].join("\n"),
  );
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /service-resource-usage\.txt must include nvidia\.com\/gpu/);
});

test("P0 evidence verifier can validate troubleshooting bundle evidence from a separate directory", () => {
  const evidenceDir = makeDir("evidence-troubleshooting");
  const troubleshootingDir = makeDir("troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN 排障证据包\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    troubleshootingDir,
  });

  assert.equal(result.ok, true);
  assert.match(result.checks.join("\n"), /troubleshooting bundle evidence is present/);
});

test("P0 evidence verifier rejects incomplete troubleshooting bundle evidence when provided", () => {
  const evidenceDir = makeDir("evidence-bad-troubleshooting");
  const troubleshootingDir = makeDir("bad-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN 排障证据包\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /troubleshooting bundle missing healthz\.json/);
  assert.match(result.failures.join("\n"), /troubleshooting bundle missing kubectl-events-all\.txt/);
  assert.match(result.failures.join("\n"), /troubleshooting bundle missing auth-redaction-proof\.txt/);
});

test("P0 evidence verifier can validate Windows preflight evidence from a separate directory", () => {
  const evidenceDir = makeDir("evidence-windows-preflight");
  const windowsPreflightDir = makeDir("windows-preflight");
  writeCompleteEvidence(evidenceDir);
  write(
    path.join(windowsPreflightDir, "p0-windows-preflight-report.md"),
    [
      "# WorkstationCFN Windows P0 preflight report",
      "## Input",
      "- Role: agent",
      "## Summary",
      "- Pass count: 7",
      "- Failure count: 0",
      "- Warning count: 1",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    windowsPreflightDir,
  });

  assert.equal(result.ok, true);
  assert.match(result.checks.join("\n"), /Windows agent preflight report has zero failures/);
});

test("P0 evidence verifier rejects Windows preflight evidence with failures", () => {
  const evidenceDir = makeDir("bad-windows-preflight");
  const windowsPreflightDir = makeDir("bad-windows-preflight-report");
  writeCompleteEvidence(evidenceDir);
  write(
    path.join(windowsPreflightDir, "p0-windows-preflight-report.md"),
    [
      "# WorkstationCFN Windows P0 preflight report",
      "## Input",
      "- Role: control-plane",
      "## Summary",
      "- Pass count: 4",
      "- Failure count: 2",
      "- Warning count: 0",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    windowsPreflightDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /Windows control-plane preflight has failures: 2/);
});

test("P0 evidence verifier can validate control-plane install evidence from a separate directory", () => {
  const evidenceDir = makeDir("evidence-install");
  const installEvidenceDir = makeDir("install-evidence");
  writeCompleteEvidence(evidenceDir);
  writeControlPlaneInstallEvidence(installEvidenceDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    installEvidenceDir,
  });

  assert.equal(result.ok, true);
  assert.match(result.checks.join("\n"), /control-plane install evidence is present/);
});

test("P0 evidence verifier rejects install evidence without install report", () => {
  const evidenceDir = makeDir("missing-install-report");
  const installEvidenceDir = makeDir("missing-install-report-evidence");
  writeCompleteEvidence(evidenceDir);
  write(path.join(installEvidenceDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(installEvidenceDir, "workstation-cfn.status.txt"), "Active: active (running)");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    installEvidenceDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /install evidence missing install-report\.md/);
});

test("P0 evidence verifier rejects incomplete control-plane install evidence", () => {
  const evidenceDir = makeDir("bad-install-evidence");
  const installEvidenceDir = makeDir("bad-install-evidence-report");
  writeCompleteEvidence(evidenceDir);
  write(path.join(installEvidenceDir, "workstation-cfn.status.txt"), "Active: active (running)");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    installEvidenceDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /install evidence missing healthz\.json/);
});

test("P0 strict site verifier rejects control-plane install evidence over 30 minutes", () => {
  const evidenceDir = makeDir("strict-slow-install");
  const installEvidenceDir = makeDir("strict-slow-install-evidence");
  const troubleshootingDir = makeDir("strict-slow-install-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeControlPlaneInstallEvidence(installEvidenceDir, 1900);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /control-plane install exceeded 1800 seconds/);
});

test("P0 strict site verifier requires agent install evidence for three child nodes", () => {
  const evidenceDir = makeDir("strict-missing-agent-install");
  const installEvidenceDir = makeDir("strict-missing-agent-install-evidence");
  const troubleshootingDir = makeDir("strict-missing-agent-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "agent-install-evidence"), { recursive: true, force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /expected at least 3 agent install evidence reports/);
});

test("P0 strict site verifier rejects duplicate agent install evidence for the same child node", () => {
  const evidenceDir = makeDir("strict-duplicate-agent-install");
  const installEvidenceDir = makeDir("strict-duplicate-agent-install-evidence");
  const troubleshootingDir = makeDir("strict-duplicate-agent-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "agent-install-evidence"), { recursive: true, force: true });
  writeAgentInstallEvidence(path.join(evidenceDir, "agent-install-evidence", "copy-1"), "gpu-01", 320);
  writeAgentInstallEvidence(path.join(evidenceDir, "agent-install-evidence", "copy-2"), "gpu-01", 330);
  writeAgentInstallEvidence(path.join(evidenceDir, "agent-install-evidence", "copy-3"), "gpu-01", 340);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /expected agent install evidence for 3 unique child nodes, found 1/);
});

test("P0 strict site verifier rejects agent install evidence for nodes that are not Ready in k3s", () => {
  const evidenceDir = makeDir("strict-agent-not-ready-in-k3s");
  const installEvidenceDir = makeDir("strict-agent-not-ready-install-evidence");
  const troubleshootingDir = makeDir("strict-agent-not-ready-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "agent-install-evidence"), { recursive: true, force: true });
  writeAgentInstallEvidence(path.join(evidenceDir, "agent-install-evidence"), "ghost-01", 320);
  writeAgentInstallEvidence(path.join(evidenceDir, "agent-install-evidence"), "ghost-02", 330);
  writeAgentInstallEvidence(path.join(evidenceDir, "agent-install-evidence"), "ghost-03", 340);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /agent install evidence nodes must be Ready in kubectl-nodes-wide\.txt/);
});

test("P0 strict site verifier rejects agent install evidence over 10 minutes", () => {
  const evidenceDir = makeDir("strict-slow-agent-install");
  const installEvidenceDir = makeDir("strict-slow-agent-install-evidence");
  const troubleshootingDir = makeDir("strict-slow-agent-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeAgentInstallEvidence(path.join(evidenceDir, "agent-install-evidence"), "gpu-01", 601);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /agent install exceeded 600 seconds/);
});

test("P0 strict site verifier requires install and troubleshooting evidence", () => {
  const evidenceDir = makeDir("strict-site-missing");
  writeCompleteEvidence(evidenceDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires control-plane install evidence/);
  assert.match(result.failures.join("\n"), /strict site verification requires troubleshooting bundle evidence/);
  const report = createEvidenceGapReport(result, { generatedAt: "2026-05-23T00:00:00.000Z" });
  assert.match(report, /install-control-plane\.sh/);
  assert.match(report, /INSTALL_EVIDENCE_DIR/);
});

test("P0 strict site verifier rejects unchecked manual acceptance checklist items", () => {
  const evidenceDir = makeDir("strict-unchecked-acceptance-report");
  const installEvidenceDir = makeDir("strict-unchecked-acceptance-install");
  const troubleshootingDir = makeDir("strict-unchecked-acceptance-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");
  write(
    path.join(evidenceDir, "p0-acceptance-report.md"),
    [
      "# WorkstationCFN P0 现场验收报告",
      "",
      "## Go / No-Go 手工判定",
      "",
      "- [x] 主节点 30 分钟内安装完成。",
      "- [ ] 至少 3 台子节点完成接入。",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /p0-acceptance-report\.md must have all Go \/ No-Go checklist items checked/);
});

test("P0 strict site verifier rejects acceptance reports without an explicit Go decision and signer", () => {
  const evidenceDir = makeDir("strict-unsigned-acceptance-report");
  const installEvidenceDir = makeDir("strict-unsigned-acceptance-install");
  const troubleshootingDir = makeDir("strict-unsigned-acceptance-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");
  write(
    path.join(evidenceDir, "p0-acceptance-report.md"),
    [
      "# WorkstationCFN P0 现场验收报告",
      "",
      "## Go / No-Go 手工判定",
      "",
      "- [x] 主节点 30 分钟内安装完成。",
      "- [x] 至少 3 台子节点完成接入。",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /p0-acceptance-report\.md must include an explicit Go decision/);
  assert.match(result.failures.join("\n"), /p0-acceptance-report\.md must include a signer/);
  assert.match(result.failures.join("\n"), /p0-acceptance-report\.md must include a sign-off date/);
});

test("P0 strict site verifier rejects acceptance reports with placeholder sign-off values", () => {
  const evidenceDir = makeDir("strict-placeholder-acceptance-report");
  const installEvidenceDir = makeDir("strict-placeholder-acceptance-install");
  const troubleshootingDir = makeDir("strict-placeholder-acceptance-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");
  write(
    path.join(evidenceDir, "p0-acceptance-report.md"),
    [
      "# WorkstationCFN P0 field acceptance report",
      "",
      "## Go / No-Go manual checklist",
      "",
      "- [x] Control plane installed within 30 minutes.",
      "- [x] At least 3 worker nodes joined.",
      "",
      "Go/No-Go: TBD",
      "Signed by: TBD",
      "Date: TBD",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /p0-acceptance-report\.md must include an explicit Go decision/);
  assert.match(result.failures.join("\n"), /p0-acceptance-report\.md must include a real signer/);
  assert.match(result.failures.join("\n"), /p0-acceptance-report\.md must include a real sign-off date/);
});

test("P0 strict site verifier rejects acceptance reports missing required manual checklist coverage", () => {
  const evidenceDir = makeDir("strict-thin-acceptance-report");
  const installEvidenceDir = makeDir("strict-thin-acceptance-install");
  const troubleshootingDir = makeDir("strict-thin-acceptance-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);
  write(
    path.join(evidenceDir, "p0-acceptance-report.md"),
    [
      "# WorkstationCFN P0 field acceptance report",
      "",
      "## Go / No-Go manual checklist",
      "",
      "- [x] At least 3 worker nodes joined.",
      "",
      "Go/No-Go: Go",
      "Signed by: Field QA",
      "Date: 2026-05-23",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /p0-acceptance-report\.md must cover manual checklist item: GPU runtime/);
});

test("P0 strict site verifier can use an externally signed acceptance report", () => {
  const evidenceDir = makeDir("strict-external-acceptance-report");
  const installEvidenceDir = makeDir("strict-external-acceptance-install");
  const troubleshootingDir = makeDir("strict-external-acceptance-troubleshooting");
  const acceptanceReportFile = path.join(makeDir("strict-signed-report"), "signed-p0-acceptance-report.md");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "p0-acceptance-report.md"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");
  write(
    acceptanceReportFile,
    [
      "# WorkstationCFN P0 现场验收报告",
      "",
      "## Go / No-Go 手工判定",
      "",
      "- [x] 主节点 30 分钟内安装完成。",
      "- [x] 至少 3 台子节点完成接入。",
      "- [x] Agent install evidence covers 3 child nodes.",
      "- [x] GPU runtime passed with gpu-runtime-preflight and nvidia.com/gpu evidence.",
      "- [x] api-dashboard-overview includes node_health, service_health, and incidents.",
      "- [x] api-services includes Ollama, OpenWebUI, and BGE service list API data.",
      "- [x] Ollama deployment rollout and API evidence passed.",
      "- [x] OpenWebUI model call uses OLLAMA_BASE_URL svc.cluster.local evidence.",
      "- [x] BGE Embedding response or Rerank response contains vector or score evidence.",
      "- [x] service-resource-usage includes CPU, memory, and nvidia.com/gpu allocation evidence.",
      "- [x] UI screenshots include ui-dashboard-overview, ui-nodes-list, ui-services-list, and ui-failure-drill.",
      "- [x] Failure drill covers node offline, deployment failure, and health failure.",
      "",
      "试点 MVP Go/No-Go：Go",
      "签核人：Field QA",
      "签核日期：2026-05-23",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
    acceptanceReportFile,
  });

  assert.equal(result.ok, true);
  assert.match(result.checks.join("\n"), /P0 acceptance report is present/);
  assert.match(result.checks.join("\n"), /P0 manual acceptance checklist is fully checked/);
});

test("P0 strict site verifier accepts complete field evidence", () => {
  const evidenceDir = makeDir("strict-site-complete");
  const installEvidenceDir = makeDir("strict-install-evidence");
  const troubleshootingDir = makeDir("strict-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN 排障证据包\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, true);
  assert.match(result.checks.join("\n"), /strict site evidence gates are enabled/);
});

test("P0 strict site verifier requires UI visual evidence screenshots", () => {
  const evidenceDir = makeDir("strict-missing-ui-visual-evidence");
  const installEvidenceDir = makeDir("strict-missing-ui-visual-install");
  const troubleshootingDir = makeDir("strict-missing-ui-visual-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "ui-dashboard-overview.png"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires UI visual evidence screenshot: ui-dashboard-overview\.png/);
});

test("P0 strict site verifier rejects UI screenshot evidence that is not an image file", () => {
  const evidenceDir = makeDir("strict-invalid-ui-visual-evidence");
  const installEvidenceDir = makeDir("strict-invalid-ui-visual-install");
  const troubleshootingDir = makeDir("strict-invalid-ui-visual-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  for (const name of [
    "ui-dashboard-overview.png",
    "ui-nodes-list.png",
    "ui-services-list.png",
    "ui-failure-drill.png",
  ]) {
    write(path.join(evidenceDir, name), "not a real image");
  }
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /UI visual evidence screenshot must be a PNG or JPEG image/);
});

test("P0 strict site verifier requires dashboard overview API evidence", () => {
  const evidenceDir = makeDir("strict-missing-dashboard-overview-api");
  const installEvidenceDir = makeDir("strict-missing-dashboard-overview-install");
  const troubleshootingDir = makeDir("strict-missing-dashboard-overview-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "api-dashboard-overview.json"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires api-dashboard-overview\.json with dashboard summary data/);
});

test("P0 strict site verifier requires service list API evidence", () => {
  const evidenceDir = makeDir("strict-missing-service-list-api");
  const installEvidenceDir = makeDir("strict-missing-service-list-install");
  const troubleshootingDir = makeDir("strict-missing-service-list-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "api-services.json"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires api-services\.json with service list data/);
});

test("P0 strict site verifier rejects weak service list API evidence", () => {
  const evidenceDir = makeDir("strict-weak-service-list-api");
  const installEvidenceDir = makeDir("strict-weak-service-list-install");
  const troubleshootingDir = makeDir("strict-weak-service-list-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeApiServicesEvidence(evidenceDir, [
    { name: "ollama", template_type: "llm", status: "running", health_status: "passing" },
    { name: "openwebui", template_type: "openwebui", node_id: "node_gpu_01", image: "open-webui", ports: [] },
    { name: "bge-embedding", template_type: "embedding", node_id: "node_gpu_01", image: "bge", ports: [{ container: 8000 }], status: "running" },
  ]);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /api-services\.json must include Ollama, OpenWebUI, and BGE services with running status, healthy state, node, image, and port data/);
});

test("P0 strict site verifier rejects service list evidence for nodes that are not Ready with agent install evidence", () => {
  const evidenceDir = makeDir("strict-ghost-service-node");
  const installEvidenceDir = makeDir("strict-ghost-service-install");
  const troubleshootingDir = makeDir("strict-ghost-service-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeApiServicesEvidence(evidenceDir, [
    {
      id: "svc_ollama",
      name: "ollama",
      template_type: "llm",
      node_id: "node_ghost",
      status: "running",
      health_status: "passing",
      image: "ollama/ollama:latest",
      ports: [{ container: 11434, host: 11434 }],
      service_name: "ollama",
      node: { id: "node_ghost", name: "ghost-service-node" },
    },
    {
      id: "svc_openwebui",
      name: "openwebui",
      template_type: "openwebui",
      node_id: "node_ghost",
      status: "running",
      health_status: "passing",
      image: "ghcr.io/open-webui/open-webui:main",
      ports: [{ container: 8080, host: 30080 }],
      service_name: "openwebui",
      node: { id: "node_ghost", name: "ghost-service-node" },
    },
    {
      id: "svc_bge_embedding",
      name: "bge-embedding",
      template_type: "embedding",
      node_id: "node_ghost",
      status: "running",
      health_status: "passing",
      image: "workstation-cfn/bge-embedding:0.1.0",
      ports: [{ container: 8000, host: 8000 }],
      service_name: "bge-embedding",
      node: { id: "node_ghost", name: "ghost-service-node" },
    },
  ]);
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /api-services\.json service node must be Ready and have agent install evidence: ghost-service-node/);
});

test("P0 strict site verifier rejects deployment failure drill without dashboard incident evidence", () => {
  const evidenceDir = makeDir("strict-weak-deployment-dashboard-incident");
  const installEvidenceDir = makeDir("strict-weak-deployment-dashboard-install");
  const troubleshootingDir = makeDir("strict-weak-deployment-dashboard-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "after-deployment-failure-dashboard-overview.json"), '{"incidents":[]}');
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /after-deployment-failure-dashboard-overview\.json must include a dashboard incident signal/);
});

test("P0 strict site verifier requires GPU preflight when GPU nodes are expected", () => {
  const evidenceDir = makeDir("strict-site-worker-preflight");
  const installEvidenceDir = makeDir("strict-worker-install-evidence");
  const troubleshootingDir = makeDir("strict-worker-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "preflight-gpu"), { recursive: true, force: true });
  write(path.join(evidenceDir, "preflight-worker", "p0-site-preflight-report.md"), "角色：worker\n- 失败项：0\n");
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN 排障证据包\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /strict site verification requires gpu preflight report when GPU nodes are expected/);
});

test("P0 strict site verifier requires GPU runtime preflight evidence when GPU nodes are expected", () => {
  const evidenceDir = makeDir("strict-site-missing-gpu-runtime");
  const installEvidenceDir = makeDir("strict-gpu-runtime-install-evidence");
  const troubleshootingDir = makeDir("strict-gpu-runtime-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "gpu-runtime-preflight.txt"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /GPU runtime preflight evidence/);
});

test("P0 strict site verifier requires dashboard API GPU accelerator metrics when GPU nodes are expected", () => {
  const evidenceDir = makeDir("strict-site-missing-api-gpu-metrics");
  const installEvidenceDir = makeDir("strict-api-gpu-metrics-install-evidence");
  const troubleshootingDir = makeDir("strict-api-gpu-metrics-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  fs.rmSync(path.join(evidenceDir, "api-nodes.json"), { force: true });
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /api-nodes\.json.*GPU accelerator metrics/);
});

test("P0 strict site verifier rejects GPU API metrics for nodes that are not Ready with agent install evidence", () => {
  const evidenceDir = makeDir("strict-site-ghost-gpu-api-node");
  const installEvidenceDir = makeDir("strict-ghost-gpu-install-evidence");
  const troubleshootingDir = makeDir("strict-ghost-gpu-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(
    path.join(evidenceDir, "api-nodes.json"),
    JSON.stringify({
      data: [{
        id: "node_ghost_gpu",
        name: "ghost-gpu",
        node_type: "gpu",
        status: "online",
        accelerators: [{
          type: "nvidia_gpu",
          vendor: "NVIDIA",
          model: "RTX 4090",
          memory_total_bytes: 24000,
          memory_used_bytes: 12000,
          utilization_percent: 68,
          temperature_celsius: 72,
          driver_version: "550.54",
        }],
      }],
    }),
  );
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /GPU API metrics node must be Ready and have agent install evidence: ghost-gpu/);
});

test("P0 strict site verifier rejects NPU API metrics for nodes that are not Ready with agent install evidence", () => {
  const evidenceDir = makeDir("strict-site-ghost-npu-api-node");
  const installEvidenceDir = makeDir("strict-ghost-npu-install-evidence");
  const troubleshootingDir = makeDir("strict-ghost-npu-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  writeNpuEvidence(evidenceDir);
  write(path.join(evidenceDir, "preflight-npu", "p0-site-preflight-report.md"), "角色：npu\n- 失败项：0\n");
  write(
    path.join(evidenceDir, "api-nodes.json"),
    JSON.stringify({
      data: [{
        id: "node_gpu_01",
        name: "gpu-01",
        node_type: "gpu",
        status: "online",
        accelerators: [{
          type: "nvidia_gpu",
          vendor: "NVIDIA",
          model: "RTX 4090",
          memory_total_bytes: 24000,
          memory_used_bytes: 12000,
          utilization_percent: 68,
          temperature_celsius: 72,
          driver_version: "550.54",
        }],
      }, {
        id: "node_ghost_npu",
        name: "ghost-npu",
        node_type: "npu",
        status: "online",
        accelerators: [{
          type: "huawei_ascend_npu",
          vendor: "Huawei",
          model: "Ascend 910B",
          memory_total_bytes: 32768,
          memory_used_bytes: 1024,
          utilization_percent: 35,
          temperature_celsius: 61,
        }],
      }],
    }),
  );
  writeControlPlaneInstallEvidence(installEvidenceDir);
  writeTroubleshootingEvidence(troubleshootingDir);

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    expectedNpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /NPU API metrics node must be Ready and have agent install evidence: ghost-npu/);
});

test("P0 strict site verifier requires concrete failure drill artifacts", () => {
  const evidenceDir = makeDir("strict-site-weak-drill");
  const installEvidenceDir = makeDir("strict-weak-drill-install-evidence");
  const troubleshootingDir = makeDir("strict-weak-drill-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  for (const name of [
    "node-offline-evidence.txt",
    "deployment-failure-rollout.txt",
    "deployment-failure-events.txt",
    "after-deployment-failure-dashboard-overview.json",
    "after-health-failure-dashboard-overview.json",
    "after-health-failure-services.json",
    "after-health-failure-events.txt",
  ]) {
    fs.rmSync(path.join(evidenceDir, name), { force: true });
  }
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /failure drill missing node-offline-evidence\.txt/);
  assert.match(result.failures.join("\n"), /failure drill missing deployment-failure-rollout\.txt/);
  assert.match(result.failures.join("\n"), /failure drill missing after-health-failure-services\.json/);
});

test("P0 strict site verifier rejects node-offline evidence without an offline signal", () => {
  const evidenceDir = makeDir("strict-site-bad-node-offline");
  const installEvidenceDir = makeDir("strict-bad-node-offline-install-evidence");
  const troubleshootingDir = makeDir("strict-bad-node-offline-troubleshooting");
  writeCompleteEvidence(evidenceDir);
  write(path.join(evidenceDir, "node-offline-evidence.txt"), "node gpu-01 remained healthy");
  writeControlPlaneInstallEvidence(installEvidenceDir);
  write(path.join(troubleshootingDir, "troubleshooting-report.md"), "# WorkstationCFN troubleshooting bundle\n");
  write(path.join(troubleshootingDir, "healthz.json"), '{"status":"ok","k3s_status":"ready"}');
  write(path.join(troubleshootingDir, "kubectl-events-all.txt"), "LAST SEEN TYPE REASON OBJECT MESSAGE");
  write(path.join(troubleshootingDir, "auth-redaction-proof.txt"), "Authorization: Bearer REDACTED\n");

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
    strictSite: true,
    installEvidenceDir,
    troubleshootingDir,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /node-offline-evidence\.txt must include an offline signal/);
});

test("P0 evidence verifier rejects GPU runtime preflight evidence with failures", () => {
  const evidenceDir = makeDir("bad-gpu-runtime");
  writeCompleteEvidence(evidenceDir);
  write(
    path.join(evidenceDir, "gpu-runtime-preflight.txt"),
    [
      "[PASS] nvidia-smi is available",
      "[FAIL] k3s reports 0 nvidia.com/gpu capacity entries; expected at least 1",
      "GPU runtime preflight completed with 1 failure(s), 0 warning(s).",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
  });

  assert.equal(result.ok, false);
  assert.match(result.failures.join("\n"), /GPU runtime preflight has failures: 1/);
});

test("P0 evidence verifier accepts valid GPU runtime preflight evidence", () => {
  const evidenceDir = makeDir("good-gpu-runtime");
  writeCompleteEvidence(evidenceDir);
  write(
    path.join(evidenceDir, "gpu-runtime-preflight.txt"),
    [
      "[PASS] nvidia-smi is available",
      "[PASS] kubectl can access k3s nodes",
      "[PASS] k3s node capacity exposes nvidia.com/gpu",
      "[PASS] NVIDIA device-plugin pod is visible",
      "GPU runtime preflight completed with 0 failure(s), 0 warning(s).",
    ].join("\n"),
  );

  const result = verifyEvidenceDirectory(evidenceDir, {
    expectedNodes: 4,
    expectedGpuNodes: 1,
  });

  assert.equal(result.ok, true);
  assert.match(result.checks.join("\n"), /GPU runtime preflight evidence has zero failures/);
});

test("P0 evidence verifier can render a markdown gap report for failed evidence", () => {
  const evidenceDir = makeDir("gap-report");
  write(path.join(evidenceDir, "healthz.json"), '{"status":"ok"}');
  write(path.join(evidenceDir, "kubectl-nodes-wide.txt"), "NAME STATUS\nmaster Ready\n");

  const result = verifyEvidenceDirectory(evidenceDir, { expectedNodes: 4, expectedGpuNodes: 1 });
  const report = createEvidenceGapReport(result, { generatedAt: "2026-05-23T00:00:00.000Z" });

  assert.equal(result.ok, false);
  assert.match(report, /# WorkstationCFN P0 evidence gap report/);
  assert.match(report, /Go\/No-Go: No-Go/);
  assert.match(report, /missing required evidence file: kubectl-describe-nodes\.txt/);
  assert.match(report, /expected at least 4 Ready nodes, found 1/);
  assert.match(report, /Next actions/);
  assert.match(report, /scripts\/p0-site-preflight\.sh/);
  assert.match(report, /scripts\/collect-p0-evidence\.sh/);
  assert.match(report, /scripts\/p0-acceptance-check\.sh/);
  assert.match(report, /scripts\/p0-failure-drill\.sh/);
});
