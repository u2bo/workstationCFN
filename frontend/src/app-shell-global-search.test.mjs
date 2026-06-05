import test from "node:test";
import assert from "node:assert/strict";

import { buildGlobalSearchResults, filterGlobalSearchGroups, summarizeGlobalHeaderMetrics } from "./app-shell-global-search.ts";

test("global search builds grouped results with detail routes", () => {
  const results = buildGlobalSearchResults({
    nodes: [{ id: "node-1", name: "gpu-worker-01", ip: "10.0.0.12", status: "online", node_role: "worker", node_type: "gpu" }],
    services: [{ id: "svc-1", name: "ollama-01", status: "running", node: { id: "node-1", name: "gpu-worker-01", status: "online" } }],
    computeTasks: [{ id: "task-1", name: "bge-rerank-test", template_id: "rerank", task_type: "rerank", status: "queued", priority: 5, image: "modelscope/rerank:latest" }],
    alerts: [{ id: "alert-1", title: "GPU 温度过高", message: "gpu-worker-01 已超过阈值", severity: "warning", category: "node", source_type: "node", status: "open" }],
    computePools: [{ id: "pool-1", name: "GPU 算力池", pool_type: "gpu", status: "active" }]
  });

  assert.deepEqual(
    results.map((item) => [item.groupLabel, item.title, item.route]),
    [
      ["节点", "gpu-worker-01", "#/nodes/node-1"],
      ["服务", "ollama-01", "#/services/svc-1"],
      ["任务", "bge-rerank-test", "#/tasks/task-1"],
      ["告警", "GPU 温度过高", "#/alerts"],
      ["算力池", "GPU 算力池", "#/compute-pools/pool-1"]
    ]
  );
});

test("global search filters results and keeps category groups", () => {
  const groups = filterGlobalSearchGroups(
    {
      nodes: [{ id: "node-1", name: "cpu-worker-01", ip: "10.0.0.22", status: "online" }],
      services: [{ id: "svc-1", name: "embedding-bge-m3", status: "running" }],
      computeTasks: [{ id: "task-1", name: "rerank-bge-m3", template_id: "rerank", task_type: "rerank", status: "queued", priority: 5, image: "modelscope/rerank:latest" }]
    },
    "bge"
  );

  assert.deepEqual(
    groups.map((group) => [group.groupLabel, group.results.map((item) => item.title)]),
    [
      ["服务", ["embedding-bge-m3"]],
      ["任务", ["rerank-bge-m3"]]
    ]
  );
});

test("global header metrics use node reports and do not fake GPU utilization", () => {
  const metrics = summarizeGlobalHeaderMetrics([
    { id: "node-1", name: "gpu-a", status: "online", node_type: "gpu", accelerator_summary: { gpu_count: 1, utilization_percent: 10 } },
    { id: "node-2", name: "gpu-b", status: "offline", node_type: "gpu", accelerator_summary: { gpu_count: 1, utilization_percent: 30 } },
    { id: "node-3", name: "cpu-a", status: "online", node_type: "cpu", accelerator_summary: { utilization_percent: 99 } }
  ]);

  assert.equal(metrics.onlineText, "在线节点 2/3");
  assert.equal(metrics.gpuUtilizationText, "GPU 利用率 20%");

  const missingGpuMetrics = summarizeGlobalHeaderMetrics([
    { id: "node-1", name: "cpu-a", status: "online", node_type: "cpu", accelerator_summary: { utilization_percent: 99 } }
  ]);

  assert.equal(missingGpuMetrics.gpuUtilizationText, "GPU 利用率 -");
});
