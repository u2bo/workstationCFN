import type { ComputePool } from "../types";

export function poolDisabledReason(pool: ComputePool) {
  if (pool.admission_status && !pool.admission_status.allowed) {
    return pool.admission_status.message || pool.admission_status.reason_code || "算力池不可用";
  }
  if (pool.status !== "active") return "算力池未启用";
  return "";
}

export function poolOptionLabel(pool: ComputePool) {
  const gpu = pool.resource_model?.gpu_count ?? pool.total_gpu_count ?? 0;
  const npu = pool.resource_model?.npu_count ?? pool.total_npu_count ?? 0;
  return `${pool.name} · ${pool.pool_type} · GPU ${gpu} · NPU ${npu}`;
}
