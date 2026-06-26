#!/usr/bin/env node

const fs = require("node:fs");
const path = require("node:path");

function readText(filePath) {
  try {
    return fs.readFileSync(filePath, "utf8");
  } catch (error) {
    if (error && error.code === "ENOENT") {
      return null;
    }
    throw error;
  }
}

function parseJson(text) {
  if (!text) return null;
  try {
    return JSON.parse(text);
  } catch {
    return null;
  }
}

function normalizeGpuVendor(value) {
  const normalized = String(value || "nvidia").trim().toLowerCase();
  if (normalized === "amd" || normalized === "rocm") return "amd";
  return "nvidia";
}

function escapeRegExp(value) {
  return String(value).replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function gpuVendorProfile(value) {
  const vendor = normalizeGpuVendor(value);
  if (vendor === "amd") {
    return {
      vendor,
      label: "AMD",
      resourceName: "amd.com/gpu",
      smiFiles: ["amd-smi.txt", "rocm-smi.txt"],
      smiPattern: /AMD|ROCm|amd-smi|rocm-smi|Instinct/i,
      runtimeSignals: [
        ["amd-smi or rocm-smi", /amd-smi|rocm-smi/i],
        ["amd.com/gpu", /amd\.com\/gpu/i],
        ["AMD device-plugin", /device-plugin/i],
      ],
    };
  }
  return {
    vendor,
    label: "NVIDIA",
    resourceName: "nvidia.com/gpu",
    smiFiles: ["nvidia-smi.txt"],
    smiPattern: /NVIDIA-SMI|Driver Version/i,
    runtimeSignals: [
      ["nvidia-smi", /nvidia-smi/i],
      ["nvidia.com/gpu", /nvidia\.com\/gpu/i],
      ["NVIDIA device-plugin", /device-plugin/i],
    ],
  };
}

function countReadyNodes(text) {
  if (!text) return 0;
  return readyNodeNames(text).size;
}

function readyNodeNames(text) {
  if (!text) return new Set();
  return new Set(text
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter((line) => line && !line.startsWith("NAME "))
    .filter((line) => /\bReady\b/.test(line))
    .map((line) => line.split(/\s+/)[0].toLowerCase())
    .filter(Boolean));
}

function countReadyControlPlaneNodes(text) {
  if (!text) return 0;
  return text
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter((line) => line && !line.startsWith("NAME "))
    .filter((line) => /\bReady\b/.test(line))
    .filter((line) => /\bcontrol-plane\b|\bmaster\b/i.test(line)).length;
}

function countGpuCapacity(text, gpuVendor = "nvidia") {
  if (!text) return 0;
  const profile = gpuVendorProfile(gpuVendor);
  const resourcePattern = escapeRegExp(profile.resourceName);
  let total = 0;
  const matches = text.matchAll(new RegExp(`${resourcePattern}:\\s*([0-9]+)`, "g"));
  for (const match of matches) {
    total += Number.parseInt(match[1], 10) || 0;
  }
  if (total > 0) return total;
  return (text.match(new RegExp(resourcePattern, "g")) || []).length;
}

function countNpuCapacity(text) {
  if (!text) return 0;
  const matches = text.match(/huawei\.com\/Ascend910|huawei\.com\/ascend|npu/gi) || [];
  return matches.length;
}

function finiteNumber(value) {
  if (Number.isFinite(value)) return value;
  if (typeof value === "string" && value.trim() !== "") {
    const parsed = Number(value);
    if (Number.isFinite(parsed)) return parsed;
  }
  return null;
}

function unwrapApiData(body) {
  if (Array.isArray(body)) return body;
  if (body && Array.isArray(body.data)) return body.data;
  return [];
}

function unwrapApiObject(body) {
  if (body && typeof body === "object" && !Array.isArray(body) && body.data && typeof body.data === "object") {
    return body.data;
  }
  return body;
}

function hasCompleteGpuAcceleratorMetrics(accelerator) {
  if (!accelerator || typeof accelerator !== "object") return false;
  const type = String(accelerator.type || accelerator.vendor || "").toLowerCase();
  const model = String(accelerator.model || "").trim();
  const driver = String(accelerator.driver_version || "").trim();
  const memoryTotal = finiteNumber(accelerator.memory_total_bytes);
  const memoryUsed = finiteNumber(accelerator.memory_used_bytes);
  const utilization = finiteNumber(accelerator.utilization_percent);
  const temperature = finiteNumber(accelerator.temperature_celsius);
  return (
    /nvidia|gpu/.test(type) &&
    model.length > 0 &&
    driver.length > 0 &&
    memoryTotal !== null &&
    memoryTotal > 0 &&
    memoryUsed !== null &&
    memoryUsed >= 0 &&
    utilization !== null &&
    temperature !== null
  );
}

function hasCompleteNpuAcceleratorMetrics(accelerator) {
  if (!accelerator || typeof accelerator !== "object") return false;
  const type = String(accelerator.type || accelerator.vendor || accelerator.model || "").toLowerCase();
  const model = String(accelerator.model || "").trim();
  const memoryTotal = finiteNumber(accelerator.memory_total_bytes);
  const memoryUsed = finiteNumber(accelerator.memory_used_bytes);
  const utilization = finiteNumber(accelerator.utilization_percent);
  const temperature = finiteNumber(accelerator.temperature_celsius);
  return (
    /npu|ascend|huawei/.test(type) &&
    model.length > 0 &&
    memoryTotal !== null &&
    memoryTotal > 0 &&
    memoryUsed !== null &&
    memoryUsed >= 0 &&
    utilization !== null &&
    temperature !== null
  );
}

function hasCompletedFailureDrill(text) {
  if (!text) return false;
  const normalized = text.toLowerCase();
  const nodeOffline = /节点离线|node offline|agent/.test(normalized);
  const deploymentFailure = /部署失败|deployment failure|rollout|任务失败/.test(normalized);
  const healthFailure = /服务健康失败|health failure|健康检查失败|scale deployment/.test(normalized);
  return nodeOffline && deploymentFailure && healthFailure;
}

function normalizePreflightRole(text) {
  if (!text) return "";
  if (/control-plane/.test(text)) return "control-plane";
  if (/\bgpu\b|角色：gpu|role:\s*gpu/i.test(text)) return "gpu";
  if (/\bnpu\b|角色：npu|role:\s*npu/i.test(text)) return "npu";
  if (/\bworker\b|角色：worker|role:\s*worker/i.test(text)) return "worker";
  return "";
}

function preflightFailureCount(text) {
  if (!text) return null;
  const match = text.match(/失败项[：:]\s*([0-9]+)/) || text.match(/fail(?:ure)?s?[：:\s-]+([0-9]+)/i);
  if (!match) return null;
  return Number.parseInt(match[1], 10);
}

function windowsPreflightRole(text) {
  if (!text) return "";
  const match = text.match(/-\s*Role:\s*(control-plane|agent)/i) || text.match(/\bRole:\s*(control-plane|agent)/i);
  return match ? match[1].toLowerCase() : "";
}

function windowsPreflightFailureCount(text) {
  if (!text) return null;
  const match = text.match(/-\s*Failure count:\s*([0-9]+)/i) || text.match(/\bFailure count:\s*([0-9]+)/i);
  if (!match) return null;
  return Number.parseInt(match[1], 10);
}

function collectPreflightReports(dirs) {
  const reports = [];
  for (const dir of dirs) {
    const direct = path.join(dir, "p0-site-preflight-report.md");
    const directText = readText(direct);
    if (directText) {
      reports.push({ file: direct, text: directText });
    }
    let entries = [];
    try {
      entries = fs.readdirSync(dir, { withFileTypes: true });
    } catch {
      continue;
    }
    for (const entry of entries) {
      if (!entry.isDirectory()) continue;
      const nested = path.join(dir, entry.name, "p0-site-preflight-report.md");
      const nestedText = readText(nested);
      if (nestedText) {
        reports.push({ file: nested, text: nestedText });
      }
    }
  }
  return reports;
}

function addMissingFileFailure(failures, fileName) {
  failures.push(`missing required evidence file: ${fileName}`);
}

function hasNonEmptyFile(filePath) {
  try {
    return fs.statSync(filePath).isFile() && fs.statSync(filePath).size > 0;
  } catch (_) {
    return false;
  }
}

function hasImageFileSignature(filePath) {
  let bytes;
  try {
    bytes = fs.readFileSync(filePath);
  } catch (_) {
    return false;
  }
  if (bytes.length < 4) return false;
  const isPng =
    bytes.length >= 8 &&
    bytes[0] === 0x89 &&
    bytes[1] === 0x50 &&
    bytes[2] === 0x4e &&
    bytes[3] === 0x47 &&
    bytes[4] === 0x0d &&
    bytes[5] === 0x0a &&
    bytes[6] === 0x1a &&
    bytes[7] === 0x0a;
  const isJpeg = bytes[0] === 0xff && bytes[1] === 0xd8 && bytes[bytes.length - 2] === 0xff && bytes[bytes.length - 1] === 0xd9;
  return isPng || isJpeg;
}

function verifyTroubleshootingBundle(dir, failures, checks) {
  if (!dir) return;
  const requiredFiles = [
    "troubleshooting-report.md",
    "healthz.json",
    "kubectl-events-all.txt",
    "auth-redaction-proof.txt",
  ];
  for (const name of requiredFiles) {
    if (!readText(path.join(dir, name))) {
      failures.push(`troubleshooting bundle missing ${name}`);
    }
  }
  const redactionProof = readText(path.join(dir, "auth-redaction-proof.txt"));
  if (redactionProof && !/Authorization:\s*Bearer\s+REDACTED/.test(redactionProof)) {
    failures.push("troubleshooting bundle auth-redaction-proof.txt must include Authorization: Bearer REDACTED");
  }
  if (!requiredFiles.some((name) => failures.includes(`troubleshooting bundle missing ${name}`))) {
    checks.push("troubleshooting bundle evidence is present");
  }
}

function verifyWindowsPreflightBundle(dir, failures, checks) {
  if (!dir) return;
  const reportPath = path.join(dir, "p0-windows-preflight-report.md");
  const reportText = readText(reportPath);
  if (!reportText) {
    failures.push("Windows preflight bundle missing p0-windows-preflight-report.md");
    return;
  }
  const role = windowsPreflightRole(reportText);
  if (!role) {
    failures.push(`Windows preflight report must include Role: agent or Role: control-plane: ${reportPath}`);
    return;
  }
  const failureCount = windowsPreflightFailureCount(reportText);
  if (failureCount === null) {
    failures.push(`Windows ${role} preflight report must include Failure count: ${reportPath}`);
    return;
  }
  if (failureCount > 0) {
    failures.push(`Windows ${role} preflight has failures: ${failureCount}`);
    return;
  }
  checks.push(`Windows ${role} preflight report has zero failures`);
}

function verifyInstallEvidenceBundle(dir, failures, checks) {
  if (!dir) return;
  const reportText = readText(path.join(dir, "install-report.md"));
  if (!reportText) {
    failures.push("install evidence missing install-report.md");
  } else if (!/WorkstationCFN Control Plane Install Report/.test(reportText) || !/healthz\.json/.test(reportText)) {
    failures.push("install-report.md must include WorkstationCFN Control Plane Install Report and healthz.json");
  }
  const healthText = readText(path.join(dir, "healthz.json"));
  if (!healthText) {
    failures.push("install evidence missing healthz.json");
  } else {
    const health = parseJson(healthText);
    if (!health || !String(health.status || "").length || !String(health.k3s_status || "").length) {
      failures.push("install evidence healthz.json must include status and k3s_status");
    }
  }
  const hasLinuxStatus = Boolean(readText(path.join(dir, "workstation-cfn.status.txt")));
  const hasWindowsTask = Boolean(readText(path.join(dir, "workstation-cfn-task.txt")));
  if (!hasLinuxStatus && !hasWindowsTask) {
    failures.push("install evidence missing workstation-cfn.status.txt or workstation-cfn-task.txt");
  }
  if (reportText && healthText && (hasLinuxStatus || hasWindowsTask)) {
    checks.push("control-plane install evidence is present");
  }
}

function elapsedSecondsFromReport(text) {
  if (!text) return null;
  const match = text.match(/Elapsed seconds:\s*([0-9]+)/i) || text.match(/耗时[：:\s]+([0-9]+)\s*秒/i);
  if (!match) return null;
  return Number.parseInt(match[1], 10);
}

function verifyControlPlaneInstallDuration(dir, strictSite, failures, checks) {
  if (!dir || !strictSite) return;
  const reportText = readText(path.join(dir, "install-report.md"));
  const elapsedSeconds = elapsedSecondsFromReport(reportText);
  if (elapsedSeconds === null) {
    failures.push("control-plane install evidence must include Elapsed seconds");
    return;
  }
  if (elapsedSeconds > 1800) {
    failures.push(`control-plane install exceeded 1800 seconds: ${elapsedSeconds}`);
    return;
  }
  checks.push("control-plane install completed within 30 minutes");
}

function collectAgentInstallReports(dir) {
  const reports = [];
  const scan = (currentDir) => {
    let entries = [];
    try {
      entries = fs.readdirSync(currentDir, { withFileTypes: true });
    } catch {
      return;
    }
    for (const entry of entries) {
      const entryPath = path.join(currentDir, entry.name);
      if (entry.isDirectory()) {
        scan(entryPath);
      } else if (/agent-install-report\.md$/i.test(entry.name)) {
        const text = readText(entryPath);
        if (text) reports.push({ file: entryPath, text });
      }
    }
  };
  scan(dir);
  return reports;
}

function agentInstallNodeName(text) {
  if (!text) return "";
  const match = text.match(/Node name:\s*([^\r\n]+)/i);
  return match ? match[1].trim().toLowerCase() : "";
}

function collectAgentInstallNodeNames(evidenceDir, agentInstallEvidenceDirs) {
  const reportDirs = [path.join(evidenceDir, "agent-install-evidence"), ...agentInstallEvidenceDirs];
  const names = new Set();
  for (const reportDir of reportDirs) {
    for (const report of collectAgentInstallReports(reportDir)) {
      const nodeName = agentInstallNodeName(report.text);
      if (nodeName) names.add(nodeName);
    }
  }
  return names;
}

function verifyAgentInstallEvidenceBundle(evidenceDir, agentInstallEvidenceDirs, expectedNodes, strictSite, nodesText, failures, checks) {
  if (!strictSite) return;
  const expectedChildNodes = Math.max(0, expectedNodes - 1);
  if (expectedChildNodes === 0) return;
  const reportDirs = [path.join(evidenceDir, "agent-install-evidence"), ...agentInstallEvidenceDirs];
  const reports = reportDirs.flatMap((reportDir) => collectAgentInstallReports(reportDir));
  if (reports.length < expectedChildNodes) {
    failures.push(`expected at least ${expectedChildNodes} agent install evidence reports, found ${reports.length}`);
    return;
  }
  const uniqueNodeNames = new Set();
  const readyNodes = readyNodeNames(nodesText);
  for (const report of reports) {
    const nodeName = agentInstallNodeName(report.text);
    if (!nodeName) {
      failures.push(`agent install report must include Node name: ${report.file}`);
      continue;
    }
    uniqueNodeNames.add(nodeName);
    if (readyNodes.size > 0 && !readyNodes.has(nodeName)) {
      failures.push(`agent install evidence nodes must be Ready in kubectl-nodes-wide.txt: ${nodeName}`);
      continue;
    }
    if (!/Result:\s*passed/i.test(report.text)) {
      failures.push(`agent install report must include Result: passed: ${report.file}`);
      continue;
    }
    if (!/Agent registration:\s*passed/i.test(report.text)) {
      failures.push(`agent install report must include Agent registration: passed: ${report.file}`);
      continue;
    }
    if (!/k3s worker join:\s*passed/i.test(report.text)) {
      failures.push(`agent install report must include k3s worker join: passed: ${report.file}`);
      continue;
    }
    const elapsedSeconds = elapsedSecondsFromReport(report.text);
    if (elapsedSeconds === null) {
      failures.push(`agent install report must include Elapsed seconds: ${report.file}`);
      continue;
    }
    if (elapsedSeconds > 600) {
      failures.push(`agent install exceeded 600 seconds: ${report.file} (${elapsedSeconds})`);
    }
  }
  if (uniqueNodeNames.size < expectedChildNodes) {
    failures.push(`expected agent install evidence for ${expectedChildNodes} unique child nodes, found ${uniqueNodeNames.size}`);
  }
  if (!failures.some((failure) => /agent install/i.test(failure))) {
    checks.push(`found ${uniqueNodeNames.size} unique agent install evidence reports within 10 minutes`);
  }
}

function gpuRuntimeFailureCount(text) {
  if (!text) return null;
  const match = text.match(/(?:AMD\s+)?GPU runtime preflight completed with\s+([0-9]+)\s+failure\(s\)/i);
  if (!match) return null;
  return Number.parseInt(match[1], 10);
}

function verifyGpuRuntimePreflightBundle(dir, expectedGpuNodes, strictSite, gpuVendor, failures, checks) {
  if (expectedGpuNodes <= 0) return;
  const profile = gpuVendorProfile(gpuVendor);
  const reportPath = path.join(dir, "gpu-runtime-preflight.txt");
  const reportText = readText(reportPath);
  if (!reportText) {
    if (strictSite) {
      failures.push("strict site verification requires GPU runtime preflight evidence: gpu-runtime-preflight.txt");
    }
    return;
  }
  const failureCount = gpuRuntimeFailureCount(reportText);
  if (failureCount === null) {
    failures.push("GPU runtime preflight evidence must include completion summary");
    return;
  }
  if (failureCount > 0) {
    failures.push(`GPU runtime preflight has failures: ${failureCount}`);
    return;
  }
  for (const [label, pattern] of profile.runtimeSignals) {
    if (!pattern.test(reportText)) {
      failures.push(`GPU runtime preflight evidence must mention ${label}`);
      return;
    }
  }
  checks.push("GPU runtime preflight evidence has zero failures");
}

function npuRuntimeFailureCount(text) {
  if (!text) return null;
  const match = text.match(/NPU runtime preflight completed with\s+([0-9]+)\s+failure\(s\)/i);
  if (!match) return null;
  return Number.parseInt(match[1], 10);
}

function verifyNpuRuntimePreflightBundle(dir, expectedNpuNodes, strictSite, failures, checks) {
  if (expectedNpuNodes <= 0) return;
  const reportPath = path.join(dir, "npu-runtime-preflight.txt");
  const reportText = readText(reportPath);
  if (!reportText) {
    if (strictSite) {
      failures.push("strict site verification requires NPU runtime preflight evidence: npu-runtime-preflight.txt");
    }
    return;
  }
  const failureCount = npuRuntimeFailureCount(reportText);
  if (failureCount === null) {
    failures.push("NPU runtime preflight evidence must include completion summary");
    return;
  }
  if (failureCount > 0) {
    failures.push(`NPU runtime preflight evidence reports failures: ${failureCount}`);
    return;
  }
  const requiredSignals = [
    ["npu-smi", /npu-smi/i],
    ["Huawei Ascend/NPU", /Ascend|Huawei|NPU/i],
    ["NPU capacity", /huawei\.com\/Ascend910|huawei\.com\/ascend|NPU resources|npu capacity/i],
  ];
  for (const [label, pattern] of requiredSignals) {
    if (!pattern.test(reportText)) {
      failures.push(`NPU runtime preflight evidence must mention ${label}`);
      return;
    }
  }
  checks.push("NPU runtime preflight evidence has zero failures");
}

function apiNodeEvidenceName(node) {
  if (!node || typeof node !== "object") return "";
  return String(node.name || node.node_name || node.hostname || "").trim().toLowerCase();
}

function verifyApiNodeGpuMetrics(evidenceDir, expectedGpuNodes, strictSite, nodesText, agentNodeNames, failures, checks) {
  if (!strictSite || expectedGpuNodes <= 0) return;
  const apiNodesText = readText(path.join(evidenceDir, "api-nodes.json"));
  if (!apiNodesText) {
    failures.push("strict site verification requires api-nodes.json with dashboard API GPU accelerator metrics");
    return;
  }
  const body = parseJson(apiNodesText);
  if (!body) {
    failures.push("api-nodes.json must be valid JSON with dashboard API GPU accelerator metrics");
    return;
  }
  const nodes = unwrapApiData(body);
  const gpuMetricCount = nodes.reduce((count, node) => {
    const accelerators = Array.isArray(node && node.accelerators) ? node.accelerators : [];
    return count + accelerators.filter(hasCompleteGpuAcceleratorMetrics).length;
  }, 0);
  if (gpuMetricCount < expectedGpuNodes) {
    failures.push(`api-nodes.json must include GPU accelerator metrics for at least ${expectedGpuNodes} GPU node(s), found ${gpuMetricCount}`);
    return;
  }
  const readyNodes = readyNodeNames(nodesText);
  for (const node of nodes) {
    const accelerators = Array.isArray(node && node.accelerators) ? node.accelerators : [];
    if (!accelerators.some(hasCompleteGpuAcceleratorMetrics)) continue;
    const nodeName = apiNodeEvidenceName(node);
    if (!nodeName || !readyNodes.has(nodeName) || !agentNodeNames.has(nodeName)) {
      failures.push(`GPU API metrics node must be Ready and have agent install evidence: ${nodeName || "(missing node name)"}`);
      return;
    }
  }
  checks.push("dashboard API node evidence includes GPU accelerator metrics");
}

function verifyApiNodeNpuMetrics(evidenceDir, expectedNpuNodes, strictSite, nodesText, agentNodeNames, failures, checks) {
  if (!strictSite || expectedNpuNodes <= 0) return;
  const apiNodesText = readText(path.join(evidenceDir, "api-nodes.json"));
  if (!apiNodesText) {
    failures.push("strict site verification requires api-nodes.json with dashboard API NPU accelerator metrics");
    return;
  }
  const body = parseJson(apiNodesText);
  if (!body) {
    failures.push("api-nodes.json must be valid JSON with dashboard API NPU accelerator metrics");
    return;
  }
  const nodes = unwrapApiData(body);
  const npuMetricCount = nodes.reduce((count, node) => {
    const accelerators = Array.isArray(node && node.accelerators) ? node.accelerators : [];
    return count + accelerators.filter(hasCompleteNpuAcceleratorMetrics).length;
  }, 0);
  if (npuMetricCount < expectedNpuNodes) {
    failures.push(`api-nodes.json must include NPU accelerator metrics for at least ${expectedNpuNodes} NPU node(s), found ${npuMetricCount}`);
    return;
  }
  const readyNodes = readyNodeNames(nodesText);
  for (const node of nodes) {
    const accelerators = Array.isArray(node && node.accelerators) ? node.accelerators : [];
    if (!accelerators.some(hasCompleteNpuAcceleratorMetrics)) continue;
    const nodeName = apiNodeEvidenceName(node);
    if (!nodeName || !readyNodes.has(nodeName) || !agentNodeNames.has(nodeName)) {
      failures.push(`NPU API metrics node must be Ready and have agent install evidence: ${nodeName || "(missing node name)"}`);
      return;
    }
  }
  checks.push("dashboard API node evidence includes NPU accelerator metrics");
}

function hasDashboardOverviewSummary(body) {
  const overview = unwrapApiObject(body);
  return Boolean(
    overview &&
    typeof overview === "object" &&
    overview.node_health &&
    typeof overview.node_health === "object" &&
    overview.service_health &&
    typeof overview.service_health === "object" &&
    Array.isArray(overview.incidents),
  );
}

function verifyDashboardOverviewEvidence(evidenceDir, strictSite, failures, checks) {
  if (!strictSite) return;
  const overviewText = readText(path.join(evidenceDir, "api-dashboard-overview.json"));
  if (!overviewText) {
    failures.push("strict site verification requires api-dashboard-overview.json with dashboard summary data");
    return;
  }
  const body = parseJson(overviewText);
  if (!body || !hasDashboardOverviewSummary(body)) {
    failures.push("api-dashboard-overview.json must include node_health, service_health, and incidents");
    return;
  }
  checks.push("dashboard overview API evidence includes node, service, and incident summary data");
}

function serviceSearchText(service) {
  return [
    service && service.name,
    service && service.template_id,
    service && service.template_type,
    service && service.image,
    service && service.service_name,
    service && service.workload_name,
  ].filter(Boolean).join(" ").toLowerCase();
}

function servicePortValues(service) {
  const ports = Array.isArray(service && service.ports) ? service.ports : [];
  const values = [];
  for (const port of ports) {
    if (port && typeof port === "object") {
      for (const value of Object.values(port)) {
        const numeric = finiteNumber(value);
        if (numeric !== null) values.push(numeric);
      }
    } else {
      const numeric = finiteNumber(port);
      if (numeric !== null) values.push(numeric);
    }
  }
  return values;
}

function hasServiceListEvidenceFields(service, requiredPorts) {
  if (!service || typeof service !== "object") return false;
  const status = String(service.status || service.desired_status || "").toLowerCase();
  const health = String(service.health_status || service.health || "").toLowerCase();
  const nodeID = String(service.node_id || (service.node && service.node.id) || "").trim();
  const image = String(service.image || "").trim();
  const ports = servicePortValues(service);
  return (
    /running|ready|healthy|available/.test(status) &&
    /passing|healthy|ok|ready|running/.test(health) &&
    nodeID.length > 0 &&
    image.length > 0 &&
    ports.length > 0 &&
    requiredPorts.some((port) => ports.includes(port))
  );
}

function serviceEvidenceNodeName(service) {
  if (!service || typeof service !== "object") return "";
  return String(
    (service.node && service.node.name) ||
    service.node_name ||
    service.hostname ||
    "",
  ).trim().toLowerCase();
}

function verifyApiServicesEvidence(evidenceDir, strictSite, nodesText, agentNodeNames, failures, checks) {
  if (!strictSite) return;
  const servicesText = readText(path.join(evidenceDir, "api-services.json"));
  if (!servicesText) {
    failures.push("strict site verification requires api-services.json with service list data");
    return;
  }
  const body = parseJson(servicesText);
  if (!body) {
    failures.push("api-services.json must be valid JSON with service list data");
    return;
  }
  const services = unwrapApiData(body);
  const required = [
    { label: "Ollama", pattern: /ollama/, ports: [11434] },
    { label: "OpenWebUI", pattern: /openwebui|open-webui/, ports: [8080, 3000, 80, 443] },
    { label: "BGE", pattern: /bge|embedding|rerank/, ports: [8000] },
  ];
  const missing = required.filter((requirement) => !services.some((service) => (
    requirement.pattern.test(serviceSearchText(service)) &&
    hasServiceListEvidenceFields(service, requirement.ports)
  )));
  if (missing.length > 0) {
    failures.push("api-services.json must include Ollama, OpenWebUI, and BGE services with running status, healthy state, node, image, and port data");
    return;
  }
  const readyNodes = readyNodeNames(nodesText);
  for (const requirement of required) {
    const service = services.find((candidate) => (
      requirement.pattern.test(serviceSearchText(candidate)) &&
      hasServiceListEvidenceFields(candidate, requirement.ports)
    ));
    const nodeName = serviceEvidenceNodeName(service);
    if (!nodeName || !readyNodes.has(nodeName) || !agentNodeNames.has(nodeName)) {
      failures.push(`api-services.json service node must be Ready and have agent install evidence: ${nodeName || "(missing node name)"}`);
      return;
    }
  }
  checks.push("dashboard API service evidence includes Ollama, OpenWebUI, and BGE service status, node, image, and port data");
}

function hasDashboardIncidentSignal(text, pattern) {
  const body = parseJson(text);
  const overview = unwrapApiObject(body);
  if (overview && typeof overview === "object" && Array.isArray(overview.incidents)) {
    if (overview.incidents.length === 0) return false;
    return pattern.test(JSON.stringify(overview.incidents));
  }
  return pattern.test(text || "");
}

function verifyFailureDrillBundle(dir, strictSite, failures, checks) {
  const reportText = readText(path.join(dir, "failure-drill-report.md"));
  if (!reportText) {
    addMissingFileFailure(failures, "failure-drill-report.md");
    return;
  }
  if (!hasCompletedFailureDrill(reportText)) {
    failures.push("failure-drill-report.md must mention node offline, deployment failure, and service health failure");
    return;
  }
  checks.push("failure drill report covers three required abnormal scenarios");
  if (!strictSite) return;

  const requiredFiles = [
    "node-offline-evidence.txt",
    "deployment-failure-rollout.txt",
    "deployment-failure-events.txt",
    "after-deployment-failure-dashboard-overview.json",
    "after-health-failure-dashboard-overview.json",
    "after-health-failure-services.json",
    "after-health-failure-events.txt",
  ];
  for (const name of requiredFiles) {
    if (!readText(path.join(dir, name))) {
      failures.push(`failure drill missing ${name}`);
    }
  }
  const nodeOfflineText = readText(path.join(dir, "node-offline-evidence.txt"));
  if (nodeOfflineText && !/offline|离线|notready|heartbeat|心跳/i.test(nodeOfflineText)) {
    failures.push("node-offline-evidence.txt must include an offline signal");
  }
  const deploymentText = [
    readText(path.join(dir, "deployment-failure-rollout.txt")) || "",
    readText(path.join(dir, "deployment-failure-events.txt")) || "",
  ].join("\n");
  if (deploymentText && !/fail|failed|error|imagepull|errimagepull|backoff|失败|错误/i.test(deploymentText)) {
    failures.push("deployment failure evidence must include a failure signal");
  }
  const deploymentDashboardText = readText(path.join(dir, "after-deployment-failure-dashboard-overview.json"));
  if (deploymentDashboardText && !hasDashboardIncidentSignal(deploymentDashboardText, /deployment|task|service|fail|error|imagepull|部署|任务|服务|失败|错误/i)) {
    failures.push("after-deployment-failure-dashboard-overview.json must include a dashboard incident signal");
  }
  const healthText = [
    readText(path.join(dir, "after-health-failure-dashboard-overview.json")) || "",
    readText(path.join(dir, "after-health-failure-services.json")) || "",
    readText(path.join(dir, "after-health-failure-events.txt")) || "",
  ].join("\n");
  if (healthText && !/unhealthy|health|scale|replicas=0|0\/|异常|失败|健康/i.test(healthText)) {
    failures.push("health failure evidence must include a health failure signal");
  }
  const healthDashboardText = readText(path.join(dir, "after-health-failure-dashboard-overview.json"));
  if (healthDashboardText && !hasDashboardIncidentSignal(healthDashboardText, /health|unhealthy|service|fail|error|健康|异常|服务|失败|错误/i)) {
    failures.push("after-health-failure-dashboard-overview.json must include a dashboard incident signal");
  }
  if (!requiredFiles.some((name) => failures.includes(`failure drill missing ${name}`))) {
    checks.push("strict failure drill artifacts are present");
  }
}

function verifyOpenWebUIModelCall(evidenceDir, strictSite, failures, checks) {
  const callText = readText(path.join(evidenceDir, "openwebui-model-call.txt"));
  if (!callText) {
    if (strictSite) {
      failures.push("strict site verification requires OpenWebUI model call evidence: openwebui-model-call.txt");
    }
    return;
  }
  if (!/response|assistant|HTTP\s*200|200 OK|模型响应|回复|成功|pong/i.test(callText)) {
    failures.push("openwebui-model-call.txt must include a model response signal");
    return;
  }
  checks.push("OpenWebUI model call evidence is present");
}

function hasRolloutSuccess(text) {
  return /successfully rolled out|deployment .* available|Available=True|ready|1\/1|availableReplicas["\s:]+[1-9]/i.test(text || "");
}

function hasServicePort(text, portPattern) {
  return portPattern.test(text || "");
}

function hasWorkloadName(text, workloadPattern) {
  return workloadPattern.test(text || "");
}

function workloadNamePattern(name) {
  return new RegExp(`(?:^|[\\s"/])${name}(?=$|[\\s".:/])`, "i");
}

function verifyRolloutEvidence(evidenceDir, strictSite, failures, checks) {
  if (!strictSite) return;

  const ollamaRollout = readText(path.join(evidenceDir, "ollama-rollout.txt"));
  const ollamaService = readText(path.join(evidenceDir, "ollama-service.txt"));
  if (!ollamaRollout) {
    failures.push("strict site verification requires Ollama rollout evidence: ollama-rollout.txt");
  } else if (!hasRolloutSuccess(ollamaRollout)) {
    failures.push("ollama-rollout.txt must include a successful rollout signal");
  } else if (!hasWorkloadName(ollamaRollout, /(?:^|\s|")ollama(?:"|\s|$)/i)) {
    failures.push("ollama-rollout.txt must mention Ollama workload");
  }
  if (!ollamaService) {
    failures.push("strict site verification requires Ollama service evidence: ollama-service.txt");
  } else if (!hasServicePort(ollamaService, /11434/i)) {
    failures.push("Ollama service evidence must include port 11434");
  } else if (!hasWorkloadName(ollamaService, /(?:^|\s|")ollama(?:"|\s|$)/i)) {
    failures.push("Ollama service evidence must mention Ollama service");
  }

  const openWebUIRollout = readText(path.join(evidenceDir, "openwebui-rollout.txt"));
  const openWebUIService = readText(path.join(evidenceDir, "openwebui-service.txt"));
  if (!openWebUIRollout) {
    failures.push("strict site verification requires OpenWebUI rollout evidence: openwebui-rollout.txt");
  } else if (!hasRolloutSuccess(openWebUIRollout)) {
    failures.push("openwebui-rollout.txt must include a successful rollout signal");
  } else if (!hasWorkloadName(openWebUIRollout, /(?:^|\s|")open-?webui(?:"|\s|$)/i)) {
    failures.push("openwebui-rollout.txt must mention OpenWebUI workload");
  }
  if (!openWebUIService) {
    failures.push("strict site verification requires OpenWebUI service evidence: openwebui-service.txt");
  } else if (!hasServicePort(openWebUIService, /8080|3000|80|443/i)) {
    failures.push("OpenWebUI service evidence must include an exposed HTTP port");
  } else if (!hasWorkloadName(openWebUIService, /(?:^|\s|")open-?webui(?:"|\s|$)/i)) {
    failures.push("OpenWebUI service evidence must mention OpenWebUI service");
  }

  if (
    ollamaRollout && hasRolloutSuccess(ollamaRollout) &&
    ollamaService && hasServicePort(ollamaService, /11434/i) &&
    openWebUIRollout && hasRolloutSuccess(openWebUIRollout) &&
    openWebUIService && hasServicePort(openWebUIService, /8080|3000|80|443/i)
  ) {
    checks.push("Ollama and OpenWebUI rollout/service evidence is present");
  }
}

function hasHealthySignal(text) {
  return /ok|healthy|ready|HTTP\s*200|200 OK|\b200\b/i.test(text || "");
}

function hasExpectedModelName(body, pattern) {
  if (!body || body.model === undefined) return true;
  return pattern.test(String(body.model));
}

function isNumericArray(value) {
  return Array.isArray(value) && value.length > 0 && value.every((item) => Number.isFinite(item));
}

function validateEmbeddingEvidence(healthText, responseText) {
  const failures = [];
  if (!healthText) {
    failures.push("BGE embedding evidence requires embedding-health.txt");
  } else if (!hasHealthySignal(healthText)) {
    failures.push("embedding-health.txt must include ok, healthy, ready, or HTTP 200");
  }
  if (!responseText) {
    failures.push("BGE embedding evidence requires embedding-response.json");
    return { ok: false, failures };
  }
  const body = parseJson(responseText);
  if (!body) {
    failures.push("embedding-response.json must be valid JSON");
    return { ok: false, failures };
  }
  if (!hasExpectedModelName(body, /bge-m3/i)) {
    failures.push("embedding-response.json model must be BAAI/bge-m3 when model is present");
  }
  const data = Array.isArray(body.data) ? body.data : [];
  const hasVector = data.some((item) => isNumericArray(item && item.embedding));
  if (!hasVector) {
    failures.push("embedding-response.json must include at least one numeric embedding vector");
  }
  return { ok: failures.length === 0, failures };
}

function validateRerankEvidence(healthText, responseText) {
  const failures = [];
  if (!healthText) {
    failures.push("BGE rerank evidence requires rerank-health.txt");
  } else if (!hasHealthySignal(healthText)) {
    failures.push("rerank-health.txt must include ok, healthy, ready, or HTTP 200");
  }
  if (!responseText) {
    failures.push("BGE rerank evidence requires rerank-response.json");
    return { ok: false, failures };
  }
  const body = parseJson(responseText);
  if (!body) {
    failures.push("rerank-response.json must be valid JSON");
    return { ok: false, failures };
  }
  if (!hasExpectedModelName(body, /bge-reranker-v2-m3/i)) {
    failures.push("rerank-response.json model must be BAAI/bge-reranker-v2-m3 when model is present");
  }
  const results = Array.isArray(body.results) ? body.results : [];
  const hasScore = results.some((item) => (
    Number.isFinite(item && item.score) || Number.isFinite(item && item.relevance_score)
  ));
  if (!hasScore) {
    failures.push("rerank-response.json must include at least one result with a numeric score");
  }
  return { ok: failures.length === 0, failures };
}

function verifyBgeRolloutEvidence(evidenceDir, kind, failures, checks) {
  const label = kind === "embedding" ? "BGE embedding" : "BGE rerank";
  const rolloutName = kind === "embedding" ? "bge-embedding-rollout.txt" : "bge-rerank-rollout.txt";
  const serviceName = kind === "embedding" ? "bge-embedding-service.txt" : "bge-rerank-service.txt";
  const workloadName = kind === "embedding" ? "bge-embedding" : "bge-rerank";
  const expectedNamePattern = workloadNamePattern(workloadName);
  const rolloutText = readText(path.join(evidenceDir, rolloutName));
  const serviceText = readText(path.join(evidenceDir, serviceName));
  let valid = true;
  if (!rolloutText) {
    failures.push(`strict site verification requires ${label} rollout evidence: ${rolloutName}`);
    return false;
  }
  if (!hasRolloutSuccess(rolloutText)) {
    failures.push(`${rolloutName} must include a successful rollout signal`);
    valid = false;
  }
  if (!hasWorkloadName(rolloutText, expectedNamePattern)) {
    failures.push(`${rolloutName} must mention ${label} workload`);
    valid = false;
  }
  if (!serviceText) {
    failures.push(`strict site verification requires ${label} service evidence: ${serviceName}`);
    return false;
  }
  if (!hasServicePort(serviceText, /8000|8080|80/i)) {
    failures.push(`${serviceName} must include an exposed HTTP port`);
    valid = false;
  }
  if (!hasWorkloadName(serviceText, expectedNamePattern)) {
    failures.push(`${serviceName} must mention ${label} service`);
    valid = false;
  }
  if (!valid) {
    return false;
  }
  checks.push(`${label} rollout/service evidence is present`);
  return true;
}

function verifyBgeEvidence(evidenceDir, strictSite, failures, checks) {
  const embeddingHealth = readText(path.join(evidenceDir, "embedding-health.txt"));
  const embeddingText = readText(path.join(evidenceDir, "embedding-response.json"));
  const rerankHealth = readText(path.join(evidenceDir, "rerank-health.txt"));
  const rerankText = readText(path.join(evidenceDir, "rerank-response.json"));
  const hasEmbeddingEvidence = Boolean(embeddingHealth || embeddingText);
  const hasRerankEvidence = Boolean(rerankHealth || rerankText);

  if (!hasEmbeddingEvidence && !hasRerankEvidence) {
    failures.push("embedding-response.json or rerank-response.json must include a valid BGE response");
    return;
  }

  let embeddingValid = false;
  let rerankValid = false;
  if (hasEmbeddingEvidence) {
    const result = validateEmbeddingEvidence(embeddingHealth, embeddingText);
    embeddingValid = result.ok;
    if (!result.ok) failures.push(...result.failures);
  }
  if (hasRerankEvidence) {
    const result = validateRerankEvidence(rerankHealth, rerankText);
    rerankValid = result.ok;
    if (!result.ok) failures.push(...result.failures);
  }

  if (embeddingValid) {
    checks.push("BGE embedding evidence is present");
    if (strictSite) verifyBgeRolloutEvidence(evidenceDir, "embedding", failures, checks);
  } else if (rerankValid) {
    checks.push("BGE rerank evidence is present");
    if (strictSite) verifyBgeRolloutEvidence(evidenceDir, "rerank", failures, checks);
  }
}

function verifyServiceResourceUsage(evidenceDir, expectedGpuNodes, strictSite, gpuVendor, failures, checks) {
  if (!strictSite) return;
  const profile = gpuVendorProfile(gpuVendor);
  const usageText = readText(path.join(evidenceDir, "service-resource-usage.txt"));
  if (!usageText) {
    failures.push("strict site verification requires service resource usage evidence: service-resource-usage.txt");
    return;
  }
  if (!/CPU(?:\(cores\))?|cpu/i.test(usageText) || !/MEMORY(?:\(bytes\))?|memory/i.test(usageText)) {
    failures.push("service-resource-usage.txt must include CPU and memory metrics");
    return;
  }
  for (const serviceName of ["ollama", "openwebui"]) {
    if (!new RegExp(serviceName, "i").test(usageText)) {
      failures.push(`service-resource-usage.txt must include ${serviceName} resource usage`);
      return;
    }
  }
  if (!/bge-embedding|bge-rerank/i.test(usageText)) {
    failures.push("service-resource-usage.txt must include BGE service resource usage");
    return;
  }
  if (expectedGpuNodes > 0 && !new RegExp(escapeRegExp(profile.resourceName), "i").test(usageText)) {
    failures.push(`service-resource-usage.txt must include ${profile.resourceName} allocation signal when GPU nodes are expected`);
    return;
  }
  checks.push("service resource usage evidence includes CPU, memory, and accelerator allocation signals");
}

function verifyUiVisualEvidence(evidenceDir, strictSite, failures, checks) {
  if (!strictSite) return;
  const requiredScreenshots = [
    "ui-dashboard-overview.png",
    "ui-nodes-list.png",
    "ui-services-list.png",
    "ui-failure-drill.png",
  ];
  for (const name of requiredScreenshots) {
    const screenshotPath = path.join(evidenceDir, name);
    if (!hasNonEmptyFile(screenshotPath)) {
      failures.push(`strict site verification requires UI visual evidence screenshot: ${name}`);
    } else if (!hasImageFileSignature(screenshotPath)) {
      failures.push(`UI visual evidence screenshot must be a PNG or JPEG image: ${name}`);
    }
  }
  if (!failures.some((failure) => /UI visual evidence screenshot/i.test(failure))) {
    checks.push("UI visual evidence screenshots are present");
  }
}

function findReportFieldValue(reportText, labels) {
  for (const label of labels) {
    const match = reportText.match(new RegExp(`(?:^|\\n)\\s*(?:${label})\\s*[：:]\\s*([^\\r\\n]+)`, "i"));
    if (match) return match[1].trim();
  }
  return "";
}

function isPlaceholderReportValue(value) {
  const normalized = String(value || "").trim().toLowerCase();
  if (!normalized) return true;
  return /^(tbd|n\/?a|none|pending|todo|to be determined|-|--|待填写|待判定|未填写|待确认|待补充|通过\/不通过)$/i.test(normalized);
}

function isDateLikeReportValue(value) {
  const normalized = String(value || "").trim();
  return /^\d{4}-\d{2}-\d{2}(?:[tT ][0-9:.+-Zz]+)?$/.test(normalized);
}

const requiredManualAcceptanceChecklistItems = [
  ["control-plane install", /control plane|install-report|30 minutes|30 分钟|主节点|涓昏妭鐐/i],
  ["3 child nodes", /3\s*(worker|child|node)|worker nodes|agent install|子节点|瀛愯妭鐐|Agent/i],
  ["GPU runtime", /GPU runtime|gpu-runtime-preflight|nvidia\.com\/gpu|amd\.com\/gpu|NVIDIA GPU|AMD GPU|GPU/i],
  ["dashboard API", /api-dashboard-overview|node_health|service_health|incidents|dashboard overview/i],
  ["service list API", /api-services|Ollama.*OpenWebUI.*BGE|OpenWebUI.*BGE|BGE.*Ollama/i],
  ["Ollama deployment", /Ollama.*(deploy|rollout|api|11434|部署|閮ㄧ讲)|ollama-rollout|ollama-service/i],
  ["OpenWebUI model call", /OpenWebUI.*(model call|OLLAMA_BASE_URL|svc\.cluster\.local|模型调用|妯″瀷)|openwebui-model-call/i],
  ["BGE service response", /BGE.*(Embedding|Rerank|response|vector|score|向量|分数|鍚戦噺|鍒嗘暟)|embedding-response|rerank-response/i],
  ["service resource usage", /service-resource-usage|CPU.*memory|CPU.*内存|CPU.*鍐呭瓨|nvidia\.com\/gpu|amd\.com\/gpu/i],
  ["UI screenshots", /ui-dashboard-overview|ui-nodes-list|ui-services-list|ui-failure-drill|screenshot|截图|鎴浘/i],
  ["failure drill", /failure drill|node offline|deployment failure|health failure|异常演练|节点离线|部署失败|服务异常|寮傚父|绂荤嚎/i],
];

function verifyAcceptanceReportChecklist(reportText, strictSite, failures, checks) {
  if (!strictSite || !reportText) return;
  if (/-\s*\[\s\]/.test(reportText)) {
    failures.push("p0-acceptance-report.md must have all Go / No-Go checklist items checked for strict site verification");
    return;
  }
  if (/-\s*\[[xX]\]/.test(reportText)) {
    checks.push("P0 manual acceptance checklist is fully checked");
  } else {
    failures.push("p0-acceptance-report.md must include checked Go / No-Go checklist items");
  }
  for (const [label, pattern] of requiredManualAcceptanceChecklistItems) {
    if (!pattern.test(reportText)) {
      failures.push(`p0-acceptance-report.md must cover manual checklist item: ${label}`);
    }
  }
  const goDecision = findReportFieldValue(reportText, ["试点\\s*MVP\\s*Go\\/No-Go", "Go\\/No-Go", "门禁结果"]);
  const signer = findReportFieldValue(reportText, ["签核人", "验收负责人", "Approved by", "Signed by"]);
  const signOffDate = findReportFieldValue(reportText, ["签核日期", "验收日期", "Date"]);
  if (isPlaceholderReportValue(goDecision) || !/^Go$/i.test(goDecision)) {
    failures.push("p0-acceptance-report.md must include an explicit Go decision");
  }
  if (!signer) {
    failures.push("p0-acceptance-report.md must include a signer");
  } else if (isPlaceholderReportValue(signer) || /^(placeholder|example|sample)$/i.test(signer)) {
    failures.push("p0-acceptance-report.md must include a real signer");
  }
  if (!signOffDate) {
    failures.push("p0-acceptance-report.md must include a sign-off date");
  } else if (isPlaceholderReportValue(signOffDate) || !isDateLikeReportValue(signOffDate)) {
    failures.push("p0-acceptance-report.md must include a real sign-off date");
  }
}

function optionEnabled(value) {
  return value === true || value === "1" || value === "true" || value === "yes";
}

function parseExpectedInteger(name, rawValue, defaultValue, minimum, description) {
  const value = rawValue === undefined || rawValue === null || rawValue === "" ? defaultValue : rawValue;
  const text = String(value).trim();
  if (!/^[0-9]+$/.test(text)) {
    return {
      value: defaultValue,
      failure: `${name} must be a ${description}`,
    };
  }
  const parsed = Number.parseInt(text, 10);
  if (parsed < minimum) {
    return {
      value: defaultValue,
      failure: `${name} must be a ${description}`,
    };
  }
  return { value: parsed, failure: null };
}

function verifyEvidenceDirectory(evidenceDir, options = {}) {
  const expectedNodesInput = options.expectedNodes ?? process.env.EXPECTED_NODES ?? 4;
  const expectedGpuNodesInput = options.expectedGpuNodes ?? process.env.EXPECTED_GPU_NODES ?? 1;
  const expectedNpuNodesInput = options.expectedNpuNodes ?? process.env.EXPECTED_NPU_NODES ?? 0;
  const gpuVendor = normalizeGpuVendor(options.gpuVendor || process.env.GPU_VENDOR || "nvidia");
  const gpuProfile = gpuVendorProfile(gpuVendor);
  const strictSite = optionEnabled(options.strictSite || process.env.STRICT_SITE || process.env.P0_STRICT_SITE);
  const failureDrillDir = options.failureDrillDir || process.env.FAILURE_DRILL_DIR || evidenceDir;
  const troubleshootingDir = options.troubleshootingDir || process.env.TROUBLESHOOTING_DIR || "";
  const windowsPreflightDir = options.windowsPreflightDir || process.env.WINDOWS_PREFLIGHT_DIR || "";
  const installEvidenceDir = options.installEvidenceDir || process.env.INSTALL_EVIDENCE_DIR || "";
  const acceptanceReportFile = options.acceptanceReportFile || process.env.P0_ACCEPTANCE_REPORT_FILE || "";
  const gpuRuntimeDir = options.gpuRuntimeDir || process.env.GPU_RUNTIME_DIR || evidenceDir;
  const agentInstallEvidenceDirs = options.agentInstallEvidenceDirs || (process.env.AGENT_INSTALL_EVIDENCE_DIRS || "")
    .split(path.delimiter)
    .filter(Boolean);
  const preflightDirs = options.preflightDirs || (process.env.PREFLIGHT_DIRS || "")
    .split(path.delimiter)
    .filter(Boolean);
  const allPreflightDirs = [evidenceDir, ...preflightDirs];
  const failures = [];
  const warnings = [];
  const checks = [];
  const expectedNodesResult = parseExpectedInteger("EXPECTED_NODES", expectedNodesInput, 4, 1, "positive integer");
  const expectedGpuNodesResult = parseExpectedInteger("EXPECTED_GPU_NODES", expectedGpuNodesInput, 1, 0, "non-negative integer");
  const expectedNpuNodesResult = parseExpectedInteger("EXPECTED_NPU_NODES", expectedNpuNodesInput, 0, 0, "non-negative integer");
  const expectedNodes = expectedNodesResult.value;
  const expectedGpuNodes = expectedGpuNodesResult.value;
  const expectedNpuNodes = expectedNpuNodesResult.value;

  for (const result of [expectedNodesResult, expectedGpuNodesResult, expectedNpuNodesResult]) {
    if (result.failure) failures.push(result.failure);
  }

  const file = (name) => path.join(evidenceDir, name);

  const healthText = readText(file("healthz.json"));
  if (!healthText) {
    addMissingFileFailure(failures, "healthz.json");
  } else {
    const health = parseJson(healthText);
    if (!health || !String(health.status || "").length || !String(health.k3s_status || "").length) {
      failures.push("healthz.json must include status and k3s_status");
    } else {
      checks.push("control plane healthz includes k3s status");
    }
  }

  const nodesText = readText(file("kubectl-nodes-wide.txt"));
  if (!nodesText) {
    addMissingFileFailure(failures, "kubectl-nodes-wide.txt");
  } else {
    const readyNodes = countReadyNodes(nodesText);
    const readyControlPlaneNodes = countReadyControlPlaneNodes(nodesText);
    if (readyNodes < expectedNodes) {
      failures.push(`expected at least ${expectedNodes} Ready nodes, found ${readyNodes}`);
    } else {
      checks.push(`found ${readyNodes} Ready nodes`);
    }
    if (readyControlPlaneNodes < 1) {
      failures.push("expected at least 1 Ready control-plane node in kubectl-nodes-wide.txt");
    } else {
      checks.push("found Ready control-plane node");
    }
  }

  const describeText = readText(file("kubectl-describe-nodes.txt"));
  if (!describeText) {
    addMissingFileFailure(failures, "kubectl-describe-nodes.txt");
  } else {
    const gpuCapacity = countGpuCapacity(describeText, gpuVendor);
    if (gpuCapacity < expectedGpuNodes) {
      failures.push(`expected at least ${expectedGpuNodes} ${gpuProfile.label} GPU capacity, found ${gpuCapacity}`);
    } else {
      checks.push(`found ${gpuProfile.label} GPU capacity ${gpuCapacity}`);
    }
    if (expectedNpuNodes > 0) {
      const npuCapacity = countNpuCapacity(describeText);
      if (npuCapacity < expectedNpuNodes) {
        failures.push(`expected at least ${expectedNpuNodes} Huawei Ascend/NPU capacity, found ${npuCapacity}`);
      } else {
        checks.push(`found Huawei Ascend/NPU capacity ${npuCapacity}`);
      }
    }
  }

  const smiEvidence = gpuProfile.smiFiles
    .map((name) => ({ name, text: readText(file(name)) }))
    .find((item) => item.text);
  const smiText = smiEvidence ? smiEvidence.text : "";
  if (expectedGpuNodes > 0 && !smiText) {
    addMissingFileFailure(failures, gpuProfile.smiFiles.join(" or "));
  } else if (expectedGpuNodes > 0 && !gpuProfile.smiPattern.test(smiText)) {
    failures.push(`${smiEvidence.name} must include ${gpuProfile.label} driver output`);
  } else if (expectedGpuNodes > 0) {
    checks.push(`${gpuProfile.label} GPU evidence is present`);
  }

  const npuSmiText = readText(file("npu-smi.txt"));
  if (expectedNpuNodes > 0 && !npuSmiText) {
    addMissingFileFailure(failures, "npu-smi.txt");
  } else if (expectedNpuNodes > 0 && !/Ascend|Huawei|NPU/i.test(npuSmiText)) {
    failures.push("npu-smi.txt must include Huawei Ascend NPU output");
  } else if (expectedNpuNodes > 0) {
    checks.push("Huawei Ascend NPU evidence is present");
  }

  const ollamaGenerateText = readText(file("ollama-generate.json"));
  if (!ollamaGenerateText) {
    addMissingFileFailure(failures, "ollama-generate.json");
  } else {
    const body = parseJson(ollamaGenerateText);
    if (!body || !String(body.response || "").length) {
      failures.push("ollama-generate.json must include a non-empty response");
    } else {
      checks.push("Ollama model generate evidence is present");
    }
  }

  const openWebUIHealth = readText(file("openwebui-health.txt"));
  if (!openWebUIHealth) {
    addMissingFileFailure(failures, "openwebui-health.txt");
  } else {
    checks.push("OpenWebUI health evidence is present");
  }

  const openWebUIOllamaEnv = readText(file("openwebui-ollama-env.txt"));
  if (!openWebUIOllamaEnv) {
    addMissingFileFailure(failures, "openwebui-ollama-env.txt");
  } else if (!/OLLAMA_BASE_URL=.*svc\.cluster\.local/i.test(openWebUIOllamaEnv)) {
    failures.push("OpenWebUI OLLAMA_BASE_URL must point to platform Ollama Service DNS (*.svc.cluster.local)");
  } else {
    checks.push("OpenWebUI points to platform Ollama Service DNS");
  }
  verifyOpenWebUIModelCall(evidenceDir, strictSite, failures, checks);

  verifyRolloutEvidence(evidenceDir, strictSite, failures, checks);
  verifyBgeEvidence(evidenceDir, strictSite, failures, checks);
  verifyServiceResourceUsage(evidenceDir, expectedGpuNodes, strictSite, gpuVendor, failures, checks);
  verifyUiVisualEvidence(evidenceDir, strictSite, failures, checks);

  verifyFailureDrillBundle(failureDrillDir, strictSite, failures, checks);

  const reportText = acceptanceReportFile
    ? readText(acceptanceReportFile)
    : readText(file("p0-acceptance-report.md"));
  if (!reportText) {
    addMissingFileFailure(failures, acceptanceReportFile || "p0-acceptance-report.md");
  } else {
    checks.push("P0 acceptance report is present");
    verifyAcceptanceReportChecklist(reportText, strictSite, failures, checks);
  }

  const preflightReports = collectPreflightReports(allPreflightDirs);
  const preflightByRole = new Map();
  for (const report of preflightReports) {
    const role = normalizePreflightRole(report.text);
    if (!role) continue;
    const count = preflightFailureCount(report.text);
    if (count === null) {
      failures.push(`${role} preflight report must include failure count: ${report.file}`);
      continue;
    }
    if (count > 0) {
      failures.push(`${role} preflight has failures: ${count}`);
      continue;
    }
    preflightByRole.set(role, report.file);
  }
  if (!preflightByRole.has("control-plane")) {
    failures.push("missing required control-plane preflight report with zero failures");
  } else {
    checks.push("control-plane preflight report has zero failures");
  }
  if (strictSite && expectedGpuNodes > 0 && !preflightByRole.has("gpu")) {
    failures.push("strict site verification requires gpu preflight report when GPU nodes are expected");
  }
  if (strictSite && expectedNpuNodes > 0 && !preflightByRole.has("npu")) {
    failures.push("strict site verification requires npu preflight report when NPU nodes are expected");
  } else if (strictSite && expectedNpuNodes > 0) {
    checks.push("npu preflight report has zero failures");
  }
  if (!preflightByRole.has("gpu") && !preflightByRole.has("worker")) {
    failures.push("missing required gpu preflight or worker preflight report with zero failures");
  } else if (preflightByRole.has("gpu")) {
    checks.push("gpu preflight report has zero failures");
  } else {
    checks.push("worker preflight report has zero failures");
  }

  if (strictSite && !troubleshootingDir) {
    failures.push("strict site verification requires troubleshooting bundle evidence");
  }
  if (strictSite && !installEvidenceDir) {
    failures.push("strict site verification requires control-plane install evidence");
  }
  verifyTroubleshootingBundle(troubleshootingDir, failures, checks);
  verifyWindowsPreflightBundle(windowsPreflightDir, failures, checks);
  verifyInstallEvidenceBundle(installEvidenceDir, failures, checks);
  verifyControlPlaneInstallDuration(installEvidenceDir, strictSite, failures, checks);
  verifyAgentInstallEvidenceBundle(evidenceDir, agentInstallEvidenceDirs, expectedNodes, strictSite, nodesText, failures, checks);
  verifyGpuRuntimePreflightBundle(gpuRuntimeDir, expectedGpuNodes, strictSite, gpuVendor, failures, checks);
  verifyNpuRuntimePreflightBundle(evidenceDir, expectedNpuNodes, strictSite, failures, checks);
  const agentNodeNames = collectAgentInstallNodeNames(evidenceDir, agentInstallEvidenceDirs);
  verifyApiNodeGpuMetrics(evidenceDir, expectedGpuNodes, strictSite, nodesText, agentNodeNames, failures, checks);
  verifyApiNodeNpuMetrics(evidenceDir, expectedNpuNodes, strictSite, nodesText, agentNodeNames, failures, checks);
  verifyDashboardOverviewEvidence(evidenceDir, strictSite, failures, checks);
  verifyApiServicesEvidence(evidenceDir, strictSite, nodesText, agentNodeNames, failures, checks);
  if (strictSite && troubleshootingDir && installEvidenceDir) {
    checks.push("strict site evidence gates are enabled");
  }

  return {
    ok: failures.length === 0,
    evidenceDir,
    checks,
    failures,
    warnings,
  };
}

function printResult(result) {
  for (const check of result.checks) {
    console.log(`[PASS] ${check}`);
  }
  for (const warning of result.warnings) {
    console.warn(`[WARN] ${warning}`);
  }
  for (const failure of result.failures) {
    console.error(`[FAIL] ${failure}`);
  }
  if (result.ok) {
    console.log(`[PASS] P0 evidence bundle is complete: ${result.evidenceDir}`);
  }
}

function actionHintsForFailures(failures) {
  const hints = new Set();
  const joined = failures.join("\n");
  if (/preflight|control-plane preflight|gpu preflight|worker preflight/i.test(joined)) {
    hints.add("Run `PREFLIGHT_ROLE=control-plane bash scripts/p0-site-preflight.sh` on the master, `PREFLIGHT_ROLE=gpu bash scripts/p0-site-preflight.sh` on the GPU worker, and `PREFLIGHT_ROLE=npu bash scripts/p0-site-preflight.sh` on NPU workers when expected, then pass the report directories with `--preflight-dir`.");
  }
  if (/kubectl|nvidia-smi|amd-smi|rocm-smi|ollama|openwebui|embedding|rerank|p0-acceptance-report|healthz|Ready nodes|control-plane node|GPU capacity/i.test(joined)) {
    hints.add("Run `bash scripts/collect-p0-evidence.sh` after services are deployed to refresh the evidence bundle.");
    hints.add("Run `bash scripts/p0-acceptance-check.sh` with `OLLAMA_URL`, `OPENWEBUI_URL`, `EMBEDDING_URL` or `RERANK_URL` to capture live smoke-test output.");
  }
  if (/BGE|embedding-health|embedding-response|rerank-health|rerank-response|numeric embedding|numeric score/i.test(joined)) {
    hints.add("For BGE evidence, archive either `embedding-health.txt` plus `embedding-response.json` with a numeric vector, or `rerank-health.txt` plus `rerank-response.json` with a numeric score.");
  }
  if (/rollout|service evidence|ollama-rollout|openwebui-rollout|bge-.*rollout|exposed HTTP port/i.test(joined)) {
    hints.add("Run `bash scripts/collect-p0-evidence.sh` with OLLAMA_DEPLOYMENT, OPENWEBUI_DEPLOYMENT, EMBEDDING_DEPLOYMENT or RERANK_DEPLOYMENT set so rollout and Service evidence files are archived.");
  }
  if (/service-resource-usage|resource usage|CPU and memory|nvidia\.com\/gpu allocation|amd\.com\/gpu allocation/i.test(joined)) {
    hints.add("Ensure metrics-server is available, then rerun `bash scripts/collect-p0-evidence.sh` so `service-resource-usage.txt` includes `kubectl top pods --containers` output and pod resource declarations.");
  }
  if (/UI visual evidence|ui-dashboard-overview|ui-nodes-list|ui-services-list|ui-failure-drill/i.test(joined)) {
    hints.add("Capture real PNG or JPEG control-console screenshots named `ui-dashboard-overview.png`, `ui-nodes-list.png`, `ui-services-list.png`, and `ui-failure-drill.png`, then place them in the evidence directory before strict-site verification.");
  }
  if (/OpenWebUI model call|openwebui-model-call/i.test(joined)) {
    hints.add("After sending one chat through OpenWebUI, save the screenshot note or API response as `openwebui-model-call.txt`, or pass `OPENWEBUI_MODEL_CALL_FILE=<file>` to `collect-p0-evidence.sh`.");
  }
  if (/GPU runtime preflight/i.test(joined)) {
    hints.add("Run `EXPECTED_GPU_NODES=1 bash scripts/gpu-runtime-preflight.sh` for NVIDIA, or `GPU_VENDOR=amd EXPECTED_GPU_NODES=1 bash scripts/gpu-runtime-preflight.sh` for AMD, then rerun `bash scripts/collect-p0-evidence.sh` to archive `gpu-runtime-preflight.txt`.");
  }
  if (/NPU runtime preflight/i.test(joined)) {
    hints.add("Run `EXPECTED_NPU_NODES=1 bash scripts/npu-runtime-preflight.sh` or rerun `bash scripts/collect-p0-evidence.sh` to archive `npu-runtime-preflight.txt`.");
  }
  if (/api-nodes\.json|dashboard API GPU accelerator metrics|GPU accelerator metrics/i.test(joined)) {
    hints.add("Run `bash scripts/collect-p0-evidence.sh` with `WORKSTATION_TOKEN` set so `api-nodes.json` captures platform-visible GPU model, memory, utilization, temperature, and driver metrics.");
  }
  if (/api-dashboard-overview\.json|dashboard summary|dashboard overview|dashboard incident/i.test(joined)) {
    hints.add("Run `bash scripts/collect-p0-evidence.sh` with `WORKSTATION_TOKEN` set so `api-dashboard-overview.json` captures node health, service health, and incident summary data.");
  }
  if (/api-services\.json|service list data|dashboard API service evidence/i.test(joined)) {
    hints.add("Run `bash scripts/collect-p0-evidence.sh` with `WORKSTATION_TOKEN` set so `api-services.json` captures Ollama, OpenWebUI, and BGE status, node, image, and port data.");
  }
  if (/dashboard API NPU accelerator metrics|NPU accelerator metrics/i.test(joined)) {
    hints.add("Run `bash scripts/collect-p0-evidence.sh` with `WORKSTATION_TOKEN` set so `api-nodes.json` captures platform-visible NPU model, memory, utilization, and temperature metrics.");
  }
  if (/failure-drill|node offline|deployment failure|health failure/i.test(joined)) {
    hints.add("Run `CONFIRM_FAILURE_DRILL=1 ENABLE_DEPLOYMENT_FAILURE_DRILL=1 NODE_NAME=<worker> SERVICE_NAME=<deployment> bash scripts/p0-failure-drill.sh` during a maintenance window, then archive node-offline-evidence.txt plus deployment and health failure outputs.");
  }
  if (/troubleshooting bundle|auth-redaction|kubectl-events-all/i.test(joined)) {
    hints.add("Run `bash scripts/collect-troubleshooting-bundle.sh` to collect the support bundle and token redaction proof.");
  }
  if (/install evidence|control-plane install evidence/i.test(joined)) {
    hints.add("Run `sudo bash scripts/install-control-plane.sh` or locate the existing install evidence directory, then pass it with `INSTALL_EVIDENCE_DIR=/var/lib/workstation-cfn/install-evidence` or `--install-evidence-dir`.");
  }
  if (/agent install|child node|Elapsed seconds|600 seconds|1800 seconds/i.test(joined)) {
    hints.add("Archive each child node's `/var/lib/workstation-cfn/agent-install-evidence` directory under `agent-install-evidence/`, or pass it with `--agent-install-evidence-dir`; each report must show a unique Node name that is Ready in `kubectl-nodes-wide.txt`, registration, k3s worker join, and elapsed seconds within 600.");
  }
  if (/Windows preflight/i.test(joined)) {
    hints.add("Run `powershell -ExecutionPolicy Bypass -File scripts\\p0-windows-preflight.ps1 -Role agent` on Windows nodes and pass the output with `--windows-preflight-dir`.");
  }
  return [...hints];
}

function createEvidenceGapReport(result, options = {}) {
  const generatedAt = options.generatedAt || new Date().toISOString();
  const lines = [
    "# WorkstationCFN P0 evidence gap report",
    "",
    `Generated at: ${generatedAt}`,
    `Evidence directory: ${result.evidenceDir}`,
    `Go/No-Go: ${result.ok ? "Go" : "No-Go"}`,
    "",
    "## Passing checks",
    "",
  ];
  if (result.checks.length === 0) {
    lines.push("- None");
  } else {
    for (const check of result.checks) {
      lines.push(`- ${check}`);
    }
  }
  lines.push("", "## Blocking gaps", "");
  if (result.failures.length === 0) {
    lines.push("- None");
  } else {
    for (const failure of result.failures) {
      lines.push(`- ${failure}`);
    }
  }
  lines.push("", "## Next actions", "");
  if (result.failures.length === 0) {
    lines.push("- Archive this evidence bundle with the signed P0 acceptance report.");
  } else {
    for (const hint of actionHintsForFailures(result.failures)) {
      lines.push(`- ${hint}`);
    }
    lines.push("- Re-run `npm run p0:verify -- <evidence-dir>` after replacing the incomplete evidence files.");
    lines.push("- Keep this report with the field run artifacts until every blocking gap is cleared.");
  }
  lines.push("");
  return lines.join("\n");
}

if (require.main === module) {
  const evidenceDir = process.argv[2] || process.env.EVIDENCE_DIR;
  const failureDrillArgIndex = process.argv.indexOf("--failure-drill-dir");
  const failureDrillDir =
    failureDrillArgIndex >= 0 && process.argv[failureDrillArgIndex + 1]
      ? process.argv[failureDrillArgIndex + 1]
      : process.env.FAILURE_DRILL_DIR;
  const preflightDirs = [];
  const troubleshootingArgIndex = process.argv.indexOf("--troubleshooting-dir");
  const troubleshootingDir =
    troubleshootingArgIndex >= 0 && process.argv[troubleshootingArgIndex + 1]
      ? process.argv[troubleshootingArgIndex + 1]
      : process.env.TROUBLESHOOTING_DIR;
  const windowsPreflightArgIndex = process.argv.indexOf("--windows-preflight-dir");
  const windowsPreflightDir =
    windowsPreflightArgIndex >= 0 && process.argv[windowsPreflightArgIndex + 1]
      ? process.argv[windowsPreflightArgIndex + 1]
      : process.env.WINDOWS_PREFLIGHT_DIR;
  const installEvidenceArgIndex = process.argv.indexOf("--install-evidence-dir");
  const installEvidenceDir =
    installEvidenceArgIndex >= 0 && process.argv[installEvidenceArgIndex + 1]
      ? process.argv[installEvidenceArgIndex + 1]
      : process.env.INSTALL_EVIDENCE_DIR;
  const gpuRuntimeArgIndex = process.argv.indexOf("--gpu-runtime-dir");
  const gpuRuntimeDir =
    gpuRuntimeArgIndex >= 0 && process.argv[gpuRuntimeArgIndex + 1]
      ? process.argv[gpuRuntimeArgIndex + 1]
      : process.env.GPU_RUNTIME_DIR;
  const gpuVendorArgIndex = process.argv.indexOf("--gpu-vendor");
  const gpuVendor =
    gpuVendorArgIndex >= 0 && process.argv[gpuVendorArgIndex + 1]
      ? process.argv[gpuVendorArgIndex + 1]
      : process.env.GPU_VENDOR;
  const acceptanceReportArgIndex = process.argv.indexOf("--acceptance-report-file");
  const acceptanceReportFile =
    acceptanceReportArgIndex >= 0 && process.argv[acceptanceReportArgIndex + 1]
      ? process.argv[acceptanceReportArgIndex + 1]
      : process.env.P0_ACCEPTANCE_REPORT_FILE;
  const agentInstallEvidenceDirs = [];
  const gapReportArgIndex = process.argv.indexOf("--gap-report");
  const gapReportPath =
    gapReportArgIndex >= 0 && process.argv[gapReportArgIndex + 1]
      ? process.argv[gapReportArgIndex + 1]
      : process.env.P0_GAP_REPORT;
  const strictSite = process.argv.includes("--strict-site") || optionEnabled(process.env.STRICT_SITE || process.env.P0_STRICT_SITE);
  for (let index = 0; index < process.argv.length; index += 1) {
    if (process.argv[index] === "--preflight-dir" && process.argv[index + 1]) {
      preflightDirs.push(process.argv[index + 1]);
    }
    if (process.argv[index] === "--agent-install-evidence-dir" && process.argv[index + 1]) {
      agentInstallEvidenceDirs.push(process.argv[index + 1]);
    }
  }
  if (preflightDirs.length === 0 && process.env.PREFLIGHT_DIRS) {
    preflightDirs.push(...process.env.PREFLIGHT_DIRS.split(path.delimiter).filter(Boolean));
  }
  if (agentInstallEvidenceDirs.length === 0 && process.env.AGENT_INSTALL_EVIDENCE_DIRS) {
    agentInstallEvidenceDirs.push(...process.env.AGENT_INSTALL_EVIDENCE_DIRS.split(path.delimiter).filter(Boolean));
  }
  if (!evidenceDir) {
    console.error("Usage: node scripts/verify-p0-evidence.cjs <evidence-dir> [--strict-site] [--failure-drill-dir <dir>] [--preflight-dir <dir>...] [--troubleshooting-dir <dir>] [--windows-preflight-dir <dir>] [--install-evidence-dir <dir>] [--agent-install-evidence-dir <dir>...] [--gpu-runtime-dir <dir>] [--gpu-vendor nvidia|amd] [--acceptance-report-file <file>] [--gap-report <file>]");
    process.exit(2);
  }
  const result = verifyEvidenceDirectory(evidenceDir, { strictSite, failureDrillDir, preflightDirs, troubleshootingDir, windowsPreflightDir, installEvidenceDir, agentInstallEvidenceDirs, gpuRuntimeDir, gpuVendor, acceptanceReportFile });
  printResult(result);
  if (gapReportPath) {
    fs.mkdirSync(path.dirname(gapReportPath), { recursive: true });
    fs.writeFileSync(gapReportPath, createEvidenceGapReport(result), "utf8");
  }
  process.exit(result.ok ? 0 : 1);
}

module.exports = {
  createEvidenceGapReport,
  verifyEvidenceDirectory,
};
