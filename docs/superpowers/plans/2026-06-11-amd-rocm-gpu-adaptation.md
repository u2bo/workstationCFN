# AMD ROCm GPU 适配 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:test-driven-development before production code changes. This plan is executed inline in the main session because the user requested not to use subagents.

**Goal:** Add AMD ROCm GPU support across Agent collection, compute-pool resource mapping, K3s task manifests, preflight scripts, frontend configuration, and MVP acceptance docs.

**Architecture:** Keep AMD as a vendor-specific collector and runtime mapping behind the existing generic accelerator model. Do not create a second scheduling path; instead, make GPU runtime resource names configurable and consume the same `resource_mapping.gpu_runtime_resource_name` field already present in compute pools.

**Tech Stack:** Go, SQLite-backed Go server, K3s Job YAML generation, Bash preflight scripts, React, TypeScript, Ant Design, Node static tests.

---

## File Structure Map

- Create: `internal/agent/collector/amd.go`
  - AMD GPU command invocation and parsers for `amd-smi` / `rocm-smi` output samples.
- Modify: `internal/agent/collector/accelerators.go`
  - Append AMD GPU collector to the accelerator list.
- Modify: `internal/agent/collector/collector_test.go`
  - Add AMD parser and topology-link tests.
- Modify: `internal/agent/collector/hardware_topology_linux.go`
  - Use all accelerator collectors, not only NVIDIA, when generating GPU/NIC topology links.
- Modify: `internal/agent/collector/pcie_parse.go`
  - Add a thin topology-link helper so AMD and NVIDIA share the same PCIe/NUMA link path.
- Modify: `internal/server/compute/task_spec.go`
  - Add `TaskGPUResourceName` helper.
- Modify: `internal/server/compute/task_spec_test.go`
  - Cover explicit AMD runtime resource selection and NVIDIA default.
- Modify: `internal/server/compute/job_manifest.go`
  - Use dynamic GPU resource name when rendering GPU limits.
- Modify: `internal/server/compute/job_manifest_test.go`
  - Cover AMD manifest rendering and existing NVIDIA default.
- Modify: `internal/server/compute/pool_resource_model.go`
  - Normalize AMD accelerator runtime resource names.
- Modify: `internal/server/compute/pool_resource_model_test.go`
  - Cover AMD GPU model aggregation.
- Create: `scripts/amd-gpu-runtime-preflight.sh`
  - Linux AMD ROCm runtime preflight.
- Modify: `scripts/gpu-runtime-preflight.sh`
  - Allow `GPU_VENDOR=amd` to delegate or check AMD path while preserving NVIDIA default.
- Modify: `frontend/src/pages/ComputePoolsPage.tsx`
  - Add GPU runtime resource quick options for NVIDIA and AMD ROCm.
- Modify: `docs/product/mvp-acceptance-checklist-and-gap-plan.md`
  - Add AMD GPU support matrix and acceptance items.
- Modify: `scripts/collect-p0-evidence.sh`
  - Collect AMD SMI evidence and pass `GPU_VENDOR` into GPU runtime preflight.
- Modify: `scripts/collect-troubleshooting-bundle.sh`
  - Include AMD SMI evidence in troubleshooting bundles.
- Modify: `scripts/verify-p0-evidence.cjs`
  - Make GPU capacity, SMI evidence, runtime preflight, and service resource checks vendor-aware.
- Modify: `scripts/verify-p0-evidence.test.cjs`
  - Add strict-site AMD evidence verification coverage.

## Tasks

### Task 1: Agent AMD Parser

- [x] Write failing tests for `parseAmdSmiJSON`, `parseRocmSmiText`, and runtime resource name output.
- [x] Run targeted Go collector tests and confirm they fail because AMD parser/topology support is missing.
- [x] Create `amd.go` with command probing and parser helpers.
- [x] Register AMD collector in `Accelerators()`.
- [x] Re-run collector tests.

### Task 2: Dynamic GPU Runtime Resource Name

- [x] Write failing tests for `TaskGPUResourceName` and AMD Job Manifest output.
- [x] Run targeted compute tests and confirm failure.
- [x] Implement resource name helper with default `nvidia.com/gpu`.
- [x] Update Job Manifest rendering to use dynamic resource name.
- [x] Re-run compute tests.

### Task 3: AMD Resource Model Normalization

- [x] Write failing test that AMD accelerator contributes `runtime_resources["amd.com/gpu"]`.
- [x] Implement vendor-based default runtime resource mapping.
- [x] Re-run pool resource model tests.

### Task 4: AMD Runtime Preflight

- [x] Add shell script static test expectation if existing tests inspect scripts.
- [x] Create AMD preflight script with `amd-smi` / `rocm-smi`, `/dev/kfd`, `/dev/dri`, `kubectl`, and device plugin checks.
- [x] Update generic GPU preflight to support `GPU_VENDOR=amd`.
- [x] Run Node script tests that cover preflight packaging/static checks.

### Task 5: Frontend Runtime Selection

- [x] Add NVIDIA / AMD ROCm / custom options in compute pool form.
- [x] Preserve existing free-form resource name behavior.
- [x] Run frontend static/type checks available in the repo.

### Task 5.5: AMD NVIDIA-Parity Topology and Evidence Gate

- [x] Write failing Go tests for AMD optional fan/power-limit fields and AMD GPU/NIC same-NUMA topology links.
- [x] Update AMD parser to emit `fan_speed_percent` and `power_limit_watts` when source tools expose them.
- [x] Update Linux topology to use `Accelerators()` for device links, so AMD `pci_bus_id` participates in existing PCIe/NUMA logic.
- [x] Write failing Node test for strict-site AMD evidence bundle.
- [x] Update P0 verifier to support `GPU_VENDOR=amd` / `--gpu-vendor amd` with `amd.com/gpu`, `amd-smi.txt` or `rocm-smi.txt`.
- [x] Update P0 evidence and troubleshooting collectors to archive AMD SMI evidence.

### Task 6: Docs and Verification

- [x] Update MVP acceptance checklist with AMD support scope.
- [x] Run targeted Go tests with 60s timeout.
- [x] Run script/static tests.
- [x] Run frontend build or targeted checks if available.
- [x] Review final diff for hard-coded NVIDIA leftovers in task scheduling.
