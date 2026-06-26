const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = path.join(process.cwd(), "frontend");
const read = (file) => fs.readFileSync(path.join(root, file), "utf8");

test("resource topology page is wired into navigation route permissions and api", () => {
  const app = read("src/App.tsx");
  const config = read("src/app-shell-config.ts");
  const client = read("src/api/client.ts");
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");

  assert.match(config, /topologyView:\s*"topology:view"/);
  assert.match(config, /key:\s*"topology"[\s\S]*label:\s*"资源拓扑"[\s\S]*route:\s*"#\/topology"/);
  assert.match(app, /ResourceTopologyPage/);
  assert.match(app, /hash === "#\/topology"/);
  assert.match(client, /resourceTopology:\s*\(\)\s*=>\s*request<ResourceTopologyResponse>\("\/api\/v1\/resource-topology"\)/);
  assert.match(page, /资源拓扑/);
});

test("resource topology frontend contract exposes typed data and grouped canvas layout", () => {
  const types = read("src/types.ts");
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");

  assert.match(types, /export interface ResourceTopologyResponse/);
  assert.match(types, /export interface ResourceTopologyEdge/);
  assert.match(types, /export interface ResourceTopologyNode/);
  assert.match(types, /export interface ResourceTopologyTask/);
  assert.match(page, /useQuery\(\{ queryKey:\s*\["resource-topology"\]/);
  assert.match(page, /apiClient\.resourceTopology/);
  assert.match(page, /topology-summary-grid/);
  assert.match(page, /topology-canvas/);
  assert.match(page, /topology-pool-section/);
  assert.match(page, /Drawer/);
  assert.match(page, /只看异常/);
  assert.match(page, /算力池/);
  assert.match(page, /节点/);
  assert.match(page, /服务/);
  assert.match(page, /任务/);
});

test("resource topology page supports filters abnormal mode and detail navigation", () => {
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");
  const styles = read("src/styles/theme.css");

  assert.match(page, /filteredPools/);
  assert.match(page, /abnormalOnly/);
  assert.match(page, /selectedObject/);
  assert.match(page, /navigate\(`?#\/nodes\/\$\{/);
  assert.match(page, /navigate\(`?#\/services\/\$\{/);
  assert.match(page, /navigate\(`?#\/tasks\/\$\{/);
  assert.match(page, /navigate\(`?#\/compute-pools\/\$\{/);
  assert.match(page, /navigate\(`?#\/compute-queues\/\$\{/);
  assert.match(page, /navigate\(`?#\/compute-quotas\/\$\{/);
  assert.match(page, /navigate\("#\/alerts"\)/);
  assert.match(styles, /\.topology-summary-grid/);
  assert.match(styles, /\.topology-node-card[\s\S]*border-radius:\s*0/);
});

test("resource topology defaults to diagram view while preserving list view", () => {
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");
  const styles = read("src/styles/theme.css");

  assert.match(page, /type TopologyViewMode = "diagram" \| "list"/);
  assert.match(page, /useState<TopologyViewMode>\("diagram"\)/);
  assert.match(page, /Segmented/);
  assert.match(page, /value:\s*"diagram"[\s\S]*label:\s*"拓扑图"/);
  assert.match(page, /value:\s*"list"[\s\S]*label:\s*"列表"/);
  assert.match(page, /topology-diagram-canvas/);
  assert.match(page, /topology-list-view/);
  assert.match(styles, /\.topology-diagram-canvas/);
  assert.match(styles, /background-image:[\s\S]*linear-gradient/);
  assert.match(styles, /\.topology-diagram-platform/);
});

test("resource topology diagram uses a draggable React Flow canvas with persisted layout", () => {
  const packageJson = read("package.json");
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");
  const styles = read("src/styles/theme.css");

  assert.match(packageJson, /"@xyflow\/react"/);
  assert.match(page, /from "@xyflow\/react"/);
  assert.match(page, /ReactFlow/);
  assert.match(page, /Background/);
  assert.match(page, /Controls/);
  assert.match(page, /MiniMap/);
  assert.match(page, /nodeTypes/);
  assert.match(page, /topologyLayoutStorageKey/);
  assert.match(page, /localStorage\.getItem\(topologyLayoutStorageKey\)/);
  assert.match(page, /localStorage\.setItem\(topologyLayoutStorageKey/);
  assert.match(page, /onNodeDragStop/);
  assert.match(page, /resetDiagramLayout/);
  assert.match(page, /重置布局/);
  assert.match(styles, /\.react-flow__node-topologyPoolNode/);
  assert.match(styles, /\.topology-flow-node/);
});

test("resource topology diagram uses readable layered layout visible edges and selection highlighting", () => {
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");
  const styles = read("src/styles/theme.css");

  assert.match(page, /platformX\s*=\s*80/);
  assert.match(page, /poolX\s*=\s*500/);
  assert.match(page, /nodeX\s*=\s*900/);
  assert.match(page, /topologyFlowPosition\("platform:control-plane",\s*\{\s*x:\s*platformX/);
  assert.match(page, /isTopologyObjectSelected/);
  assert.match(page, /selectedTopologyIDs/);
  assert.match(page, /topology-flow-node-selected/);
  assert.match(page, /topology-flow-edge-highlight/);
  assert.match(page, /metrics:\s*\[tone\.text,\s*`任务 \$\{group\.tasks\.length\}`\]/);
  assert.doesNotMatch(page, /`调度器 \$\{node\.scheduler_status\?\.status/);
  assert.match(styles, /\.react-flow__edge\.topology-flow-edge-normal path/);
  assert.match(styles, /\.react-flow__edge\.topology-flow-edge-highlight path/);
  assert.match(styles, /\.topology-flow-node-selected/);
  assert.match(styles, /\.topology-diagram-canvas[\s\S]*background-color:\s*#fbfcfa/);
  assert.match(styles, /\.topology-diagram-canvas \.react-flow__minimap[\s\S]*opacity:\s*0\.72/);
});

test("resource topology diagram exposes handles dynamic spacing and status sidebars", () => {
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");
  const styles = read("src/styles/theme.css");

  assert.match(page, /Handle,/);
  assert.match(page, /<Handle[\s\S]*type="target"[\s\S]*position=\{Position\.Left\}/);
  assert.match(page, /<Handle[\s\S]*type="source"[\s\S]*position=\{Position\.Right\}/);
  assert.match(page, /topologyGroupHeight/);
  assert.match(page, /topologyNodeSpacing/);
  assert.doesNotMatch(page, /nodeIndex\s*\*\s*88/);
  assert.match(page, /function topologyPoolTone/);
  assert.match(page, /function topologyNodeTone/);
  assert.match(page, /tone:\s*topologyNodeTone\(node\)/);
  assert.match(styles, /\.topology-flow-handle/);
  assert.match(styles, /\.topology-flow-node-offline/);
  assert.match(styles, /\.topology-flow-node-disabled/);
  assert.match(styles, /\.topology-flow-node-online/);
});

test("resource topology diagram defaults to an overview zoom instead of an oversized crop", () => {
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");

  assert.match(page, /const topologyFitViewOptions = \{\s*padding:\s*0\.36,\s*maxZoom:\s*0\.72\s*\}/);
  assert.match(page, /fitViewOptions=\{topologyFitViewOptions\}/);
  assert.match(page, /flowInstance\?\.fitView\(\{ \.\.\.topologyFitViewOptions,\s*duration:\s*240 \}\)/);
  assert.match(page, /topologyInitialViewApplied/);
  assert.match(page, /flowInstance\.fitView\(\{ \.\.\.topologyFitViewOptions,\s*duration:\s*160 \}\)/);
}
);

test("resource topology list view uses consistent workload chips and topology status markers", () => {
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");
  const styles = read("src/styles/theme.css");

  assert.match(page, /diagramPoolGroups\.map\(\(group\)\s*=>/);
  assert.match(page, /const poolTone = topologyPoolTone\(group\)/);
  assert.match(page, /topology-pool-section-\$\{poolTone\.tone\}/);
  assert.match(page, /const nodeCardTone = alertCount \? "danger" : topologyNodeTone\(node\)/);
  assert.match(page, /topology-node-card-\$\{nodeCardTone\}/);
  assert.match(page, /className="topology-chip topology-chip-workload"/);
  assert.match(page, /className="topology-chip-label"/);
  assert.match(styles, /\.topology-pool-section-online/);
  assert.match(styles, /\.topology-pool-section-offline/);
  assert.match(styles, /\.topology-node-card-online/);
  assert.match(styles, /\.topology-node-card-offline/);
  assert.match(styles, /\.topology-node-workloads[\s\S]*grid-template-columns:\s*repeat\(auto-fit,\s*minmax\(220px,\s*1fr\)\)/);
  assert.match(styles, /\.topology-chip-workload[\s\S]*max-width:\s*none/);
  assert.match(styles, /\.topology-chip-label[\s\S]*text-overflow:\s*ellipsis/);
});

test("resource topology surfaces pool admission and resource model state", () => {
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");

  assert.match(page, /admission_status/);
  assert.match(page, /POOL_IN_MAINTENANCE|POOL_NOT_SCHEDULABLE/);
  assert.match(page, /resource_model/);
});

test("resource topology surfaces hardware topology readiness", () => {
  const page = read("src/pages/topology/ResourceTopologyPage.tsx");
  const types = read("src/types.ts");

  assert.match(types, /topology_ready_node_count/);
  assert.match(types, /high_speed_nic_count/);
  assert.match(types, /rdma_capable_node_count/);
  assert.match(page, /hardware_topology_summary/);
  assert.match(page, /拓扑就绪/);
  assert.match(page, /高速网卡 \/ RDMA/);
});
