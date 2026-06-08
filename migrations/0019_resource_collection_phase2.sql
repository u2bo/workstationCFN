-- +goose Up
-- +goose NO TRANSACTION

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

-- +goose Down
DROP TABLE IF EXISTS node_device_links;
DROP TABLE IF EXISTS node_network_interfaces;
DROP INDEX IF EXISTS idx_node_hardware_topology_snapshots_node_collected;
DROP TABLE IF EXISTS node_hardware_topology_snapshots;
