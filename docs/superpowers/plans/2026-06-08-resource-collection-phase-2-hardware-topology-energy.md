# Resource Collection Phase 2 Hardware Topology and Energy Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Close the resource collection Phase 2 loop by collecting, storing, exposing, and displaying network, GPU energy, NUMA, PCIe, NIC, and hardware topology data.

**Architecture:** Extend the Go Agent with focused collectors for fast metrics and low-frequency hardware topology snapshots. Store canonical structured data in the server `nodes` domain with SQLite migrations, keep raw topology evidence only for troubleshooting, and expose it through node detail and hardware-topology APIs. The React UI adds readable node-detail and topology summaries without changing scheduling behavior yet.

**Tech Stack:** Go Agent, Go control plane, SQLite migrations, sqlc-compatible schema, React + TypeScript + Vite + Ant Design, Node static tests, Go unit tests.

---

## 0. Source Documents and Invariants

**Spec:** `docs/superpowers/specs/2026-06-08-resource-collection-phase-2-hardware-topology-energy-design.md`

**Current invariants:**

- `cmd/workstation-server` remains an adapter layer; domain logic belongs in `internal/server/nodes`, `internal/server/compute`, or `internal/server/observability`.
- Agent collection logic belongs in `internal/agent/collector`; app scheduling and HTTP upload belongs in `internal/agent/app`.
- Existing fast resource metrics continue to use `/api/agent/v1/metrics`.
- Existing accelerator inventory and metrics continue to use `/api/agent/v1/accelerators`.
- New hardware topology snapshots use one new Agent endpoint: `/api/agent/v1/hardware-topology`.
- Unknown or unsupported metrics must be represented as `nil` or explicit `unsupported` status, never as fake `0`.
- The first implementation must not enable hard scheduling decisions based on topology; it only exposes data and warnings.

## 1. File Structure Plan

### Database and Server Domain

- Create: `migrations/0019_resource_collection_phase2.sql`
  - Adds accelerator fields, accelerator metric fields, hardware topology snapshots, network interfaces, device links.
- Modify: `internal/server/nodes/agent_report_store.go`
  - Writes network bytes, extended accelerator metrics, hardware topology reports.
- Modify: `internal/server/nodes/read_store.go`
  - Reads latest network metrics, accelerator extended fields, topology summary, NICs, device links.
- Modify: `internal/server/nodes/agent_handlers.go`
  - Adds `AgentHardwareTopologyUploadRequest` and `HandleAgentHardwareTopology`.
- Modify: `internal/server/nodes/handlers.go`
  - Adds handler dependency slots for topology upload and topology read.
- Modify: `internal/server/nodes/response_helpers.go`
  - Adds extended accelerator and resource summary fields.
- Modify: `internal/server/nodes/detail_read.go`
  - Adds topology summary, NICs, and device links to node detail.
- Modify: `internal/server/nodes/response_model.go`
  - Adds JSON fields to `NodeResponse`.
- Modify: `cmd/workstation-server/nodes_agent_adapter.go`
  - Maps raw Agent payload to domain report structs.
- Modify: `cmd/workstation-server/nodes_detail_adapter.go`
  - Wires hardware topology read functions into `NodeRead`.
- Modify: `cmd/workstation-server/nodes_handlers_adapter.go`
  - Wires `RecordAgentHardwareTopology`.
- Modify: `cmd/workstation-server/routes_nodes_adapter.go`
  - Adds `/api/agent/v1/hardware-topology` route and node topology detail route if needed.
- Modify: `internal/server/app/route_builder.go`
  - Adds route binding for the new Agent endpoint and optional authenticated node topology endpoint.

### Agent Collection

- Modify: `internal/agent/config/config.go`
  - Adds topology interval fields.
- Modify: `internal/agent/client/client.go`
  - Adds topology interval response field if server returns it.
- Modify: `internal/agent/app/app.go`
  - Adds low-frequency topology ticker and upload flow.
- Create: `internal/agent/collector/network.go`
  - Collects network counters and interface inventory across Linux/Windows where possible.
- Create: `internal/agent/collector/hardware_topology.go`
  - Defines shared topology snapshot structs and status helpers.
- Create: `internal/agent/collector/hardware_topology_linux.go`
  - Linux command/sysfs collection orchestration.
- Create: `internal/agent/collector/hardware_topology_other.go`
  - Non-Linux fallback that reports supported basic capabilities only.
- Create: `internal/agent/collector/numa_parse.go`
  - Parses `lscpu -J`, `numactl --hardware`, or `/sys/devices/system/node` derived text.
- Create: `internal/agent/collector/pcie_parse.go`
  - Parses `lspci` and sysfs PCI attributes.
- Modify: `internal/agent/collector/nvidia.go`
  - Adds PCI bus, fan speed, power limit, VBIOS, compute mode.
- Modify: `internal/agent/collector/accelerators.go`
  - Keeps accelerator aggregation stable.
- Modify: `internal/agent/logging/operation_logger.go`
  - Logs topology report success/failure without noisy raw payloads.

### Frontend

- Modify: `frontend/src/types.ts`
  - Adds network, accelerator energy, hardware topology, NIC, device link types.
- Modify: `frontend/src/api/client.ts`
  - Adds node hardware topology API client if a separate detail endpoint is created.
- Modify: `frontend/src/pages/NodeDetailPage.tsx`
  - Adds network metrics, energy/temperature block, hardware topology block, extended accelerator columns.
- Modify: `frontend/src/pages/ResourceTopologyPage.tsx`
  - Adds topology readiness and high-speed NIC summary on node cards.
- Modify: `frontend/src/pages/ComputePoolDetailPage.tsx`
  - Adds topology readiness summary to resource model section.
- Modify: `frontend/src/pages/node-metrics-display.test.cjs`
  - Covers new node-detail fields and table columns.
- Modify: `frontend/src/pages/resource-topology-page.test.cjs`
  - Covers topology readiness display.
- Modify: `frontend/src/pages/compute-pools-page.test.cjs`
  - Covers compute pool resource model topology summary.

### Tests

- Modify: `internal/agent/collector/collector_test.go`
  - Adds parser tests for network, NVIDIA extended metrics, NUMA, PCIe.
- Modify: `internal/agent/app/app_test.go`
  - Verifies topology interval default and once-run upload behavior.
- Modify: `internal/server/nodes/agent_report_store_test.go`
  - Verifies network fields, extended accelerator fields, topology snapshot, NIC, device link writes.
- Modify: `internal/server/nodes/read_store_test.go`
  - Verifies latest topology and NIC reads.
- Modify: `internal/server/nodes/handlers_agent_reports_test.go`
  - Verifies new Agent topology endpoint passes payload and bearer token.
- Modify: `internal/server/nodes/detail_read_test.go`
  - Verifies node detail includes topology summary and network metrics.
- Modify: `internal/server/nodes/response_model_test.go`
  - Verifies response includes new fields.

---

## Task 1: Database Migration for Resource Collection Phase 2

**Files:**
- Create: `migrations/0019_resource_collection_phase2.sql`
- Test: `internal/server/app/migrations_test.go`
- Test: `scripts/project-structure.test.cjs`

- [ ] **Step 1: Write migration expectations**

Add a project-structure or migration test assertion that migration `0019_resource_collection_phase2.sql` exists and includes:

```text
node_hardware_topology_snapshots
node_network_interfaces
node_device_links
fan_speed_percent
power_limit_watts
pci_bus_id
```

- [ ] **Step 2: Run the targeted static test and verify it fails**

Run:

```powershell
npm test -- scripts/project-structure.test.cjs
```

Expected: FAIL because migration `0019_resource_collection_phase2.sql` does not exist yet.

- [ ] **Step 3: Add the migration**

Create `migrations/0019_resource_collection_phase2.sql`:

```sql
ALTER TABLE accelerators ADD COLUMN pci_bus_id TEXT;
ALTER TABLE accelerators ADD COLUMN numa_node INTEGER;
ALTER TABLE accelerators ADD COLUMN vbios_version TEXT;
ALTER TABLE accelerators ADD COLUMN compute_mode TEXT;
ALTER TABLE accelerators ADD COLUMN mig_mode TEXT;
ALTER TABLE accelerators ADD COLUMN topology_json TEXT NOT NULL DEFAULT '{}';

ALTER TABLE accelerator_metrics ADD COLUMN fan_speed_percent REAL;
ALTER TABLE accelerator_metrics ADD COLUMN power_limit_watts REAL;
ALTER TABLE accelerator_metrics ADD COLUMN energy_joules REAL;

CREATE TABLE IF NOT EXISTS node_hardware_topology_snapshots (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL,
  summary_json TEXT NOT NULL DEFAULT '{}',
  raw_json TEXT NOT NULL DEFAULT '{}',
  collector_version TEXT,
  collected_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_node_hardware_topology_snapshots_node_collected
  ON node_hardware_topology_snapshots(node_id, collected_at DESC);

CREATE TABLE IF NOT EXISTS node_network_interfaces (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  name TEXT NOT NULL,
  mac_address TEXT,
  ips_json TEXT NOT NULL DEFAULT '[]',
  status TEXT NOT NULL,
  speed_mbps INTEGER,
  duplex TEXT,
  mtu INTEGER,
  driver TEXT,
  pci_bus_id TEXT,
  numa_node INTEGER,
  rx_bytes INTEGER,
  tx_bytes INTEGER,
  rdma_capable INTEGER NOT NULL DEFAULT 0,
  capabilities_json TEXT NOT NULL DEFAULT '{}',
  collected_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(node_id, name)
);

CREATE TABLE IF NOT EXISTS node_device_links (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  source_type TEXT NOT NULL,
  source_id TEXT NOT NULL,
  target_type TEXT NOT NULL,
  target_id TEXT NOT NULL,
  relation_type TEXT NOT NULL,
  distance_score INTEGER,
  status TEXT NOT NULL,
  evidence_json TEXT NOT NULL DEFAULT '{}',
  collected_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(node_id, source_type, source_id, target_type, target_id, relation_type)
);
```

- [ ] **Step 4: Run migration tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/app -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 5: Run static test**

Run:

```powershell
npm test -- scripts/project-structure.test.cjs
```

Expected: PASS.

- [ ] **Step 6: Commit**

```powershell
git add migrations/0019_resource_collection_phase2.sql internal/server/app/migrations_test.go scripts/project-structure.test.cjs
git commit -m "feat: add resource collection phase 2 schema"
```

---

## Task 2: Extend Agent Fast Metrics with Network Counters

**Files:**
- Create: `internal/agent/collector/network.go`
- Modify: `internal/agent/collector/resources.go`
- Modify: `internal/agent/collector/collector_test.go`
- Modify: `internal/agent/logging/operation_logger.go`
- Test: `internal/agent/collector/collector_test.go`
- Test: `internal/agent/logging/logging_test.go`

- [ ] **Step 1: Write failing collector tests**

Add tests to `internal/agent/collector/collector_test.go`:

```go
func TestPayloadIncludesNetworkCountersWhenAvailable(t *testing.T) {
	payload := Payload("node_1")
	if _, ok := payload["network"]; !ok {
		t.Fatalf("expected network metrics in payload: %+v", payload)
	}
}

func TestParseLinuxNetworkStatsSkipsLoopback(t *testing.T) {
	items := []NetworkInterfaceSample{
		{Name: "lo", Status: "up", RxBytes: 100, TxBytes: 200},
		{Name: "ens3", Status: "up", RxBytes: 1000, TxBytes: 2000},
	}
	got := SummarizeNetworkCounters(items)
	if got.RxBytes != 1000 || got.TxBytes != 2000 || got.PrimaryInterface != "ens3" {
		t.Fatalf("unexpected network summary: %+v", got)
	}
}
```

- [ ] **Step 2: Run collector tests and verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/agent/collector -run "TestPayloadIncludesNetworkCounters|TestParseLinuxNetworkStats" -count=1 -timeout=60s
```

Expected: FAIL because network types/functions do not exist.

- [ ] **Step 3: Add network collector**

Create `internal/agent/collector/network.go` with focused types:

```go
type NetworkInterfaceSample struct {
	Name             string
	MACAddress       string
	IPs              []string
	Status           string
	SpeedMbps        int64
	Duplex           string
	MTU              int64
	Driver           string
	PCIBusID         string
	NUMANode         *int64
	RxBytes          int64
	TxBytes          int64
	RDMACapable      bool
	Capabilities     map[string]any
	CollectionStatus string
}

type NetworkCounterSummary struct {
	RxBytes          int64
	TxBytes          int64
	PrimaryInterface string
}
```

Implement:

```go
func NetworkInterfaces() []NetworkInterfaceSample
func NetworkCounters() map[string]any
func SummarizeNetworkCounters(items []NetworkInterfaceSample) NetworkCounterSummary
```

Implementation notes:

- Linux: read `/sys/class/net/<iface>/statistics/rx_bytes` and `tx_bytes`.
- Windows: use PowerShell CIM for adapter status and speed, and `Get-NetAdapterStatistics` for bytes when available.
- Unsupported or failed fields remain absent or nil.
- Skip loopback and likely virtual interfaces for the summary, but keep interface inventory available for topology later.

- [ ] **Step 4: Add network to existing payload**

Modify `internal/agent/collector/resources.go`:

```go
network := NetworkCounters()
payload := map[string]any{
  "node_id": nodeID,
  ...
}
if len(network) > 0 {
  payload["network"] = network
}
```

- [ ] **Step 5: Update resource report logging**

Modify `internal/agent/logging/operation_logger.go` so resource success logs include network if present:

```text
network_rx=<value> network_tx=<value> network_primary=<iface>
```

Do not log IP lists or raw topology.

- [ ] **Step 6: Run tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/agent/collector ./internal/agent/logging -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 7: Commit**

```powershell
git add internal/agent/collector/network.go internal/agent/collector/resources.go internal/agent/collector/collector_test.go internal/agent/logging/operation_logger.go internal/agent/logging/logging_test.go
git commit -m "feat: collect agent network counters"
```

---

## Task 3: Persist Network Metrics in the Server

**Files:**
- Modify: `internal/server/nodes/agent_report_store.go`
- Modify: `cmd/workstation-server/nodes_agent_adapter.go`
- Modify: `internal/server/nodes/read_store.go`
- Modify: `internal/server/nodes/response_helpers.go`
- Modify: `internal/server/nodes/detail_read.go`
- Test: `internal/server/nodes/agent_report_store_test.go`
- Test: `internal/server/nodes/read_store_test.go`
- Test: `internal/server/nodes/detail_read_test.go`

- [ ] **Step 1: Write failing store test**

In `internal/server/nodes/agent_report_store_test.go`, extend `TestRecordAgentMetricsCreatesNodeMetric`:

```go
NetworkRxBytes: 1234,
NetworkTxBytes: 5678,
```

Query:

```sql
SELECT network_rx_bytes, network_tx_bytes FROM node_metrics WHERE id='metric_1'
```

Expected values: `1234`, `5678`.

- [ ] **Step 2: Run target server test and verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/nodes -run TestRecordAgentMetricsCreatesNodeMetric -count=1 -timeout=60s
```

Expected: FAIL because `AgentMetricsReport` has no network fields or insert ignores them.

- [ ] **Step 3: Add network fields to report and insert**

Modify `AgentMetricsReport`:

```go
NetworkRxBytes int64
NetworkTxBytes int64
```

Modify insert SQL to include:

```sql
network_rx_bytes, network_tx_bytes
```

- [ ] **Step 4: Map Agent payload fields in adapter**

Modify `cmd/workstation-server/nodes_agent_adapter.go`:

```go
network := mapValue(payload["network"])
NetworkRxBytes: int64(numberValue(network["rx_bytes"])),
NetworkTxBytes: int64(numberValue(network["tx_bytes"])),
```

Keep missing network fields as zero only at the storage boundary if the column is nullable and the API can still distinguish unknown through missing source. Prefer `sql.NullInt64` if exact unknown support is practical.

- [ ] **Step 5: Expose network fields in latest metric read**

Modify `NodeMetricRecord`:

```go
NetworkRxBytes *int64
NetworkTxBytes *int64
```

Modify `LatestNodeMetric` SELECT and `NodeMetricMap`.

- [ ] **Step 6: Add network to resource summary**

Modify `NodeRead.Build` resource summary:

```go
"network_rx_bytes": metric["network_rx_bytes"],
"network_tx_bytes": metric["network_tx_bytes"],
```

- [ ] **Step 7: Run node tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/nodes -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 8: Commit**

```powershell
git add internal/server/nodes/agent_report_store.go cmd/workstation-server/nodes_agent_adapter.go internal/server/nodes/read_store.go internal/server/nodes/response_helpers.go internal/server/nodes/detail_read.go internal/server/nodes/*_test.go
git commit -m "feat: persist node network metrics"
```

---

## Task 4: Extend NVIDIA Accelerator Collection and Persistence

**Files:**
- Modify: `internal/agent/collector/nvidia.go`
- Modify: `internal/agent/collector/collector_test.go`
- Modify: `internal/server/nodes/agent_report_store.go`
- Modify: `cmd/workstation-server/nodes_agent_adapter.go`
- Modify: `internal/server/nodes/read_store.go`
- Modify: `internal/server/nodes/response_helpers.go`
- Modify: `frontend/src/types.ts`
- Test: `internal/server/nodes/agent_report_store_test.go`
- Test: `internal/server/nodes/read_store_test.go`
- Test: `frontend/src/pages/node-metrics-display.test.cjs`

- [ ] **Step 1: Add parser test for extended NVIDIA CSV**

Refactor `nvidiaSmi` parsing into a pure helper if needed:

```go
func TestParseNvidiaSmiIncludesTopologyAndEnergyFields(t *testing.T) {
	raw := "0, GPU-1, NVIDIA RTX 4090, 00000000:65:00.0, 24576, 4096, 68, 72, 260, 450, 42, 555.42, 95.02, Default"
	items := parseNvidiaSmiCSV(raw)
	item := items[0]
	if item["pci_bus_id"] != "00000000:65:00.0" || item["fan_speed_percent"].(float64) != 42 || item["power_limit_watts"].(float64) != 450 {
		t.Fatalf("extended fields missing: %+v", item)
	}
}
```

- [ ] **Step 2: Run parser test and verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/agent/collector -run TestParseNvidiaSmiIncludesTopologyAndEnergyFields -count=1 -timeout=60s
```

Expected: FAIL.

- [ ] **Step 3: Extend nvidia-smi query**

Modify query fields:

```text
index,uuid,name,pci.bus_id,memory.total,memory.used,utilization.gpu,temperature.gpu,power.draw,power.limit,fan.speed,driver_version,vbios_version,compute_mode
```

Map new fields:

```go
"pci_bus_id":          parts[3],
"fan_speed_percent":   parseNumber(parts[10]),
"power_limit_watts":   parseNumber(parts[9]),
"vbios_version":       parts[12],
"compute_mode":        parts[13],
```

Keep parsing tolerant for older drivers that return fewer fields.

- [ ] **Step 4: Add server report fields**

Extend `AgentAccelerator`:

```go
PCIBusID         string
NUMANode         *int64
VBIOSVersion     string
ComputeMode      string
MIGMode          string
TopologyJSON     string
FanSpeedPercent  *float64
PowerLimitWatts  *float64
EnergyJoules     *float64
```

Update `RecordAgentAccelerators` insert/update and metrics insert.

- [ ] **Step 5: Map raw Agent payload in adapter**

Modify `cmd/workstation-server/nodes_agent_adapter.go`:

```go
PCIBusID: stringValue(item["pci_bus_id"]),
VBIOSVersion: stringValue(item["vbios_version"]),
ComputeMode: stringValue(item["compute_mode"]),
FanSpeedPercent: nullableFloatFromAny(item["fan_speed_percent"]),
PowerLimitWatts: nullableFloatFromAny(item["power_limit_watts"]),
```

If helper functions are missing, add focused helpers in the adapter rather than duplicating broad conversions.

- [ ] **Step 6: Read and respond with extended fields**

Update `NodeAcceleratorRecord`, `ListNodeAccelerators`, and `NodeAcceleratorRecordMap`.

Expose JSON keys:

```json
pci_bus_id
numa_node
fan_speed_percent
power_limit_watts
vbios_version
compute_mode
mig_mode
```

- [ ] **Step 7: Update frontend types**

Modify `NodeAccelerator` in `frontend/src/types.ts`:

```ts
pci_bus_id?: string;
numa_node?: number;
fan_speed_percent?: number;
power_limit_watts?: number;
vbios_version?: string;
compute_mode?: string;
mig_mode?: string;
```

- [ ] **Step 8: Run tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/agent/collector ./internal/server/nodes -count=1 -timeout=60s
npm test -- frontend/src/pages/node-metrics-display.test.cjs
```

Expected: PASS.

- [ ] **Step 9: Commit**

```powershell
git add internal/agent/collector/nvidia.go internal/agent/collector/collector_test.go internal/server/nodes cmd/workstation-server/nodes_agent_adapter.go frontend/src/types.ts frontend/src/pages/node-metrics-display.test.cjs
git commit -m "feat: collect extended accelerator energy fields"
```

---

## Task 5: Add Agent Hardware Topology Snapshot Collector

**Files:**
- Create: `internal/agent/collector/hardware_topology.go`
- Create: `internal/agent/collector/hardware_topology_linux.go`
- Create: `internal/agent/collector/hardware_topology_other.go`
- Create: `internal/agent/collector/numa_parse.go`
- Create: `internal/agent/collector/pcie_parse.go`
- Modify: `internal/agent/collector/network.go`
- Modify: `internal/agent/collector/collector_test.go`

- [ ] **Step 1: Write parser tests**

Add tests:

```go
func TestParseLscpuJSONBuildsNUMANodes(t *testing.T) { ... }
func TestParseLspciDeviceIncludesPCIBusAndNUMA(t *testing.T) { ... }
func TestHardwareTopologyUnsupportedOnNonLinuxHasExplicitStatus(t *testing.T) { ... }
```

Expected fields:

- NUMA node count.
- PCI device `pci_bus_id`.
- Device `numa_node`.
- Unsupported status on non-Linux.

- [ ] **Step 2: Run tests and verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/agent/collector -run "TestParseLscpu|TestParseLspci|TestHardwareTopology" -count=1 -timeout=60s
```

Expected: FAIL because types/functions do not exist.

- [ ] **Step 3: Define shared snapshot structs**

Create `internal/agent/collector/hardware_topology.go`:

```go
type HardwareTopologySnapshot struct {
	NodeID           string
	CollectedAt      string
	CollectorVersion string
	Status           string
	Capabilities     map[string]string
	NUMANodes        []NUMANodeInfo
	PCIeDevices      []PCIeDeviceInfo
	NetworkInterfaces []NetworkInterfaceSample
	DeviceLinks      []DeviceLinkInfo
	Raw              map[string]any
}
```

Use JSON tags matching the spec payload.

- [ ] **Step 4: Implement non-Linux fallback**

Create `internal/agent/collector/hardware_topology_other.go`:

```go
//go:build !linux

func HardwareTopology(nodeID, collectorVersion string) HardwareTopologySnapshot {
	return HardwareTopologySnapshot{
		NodeID: nodeID,
		Status: "unsupported",
		Capabilities: map[string]string{"hardware_topology": "unsupported"},
		NetworkInterfaces: NetworkInterfaces(),
	}
}
```

- [ ] **Step 5: Implement Linux collector orchestration**

Create `internal/agent/collector/hardware_topology_linux.go`:

```go
//go:build linux

func HardwareTopology(nodeID, collectorVersion string) HardwareTopologySnapshot {
	// collect NUMA, PCIe, network inventory, and device links
}
```

Implementation rules:

- Use short command timeouts.
- Prefer `/sys` for stable values.
- Store missing tools as capability `command_missing`.
- Return `partial` if at least one collector succeeds and one fails.

- [ ] **Step 6: Implement parser helpers**

Create parse helpers that are buildable on Windows too:

```go
func parseLscpuJSON(raw string) []NUMANodeInfo
func parseLspciMachineReadable(raw string) []PCIeDeviceInfo
func buildDeviceLinks(gpus []map[string]any, nics []NetworkInterfaceSample, pcie []PCIeDeviceInfo) []DeviceLinkInfo
```

- [ ] **Step 7: Run collector tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/agent/collector -count=1 -timeout=60s
```

Expected: PASS on Windows and Linux.

- [ ] **Step 8: Commit**

```powershell
git add internal/agent/collector/hardware_topology*.go internal/agent/collector/numa_parse.go internal/agent/collector/pcie_parse.go internal/agent/collector/network.go internal/agent/collector/collector_test.go
git commit -m "feat: collect hardware topology snapshots"
```

---

## Task 6: Upload Hardware Topology from Agent

**Files:**
- Modify: `internal/agent/config/config.go`
- Modify: `internal/agent/client/client.go`
- Modify: `internal/agent/app/app.go`
- Modify: `internal/agent/app/app_test.go`
- Modify: `internal/agent/logging/operation_logger.go`
- Modify: `internal/agent/logging/logging_test.go`

- [ ] **Step 1: Write app tests**

In `internal/agent/app/app_test.go`, add:

```go
func TestDefaultTopologyIntervalIsTenMinutes(t *testing.T) { ... }
func TestOnceRunReportsHardwareTopology(t *testing.T) { ... }
```

Expected:

- Default interval is `10*time.Minute`.
- `Run(ctx, once=true)` posts to `/api/agent/v1/hardware-topology` after metrics and accelerators.

- [ ] **Step 2: Run tests and verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/agent/app -run "TestDefaultTopologyInterval|TestOnceRunReportsHardwareTopology" -count=1 -timeout=60s
```

Expected: FAIL.

- [ ] **Step 3: Extend config and registration response**

Add:

```go
TopologyIntervalSeconds int64 `json:"topology_interval_seconds"`
```

Default:

```go
func topologyInterval(config agentconfig.Config) time.Duration {
	if config.TopologyIntervalSeconds <= 0 {
		return 10 * time.Minute
	}
	return time.Duration(config.TopologyIntervalSeconds) * time.Second
}
```

- [ ] **Step 4: Add report method**

In `internal/agent/app/app.go`:

```go
func (c *Client) reportHardwareTopologyWithLog(config agentconfig.Config, ops *agentlogging.OperationLogger) error {
	auth := "Bearer " + config.AgentToken
	snapshot := agentcollector.HardwareTopology(config.NodeID, Version)
	return c.control.Post("/api/agent/v1/hardware-topology", snapshot, auth, nil)
}
```

- [ ] **Step 5: Add topology ticker**

In `Run`:

- Report topology once after successful registration/report.
- Add ticker only when not `once`.
- On ticker failure, log and continue like metrics.

- [ ] **Step 6: Update logs**

Add `TopologySucceeded` or generic operation success log:

```text
hardware topology report succeeded node_id=node_1 status=partial numa_nodes=2 pcie_devices=12 nics=4 links=3
```

- [ ] **Step 7: Run agent tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/agent/app ./internal/agent/config ./internal/agent/client ./internal/agent/logging -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 8: Commit**

```powershell
git add internal/agent/config internal/agent/client internal/agent/app internal/agent/logging
git commit -m "feat: upload hardware topology from agent"
```

---

## Task 7: Server Endpoint and Persistence for Hardware Topology

**Files:**
- Modify: `internal/server/nodes/agent_handlers.go`
- Modify: `internal/server/nodes/handlers.go`
- Modify: `internal/server/nodes/agent_report_store.go`
- Modify: `cmd/workstation-server/nodes_agent_adapter.go`
- Modify: `cmd/workstation-server/nodes_handlers_adapter.go`
- Modify: `cmd/workstation-server/routes_nodes_adapter.go`
- Modify: `internal/server/app/route_builder.go`
- Test: `internal/server/nodes/handlers_agent_reports_test.go`
- Test: `internal/server/nodes/agent_report_store_test.go`
- Test: `internal/server/app/route_builder_test.go`

- [ ] **Step 1: Write endpoint handler test**

In `internal/server/nodes/handlers_agent_reports_test.go`:

```go
func TestHandleAgentHardwareTopologyPassesPayloadAndBearerToken(t *testing.T) { ... }
```

Expected:

- POST `/api/agent/v1/hardware-topology`.
- Handler receives `node_id`, `status`, `network_interfaces`, `device_links`.
- Bearer token is passed.

- [ ] **Step 2: Run handler test and verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/nodes -run TestHandleAgentHardwareTopology -count=1 -timeout=60s
```

Expected: FAIL.

- [ ] **Step 3: Add request and handler**

In `agent_handlers.go`:

```go
type AgentHardwareTopologyUploadRequest struct {
	NodeID string `json:"node_id"`
	Status string `json:"status"`
	CollectorVersion string `json:"collector_version"`
	Capabilities map[string]string `json:"capabilities"`
	NUMANodes []map[string]any `json:"numa_nodes"`
	PCIeDevices []map[string]any `json:"pcie_devices"`
	NetworkInterfaces []map[string]any `json:"network_interfaces"`
	DeviceLinks []map[string]any `json:"device_links"`
	Raw map[string]any `json:"raw"`
}
```

Add `HandleAgentHardwareTopology`.

- [ ] **Step 4: Add domain store report structs**

In `agent_report_store.go`, add:

```go
type AgentHardwareTopologyReport struct {
	SnapshotID string
	NodeID string
	Status string
	SummaryJSON string
	RawJSON string
	CollectorVersion string
	CollectedAtMs int64
	NetworkInterfaces []AgentNetworkInterface
	DeviceLinks []AgentDeviceLink
}
```

Implement `RecordAgentHardwareTopology(sqlDB *sql.DB, req AgentHardwareTopologyReport) error`.

Store:

- One snapshot row.
- Upsert network interfaces by `(node_id, name)`.
- Upsert device links by unique relation.
- Update node `updated_at`.

- [ ] **Step 5: Add adapter mapping**

In `cmd/workstation-server/nodes_agent_adapter.go`, map JSON payload into typed report.

Rules:

- Generate IDs in adapter or domain layer consistently with existing metric ID style.
- Marshal summary and raw using `encoding/json`.
- Do not store bearer token or secrets in raw JSON.

- [ ] **Step 6: Add routes**

Wire:

```text
/api/agent/v1/hardware-topology
```

through:

- `internal/server/app/route_builder.go`
- `cmd/workstation-server/routes_nodes_adapter.go`
- `cmd/workstation-server/nodes_handlers_adapter.go`

- [ ] **Step 7: Run endpoint and store tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/nodes ./internal/server/app -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 8: Commit**

```powershell
git add internal/server/nodes cmd/workstation-server/nodes_agent_adapter.go cmd/workstation-server/nodes_handlers_adapter.go cmd/workstation-server/routes_nodes_adapter.go internal/server/app/route_builder.go internal/server/app/route_builder_test.go
git commit -m "feat: store hardware topology reports"
```

---

## Task 8: Expose Hardware Topology in Node Detail API

**Files:**
- Modify: `internal/server/nodes/read_store.go`
- Modify: `internal/server/nodes/detail_read.go`
- Modify: `internal/server/nodes/response_model.go`
- Modify: `internal/server/nodes/response_helpers.go`
- Modify: `cmd/workstation-server/nodes_detail_adapter.go`
- Test: `internal/server/nodes/read_store_test.go`
- Test: `internal/server/nodes/detail_read_test.go`
- Test: `internal/server/nodes/response_model_test.go`

- [ ] **Step 1: Write failing read tests**

Add tests:

```go
func TestLatestHardwareTopologySummaryReturnsSnapshot(t *testing.T) { ... }
func TestListNodeNetworkInterfacesReturnsLatestInventory(t *testing.T) { ... }
func TestListNodeDeviceLinksReturnsRelations(t *testing.T) { ... }
```

- [ ] **Step 2: Run read tests and verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/nodes -run "TestLatestHardwareTopology|TestListNodeNetwork|TestListNodeDevice" -count=1 -timeout=60s
```

Expected: FAIL.

- [ ] **Step 3: Add read store records**

Add:

```go
type HardwareTopologySummaryRecord struct { ... }
type NodeNetworkInterfaceRecord struct { ... }
type NodeDeviceLinkRecord struct { ... }
```

Add functions:

```go
LatestHardwareTopologySummary(sqlDB *sql.DB, nodeID string) (map[string]any, bool, error)
ListNodeNetworkInterfaces(sqlDB *sql.DB, nodeID string) ([]map[string]any, error)
ListNodeDeviceLinks(sqlDB *sql.DB, nodeID string) ([]map[string]any, error)
```

- [ ] **Step 4: Extend `NodeRead`**

Add dependency fields:

```go
HardwareTopologySummary func(string) map[string]any
NetworkInterfaces func(string) []map[string]any
DeviceLinks func(string) []map[string]any
```

Add fields to `NodeView`:

```go
HardwareTopologySummary map[string]any
NetworkInterfaces []map[string]any
DeviceLinks []map[string]any
```

- [ ] **Step 5: Extend response model**

Add JSON keys:

```go
HardwareTopologySummary map[string]any `json:"hardware_topology_summary,omitempty"`
NetworkInterfaces []map[string]any `json:"network_interfaces,omitempty"`
DeviceLinks []map[string]any `json:"device_links,omitempty"`
```

- [ ] **Step 6: Wire adapter**

Modify `cmd/workstation-server/nodes_detail_adapter.go` to provide read functions using `a.sqlDB`.

- [ ] **Step 7: Run tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/nodes ./cmd/workstation-server -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 8: Commit**

```powershell
git add internal/server/nodes cmd/workstation-server/nodes_detail_adapter.go
git commit -m "feat: expose node hardware topology details"
```

---

## Task 9: Add Frontend Types and Node Detail UI

**Files:**
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/pages/NodeDetailPage.tsx`
- Modify: `frontend/src/pages/node-metrics-display.test.cjs`

- [ ] **Step 1: Write failing frontend static test**

In `frontend/src/pages/node-metrics-display.test.cjs`, assert:

```js
assert.match(types, /interface NodeNetworkInterface/);
assert.match(types, /interface NodeHardwareTopologySummary/);
assert.match(source, /硬件拓扑/);
assert.match(source, /能耗与温度/);
assert.match(source, /network_rx_bytes/);
assert.match(source, /fan_speed_percent/);
assert.match(source, /pci_bus_id/);
```

- [ ] **Step 2: Run test and verify failure**

Run:

```powershell
npm test -- frontend/src/pages/node-metrics-display.test.cjs
```

Expected: FAIL.

- [ ] **Step 3: Add TypeScript interfaces**

In `frontend/src/types.ts`:

```ts
export interface NodeHardwareTopologySummary {
  status?: string;
  last_collected_at?: string;
  numa_node_count?: number;
  pcie_device_count?: number;
  network_interface_count?: number;
  high_speed_nic_count?: number;
  rdma_capable?: boolean;
  warnings?: string[];
}

export interface NodeNetworkInterface {
  id?: string;
  name: string;
  mac_address?: string;
  ips?: string[];
  status?: string;
  speed_mbps?: number;
  driver?: string;
  pci_bus_id?: string;
  numa_node?: number;
  rx_bytes?: number;
  tx_bytes?: number;
  rdma_capable?: boolean;
}
```

Extend `WorkstationNode`.

- [ ] **Step 4: Add node detail UI blocks**

In `NodeDetailPage.tsx` add:

- Resource status: network receive/send.
- Energy card: max temperature, power draw, fan speed, power limit.
- Accelerator columns: PCI Bus ID, NUMA, fan, power limit.
- Hardware topology card: status, NUMA node count, PCIe device count, NIC count, RDMA status.
- NIC table: name, status, speed, driver, MAC, IPs, PCI Bus ID, NUMA.

UI rules:

- Use existing `ConsoleTable`.
- All long values use `DetailValue`.
- Keep squared enterprise card/table style.
- Do not add nested cards inside cards.

- [ ] **Step 5: Run frontend static test**

Run:

```powershell
npm test -- frontend/src/pages/node-metrics-display.test.cjs
```

Expected: PASS.

- [ ] **Step 6: Run frontend typecheck/build**

Run:

```powershell
npm run frontend:typecheck
npm run frontend:build
```

Expected: PASS. Vite chunk warning is acceptable.

- [ ] **Step 7: Commit**

```powershell
git add frontend/src/types.ts frontend/src/pages/NodeDetailPage.tsx frontend/src/pages/node-metrics-display.test.cjs
git commit -m "feat: display node hardware topology metrics"
```

---

## Task 10: Add Topology Readiness to Resource Topology and Compute Pools

**Files:**
- Modify: `internal/server/compute/pool_resource_model.go`
- Modify: `internal/server/compute/pool_resource_model_test.go`
- Modify: `cmd/workstation-server/compute_pool_adapter.go`
- Modify: `internal/server/topology/graph.go`
- Modify: `internal/server/topology/graph_test.go`
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/pages/ResourceTopologyPage.tsx`
- Modify: `frontend/src/pages/ComputePoolDetailPage.tsx`
- Test: `frontend/src/pages/resource-topology-page.test.cjs`
- Test: `frontend/src/pages/compute-pools-page.test.cjs`

- [ ] **Step 1: Write backend resource model tests**

Add expectations:

```go
if model.TopologyReadyNodeCount != 1 || model.HighSpeedNICCount != 2 || model.RDMACapableNodeCount != 1 {
	t.Fatalf("topology readiness missing: %+v", model)
}
```

- [ ] **Step 2: Run backend tests and verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/compute ./internal/server/topology -run "TestBuildPoolResourceModel|TestSummarize" -count=1 -timeout=60s
```

Expected: FAIL.

- [ ] **Step 3: Extend resource model structs**

Add:

```go
TopologyReadyNodeCount int64 `json:"topology_ready_node_count"`
HighSpeedNICCount int64 `json:"high_speed_nic_count"`
RDMACapableNodeCount int64 `json:"rdma_capable_node_count"`
TopologyWarnings []string `json:"topology_warnings,omitempty"`
```

Keep dynamic aggregation from node details/read store, not a separate persisted pool snapshot.

- [ ] **Step 4: Extend topology graph node summary**

Add topology status into `GraphNode` and summary calculation:

```go
HardwareTopologySummary map[string]any
```

Resource topology should show status but not make scheduling decisions.

- [ ] **Step 5: Add frontend static tests**

Assert resource topology and compute pools pages render:

```text
拓扑画像
高速网卡
RDMA
```

- [ ] **Step 6: Update frontend pages**

In `ResourceTopologyPage.tsx`:

- Add topology status chip on node cards.
- Add abnormal filter support for topology failed/expired if current filters can support it without new backend API.

In `ComputePoolDetailPage.tsx`:

- Add topology readiness values to resource model section.

- [ ] **Step 7: Run tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/compute ./internal/server/topology ./cmd/workstation-server -count=1 -timeout=60s
npm test -- frontend/src/pages/resource-topology-page.test.cjs frontend/src/pages/compute-pools-page.test.cjs
```

Expected: PASS.

- [ ] **Step 8: Commit**

```powershell
git add internal/server/compute internal/server/topology cmd/workstation-server/compute_pool_adapter.go frontend/src/types.ts frontend/src/pages/ResourceTopologyPage.tsx frontend/src/pages/ComputePoolDetailPage.tsx frontend/src/pages/resource-topology-page.test.cjs frontend/src/pages/compute-pools-page.test.cjs
git commit -m "feat: surface topology readiness in pools"
```

---

## Task 11: Add Operational Warnings Without Hard Scheduling Enforcement

**Files:**
- Modify: `internal/server/nodes/accelerators.go`
- Modify: `internal/server/nodes/accelerators_test.go`
- Modify: `internal/server/observability/dashboard.go`
- Modify: `internal/server/observability/handlers_dashboard_test.go`
- Modify: `frontend/src/pages/DashboardPage.tsx`
- Modify: `frontend/src/pages/dashboard-page.test.cjs`

- [ ] **Step 1: Write backend warning tests**

Add tests for:

- GPU temperature warning at `>= 80`.
- GPU critical at `>= 88`.
- Power draw near limit at `>= 90%`.
- Topology snapshot status `failed` contributes a warning.

- [ ] **Step 2: Run tests and verify failure**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/nodes ./internal/server/observability -run "TestAcceleratorSummary|TestDashboard" -count=1 -timeout=60s
```

Expected: FAIL.

- [ ] **Step 3: Extend summary helpers**

Add warning fields:

```json
thermal_status
power_status
hardware_topology_status
warnings
```

Do not create alerts in this task unless current observability store already has a clear one-step insert path. This task is warning visibility, not alert-rule engine work.

- [ ] **Step 4: Show warnings in dashboard/node detail**

Dashboard can show aggregate warning count or text in existing abnormal/incident section.

Node detail can show warning chips in the energy and topology blocks.

- [ ] **Step 5: Run tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./internal/server/nodes ./internal/server/observability -count=1 -timeout=60s
npm test -- frontend/src/pages/dashboard-page.test.cjs frontend/src/pages/node-metrics-display.test.cjs
```

Expected: PASS.

- [ ] **Step 6: Commit**

```powershell
git add internal/server/nodes internal/server/observability frontend/src/pages/DashboardPage.tsx frontend/src/pages/dashboard-page.test.cjs frontend/src/pages/node-metrics-display.test.cjs
git commit -m "feat: add hardware resource warning summaries"
```

---

## Task 12: Update Documentation and Acceptance Evidence

**Files:**
- Modify: `docs/api/mvp-data-model-and-api-spec.md`
- Modify: `docs/product/lenovo-requirement-gap-and-delivery-plan.md`
- Modify: `docs/superpowers/specs/2026-06-08-resource-collection-phase-2-hardware-topology-energy-design.md`
- Modify: `scripts/acceptance.static.test.cjs`
- Optional Modify: `scripts/verify-p0-evidence.cjs`

- [ ] **Step 1: Write static docs test**

Add assertions that docs mention:

```text
hardware topology
network_rx_bytes
fan_speed_percent
pci_bus_id
node_hardware_topology_snapshots
```

- [ ] **Step 2: Run static test and verify failure**

Run:

```powershell
npm test -- scripts/acceptance.static.test.cjs
```

Expected: FAIL until docs are updated.

- [ ] **Step 3: Update API/data model docs**

Add:

- New migration tables.
- New Agent endpoint.
- Node detail response fields.
- Windows/Linux support boundary.

- [ ] **Step 4: Update Lenovo gap plan**

Mark resource collection items as:

- GPU temperature/power: implemented before Phase 2, enhanced with fan/power limit.
- Network counters: Phase 2.
- NUMA/PCIe/NIC topology: Phase 2.
- Topology-aware scheduling: future reserved, not hard scheduling yet.

Use UTF-8 safe editing. If the existing file renders garbled in the terminal, use an editor or a careful encoding-aware workflow and verify the rendered text before committing.

- [ ] **Step 5: Update evidence verifier only if required**

Only extend `scripts/verify-p0-evidence.cjs` if the next field acceptance requires topology evidence as a gate. For this implementation, prefer a P1 evidence item instead of making P0 stricter.

- [ ] **Step 6: Run docs/static tests**

Run:

```powershell
npm test -- scripts/acceptance.static.test.cjs
```

Expected: PASS.

- [ ] **Step 7: Commit**

```powershell
git add docs/api/mvp-data-model-and-api-spec.md docs/product/lenovo-requirement-gap-and-delivery-plan.md docs/superpowers/specs/2026-06-08-resource-collection-phase-2-hardware-topology-energy-design.md scripts/acceptance.static.test.cjs scripts/verify-p0-evidence.cjs
git commit -m "docs: document resource collection phase 2"
```

---

## Task 13: Final Verification

**Files:**
- No source changes unless verification reveals issues.

- [ ] **Step 1: Run Go formatting**

Run:

```powershell
npm run go:fmt
```

Expected: command exits 0.

- [ ] **Step 2: Run Go tests**

Run:

```powershell
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go test ./... -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 3: Run frontend/static tests**

Run:

```powershell
npm test
```

Expected: PASS, all tests pass.

- [ ] **Step 4: Run frontend build**

Run:

```powershell
npm run frontend:build
```

Expected: PASS. Vite chunk-size warning is acceptable if unchanged.

- [ ] **Step 5: Build server and agent**

Run:

```powershell
New-Item -ItemType Directory -Force '.tmp\verify-build' | Out-Null
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go build -o .tmp\verify-build\workstation-server.exe ./cmd/workstation-server
$env:GOCACHE='D:\opc\WorkstationCFN\.cache\go-build'; go build -o .tmp\verify-build\workstation-agent.exe ./cmd/workstation-agent
```

Expected: both builds exit 0.

- [ ] **Step 6: Optional live smoke test**

If a Linux worker is available:

```bash
sudo systemctl restart workstation-cfn-agent
sleep 45
curl -H "Authorization: Bearer <admin-token>" http://<server>:63382/api/v1/nodes/<node-id>
```

Expected:

- `resource_summary.network_rx_bytes` or `network_tx_bytes` present.
- `accelerators[].pci_bus_id` present on NVIDIA GPU nodes when `nvidia-smi` supports it.
- `hardware_topology_summary.status` is `ok`, `partial`, or `unsupported`, never empty for a reporting Agent.

- [ ] **Step 7: Check git status**

Run:

```powershell
git status --short --branch
git log --oneline -12
```

Expected: clean working tree except intentional untracked artifacts under `.tmp`, and recent commits match this plan.

---

## Rollout Notes

- Existing nodes without upgraded Agent will simply omit new fields.
- Existing running services and tasks are not affected.
- Existing scheduling decisions are not changed.
- Hardware topology failures should show as `partial`, `unsupported`, or `failed`, not block node onboarding.
- For field delivery, position this as P1 resource visibility and scheduling-preparation capability, not as mature topology-aware scheduling.

## Stop Conditions

Stop and reassess if any of these happen:

- Migration requires rewriting existing `0001_init_schema.sql` rather than forward-only `0019`.
- New collectors require admin/root-only commands for the common Linux path.
- Frontend page becomes visually overloaded; split into tabs or collapsible sections before adding more tables.
- Hardware topology raw payload includes secrets, tokens, or excessive command output.
- Topology data starts to influence scheduling hard decisions before product approval.

